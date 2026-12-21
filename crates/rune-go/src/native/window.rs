//! Native host actions. The JSON renderer never grants access to these commands.
use super::{EmbedHandle, EmbedState, Error, Window, checked};
use rune::{
    ColorScheme, FontSmoothing, Haptic, HapticOutcome, ImpactStrength, Titlebar, WindowOptions,
};
use std::ffi::{CStr, c_char};

#[repr(C)]
pub(super) struct Options {
    pub width: f32,
    pub height: f32,
    min_width: f32,
    min_height: f32,
    titlebar: f32,
    pub transparent: bool,
    pub fit: bool,
    disable_font_smoothing: bool,
}

impl Options {
    pub(super) fn apply(self, mut app: Window) -> Result<Window, String> {
        if [self.min_width, self.min_height, self.titlebar]
            .iter()
            .any(|v| !v.is_finite() || *v < 0.)
            || (self.min_width > 0.) != (self.min_height > 0.)
        {
            return Err("Invalid minimum window size or title bar height".into());
        }
        if self.min_width > 0. {
            app = app.window_options(
                WindowOptions::default()
                    .transparent(self.transparent)
                    .min_size((self.min_width, self.min_height)),
            );
        }
        if self.titlebar > 0. {
            app = app.titlebar(Titlebar::new(self.titlebar));
        }
        if self.disable_font_smoothing {
            app = app.font_smoothing(FontSmoothing::Off);
        }
        Ok(app)
    }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_window(
    handle: *const EmbedHandle,
    command: u8,
    arg: *const c_char,
) -> Error {
    checked(|| {
        // SAFETY: Go holds the handle lock and lends the C string only for this call.
        let (host, arg) = unsafe { (&*handle, CStr::from_ptr(arg)) };
        if !host.is_mounted() {
            return Err("Rune closed the host".into());
        }
        let arg = arg.to_str().map_err(|e| e.to_string())?;
        let app = host.app_handle();
        match command {
            0 => {
                let title = arg.to_owned();
                app.update_if(move |_, tx| {
                    tx.set_title(title);
                    false
                })
            }
            1 => {
                let scheme = match arg {
                    "system" => ColorScheme::System,
                    "dark" => ColorScheme::Dark,
                    "light" => ColorScheme::Light,
                    _ => return Err("Unknown color scheme".into()),
                };
                app.update_if(move |_, tx| {
                    tx.set_color_scheme(scheme);
                    false
                })
            }
            2 => {
                let pattern = match arg {
                    "selection" => Haptic::Selection,
                    "light" => Haptic::Impact(ImpactStrength::Light),
                    "medium" => Haptic::Impact(ImpactStrength::Medium),
                    "heavy" => Haptic::Impact(ImpactStrength::Heavy),
                    "success" => Haptic::Notify(HapticOutcome::Success),
                    "warning" => Haptic::Notify(HapticOutcome::Warning),
                    "error" => Haptic::Notify(HapticOutcome::Error),
                    _ => return Err("Unknown haptic pattern".into()),
                };
                app.update_if(move |_, tx| {
                    tx.haptic(pattern);
                    false
                })
            }
            3 => {
                let text = arg.to_owned();
                app.update_if(move |_, tx| {
                    tx.copy_then(text, |s: &mut EmbedState, result, tx| {
                        if result.is_err() {
                            s.report_action_error("The clipboard refused the text.");
                        }
                        tx.live_only();
                    });
                    false
                })
            }
            4 => {
                let url = arg.to_owned();
                app.update_if(move |s, tx| {
                    if tx
                        .open_url_redacted_then(&url, |s: &mut EmbedState, result, tx| {
                            if result.is_err() {
                                s.report_action_error("The system could not open the link.");
                            }
                            tx.live_only();
                        })
                        .is_err()
                    {
                        s.report_action_error("Rune refused the link.");
                    }
                    false
                })
            }
            5 => {
                let lists = rune_json::parse_owned(arg).map_err(|e| e.to_string())?;
                let Some([sans, mono]) = lists.as_array() else {
                    return Err("Expected sans and mono family lists".into());
                };
                let family = |value: &rune_json::Value| {
                    value
                        .as_str()
                        .filter(|s| !s.trim().is_empty() && !s.contains(char::is_control))
                        .map(str::to_owned)
                        .ok_or("Invalid font family list")
                };
                let (sans, mono) = (family(sans)?, family(mono)?);
                app.update_if(move |_, tx| {
                    tx.set_font_families(sans, mono);
                    false
                })
            }
            6 => app.update_if(|_, tx| {
                tx.request_paste();
                false
            }),
            _ => return Err("Unknown native action".into()),
        }
        Ok(())
    })
}
