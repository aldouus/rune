//! Native ABI for the Go package.
//!
//! The caller owns each box. Only the handle can cross threads. The app and test runtime
//! stay on the creating OS thread. No Go pointers survive a call.

#![allow(unsafe_code)]

mod credentials;
mod menu;
mod notifications;
mod picker;
mod presence;
mod replay;
mod voice;
mod window;

use std::ffi::{CStr, CString, c_char};
use std::panic::{AssertUnwindSafe, catch_unwind};
use std::ptr;
use std::sync::Arc;

use rune::{App, Env, Key, KeyEvent, Mods, Runtime};
use rune_embed::{
    EmbedHandle, EmbedOptions, EmbedState, NodeId, build_app, encode_event_json, parse_command_json,
};
use rune_host::app::shell_hooks::MenuGuard;

type Window = App<EmbedState>;
struct TestRuntime {
    menu: MenuGuard,
    runtime: Runtime<EmbedState>,
}

impl std::ops::Deref for TestRuntime {
    type Target = Runtime<EmbedState>;
    fn deref(&self) -> &Self::Target {
        &self.runtime
    }
}

impl std::ops::DerefMut for TestRuntime {
    fn deref_mut(&mut self) -> &mut Self::Target {
        &mut self.runtime
    }
}
type Error = *mut c_char;

