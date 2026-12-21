//! Property updates and commands never change the forest. Save the edited
//! values and ancestor revisions only, even when a list has thousands of rows.
use super::{ControlledInput, NodeId, NodeProps, TreeOp, TreeStore};
use rune_core::fx::FxHashMap;

struct Value {
    key: Option<String>,
    props: NodeProps,
    input: Option<ControlledInput>,
}

#[derive(Default)]
pub(super) struct Values {
    saved: FxHashMap<NodeId, Value>,
    versions: FxHashMap<NodeId, u64>,
    tx_len: usize,
}

impl Values {
    /// Structural changes can reparent whole subtrees. Leave them to the
    /// forest snapshot, including the watched IDs and input descendant counts.
    pub(super) fn capture(store: &TreeStore, ops: &[TreeOp]) -> Option<Self> {
        let mut undo = Self {
            tx_len: store.pending_tx.len(),
            ..Default::default()
        };
        for op in ops {
            let id = match op {
                TreeOp::SetKey { id, .. }
                | TreeOp::SetProps { id, .. }
                | TreeOp::PatchProps { id, .. }
                | TreeOp::SetText { id, .. }
                | TreeOp::SetValue { id, .. } => *id,
                TreeOp::Focus { .. }
                | TreeOp::Blur
                | TreeOp::Animate
                | TreeOp::Instant
                | TreeOp::ScrollTo { .. }
                | TreeOp::KeepOnScreen { .. }
                | TreeOp::ScrollToBottom { .. }
                | TreeOp::ReleaseStickBottom { .. }
                | TreeOp::ScrollIntoView { .. } => continue,
                TreeOp::Clear
                | TreeOp::SetRoot { .. }
                | TreeOp::Create { .. }
                | TreeOp::SetChildren { .. }
                | TreeOp::InsertChild { .. }
                | TreeOp::RemoveChild { .. }
                | TreeOp::MoveChild { .. }
                | TreeOp::Remove { .. }
                | TreeOp::WantRects { .. } => return None,
            };
            let Some(node) = store.nodes.get(&id) else {
                // apply_op reports the first invalid operation in patch order.
                continue;
            };
            undo.saved.entry(id).or_insert_with(|| Value {
                key: node.key.clone(),
                props: node.props.clone(),
                input: store.inputs.get(&id).cloned(),
            });
            let mut current = Some(id);
            while let Some(key) = current {
                let ancestor = &store.nodes[&key];
                if undo
                    .versions
                    .insert(key, ancestor.subtree_version)
                    .is_some()
                {
                    break;
                }
                current = ancestor.parent;
            }
        }
        Some(undo)
    }

    pub(super) fn restore(self, store: &mut TreeStore) {
        for (id, old) in self.saved {
            let node = store
                .nodes
                .get_mut(&id)
                .expect("property patches preserve nodes");
            node.key = old.key;
            node.props = old.props;
            if let Some(input) = old.input {
                store.inputs.insert(id, input);
            }
        }
        for (id, version) in self.versions {
            store
                .nodes
                .get_mut(&id)
                .expect("property patches preserve ancestors")
                .subtree_version = version;
        }
        store.pending_tx.truncate(self.tx_len);
    }
}
