// Package rune drives Rune's retained tree from Go. Node IDs are stable across
// commits. Rust owns layout, motion, input state and presentation.
package rune

type ID uint32
type Kind string

const (
	Box       Kind = "box"
	Row       Kind = "row"
	Col       Kind = "col"
	Spacer    Kind = "spacer"
	Text      Kind = "text"
	TextInput Kind = "text_input"
	Image     Kind = "image"
	Vector    Kind = "vector"
)

// Props uses rune-embed's wire names. In PatchProps, omit a field to keep it,
// use nil to clear an optional field, and false to reset a boolean.
type Props map[string]any

type Tree struct {
	ID       ID     `json:"id"`
	Kind     Kind   `json:"kind"`
	Key      string `json:"key,omitempty"`
	Props    Props  `json:"props,omitempty"`
	Children []Tree `json:"children,omitempty"`
}

// A Patch commits all operations atomically. Send it once per state change.
type Patch []Op
type Op map[string]any

func Clear() Op        { return Op{"op": "clear"} }
func SetRoot(id ID) Op { return Op{"op": "set_root", "id": id} }
func ClearRoot() Op    { return Op{"op": "set_root", "id": nil} }
func Create(id ID, kind Kind, props Props) Op {
	return Op{"op": "create", "id": id, "kind": kind, "props": nonNil(props)}
}
func SetKey(id ID, key string) Op    { return Op{"op": "set_key", "id": id, "key": key} }
func ClearKey(id ID) Op              { return Op{"op": "set_key", "id": id, "key": nil} }
func SetProps(id ID, props Props) Op { return Op{"op": "set_props", "id": id, "props": nonNil(props)} }
func PatchProps(id ID, patch Props) Op {
	return Op{"op": "patch_props", "id": id, "patch": nonNil(patch)}
}
func SetText(id ID, text string) Op { return Op{"op": "set_text", "id": id, "text": text} }

// SetValue acknowledges the input event that produced value. Pass its Seq,
// including zero. Rust ignores stale echoes. A nil selection leaves the
// selection under Rune's control.
func SetValue(id ID, value string, seq uint64, selection *[2]uint32) Op {
	op := Op{"op": "set_value", "id": id, "value": value, "ack_seq": seq}
	if selection != nil {
		op["selection"] = *selection
	}
	return op
}

func SetChildren(parent ID, children ...ID) Op {
	return Op{"op": "set_children", "parent": parent, "children": ids(children)}
}
func InsertChild(parent, child ID, index uint32) Op {
	return Op{"op": "insert_child", "parent": parent, "child": child, "index": index}
}
func AppendChild(parent, child ID) Op {
	return Op{"op": "insert_child", "parent": parent, "child": child}
}
func RemoveChild(parent, child ID) Op {
	return Op{"op": "remove_child", "parent": parent, "child": child}
}
func MoveChild(parent, child ID, index uint32) Op {
	return Op{"op": "move_child", "parent": parent, "child": child, "index": index}
}
func Remove(id ID, recursive bool) Op { return Op{"op": "remove", "id": id, "recursive": recursive} }
func WantRects(nodes ...ID) Op        { return Op{"op": "want_rects", "ids": ids(nodes)} }
func Focus(id ID, ring bool) Op       { return Op{"op": "focus", "id": id, "ring": ring} }
func Blur() Op                        { return Op{"op": "blur"} }
func ScrollTo(id ID, x, y float32, instant bool) Op {
	return Op{"op": "scroll_to", "id": id, "x": x, "y": y, "instant": instant}
}
func ScrollIntoView(id ID) Op { return Op{"op": "scroll_into_view", "id": id} }

// ReleaseStickBottom stops a scroll container from following its content.
func ReleaseStickBottom(id ID) Op { return Op{"op": "release_stick_bottom", "id": id} }

// ScrollToBottom shows the end of the list. A sticky viewport will follow new rows again.
func ScrollToBottom(id ID, instant bool) Op {
	return Op{"op": "scroll_to_bottom", "id": id, "instant": instant}
}

// KeepOnScreen holds a visible element in place across this patch, for example
// while inserting earlier rows above it.
func KeepOnScreen(id ID) Op { return Op{"op": "keep_on_screen", "id": id} }

func ids(nodes []ID) []ID {
	if nodes == nil {
		return []ID{}
	}
	return nodes
}

func nonNil(props Props) Props {
	if props == nil {
		return Props{}
	}
	return props
}
