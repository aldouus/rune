//! The native event loop must decide whether a key is handled synchronously.
//! Register chords ahead of time. Ordinary key reports leave editing to Rune.
use crate::{EmbedEvent, EmbedState, NodeId, NodeProps, PatchError};
use rune::{BackGestureEvent, BackSwipeEdge, Chord, Drag, KeyEvent, Mods, Phase, PointerEvent, Tx};

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct Modifiers {
    pub cmd: bool,
    pub ctrl: bool,
    pub alt: bool,
    pub shift: bool,
    pub logo: bool,
}

impl From<Mods> for Modifiers {
    fn from(m: Mods) -> Self {
        Self {
            cmd: m.cmd,
            ctrl: m.ctrl,
            alt: m.alt,
            shift: m.shift,
            logo: m.logo,
        }
    }
}

#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct KeyData {
    /// A DOM KeyboardEvent.key name, including text characters.
    pub name: String,
    pub mods: Modifiers,
    pub repeated: bool,
    /// The matching registered chord, if any.
    pub shortcut: Option<String>,
}

#[derive(Clone, Copy, Debug, Default, PartialEq)]
pub struct PointerData {
    /// Position in the element and in the window, in logical points.
    pub local: [f32; 2],
    pub window: [f32; 2],
    pub delta: [f32; 2],
    pub velocity: [f32; 2],
    pub touch: bool,
    pub mods: Modifiers,
    pub phase: GesturePhase,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum GesturePhase {
    Start,
    #[default]
    Move,
    End,
    Cancel,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum DragAxis {
    Horizontal,
    Vertical,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum PointerAction {
    /// A primary press with modifiers. Ordinary presses use EmbedEvent::Press.
    Press,
    Move,
    Drag,
    LongPress,
    SecondaryPress,
}

#[derive(Clone, Copy, Debug, Default, PartialEq)]
pub struct BackData {
    pub phase: GesturePhase,
    pub progress: f32,
    pub y: f32,
    pub right: bool,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub enum WindowEvent {
    Focus(bool),
    Visible(bool),
    Online(bool),
    OpenUrl(String),
}

impl From<BackGestureEvent> for BackData {
    fn from(event: BackGestureEvent) -> Self {
        match event {
            BackGestureEvent::Started { touch_y, edge } => Self {
                phase: GesturePhase::Start,
                progress: 0.,
                y: touch_y,
                right: edge == BackSwipeEdge::Right,
            },
            BackGestureEvent::Progressed {
                progress,
                touch_y,
                edge,
            } => Self {
                phase: GesturePhase::Move,
                progress,
                y: touch_y,
                right: edge == BackSwipeEdge::Right,
            },
            BackGestureEvent::Committed => Self {
                phase: GesturePhase::End,
                progress: 1.,
                ..Self::default()
            },
            BackGestureEvent::Cancelled => Self {
                phase: GesturePhase::Cancel,
                ..Self::default()
            },
        }
    }
}

impl PointerData {
    pub(crate) fn point(p: PointerEvent, tx: &Tx) -> Self {
        Self {
            local: [p.x, p.y],
            window: [p.window_x, p.window_y],
            touch: p.touch(),
            mods: tx.mods().into(),
            ..Self::default()
        }
    }
    pub(crate) fn drag(d: &Drag) -> Self {
        let phase = match d.phase {
            Phase::Down => GesturePhase::Start,
            Phase::Move => GesturePhase::Move,
            Phase::Up if d.cancelled() => GesturePhase::Cancel,
            Phase::Up => GesturePhase::End,
        };
        Self {
            local: [d.x, d.y],
            window: d.window_point(),
            delta: [d.dx, d.dy],
            velocity: d.velocity(),
            touch: d.touch(),
            mods: d.press_mods().into(),
            phase,
        }
    }
}

pub(crate) fn validate_shortcuts(shortcuts: &[String]) -> Result<(), PatchError> {
    if shortcuts.len() > 256 {
        return Err(PatchError::LimitExceeded {
            what: "shortcuts",
            limit: 256,
        });
    }
    if shortcuts
        .iter()
        .any(|s| s.len() > 128 || Chord::parse(s).is_err())
    {
        return Err(PatchError::InvalidProperty("shortcut"));
    }
    Ok(())
}

impl EmbedState {
    fn root_listener(&self, listens: impl FnOnce(&NodeProps) -> bool) -> Option<NodeId> {
        let id = self.store().root()?;
        let props = self.store().props_of(id)?;
        (listens(props) && !props.disabled).then_some(id)
    }

    pub(crate) fn pointer(
        &self,
        id: NodeId,
        action: PointerAction,
        pointer: PointerData,
        tx: &mut Tx,
    ) {
        self.emit(EmbedEvent::Pointer {
            id,
            key: self.node_key_owned(id),
            action,
            pointer,
        });
        tx.live_only();
    }

    pub(crate) fn key_event(&self, id: NodeId, event: &KeyEvent, up: bool, tx: &Tx) -> bool {
        let Some(props) = self.store().props_of(id) else {
            return false;
        };
        if props.disabled || (!props.on_key && props.shortcuts.is_none()) {
            return false;
        }
        let shortcut = props
            .shortcuts
            .iter()
            .flatten()
            .find(|s| Chord::parse(s).is_ok_and(|chord| chord.matches_tx(event, tx)));
        // A parent observer must not see keystrokes the user is entering into a text field.
        if shortcut.is_none() && (!props.on_key || tx.text_focused()) {
            return false;
        }
        let Some(name) = rune::dom_key(&event.key) else {
            return false;
        };
        let stroke = KeyData {
            name: name.into_owned(),
            mods: event.mods.into(),
            repeated: tx.key_repeat(),
            shortcut: shortcut.cloned(),
        };
        self.emit(EmbedEvent::Key {
            id,
            key: self.node_key_owned(id),
            up,
            stroke,
        });
        shortcut.is_some()
    }

    pub(crate) fn window_key(&self, event: &KeyEvent, up: bool, tx: &Tx) -> bool {
        self.store()
            .root()
            .is_some_and(|id| self.key_event(id, event, up, tx))
    }

    pub(crate) fn back(&mut self, event: BackGestureEvent, tx: &mut Tx) -> bool {
        let Some(id) = self.root_listener(|p| p.on_back) else {
            return false;
        };
        self.emit(EmbedEvent::Back {
            id,
            key: self.node_key_owned(id),
            gesture: event.into(),
        });
        tx.live_only();
        true
    }

    pub(crate) fn window(&self, event: WindowEvent) {
        if let Some(id) = self.root_listener(|p| p.on_lifecycle) {
            self.emit(EmbedEvent::Window {
                id,
                key: self.node_key_owned(id),
                event,
            });
        }
    }
}
