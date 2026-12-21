//! JSON event envelopes share the node identity for all retained elements.
use super::{Decode, Encode, Error, Node, NodeId, Writer, def, req, take_tag};
use crate::json::ObjectWriter;
use crate::{EmbedEvent, PointerAction, WindowEvent};

fn begin_event<'w>(
    w: &'w mut Writer<'_>,
    tag: &'static str,
    id: &NodeId,
    key: &Option<String>,
) -> Result<ObjectWriter<'w>, Error> {
    let mut obj = w.object();
    obj.field_str("type", tag);
    obj.field("id", id)?;
    if let Some(k) = key {
        obj.field_str("key", k);
    }
    Ok(obj)
}

impl Encode for EmbedEvent {
    fn encode(&self, w: &mut Writer<'_>) -> Result<(), Error> {
        match self {
            Self::Key {
                id,
                key,
                up,
                stroke,
            } => {
                let mut obj = begin_event(w, if *up { "key_up" } else { "key_down" }, id, key)?;
                obj.field("stroke", stroke)?;
                obj.end();
            }
            Self::Pointer {
                id,
                key,
                action,
                pointer,
            } => {
                let name = match action {
                    PointerAction::Press => "press",
                    PointerAction::Move => "pointer_move",
                    PointerAction::Drag => "drag",
                    PointerAction::LongPress => "long_press",
                    PointerAction::SecondaryPress => "secondary_press",
                };
                let mut obj = begin_event(w, name, id, key)?;
                obj.field("pointer", pointer)?;
                obj.end();
            }
            Self::Back { id, key, gesture } => {
                let mut obj = begin_event(w, "back", id, key)?;
                obj.field("gesture", gesture)?;
                obj.end();
            }
            Self::Dismiss { id, key } => begin_event(w, "dismiss", id, key)?.end(),
            Self::Window { id, key, event } => {
                let (name, active) = match event {
                    WindowEvent::Focus(value) => ("window_focus", Some(value)),
                    WindowEvent::Visible(value) => ("visibility", Some(value)),
                    WindowEvent::Online(value) => ("network", Some(value)),
                    WindowEvent::OpenUrl(_) => ("open_url", None),
                };
                let mut obj = begin_event(w, name, id, key)?;
                if let Some(active) = active {
                    obj.field("active", active)?;
                }
                if let WindowEvent::OpenUrl(url) = event {
                    obj.field_str("target", url);
                }
                obj.end();
            }
            Self::Viewport { id, key, viewport } => {
                let mut obj = begin_event(w, "viewport", id, key)?;
                obj.field("viewport", viewport)?;
                obj.end();
            }
            Self::Scroll { id, key, position } => {
                let mut obj = begin_event(w, "scroll", id, key)?;
                obj.field("position", position)?;
                obj.end();
            }
            Self::Link { id, key, target } => {
                let mut obj = begin_event(w, "link", id, key)?;
                obj.field_str("target", target);
                obj.end();
            }
            Self::Press { id, key } => begin_event(w, "press", id, key)?.end(),
            Self::DoublePress { id, key } => begin_event(w, "double_press", id, key)?.end(),
            Self::Input {
                id,
                key,
                value,
                seq,
                anchor,
                focus,
            } => {
                let mut obj = begin_event(w, "input", id, key)?;
                obj.field_str("value", value);
                obj.field("seq", seq)?;
                obj.field("anchor", anchor)?;
                obj.field("focus", focus)?;
                obj.end();
            }
            Self::Submit {
                id,
                key,
                value,
                seq,
            } => {
                let mut obj = begin_event(w, "submit", id, key)?;
                obj.field_str("value", value);
                obj.field("seq", seq)?;
                obj.end();
            }
            Self::Focus { id, key, focused } => {
                let mut obj = begin_event(w, "focus", id, key)?;
                obj.field("focused", focused)?;
                obj.end();
            }
            Self::Hover { id, key, hovered } => {
                let mut obj = begin_event(w, "hover", id, key)?;
                obj.field("hovered", hovered)?;
                obj.end();
            }
            Self::LayoutRect {
                id,
                key,
                rect,
                scale,
            } => {
                let mut obj = begin_event(w, "layout_rect", id, key)?;
                obj.field("rect", rect)?;
                obj.field("scale", scale)?;
                obj.end();
            }
            Self::ActionError { message } => {
                return encode_tagged!(w, "type" => "action_error", "message" => message);
            }
            Self::Error { message } => {
                return encode_tagged!(w, "type" => "error", "message" => message);
            }
            Self::Unmounted => return encode_tagged!(w, "type" => "unmounted"),
        }
        Ok(())
    }
}

