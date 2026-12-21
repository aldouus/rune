use super::{El, EmbedEvent, EmbedState, NodeId, NodeProps};
use crate::{PointerAction, PointerData, RoleKind};

pub(super) fn bind(mut out: El, id: NodeId, p: &NodeProps) -> El {
    if p.on_key || p.shortcuts.is_some() {
        out = out
            .on_key_preview(move |s: &mut EmbedState, key, tx| {
                s.store().root() != Some(id) && s.key_event(id, key, false, tx)
            })
            .on_key_up(move |s: &mut EmbedState, key, tx| {
                s.store().root() != Some(id) && s.key_event(id, key, true, tx)
            });
    }
    if p.on_pointer_move {
        out = out.on_pointer_move_local(move |s: &mut EmbedState, point, tx| {
            s.pointer(id, PointerAction::Move, PointerData::point(point, tx), tx);
        });
    }
    if p.on_drag {
        out = out.on_drag(move |s: &mut EmbedState, d, tx| {
            s.pointer(id, PointerAction::Drag, PointerData::drag(d), tx);
        });
        if let Some(axis) = p.drag_axis {
            let horizontal = axis == crate::DragAxis::Horizontal;
            out = out.touch_drag_axis(horizontal).claims_drag_axis(horizontal);
        }
    }
    if p.on_long_press {
        out = out.on_long_press(move |s: &mut EmbedState, point, tx| {
            s.pointer(
                id,
                PointerAction::LongPress,
                PointerData::point(point, tx),
                tx,
            );
        });
    }
    if p.on_secondary_press {
        out = out.on_secondary_press_local(move |s: &mut EmbedState, point, tx| {
            s.pointer(
                id,
                PointerAction::SecondaryPress,
                PointerData::point(point, tx),
                tx,
            );
        });
    }
    if p.modal {
        out = out.modal_tx(true, move |s: &mut EmbedState, tx| {
            s.emit(EmbedEvent::Dismiss {
                id,
                key: s.node_key_owned(id),
            });
            tx.live_only();
        });
    }
    if p.window_drag {
        out = out.window_drag();
    }
    if p.checked
        || matches!(
            p.role,
            Some(RoleKind::Switch | RoleKind::Checkbox | RoleKind::Radio)
        )
    {
        out = out.checked(p.checked);
    }
    if p.selected || matches!(p.role, Some(RoleKind::Tab | RoleKind::Option)) {
        out = out.a11y_selected(p.selected);
    }
    out
}
