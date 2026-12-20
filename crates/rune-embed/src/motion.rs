//! Wire descriptions for effects that compose existing Rune primitives.
use crate::{ColorSpec, PatchError};
use rune::{Edge, Spring, SpringPair, Transition};

#[derive(Clone, Copy, Debug, Default, PartialEq)]
pub struct TransitionSpec {
    pub fade: bool,
    pub edge: Option<Edge>,
    pub x: f32,
    pub y: f32,
    pub scale: Option<f32>,
}

impl TransitionSpec {
    pub(crate) fn validate(self) -> Result<(), PatchError> {
        if !self.x.is_finite()
            || !self.y.is_finite()
            || self.scale.is_some_and(|s| !s.is_finite() || s < 0.)
        {
            return Err(PatchError::InvalidProperty("transition"));
        }
        Ok(())
    }

    pub(crate) fn effect(self, spring: Option<Spring>) -> Transition {
        let mut effect = self
            .edge
            .map_or_else(Transition::identity, Transition::move_edge);
        if self.fade {
            effect = effect.combined(Transition::opacity());
        }
        if self.x != 0. || self.y != 0. {
            effect = effect.combined(Transition::offset(self.x, self.y));
        }
        if let Some(scale) = self.scale {
            effect = effect.combined(Transition::scale(scale));
        }
        if let Some(spring) = spring {
            effect = effect.springs(SpringPair::new(spring, spring));
        }
        effect
    }
}

#[derive(Clone, Debug, Default, PartialEq)]
pub struct ShadowSpec {
    pub y: f32,
    pub blur: f32,
    pub color: Option<ColorSpec>,
}

impl ShadowSpec {
    pub(crate) fn validate(&self) -> Result<(), PatchError> {
        if !self.y.is_finite() || !self.blur.is_finite() || self.blur < 0. {
            return Err(PatchError::InvalidProperty("shadow"));
        }
        self.color
            .as_ref()
            .ok_or(PatchError::InvalidProperty("shadow color"))?
            .to_color()?;
        Ok(())
    }
}

pub(crate) fn validate_spring(s: Spring) -> Result<(), PatchError> {
    Spring::try_new(s.duration, s.bounce).ok_or(PatchError::InvalidProperty("motion"))?;
    Ok(())
}