fn checked(f: impl FnOnce() -> Result<(), String>) -> Error {
    match catch_unwind(AssertUnwindSafe(f)) {
        Ok(Ok(())) => ptr::null_mut(),
        Ok(Err(message)) => CString::new(message.replace('\0', "\\0"))
            .unwrap()
            .into_raw(),
        Err(_) => c"Rune panicked".to_owned().into_raw(),
    }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_free_string(value: *mut c_char) {
    // SAFETY: Go returns each non-null CString::into_raw result once.
    drop(unsafe { CString::from_raw(value) });
}

// The callback copies a borrowed event and returns immediately. A null event releases
// the cgo.Handle only after the last in-flight callback returns.
struct Sink {
    token: usize,
    send: extern "C" fn(usize, *const u8, usize),
}

impl Sink {
    fn emit(&self, event: rune_embed::EmbedEvent) {
        let json = encode_event_json(&event).unwrap_or_else(|_| {
            r#"{"type":"error","message":"Rune could not encode the event"}"#.into()
        });
        (self.send)(self.token, json.as_ptr(), json.len());
    }
}

impl Drop for Sink {
    fn drop(&mut self) {
        (self.send)(self.token, ptr::null(), 0);
    }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_new_with_menu(
    title: *const c_char,
    menu: *const c_char,
    opts: window::Options,
    token: usize,
    send: extern "C" fn(usize, *const u8, usize),
    window: *mut *mut Window,
    handle: *mut *mut EmbedHandle,
) -> Error {
    let sink = Arc::new(Sink { token, send });
    checked(move || {
        // SAFETY: Go supplies a NUL-terminated string valid for this call.
        let title = unsafe { CStr::from_ptr(title) }
            .to_str()
            .map_err(|e| e.to_string())?;
        let options = EmbedOptions::new()
            .size(opts.width, opts.height)
            .transparent(opts.transparent)
            .fit_content_height(opts.fit);
        let (app, host) = build_app(options);
        let app = opts.apply(app)?;
        let app = if menu.is_null() {
            app
        } else {
            // SAFETY: Go lends the nul-terminated menu description for this call.
            let json = unsafe { CStr::from_ptr(menu) }
                .to_str()
                .map_err(|e| e.to_string())?;
            menu::install(app, &sink, json)?
        };
        if !title.is_empty() {
            let title = title.to_owned();
            host.app_handle().update_if(move |_, tx| {
                tx.set_title(title);
                false
            });
        }
        // A closing window can cancel readiness. A pending hook must not
        // keep the Go callback alive after the event sink is removed.
        let ready = Arc::downgrade(&sink);
        let app = app.on_ready(move |_| {
            if let Some(sink) = ready.upgrade() {
                let json = br#"{"type":"ready"}"#;
                (sink.send)(sink.token, json.as_ptr(), json.len());
            }
        });
        host.set_on_event(move |event| sink.emit(event));
        // SAFETY: Go provides two writable out-pointers and assumes ownership on success.
        unsafe {
            *window = Box::into_raw(Box::new(app.args([])));
            *handle = Box::into_raw(Box::new(host));
        }
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_dispatch(
    handle: *const EmbedHandle,
    command: *const u8,
    len: usize,
) -> Error {
    checked(|| {
        // SAFETY: Go holds the handle lock and pins the nonempty JSON buffer
        // for the duration of the call. The parsed command owns its data.
        let (host, raw) = unsafe { (&*handle, std::slice::from_raw_parts(command, len)) };
        if !host.is_mounted() {
            return Err("Rune closed the host".into());
        }
        let json = std::str::from_utf8(raw).map_err(|e| e.to_string())?;
        let cmd = parse_command_json(json).map_err(|e| e.to_string())?;
        host.dispatch(cmd);
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_release(handle: *mut EmbedHandle) {
    // SAFETY: Go has excluded all dispatch calls and transfers ownership once.
    let host = unsafe { Box::from_raw(handle) };
    host.clear_on_event();
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_cancel(window: *mut Window) {
    // SAFETY: the caller cancels an unstarted app once on its creating thread.
    drop(unsafe { Box::from_raw(window) });
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_run(window: *mut Window) -> Error {
    // Go owns the process. Return to main so it can finish event delivery
    // and run deferred cleanup instead of exiting from Rust.
    #[cfg(not(any(target_os = "android", target_os = "ios")))]
    rune::orderly_exit();
    // SAFETY: the caller transfers the app once on its creating thread.
    checked(|| unsafe { Box::from_raw(window) }.try_run())
}

#[cfg(target_os = "ios")]
#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_view(window: *mut Window, view: *mut *mut std::ffi::c_void) -> Error {
    checked(|| {
        // SAFETY: the UIKit caller supplies an owned app and writable pointer on the main thread.
        unsafe { *view = rune::ios::view_app(*Box::from_raw(window)) };
        Ok(())
    })
}

#[cfg(target_os = "android")]
#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_load(vm: *mut std::ffi::c_void, start: extern "C" fn()) -> i32 {
    static ENTRY: std::sync::OnceLock<extern "C" fn()> = std::sync::OnceLock::new();
    if ENTRY.set(start).is_err() {
        return -1;
    }
    // SAFETY: the Go JNI_OnLoad export passes ART's JavaVM and a process-lifetime entry point.
    unsafe { rune::__android::jni_on_load(vm, || ENTRY.get().unwrap()()) }
}

#[cfg(target_os = "android")]
#[unsafe(no_mangle)]
extern "C" fn rune_go_android_dir(cache: bool) -> *mut c_char {
    let path = if cache {
        rune::android::cache_dir()
    } else {
        rune::android::files_dir()
    };
    path.and_then(|p| CString::new(p.as_os_str().as_encoded_bytes()).ok())
        .map_or(ptr::null_mut(), CString::into_raw)
}

// Exercise the same AppHandle, queue and callbacks without a platform event loop.
#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_headless(
    window: *mut Window,
    width: f32,
    height: f32,
    out: *mut *mut TestRuntime,
) -> Error {
    checked(|| {
        // SAFETY: the creating thread consumes the app and supplies a writable runtime slot.
        let app = unsafe { Box::from_raw(window) };
        let mut menu = MenuGuard::attach(&app.shared, true);
        menu.drain();
        let mut runtime = app.headless_runtime_with_on_ready((width, height), Env::default());
        // A replay owns its clipboard. Copy and paste must never touch a
        // user's clipboard or carry a value to the next replay.
        runtime.use_clipboard(&rune::clipboard::memory());
        let rt = TestRuntime { menu, runtime };
        // SAFETY: the caller owns this slot and will release the runtime on the same thread.
        unsafe { *out = Box::into_raw(Box::new(rt)) };
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_frame(rt: *mut TestRuntime, dt: f64) -> Error {
    checked(|| {
        // SAFETY: the driver has exclusive access on the runtime thread.
        unsafe { &mut *rt }.frame(dt);
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_click(rt: *mut TestRuntime, id: u32) -> Error {
    checked(|| {
        // SAFETY: the driver has exclusive access on the runtime thread.
        let runtime = unsafe { &mut *rt };
        // Runtime::try_click resets sticky lists as if a session just opened.
        // Use its clipped hit point with the same scroll policy as Settle.
        runtime.core_mut().settle_reveal();
        runtime.frame(1. / 60.);
        let (x, y) = runtime
            .core()
            .find_click_point(&NodeId(id).element_key())
            .map_err(|e| e.to_string())?;
        runtime.pointer_move(x, y);
        runtime.pointer_down(x, y);
        runtime.pointer_up(x, y);
        runtime.frame(1. / 60.);
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_key(rt: *mut TestRuntime, text: *const c_char) -> Error {
    checked(|| {
        let key = if text.is_null() {
            Key::Enter
        } else {
            // SAFETY: Go supplies a NUL-terminated string for this call.
            Key::Text(
                unsafe { CStr::from_ptr(text) }
                    .to_str()
                    .map_err(|e| e.to_string())?
                    .into(),
            )
        };
        // SAFETY: the driver has exclusive access on the runtime thread.
        unsafe { &mut *rt }.key(KeyEvent {
            key,
            mods: Mods::default(),
        });
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_end(rt: *mut TestRuntime) {
    // SAFETY: Go releases the owned runtime once on its creating thread.
    drop(unsafe { Box::from_raw(rt) });
}
