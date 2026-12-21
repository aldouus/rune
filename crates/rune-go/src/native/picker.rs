//! One-shot document, photo and folder selection. Never read a provider on the UI thread.
use super::{EmbedHandle, EmbedState, Error, TestRuntime, checked};
use rune::{FileDialogKind, FileDialogOptions, FileHandle, PhotoPickerOptions};
use std::ffi::{CStr, CString, c_char};
use std::io::Read;
use std::panic::{AssertUnwindSafe, catch_unwind};
use std::ptr;

type SendFile = extern "C" fn(usize, u8, *const c_char, *const c_char, *const u8, usize);

struct Reply {
    token: usize,
    send: Option<SendFile>,
    on_drop: u8,
}

impl Reply {
    fn new(token: usize, send: SendFile) -> Self {
        Self {
            token,
            send: Some(send),
            on_drop: 1,
        }
    }

    fn worker(mut self, work: impl FnOnce(Self) + Send + 'static) {
        // Once the user selected a file, a failed worker is an I/O error.
        self.on_drop = 2;
        drop(
            std::thread::Builder::new()
                .name("rune-file".into())
                .spawn(move || work(self)),
        );
    }

    fn finish(mut self, status: u8) {
        if let Some(send) = self.send.take() {
            send(self.token, status, ptr::null(), ptr::null(), ptr::null(), 0);
        }
    }

    fn selected<E>(self, file: Result<Option<FileHandle>, E>, limit: usize) {
        match file {
            Err(_) => self.finish(2),
            Ok(None) => self.finish(1),
            Ok(Some(file)) => self.worker(move |reply| reply.read(file, limit)),
        }
    }

    fn read(mut self, file: FileHandle, limit: usize) {
        let Ok(name) = CString::new(file.name()) else {
            return self.finish(2);
        };
        let Ok(mime) = CString::new(file.mime().unwrap_or("")) else {
            return self.finish(2);
        };
        if file.size().is_some_and(|size| size > limit as u64) {
            return self.finish(3);
        }
        let Ok(reader) = file.reader() else {
            return self.finish(2);
        };
        let mut data = Vec::new();
        if reader
            .take(limit as u64 + 1)
            .read_to_end(&mut data)
            .is_err()
        {
            return self.finish(2);
        }
        if data.len() > limit {
            return self.finish(3);
        }
        if let Some(send) = self.send.take() {
            send(
                self.token,
                0,
                name.as_ptr(),
                mime.as_ptr(),
                data.as_ptr(),
                data.len(),
            );
        }
    }

    fn folder(mut self, path: std::path::PathBuf) {
        let Some(path) = path.to_str().and_then(|s| CString::new(s).ok()) else {
            return self.finish(2);
        };
        if let Some(send) = self.send.take() {
            send(self.token, 0, path.as_ptr(), ptr::null(), ptr::null(), 0);
        }
    }
}

