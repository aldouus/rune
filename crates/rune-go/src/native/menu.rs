//! Go uses the native host's command registration, shortcuts and validation.
use super::{Error, Sink, TestRuntime, Window, checked};
use rune::{MenuItem, Shortcut};
use rune_json::Value;
use std::collections::HashSet;
use std::ffi::{CStr, c_char};
use std::sync::Arc;

pub(super) fn install(mut app: Window, sink: &Arc<Sink>, json: &str) -> Result<Window, String> {
    let menu = rune_json::parse_owned(json).map_err(|e| e.to_string())?;
    let items = menu.as_array().ok_or("Expected an array of menu items")?;
    let mut seen = HashSet::new();
    for item in items {
        let text = |key: &str| item.get(key).and_then(Value::as_str).unwrap_or_default();
        let (id, title, group) = (text("id"), text("title"), text("menu"));
        if id.trim().is_empty()
            || title.trim().is_empty()
            || [id, title, group]
                .iter()
                .any(|s| s.contains(char::is_control))
            || !seen.insert(id)
        {
            return Err("Expected a title and unique menu command ID".into());
        }
        // A menu can remain in the OS after the window closes. Retain no
        // host handle, and encode the immutable event only once.
        let host = Arc::downgrade(sink);
        let mut event = String::from(r#"{"type":"menu_command","target":"#);
        rune_json::write_escaped_str(&mut event, id);
        event.push('}');
        let mut command = MenuItem::with_action(title, move |_, _| {
            if let Some(host) = host.upgrade() {
                (host.send)(host.token, event.as_ptr(), event.len());
            }
        })
        .id(id)
        .enabled(item.get("disabled").and_then(Value::as_bool) != Some(true));
        if !group.is_empty() {
            command = command.menu(group);
        }
        let key = text("shortcut");
        if !key.is_empty() {
            command = command.key_equivalent(key.parse::<Shortcut>().map_err(|e| e.to_string())?);
        }
        app = app.menu_item(command);
    }
    Ok(app)
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_menu_command(rt: *mut TestRuntime, id: *const c_char) -> Error {
    checked(|| {
        // SAFETY: replay holds the runtime exclusively and lends the selector.
        let (rt, id) = unsafe { (&mut *rt, CStr::from_ptr(id)) };
        let id = id.to_str().map_err(|e| e.to_string())?;
        rt.menu.fire(id).map_err(|e| e.to_string())
    })
}
