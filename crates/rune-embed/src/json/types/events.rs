//! JSON event envelopes share the node identity for all retained elements.
use super::{Decode, Encode, Error, Node, NodeId, Writer, def, req, take_tag};
use crate::EmbedEvent;
use crate::json::ObjectWriter;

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
            "error",
            "unmounted",
        ];
        match take_tag(node, "type")? {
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
            "press" => Ok(Self::Press {
                id: req(node, "id")?,
                key: def(node, "key")?,
            }),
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
            "error" => Ok(Self::Error {
                message: req(node, "message")?,
            }),
            "unmounted" => Ok(Self::Unmounted),
            other => Err(Error::unknown_variant(other, VARIANTS)),
        }
    }
}
