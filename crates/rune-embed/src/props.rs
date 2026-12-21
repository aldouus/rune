//! Node property definitions ([`NodeProps`], [`PropsPatch`], [`PropChange`]) and
//! finite-float sanitization / patch-application helpers.

use crate::content::{ImageFit, PixelBuffer, TextSpan, VectorPath, validate_paths, validate_spans};
use crate::input::DragAxis;
use crate::motion::{ShadowSpec, TransitionSpec, validate_spring};
use crate::types::{
    ClipMode, ColorSpec, CursorKind, InputModeKind, ItemsAlign, Justify, Limits, PatchError,
    RoleKind, ScrollMode, TextAlign,
};
use rune::Spring;
/// Three-state change wrapper for partial property patches ([`PropsPatch`]).
///
/// In JSON:
/// - omitted field -> [`Self::Keep`]
/// - explicit `null` -> [`Self::Clear`]
/// - value -> [`Self::Set`]
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum PropChange<T> {
    /// Leave the existing property unchanged.
    #[default]
    Keep,
    /// Reset the optional property to `None`.
    Clear,
    /// Replace the optional property with `Some(value)`.
    Set(T),
}

impl<T> PropChange<T> {
    /// Returns `true` when this change leaves the property untouched.
    #[inline]
    pub const fn is_keep(&self) -> bool {
        matches!(self, Self::Keep)
    }

    /// Applies this change to `slot`, returning `true` when `slot` changed.
    #[inline]
    pub fn apply_to(self, slot: &mut Option<T>) -> bool
    where
        T: PartialEq,
    {
        match self {
            Self::Keep => false,
            Self::Clear => slot.take().is_some(),
            Self::Set(value) => {
                if slot.as_ref() == Some(&value) {
                    false
                } else {
                    *slot = Some(value);
                    true
                }
            }
        }
    }
}

/// Full declarative property set for an embedded Rune node.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct NodeProps {
    // ── Layout ───────────────────────────────────────────────────────────────
    pub w: Option<f32>,
    pub h: Option<f32>,
    pub w_full: bool,
    pub h_full: bool,
    pub w_fit: bool,
    pub h_fit: bool,
    pub w_frac: Option<f32>,
    pub h_frac: Option<f32>,
    pub min_w: Option<f32>,
    pub max_w: Option<f32>,
    pub min_h: Option<f32>,
    pub max_h: Option<f32>,
    pub grow: Option<f32>,
    pub shrink: Option<f32>,
    pub aspect_ratio: Option<f32>,
    pub pad: Option<f32>,
    pub px: Option<f32>,
    pub py: Option<f32>,
    pub pt: Option<f32>,
    pub pr: Option<f32>,
    pub pb: Option<f32>,
    pub pl: Option<f32>,
    pub mt: Option<f32>,
    pub mr: Option<f32>,
    pub mb: Option<f32>,
    pub ml: Option<f32>,
    pub gap: Option<f32>,
    pub flex_wrap: bool,
    pub align_items: Option<ItemsAlign>,
    pub justify: Option<Justify>,
    pub absolute: Option<[f32; 2]>,

    // ── Visual ───────────────────────────────────────────────────────────────
    pub fill: Option<ColorSpec>,
    pub gradient: Option<[ColorSpec; 2]>,
    pub radius: Option<f32>,
    pub corners: Option<[f32; 4]>,
    pub border_width: Option<f32>,
    pub border_color: Option<ColorSpec>,
    pub opacity: Option<f32>,
    pub clip: Option<ClipMode>,
    pub cursor: Option<CursorKind>,

    // ── Scroll ───────────────────────────────────────────────────────────────
    pub scroll: Option<ScrollMode>,

    // ── Text ─────────────────────────────────────────────────────────────────
    pub text: Option<String>,
    pub font_size: Option<f32>,
    pub font_weight: Option<f32>,
    pub line_height: Option<f32>,
    pub tracking: Option<f32>,
    pub mono: bool,
    pub italic: bool,
    pub color: Option<ColorSpec>,
    pub text_align: Option<TextAlign>,
    pub wrap_text: bool,
    pub truncate: bool,
    pub max_lines: Option<usize>,
    pub selectable: bool,

    // ── Controlled text input ────────────────────────────────────────────────
    pub value: Option<String>,
    pub ack_seq: Option<u64>,
    pub placeholder: Option<String>,
    pub placeholder_color: Option<ColorSpec>,
    pub caret_color: Option<ColorSpec>,
    pub selection_color: Option<ColorSpec>,
    pub single_line: bool,
    pub return_inserts_newline: bool,
    pub secure: bool,
    pub read_only: bool,
    pub max_len: Option<usize>,
    pub input_mode: Option<InputModeKind>,

    // ── Events & focus ───────────────────────────────────────────────────────
    pub on_press: bool,
    pub on_double_press: bool,
    pub on_input: bool,
    pub on_submit: bool,
    pub on_focus: bool,
    pub on_hover: bool,
    pub want_rect: bool,
    pub focusable: Option<bool>,
    pub disabled: bool,

    // ── Accessibility & test hooks ───────────────────────────────────────────
    pub label: Option<String>,
    pub role: Option<RoleKind>,
    pub test_id: Option<String>,
    pub motion: Option<Spring>,
    pub transition: Option<TransitionSpec>,
    pub offset: Option<[f32; 2]>,
    pub rotate: Option<f32>,
    pub scale: Option<f32>,
    pub hover_fill: Option<ColorSpec>,
    pub press_fill: Option<ColorSpec>,
    pub press_scale: Option<f32>,
    pub shadow: Option<ShadowSpec>,
    pub align_self: Option<ItemsAlign>,
    pub on_key: bool,
    pub shortcuts: Option<Vec<String>>,
    pub on_pointer_move: bool,
    pub on_drag: bool,
    pub drag_axis: Option<DragAxis>,
    pub on_long_press: bool,
    pub on_secondary_press: bool,
    pub on_back: bool,
    pub on_lifecycle: bool,
    pub modal: bool,
    pub window_drag: bool,
    pub checked: bool,
    pub selected: bool,
    pub virtual_row_height: Option<f32>,
    pub on_scroll: bool,
    pub on_viewport: bool,
    pub spans: Option<Vec<TextSpan>>,
    pub paths: Option<Vec<VectorPath>>,
    pub view_box: Option<[f32; 2]>,
    pub pixels: Option<PixelBuffer>,
    pub image_fit: Option<ImageFit>,
}

