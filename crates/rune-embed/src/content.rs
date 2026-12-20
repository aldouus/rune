//! Content is data, never a request to fetch a URL or read a file.
//! Pixels are decoded by the producer. Cloning a patch shares its pixel storage.

use crate::{ColorSpec, Limits, PatchError};
use std::sync::Arc;

#[derive(Clone, Debug, Default, PartialEq)]
pub struct TextSpan {
    pub text: String,
    pub color: Option<ColorSpec>,
    pub background: Option<ColorSpec>,
    pub weight: Option<f32>,
    pub size: Option<f32>,
    pub italic: bool,
    pub mono: bool,
    pub underline: Option<ColorSpec>,
    /// Opaque target returned by a link event. Rune never opens it on its own.
    pub link: Option<String>,
}

#[derive(Clone, Debug, Default, PartialEq)]
pub struct VectorPath {
    /// SVG path data in the node's view box.
    pub d: String,
    pub fill: Option<ColorSpec>,
    pub stroke: Option<ColorSpec>,
    pub width: Option<f32>,
    pub cap: Option<StrokeCap>,
    pub even_odd: bool,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum StrokeCap {
    Round,
    Square,
    Butt,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ImageFit {
    Fit,
    Fill,
    Stretch,
}

/// Tight rows of straight-alpha sRGB bytes. Use a fresh buffer to update an image.
#[derive(Clone, PartialEq, Eq)]
pub struct PixelBuffer {
    pub(crate) width: u32,
    pub(crate) height: u32,
    pub(crate) rgba: Arc<[u8]>,
}

impl std::fmt::Debug for PixelBuffer {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("PixelBuffer")
            .field("width", &self.width)
            .field("height", &self.height)
            .finish_non_exhaustive()
    }
}

impl PixelBuffer {
    /// Maximum decoded size of one embedded image, including its alpha channel.
    pub const MAX_BYTES: usize = 16 * 1024 * 1024;

    pub(crate) fn len_for(width: u32, height: u32) -> Result<usize, PatchError> {
        if width == 0 || height == 0 || width > 16384 || height > 16384 {
            return Err(PatchError::InvalidProperty("image dimensions"));
        }
        let bytes = width as usize * height as usize * 4;
        if bytes > Self::MAX_BYTES {
            return Err(PatchError::LimitExceeded {
                what: "image bytes",
                limit: Self::MAX_BYTES,
            });
        }
        Ok(bytes)
    }

    pub fn new(width: u32, height: u32, rgba: impl Into<Arc<[u8]>>) -> Result<Self, PatchError> {
        let len = Self::len_for(width, height)?;
        let rgba = rgba.into();
        if rgba.len() != len {
            return Err(PatchError::InvalidProperty("RGBA byte count"));
        }
        Ok(Self {
            width,
            height,
            rgba,
        })
    }

    pub fn size(&self) -> (u32, u32) {
        (self.width, self.height)
    }

    pub fn rgba(&self) -> &[u8] {
        &self.rgba
    }
}

pub(crate) fn validate_spans(runs: &[TextSpan], limits: Limits) -> Result<(), PatchError> {
    let mut remaining = limits.max_string_bytes.min(u32::MAX as usize);
    for span in runs {
        remaining = remaining
            .checked_sub(span.text.len())
            .and_then(|n| n.checked_sub(span.link.as_ref().map_or(0, String::len)))
            .ok_or(PatchError::LimitExceeded {
                what: "span bytes",
                limit: limits.max_string_bytes,
            })?;
        if [span.weight, span.size]
            .into_iter()
            .flatten()
            .any(|v| !v.is_finite() || v <= 0.)
        {
            return Err(PatchError::InvalidProperty("span font"));
        }
        for color in [&span.color, &span.underline, &span.background]
            .into_iter()
            .flatten()
        {
            color.to_color()?;
        }
    }
    Ok(())
}

pub(crate) fn validate_paths(paths: &[VectorPath], limits: Limits) -> Result<(), PatchError> {
    let mut remaining = limits.max_string_bytes;
    for path in paths {
        remaining = remaining
            .checked_sub(path.d.len())
            .ok_or(PatchError::LimitExceeded {
                what: "path bytes",
                limit: limits.max_string_bytes,
            })?;
        if path.d.is_empty()
            || (path.fill.is_none() && path.stroke.is_none())
            || path.width.is_some_and(|v| !v.is_finite() || v <= 0.)
        {
            return Err(PatchError::InvalidProperty("vector path"));
        }
        for color in [&path.fill, &path.stroke].into_iter().flatten() {
            color.to_color()?;
        }
    }
    Ok(())
}
