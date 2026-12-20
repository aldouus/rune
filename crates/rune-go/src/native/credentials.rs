//! Exact-account operations never enter the patch queue or the event log.
use super::{Error, checked};
use rune::credentials::Credentials;
use std::ffi::{CStr, c_char};

#[unsafe(no_mangle)]
extern "C" fn rune_go_persistent_credentials() -> bool {
    Credentials::system().is_persistent()
}

unsafe fn names<'a>(
    service: *const c_char,
    account: *const c_char,
) -> Result<(&'a str, &'a str), String> {
    // SAFETY: the caller keeps both NUL-terminated names alive for this call.
    let (service, account) = unsafe { (CStr::from_ptr(service), CStr::from_ptr(account)) };
    Ok((
        service.to_str().map_err(|e| e.to_string())?,
        account.to_str().map_err(|e| e.to_string())?,
    ))
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_read_secret(
    service: *const c_char,
    account: *const c_char,
    token: usize,
    copy: extern "C" fn(usize, *const u8, usize),
) -> Error {
    checked(|| {
        // SAFETY: Go lends the strings and callback token until we return.
        let (service, account) = unsafe { names(service, account)? };
        if let Some(value) = Credentials::system()
            .read_account(service, account)
            .map_err(|e| e.to_string())?
        {
            let bytes = value.secret();
            if bytes.len() > i32::MAX as usize {
                return Err("Credential is too large".into());
            }
            copy(token, bytes.as_ptr(), bytes.len());
        }
        Ok(())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_write_secret(
    service: *const c_char,
    account: *const c_char,
    secret: *const u8,
    size: usize,
) -> Error {
    checked(|| {
        // SAFETY: Go lends both strings and pins the input for the duration of the call.
        let (service, account) = unsafe { names(service, account)? };
        let secret = if size == 0 {
            &[]
        } else {
            // SAFETY: Go passes a readable slice with exactly size bytes.
            unsafe { std::slice::from_raw_parts(secret, size) }
        };
        Credentials::system()
            .write_account(service, account, secret)
            .map_err(|e| e.to_string())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_delete_secret(
    service: *const c_char,
    account: *const c_char,
) -> Error {
    checked(|| {
        // SAFETY: both Go strings remain valid until we return.
        let (service, account) = unsafe { names(service, account)? };
        Credentials::system()
            .delete_account(service, account)
            .map(|_| ())
            .map_err(|e| e.to_string())
    })
}