/// Partial property update applied by [`TreeOp::PatchProps`].
///
/// Only fields set to `PropChange::Set` / `PropChange::Clear` (or `Some(bool)` for boolean flags)
/// are modified.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct PropsPatch {
    pub w: PropChange<f32>,
    pub h: PropChange<f32>,
    pub w_full: Option<bool>,
    pub h_full: Option<bool>,
    pub w_fit: Option<bool>,
    pub h_fit: Option<bool>,
    pub w_frac: PropChange<f32>,
    pub h_frac: PropChange<f32>,
    pub min_w: PropChange<f32>,
    pub max_w: PropChange<f32>,
    pub min_h: PropChange<f32>,
    pub max_h: PropChange<f32>,
    pub grow: PropChange<f32>,
    pub shrink: PropChange<f32>,
    pub aspect_ratio: PropChange<f32>,
    pub pad: PropChange<f32>,
    pub px: PropChange<f32>,
    pub py: PropChange<f32>,
    pub pt: PropChange<f32>,
    pub pr: PropChange<f32>,
    pub pb: PropChange<f32>,
    pub pl: PropChange<f32>,
    pub mt: PropChange<f32>,
    pub mr: PropChange<f32>,
    pub mb: PropChange<f32>,
    pub ml: PropChange<f32>,
    pub gap: PropChange<f32>,
    pub flex_wrap: Option<bool>,
    pub align_items: PropChange<ItemsAlign>,
    pub justify: PropChange<Justify>,
    pub absolute: PropChange<[f32; 2]>,

    pub fill: PropChange<ColorSpec>,
    pub gradient: PropChange<[ColorSpec; 2]>,
    pub radius: PropChange<f32>,
    pub corners: PropChange<[f32; 4]>,
    pub border_width: PropChange<f32>,
    pub border_color: PropChange<ColorSpec>,
    pub opacity: PropChange<f32>,
    pub clip: PropChange<ClipMode>,
    pub cursor: PropChange<CursorKind>,
    pub scroll: PropChange<ScrollMode>,

    pub text: PropChange<String>,
    pub font_size: PropChange<f32>,
    pub font_weight: PropChange<f32>,
    pub line_height: PropChange<f32>,
    pub tracking: PropChange<f32>,
    pub mono: Option<bool>,
    pub italic: Option<bool>,
    pub color: PropChange<ColorSpec>,
    pub text_align: PropChange<TextAlign>,
    pub wrap_text: Option<bool>,
    pub truncate: Option<bool>,
    pub max_lines: PropChange<usize>,
    pub selectable: Option<bool>,

    pub value: PropChange<String>,
    pub ack_seq: PropChange<u64>,
    pub placeholder: PropChange<String>,
    pub placeholder_color: PropChange<ColorSpec>,
    pub caret_color: PropChange<ColorSpec>,
    pub selection_color: PropChange<ColorSpec>,
    pub single_line: Option<bool>,
    pub return_inserts_newline: Option<bool>,
    pub secure: Option<bool>,
    pub read_only: Option<bool>,
    pub max_len: PropChange<usize>,
    pub input_mode: PropChange<InputModeKind>,

    pub on_press: Option<bool>,
    pub on_double_press: Option<bool>,
    pub on_input: Option<bool>,
    pub on_submit: Option<bool>,
    pub on_focus: Option<bool>,
    pub on_hover: Option<bool>,
    pub want_rect: Option<bool>,
    pub focusable: PropChange<bool>,
    pub disabled: Option<bool>,

    pub label: PropChange<String>,
    pub role: PropChange<RoleKind>,
    pub test_id: PropChange<String>,
    pub motion: PropChange<Spring>,
    pub transition: PropChange<TransitionSpec>,
    pub offset: PropChange<[f32; 2]>,
    pub rotate: PropChange<f32>,
    pub scale: PropChange<f32>,
    pub hover_fill: PropChange<ColorSpec>,
    pub press_fill: PropChange<ColorSpec>,
    pub press_scale: PropChange<f32>,
    pub shadow: PropChange<ShadowSpec>,
    pub align_self: PropChange<ItemsAlign>,
    pub on_key: Option<bool>,
    pub shortcuts: PropChange<Vec<String>>,
    pub on_pointer_move: Option<bool>,
    pub on_drag: Option<bool>,
    pub drag_axis: PropChange<DragAxis>,
    pub on_long_press: Option<bool>,
    pub on_secondary_press: Option<bool>,
    pub on_back: Option<bool>,
    pub on_lifecycle: Option<bool>,
    pub modal: Option<bool>,
    pub window_drag: Option<bool>,
    pub checked: Option<bool>,
    pub selected: Option<bool>,
    pub virtual_row_height: PropChange<f32>,
    pub on_scroll: Option<bool>,
    pub on_viewport: Option<bool>,
    pub spans: PropChange<Vec<TextSpan>>,
    pub paths: PropChange<Vec<VectorPath>>,
    pub view_box: PropChange<[f32; 2]>,
    pub pixels: PropChange<PixelBuffer>,
    pub image_fit: PropChange<ImageFit>,
}

