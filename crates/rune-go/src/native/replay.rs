//! Replay owns the runtime on one locked thread. Capture returns independent
//! bytes so Go can keep the image after the next frame or after shutdown.
use super::{Error, NodeId, TestRuntime, checked};

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_viewport(
    rt: *mut TestRuntime,
    w: f32,
    h: f32,
    scale: f32,
    dark: bool,
    top: f32,
    right: f32,
    bottom: f32,
    left: f32,
    keyboard: f32,
) -> Error {
    checked(|| {
        if [w, h, scale].iter().any(|v| !v.is_finite() || *v <= 0.)
            || [top, right, bottom, left, keyboard]
                .iter()
                .any(|v| !v.is_finite() || *v < 0.)
        {
            return Err("Invalid viewport dimensions or insets".into());
        }
        // SAFETY: the driver has exclusive access on the runtime thread.
        let runtime = unsafe { &mut *rt };
        runtime.set_viewport((w, h), scale);
        runtime.set_safe_area([top, right, bottom, left]);
        runtime.set_keyboard_inset(keyboard);
        runtime.set_system_dark(dark);
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_pointer(rt: *mut TestRuntime, action: u8, x: f32, y: f32) -> Error {
    checked(|| {
        if !x.is_finite() || !y.is_finite() {
            return Err("Invalid pointer position".into());
        }
        // SAFETY: the driver has exclusive access on the runtime thread.
        let runtime = unsafe { &mut *rt };
        match action {
            0 => runtime.pointer_move(x, y),
            1 => runtime.pointer_down(x, y),
            2 => runtime.pointer_up(x, y),
            3 => runtime.secondary_down(x, y),
            4 => runtime.secondary_up(x, y),
            _ => return Err("Unknown pointer action".into()),
        }
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_settle(rt: *mut TestRuntime) -> Error {
    checked(|| {
        // SAFETY: the driver has exclusive access on the runtime thread.
        let runtime = unsafe { &mut *rt };
        runtime.frame(0.);
        runtime.settle_all();
        runtime.frame(0.);
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_bounds(
    rt: *const TestRuntime,
    id: u32,
    rect: *mut [f32; 4],
    mounted: *mut bool,
) -> Error {
    checked(|| {
        // SAFETY: the driver has exclusive access on the runtime thread.
        let bounds = unsafe { &*rt }.presented(&NodeId(id).element_key());
        // SAFETY: the C caller provides four writable floats and one separate bool.
        unsafe {
            *mounted = bounds.is_some();
            *rect = bounds.map_or([0.; 4], |(r, _)| r);
        }
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_capture(
    rt: *mut TestRuntime,
    id: u32,
    data: *mut *mut u8,
    len: *mut usize,
) -> Error {
    checked(|| {
        // SAFETY: the driver has exclusive access on the runtime thread.
        let pixels = unsafe { &mut *rt }.capture_subtree_pixels(&NodeId(id).element_key())?;
        let png = pixels
            .to_png()
            .map_err(|e| e.to_string())?
            .into_boxed_slice();
        // SAFETY: the caller supplies two distinct writable slots and will return
        // the exact pointer and length to rune_go_free_png after copying.
        unsafe {
            *len = png.len();
            *data = Box::into_raw(png).cast::<u8>();
        }
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_free_png(data: *mut u8, len: usize) {
    // SAFETY: this is the original boxed slice produced by rune_go_capture.
    drop(unsafe { Box::from_raw(std::ptr::slice_from_raw_parts_mut(data, len)) });
}
