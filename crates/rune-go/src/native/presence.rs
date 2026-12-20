//! A prompt consumes its reply, even when the window closes before delivery.
use super::{EmbedHandle, EmbedState, Error, TestRuntime, checked};
use rune::{UserPresenceError, UserPresenceOptions, UserPresenceResult};
use std::ffi::{CStr, c_char};
use std::panic::{AssertUnwindSafe, catch_unwind};

struct Reply {
    token: usize,
    send: extern "C" fn(usize, u8),
    status: u8,
}

impl Reply {
    fn finish(mut self, result: UserPresenceResult) {
        self.status = match result {
            Ok(()) => 0,
            Err(UserPresenceError::Unavailable) => 1,
            Err(UserPresenceError::NotEnrolled) => 2,
            Err(UserPresenceError::Cancelled) => 3,
            Err(UserPresenceError::LockedOut) => 4,
            Err(_) => 5,
        };
    }
}

impl Drop for Reply {
    fn drop(&mut self) {
        (self.send)(self.token, self.status);
    }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_presence(
    handle: *const EmbedHandle,
    reason: *const c_char,
    fallback: bool,
    token: usize,
    send: extern "C" fn(usize, u8),
) {
    let reply = Reply {
        token,
        send,
        status: 3,
    };
    drop(catch_unwind(AssertUnwindSafe(move || {
        // SAFETY: Go holds its handle lock and lends reason only for this call.
        let (host, reason) = unsafe { (&*handle, CStr::from_ptr(reason)) };
        if !host.is_mounted() {
            return;
        }
        let Ok(reason) = reason.to_str() else {
            reply.finish(Err(UserPresenceError::Failed("Invalid reason".into())));
            return;
        };
        let options = UserPresenceOptions::new(reason).allow_device_credential(fallback);
        if let Err(error) = options.validate() {
            reply.finish(Err(error));
            return;
        }
        host.app_handle().update_if(move |_, tx| {
            tx.request_user_presence(options, move |_: &mut EmbedState, result, _| {
                reply.finish(result);
            });
            false
        });
    })));
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_resolve_presence(rt: *mut TestRuntime, verified: bool) -> Error {
    checked(|| {
        let result = if verified {
            Ok(())
        } else {
            Err(UserPresenceError::Cancelled)
        };
        // SAFETY: only the active headless replay owns this runtime on its OS thread.
        unsafe { &mut *rt }
            .resolve_user_presence(result)
            .map_err(|e| e.to_string())
    })
}