pub(crate) fn check_str(s: &str, what: &'static str, limits: Limits) -> Result<(), PatchError> {
    if s.len() > limits.max_string_bytes {
        return Err(PatchError::LimitExceeded {
            what,
            limit: limits.max_string_bytes,
        });
    }
    Ok(())
}

fn check_opt_str(s: Option<&str>, what: &'static str, limits: Limits) -> Result<(), PatchError> {
    if let Some(v) = s {
        check_str(v, what, limits)?;
    }
    Ok(())
}

fn check_color(c: Option<&ColorSpec>) -> Result<(), PatchError> {
    if let Some(spec) = c {
        spec.to_color()?;
    }
    Ok(())
}

pub(crate) fn validate_props(p: &NodeProps, limits: Limits) -> Result<(), PatchError> {
    if let Some(spring) = p.motion {
        validate_spring(spring)?;
    }
    if let Some(effect) = p.transition {
        effect.validate()?;
    }
    if let Some(shadow) = &p.shadow {
        shadow.validate()?;
    }
    check_color(p.hover_fill.as_ref())?;
    check_color(p.press_fill.as_ref())?;
    if let Some(shortcuts) = &p.shortcuts {
        crate::input::validate_shortcuts(shortcuts)?;
    }
    if let Some(height) = p.virtual_row_height {
        check_row_height(height)?;
    }
    if let Some(runs) = &p.spans {
        validate_spans(runs, limits)?;
    }
    if let Some(paths) = &p.paths {
        validate_paths(paths, limits)?;
    }
    if let Some(size) = p.view_box {
        check_box(size)?;
    }
    check_opt_str(p.text.as_deref(), "text", limits)?;
    check_opt_str(p.value.as_deref(), "value", limits)?;
    check_opt_str(p.placeholder.as_deref(), "placeholder", limits)?;
    check_opt_str(p.label.as_deref(), "label", limits)?;
    check_opt_str(p.test_id.as_deref(), "test_id", limits)?;
    check_color(p.fill.as_ref())?;
    if let Some([top, bottom]) = &p.gradient {
        top.to_color()?;
        bottom.to_color()?;
    }
    check_color(p.border_color.as_ref())?;
    check_color(p.color.as_ref())?;
    check_color(p.placeholder_color.as_ref())?;
    check_color(p.caret_color.as_ref())?;
    check_color(p.selection_color.as_ref())?;
    Ok(())
}