impl Decode for EmbedEvent {
    fn decode(node: Node<'_>) -> Result<Self, Error> {
        const VARIANTS: &[&str] = &[
            "key_down",
            "key_up",
            "pointer_move",
            "drag",
            "long_press",
            "secondary_press",
            "back",
            "dismiss",
            "window_focus",
            "visibility",
            "network",
            "open_url",
            "viewport",
            "scroll",
            "link",
            "press",
            "double_press",
            "input",
            "submit",
            "focus",
            "hover",
            "layout_rect",
            "action_error",
            "error",
            "unmounted",
        ];
        match take_tag(node, "type")? {
            kind @ ("key_up" | "key_down") => Ok(Self::Key {
                id: req(node, "id")?,
                key: def(node, "key")?,
                up: kind == "key_up",
                stroke: req(node, "stroke")?,
            }),
            kind @ ("pointer_move" | "drag" | "long_press" | "secondary_press") => {
                let action = match kind {
                    "pointer_move" => PointerAction::Move,
                    "drag" => PointerAction::Drag,
                    "long_press" => PointerAction::LongPress,
                    _ => PointerAction::SecondaryPress,
                };
                Ok(Self::Pointer {
                    id: req(node, "id")?,
                    key: def(node, "key")?,
                    action,
                    pointer: req(node, "pointer")?,
                })
            }
            "back" => Ok(Self::Back {
                id: req(node, "id")?,
                key: def(node, "key")?,
                gesture: req(node, "gesture")?,
            }),
            "dismiss" => Ok(Self::Dismiss {
                id: req(node, "id")?,
                key: def(node, "key")?,
            }),
            kind @ ("window_focus" | "visibility" | "network" | "open_url") => {
                let event = match kind {
                    "window_focus" => WindowEvent::Focus(req(node, "active")?),
                    "visibility" => WindowEvent::Visible(req(node, "active")?),
                    "network" => WindowEvent::Online(req(node, "active")?),
                    _ => WindowEvent::OpenUrl(req(node, "target")?),
                };
                Ok(Self::Window {
                    id: req(node, "id")?,
                    key: def(node, "key")?,
                    event,
                })
            }
            "viewport" => Ok(Self::Viewport {
                id: req(node, "id")?,
                key: def(node, "key")?,
                viewport: req(node, "viewport")?,
            }),
            "scroll" => Ok(Self::Scroll {
                id: req(node, "id")?,
                key: def(node, "key")?,
                position: req(node, "position")?,
            }),
            "link" => Ok(Self::Link {
                id: req(node, "id")?,
                key: def(node, "key")?,
                target: req(node, "target")?,
            }),
            "press" => {
                let id = req(node, "id")?;
                let key = def(node, "key")?;
                match def(node, "pointer")? {
                    Some(pointer) => Ok(Self::Pointer {
                        id, key, pointer, action: PointerAction::Press,
                    }),
                    None => Ok(Self::Press { id, key }),
                }
            }
            "double_press" => Ok(Self::DoublePress {
                id: req(node, "id")?,
                key: def(node, "key")?,
            }),
            "input" => Ok(Self::Input {
                id: req(node, "id")?,
                key: def(node, "key")?,
                value: req(node, "value")?,
                seq: req(node, "seq")?,
                anchor: req(node, "anchor")?,
                focus: req(node, "focus")?,
            }),
            "submit" => Ok(Self::Submit {
                id: req(node, "id")?,
                key: def(node, "key")?,
                value: req(node, "value")?,
                seq: req(node, "seq")?,
            }),
            "focus" => Ok(Self::Focus {
                id: req(node, "id")?,
                key: def(node, "key")?,
                focused: req(node, "focused")?,
            }),
            "hover" => Ok(Self::Hover {
                id: req(node, "id")?,
                key: def(node, "key")?,
                hovered: req(node, "hovered")?,
            }),
            "layout_rect" => Ok(Self::LayoutRect {
                id: req(node, "id")?,
                key: def(node, "key")?,
                rect: req(node, "rect")?,
                scale: req(node, "scale")?,
            }),
            "action_error" => Ok(Self::ActionError {
                message: req(node, "message")?,
            }),
            "error" => Ok(Self::Error {
                message: req(node, "message")?,
            }),
            "unmounted" => Ok(Self::Unmounted),
            other => Err(Error::unknown_variant(other, VARIANTS)),
        }
    }
}