impl Drop for Reply {
    fn drop(&mut self) {
        if let Some(send) = self.send.take() {
            send(
                self.token,
                self.on_drop,
                ptr::null(),
                ptr::null(),
                ptr::null(),
                0,
            );
        }
    }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_pick(
    handle: *const EmbedHandle,
    kind: u8,
    limit: usize,
    token: usize,
    send: SendFile,
) {
    let reply = Reply::new(token, send);
    drop(catch_unwind(AssertUnwindSafe(move || {
        // SAFETY: Go holds the host lock for this call.
        let host = unsafe { &*handle };
        if !host.is_mounted() {
            return;
        }
        if kind != 2 && (limit == 0 || limit > i32::MAX as usize) {
            return reply.finish(3);
        }
        host.app_handle().update_if(move |_, tx| {
            if kind == 2 {
                tx.open_folder(
                    FileDialogOptions::default(),
                    move |_: &mut EmbedState, result, _| match result {
                        Ok(Some(path)) => reply.folder(path),
                        Ok(None) => reply.finish(1),
                        Err(_) => reply.finish(2),
                    },
                );
            } else if kind == 1 {
                tx.pick_photos(
                    PhotoPickerOptions::new(),
                    move |_: &mut EmbedState, result, _| {
                        reply.selected(
                            result.map(|files| files.and_then(|f| f.into_iter().next())),
                            limit,
                        );
                    },
                );
            } else {
                tx.pick_file(
                    FileDialogOptions::default(),
                    move |_: &mut EmbedState, result, _| {
                        reply.selected(result, limit);
                    },
                );
            }
            false
        });
    })));
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_save(
    handle: *const EmbedHandle,
    name: *const c_char,
    data: *const u8,
    len: usize,
    token: usize,
    send: SendFile,
) {
    let reply = Reply::new(token, send);
    drop(catch_unwind(AssertUnwindSafe(move || {
        // SAFETY: the host lock and the suggested name are valid for this call.
        let (host, name) = unsafe { (&*handle, CStr::from_ptr(name)) };
        if !host.is_mounted() {
            return;
        }
        let name = name.to_string_lossy().into_owned();
        let bytes = if len == 0 {
            Vec::new()
        } else {
            // SAFETY: Go lends len readable bytes until this function returns.
            unsafe { std::slice::from_raw_parts(data, len) }.to_vec()
        };
        host.app_handle().update_if(move |_, tx| {
            let options = FileDialogOptions {
                file_name: Some(name),
                ..Default::default()
            };
            tx.pick_save_file(options, move |_: &mut EmbedState, result, _| match result {
                Ok(Some(file)) => {
                    // The provider can block on disk access or a remote volume.
                    reply.worker(move |reply| {
                        let status = if file.write_bytes(&bytes).is_ok() {
                            0
                        } else {
                            2
                        };
                        reply.finish(status);
                    });
                }
                Ok(None) => reply.finish(1),
                Err(_) => reply.finish(2),
            });
            false
        });
    })));
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_resolve_save(rt: *mut TestRuntime, path: *const c_char) -> Error {
    // SAFETY: the caller owns the runtime and lends an optional terminated path.
    unsafe { resolve_path(rt, path, FileDialogKind::Save) }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_resolve_folder(rt: *mut TestRuntime, path: *const c_char) -> Error {
    // SAFETY: the caller owns the runtime and lends an optional terminated path.
    unsafe { resolve_path(rt, path, FileDialogKind::Folder) }
}

unsafe fn resolve_path(
    rt: *mut TestRuntime,
    path: *const c_char,
    expected: FileDialogKind,
) -> Error {
    checked(|| {
        let chosen = if path.is_null() {
            None
        } else {
            // SAFETY: the caller lends one NUL-terminated path for this call.
            let name = unsafe { CStr::from_ptr(path) }
                .to_str()
                .map_err(|e| e.to_string())?;
            Some(std::path::PathBuf::from(name))
        };
        // SAFETY: only the active replay owns its runtime.
        let rt = unsafe { &mut *rt };
        if !matches!(rt.file_dialog(), Some((kind, _)) if kind == expected) {
            return Err(format!("No {expected:?} dialog is open"));
        }
        rt.resolve_file_dialog(chosen).map_err(|e| e.to_string())
    })
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_resolve_picker(
    rt: *mut TestRuntime,
    name: *const c_char,
    mime: *const c_char,
    data: *const u8,
    len: usize,
) -> Error {
    checked(|| {
        let file = if name.is_null() {
            None
        } else {
            // SAFETY: the caller lends both strings and the byte range for this call.
            let (name, mime) = unsafe { (CStr::from_ptr(name), CStr::from_ptr(mime)) };
            let data = if len == 0 {
                &[]
            } else {
                // SAFETY: Go supplies a nonempty range valid for this call.
                unsafe { std::slice::from_raw_parts(data, len) }
            };
            Some(
                FileHandle::from_bytes(name.to_string_lossy(), data)
                    .with_mime(mime.to_string_lossy()),
            )
        };
        // SAFETY: only the active replay owns the runtime.
        let rt = unsafe { &mut *rt };
        if !matches!(rt.file_dialog(), Some((FileDialogKind::Open, _))) {
            return Err("No file picker is open".into());
        }
        rt.resolve_file_dialog_handle(file)
            .map_err(|e| e.to_string())
    })
}