fn check_row_height(height: f32) -> Result<(), PatchError> {
    if !height.is_finite() || height <= 0. {
        return Err(PatchError::InvalidProperty("estimated row height"));
    }
    Ok(())
}

fn check_box(size: [f32; 2]) -> Result<(), PatchError> {
    if size.iter().any(|v| !v.is_finite() || *v <= 0.) {
        return Err(PatchError::InvalidProperty("view box"));
    }
    Ok(())
}

pub(crate) fn validate_props_patch(p: &PropsPatch, limits: Limits) -> Result<(), PatchError> {
    if let PropChange::Set(spring) = p.motion {
        validate_spring(spring)?;
    }
    if let PropChange::Set(effect) = p.transition {
        effect.validate()?;
    }
    if let PropChange::Set(shadow) = &p.shadow {
        shadow.validate()?;
    }
    if let PropChange::Set(shortcuts) = &p.shortcuts {
        crate::input::validate_shortcuts(shortcuts)?;
    }
    if let PropChange::Set(height) = p.virtual_row_height {
        check_row_height(height)?;
    }
    if let PropChange::Set(runs) = &p.spans {
        validate_spans(runs, limits)?;
    }
    if let PropChange::Set(paths) = &p.paths {
        validate_paths(paths, limits)?;
    }
    if let PropChange::Set(size) = p.view_box {
        check_box(size)?;
    }
    if let PropChange::Set([top, bottom]) = &p.gradient {
        top.to_color()?;
        bottom.to_color()?;
    }
    for (change, what) in [
        (&p.text, "text"),
        (&p.value, "value"),
        (&p.placeholder, "placeholder"),
        (&p.label, "label"),
        (&p.test_id, "test_id"),
    ] {
        if let PropChange::Set(s) = change {
            check_str(s, what, limits)?;
        }
    }
    for c in [
        &p.hover_fill,
        &p.press_fill,
        &p.fill,
        &p.border_color,
        &p.color,
        &p.placeholder_color,
        &p.caret_color,
        &p.selection_color,
    ] {
        if let PropChange::Set(spec) = c {
            spec.to_color()?;
        }
    }
    Ok(())
}
#[inline]
fn clean_f32(v: f32) -> Option<f32> {
    if v.is_finite() {
        Some(if v == 0.0 { 0.0 } else { v })
    } else {
        None
    }
}

#[inline]
fn clean_pair(v: [f32; 2]) -> Option<[f32; 2]> {
    Some([clean_f32(v[0])?, clean_f32(v[1])?])
}

#[inline]
fn clean_quad(v: [f32; 4]) -> Option<[f32; 4]> {
    Some([
        clean_f32(v[0])?,
        clean_f32(v[1])?,
        clean_f32(v[2])?,
        clean_f32(v[3])?,
    ])
}

#[inline]
fn clean_clip(c: ClipMode) -> Option<ClipMode> {
    match c {
        ClipMode::Rounded { radius } => Some(ClipMode::Rounded {
            radius: clean_f32(radius)?.max(0.0),
        }),
        ClipMode::Soft { fade } => Some(ClipMode::Soft {
            fade: clean_f32(fade)?.max(0.0),
        }),
        ClipMode::X => Some(ClipMode::X),
        ClipMode::Y => Some(ClipMode::Y),
    }
}

