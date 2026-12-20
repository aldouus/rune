//! Native notification commands are not part of the embed protocol.
use super::{Error, checked};
use rune_json::Value;
use rune_notify::{self as notify, Notification, Permission, PermissionOptions};
use std::ffi::{CStr, c_char};
use std::panic::{AssertUnwindSafe, catch_unwind};
use std::time::Duration;

const PAYLOAD: &str = "payload";

type ClickFn = extern "C" fn(*const u8, usize, *const u8, usize, *const u8, usize);

#[unsafe(no_mangle)]
extern "C" fn rune_go_notifications(click: ClickFn) -> Error {
    checked(|| {
        if notify::is_headless() {
            return Ok(());
        }
        notify::prepare();
        notify::on_click(move |event| {
            let action = event.action().unwrap_or_default();
            let data = event.get(PAYLOAD).unwrap_or_default();
            if event.id.len() <= 65536 && action.len() <= 65536 && data.len() <= 65536 {
                click(
                    event.id.as_ptr(),
                    event.id.len(),
                    action.as_ptr(),
                    action.len(),
                    data.as_ptr(),
                    data.len(),
                );
            }
        });
        Ok(())
    })
}

fn field<'a>(v: &'a Value, key: &str) -> &'a str {
    v.get(key).and_then(Value::as_str).unwrap_or_default()
}

fn parse(input: &str) -> Result<Notification, String> {
    let v = rune_json::parse_owned(input).map_err(|e| e.to_string())?;
    let id = field(&v, "id");
    let title = field(&v, "title");
    if id.is_empty() || title.is_empty() {
        return Err("Missing notification ID or title".into());
    }
    let mut n = Notification::new(id, title).body(field(&v, "body"));
    if !field(&v, "group").is_empty() {
        n = n.group(field(&v, "group"));
    }
    if !field(&v, PAYLOAD).is_empty() {
        n = n.info(PAYLOAD, field(&v, PAYLOAD));
    }
    if let Some(true) = v.get("sound").and_then(Value::as_bool) {
        n = n.sound(true);
    }
    if let Some(seconds) = v.get("expires").and_then(Value::as_u64).filter(|s| *s > 0) {
        n = n.expires_after(Duration::from_secs(seconds));
    }
    if let Some(actions) = v.get("actions").and_then(Value::as_array) {
        for action in actions {
            let (id, label) = (field(action, "id"), field(action, "label"));
            if id.is_empty() || label.is_empty() {
                return Err("Missing action ID or label".into());
            }
            n = n.action(id, label);
        }
    }
    Ok(n)
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_notify(command: u8, value: *const c_char, count: u32) -> Error {
    checked(|| {
        // SAFETY: Go lends a NUL-terminated UTF-8 string while this command runs.
        let value = unsafe { CStr::from_ptr(value) }
            .to_str()
            .map_err(|e| e.to_string())?;
        let headless = notify::is_headless();
        match command {
            0 => {
                let n = parse(value)?;
                if headless || !notify::post(&n) {
                    return Err("Notifications are unavailable".into());
                }
            }
            1 if !headless => notify::remove(&[value]),
            2 if !headless => notify::remove_group(value),
            3 if !headless => {
                let ok = if count == 0 {
                    notify::clear_badge()
                } else {
                    notify::set_badge(count)
                };
                if !ok {
                    return Err("The badge is unavailable".into());
                }
            }
            1..=3 => (),
            _ => return Err("Invalid notification command".into()),
        }
        Ok(())
    })
}

struct Answer {
    token: usize,
    callback: extern "C" fn(usize, u8),
    result: u8,
}

impl Answer {
    fn finish(mut self, p: Permission) {
        self.result = match p {
            Permission::NotDetermined => 1,
            Permission::Denied => 2,
            Permission::Allowed => 3,
            Permission::Provisional => 4,
            _ => 0,
        };
    }
}

impl Drop for Answer {
    fn drop(&mut self) {
        (self.callback)(self.token, self.result);
    }
}

#[unsafe(no_mangle)]
extern "C" fn rune_go_notify_permission(
    prompt: bool,
    sound: bool,
    token: usize,
    callback: extern "C" fn(usize, u8),
) {
    let reply = Answer {
        token,
        callback,
        result: 0,
    };
    drop(catch_unwind(AssertUnwindSafe(move || {
        if notify::is_headless() {
            return;
        }
        let complete = move |p| reply.finish(p);
        if prompt {
            notify::request_permission_with_options(
                PermissionOptions::new().sound(sound),
                complete,
            );
        } else {
            notify::permission(complete);
        }
    })));
}

#[cfg(test)]
mod tests;