pub(crate) fn sanitize_props(src: &NodeProps) -> NodeProps {
    let mut out = src.clone();
    macro_rules! clean {
        ($($f:ident)*) => { $(out.$f = out.$f.and_then(clean_f32);)* };
    }
    clean!(w h w_frac h_frac min_w max_w min_h max_h grow shrink aspect_ratio pad px py pt pr pb pl mt
        mr mb ml gap radius border_width font_size font_weight line_height tracking);
    clean!(virtual_row_height);
    clean!(rotate scale press_scale);
    out.offset = out.offset.and_then(clean_pair);
    out.absolute = out.absolute.and_then(clean_pair);
    out.corners = out.corners.and_then(clean_quad);
    out.opacity = out.opacity.and_then(clean_f32).map(|o| o.clamp(0.0, 1.0));
    out.clip = out.clip.and_then(clean_clip);
    out
}

#[inline]
fn apply_bool(slot: &mut bool, next: Option<bool>) -> bool {
    if let Some(v) = next
        && *slot != v
    {
        *slot = v;
        return true;
    }
    false
}

/// Applies `change` to `slot` after passing a `Set` value through `clean` (`None` clears).
#[inline]
fn apply_clean<T: PartialEq>(
    slot: &mut Option<T>,
    change: PropChange<T>,
    clean: impl FnOnce(T) -> Option<T>,
) -> bool {
    match change {
        PropChange::Set(v) => clean(v).map_or(PropChange::Clear, PropChange::Set),
        other => other,
    }
    .apply_to(slot)
}

pub(crate) fn apply_props_patch(dst: &mut NodeProps, p: &PropsPatch, apply_value: bool) -> bool {
    let mut c = false;
    macro_rules! apply {
        (f32: $($f:ident)*) => { $(c |= apply_clean(&mut dst.$f, p.$f, clean_f32);)* };
        (bool: $($f:ident)*) => { $(c |= apply_bool(&mut dst.$f, p.$f);)* };
        (copy: $($f:ident)*) => { $(c |= p.$f.apply_to(&mut dst.$f);)* };
        (clone: $($f:ident)*) => { $(c |= p.$f.clone().apply_to(&mut dst.$f);)* };
    }
    apply!(f32: w h w_frac h_frac min_w max_w min_h max_h grow shrink aspect_ratio pad px py pt pr pb pl
        mt mr mb ml gap radius border_width font_size font_weight line_height tracking);
    apply!(bool: w_full h_full w_fit h_fit flex_wrap mono italic wrap_text truncate selectable
        single_line return_inserts_newline secure read_only on_press on_double_press on_input on_submit on_focus on_hover
        want_rect disabled);
    apply!(copy: align_items justify cursor scroll text_align max_lines max_len input_mode focusable
        role);
    apply!(clone: fill gradient border_color text color placeholder placeholder_color caret_color
        selection_color label test_id);
    apply!(copy: view_box image_fit drag_axis);
    apply!(clone: spans paths pixels);
    apply!(bool: on_scroll on_viewport);
    apply!(f32: virtual_row_height);
    apply!(bool: on_key on_pointer_move on_drag on_long_press on_secondary_press on_back on_lifecycle modal window_drag checked selected);
    apply!(clone: shortcuts);
    apply!(copy: motion transition align_self);
    c |= apply_clean(&mut dst.offset, p.offset, clean_pair);
    apply!(clone: hover_fill press_fill shadow);
    apply!(f32: rotate scale press_scale);
    c |= apply_clean(&mut dst.absolute, p.absolute, clean_pair);
    c |= apply_clean(&mut dst.corners, p.corners, clean_quad);
    c |= apply_clean(&mut dst.opacity, p.opacity, |o| {
        clean_f32(o).map(|v| v.clamp(0.0, 1.0))
    });
    c |= apply_clean(&mut dst.clip, p.clip, clean_clip);
    if apply_value {
        c |= p.value.clone().apply_to(&mut dst.value);
        c |= p.ack_seq.apply_to(&mut dst.ack_seq);
    }
    c
}
