package ui

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/anomalyco/rune/go"
)

// Renderer reconciles successive views for one host. Its zero value is ready
// to use. Serialize Render and Handle with changes to the view model.
type Renderer struct {
	last     rune.ID
	reserved map[string]rune.ID
	current  frame
}

type frame struct {
	root  rune.ID
	names map[string]rune.ID
	nodes map[rune.ID]*node
}

// Keep only the data required to diff and dispatch the next frame. In
// particular, do not retain the view's builder or any removed handlers.
type node struct {
	id, parent rune.ID
	kind       rune.Kind
	key        string
	props      rune.Props
	slots      []rune.ID
	handle     func(rune.Event) bool
	seq        uint64
}

func (r *Renderer) next() rune.ID { r.last++; return r.last }

// Reserve returns an ID for a named element before its first render, for
// example when preparing a replay. Only reserve a bounded set of names.
func (r *Renderer) Reserve(key string) rune.ID {
	if key == "" {
		return 0
	}
	if id := r.reserved[key]; id != 0 {
		return id
	}
	if r.reserved == nil {
		r.reserved = make(map[string]rune.ID)
	}
	id := r.ID(key)
	if id == 0 {
		id = r.next()
	}
	r.reserved[key] = id
	return id
}

// ID returns zero when the named element is absent.
func (r *Renderer) ID(key string) rune.ID { return r.current.names[key] }
func (r *Renderer) Root() rune.ID         { return r.current.root }
func (r *Renderer) Count() int            { return len(r.current.nodes) }

// Handle invokes the current callback for a live node. It returns false
// for an unhandled event or a stale edit.
func (r *Renderer) Handle(event rune.Event) bool {
	n := r.current.nodes[event.ID]
	if n == nil || n.handle == nil || n.props["disabled"] == true {
		return false
	}
	if event.Type == rune.Input {
		if n.props["on_input"] != true || (n.seq != 0 && event.Seq <= n.seq) {
			return false
		}
		n.seq = event.Seq
	}
	return n.handle(event)
}

type build struct {
	*Renderer
	frame
	patch rune.Patch
	links rune.Patch
}

// Render builds a single atomic patch. Apply it before the next event.
// Named elements match by key and kind. Other elements match by parent,
// child position and kind. A failed render leaves the last view active.
func (r *Renderer) Render(root Element) (rune.Patch, error) {
	if root.Kind == "" {
		return nil, errors.New("rune: missing view root")
	}
	b := build{Renderer: r, frame: frame{
		names: make(map[string]rune.ID, len(r.current.names)),
		nodes: make(map[rune.ID]*node, r.Count()),
	}}
	id, err := b.visit(root, 0, 0)
	if err != nil {
		return nil, err
	}
	b.root = id

	// Create all nodes first. Attach parents before their descendants so a
	// moved subtree is free of its former ancestors when it adopts children.
	if old := r.current.nodes[id]; old != nil && old.parent != 0 {
		b.patch = append(b.patch, rune.RemoveChild(old.parent, id))
	}
	slices.Reverse(b.links)
	b.patch = append(b.patch, b.links...)
	if r.current.root != id {
		b.patch = append(b.patch, rune.SetRoot(id))
	}
	// Reparenting has detached surviving children. Remove each orphan once.
	for id, old := range r.current.nodes {
		if b.nodes[id] == nil && (old.parent == 0 || b.nodes[old.parent] != nil) {
			b.patch = append(b.patch, rune.Remove(id, true))
		}
	}
	r.current = b.frame
	return b.patch, nil
}

func (b *build) match(e Element, parent rune.ID, index int) (rune.ID, error) {
	var id rune.ID
	if e.Key != "" {
		if b.names[e.Key] != 0 {
			return 0, fmt.Errorf("rune: duplicate view key %q", e.Key)
		}
		if id = b.reserved[e.Key]; id != 0 {
			if old := b.current.nodes[id]; old != nil && old.kind != e.Kind {
				return 0, fmt.Errorf("rune: reserved element %q changed kind", e.Key)
			}
			return id, nil
		}
		id = b.current.names[e.Key]
	} else if parent == 0 {
		id = b.current.root
	} else if old := b.current.nodes[parent]; old != nil && index < len(old.slots) {
		id = old.slots[index]
	}
	if old := b.current.nodes[id]; old != nil && old.key == e.Key && old.kind == e.Kind {
		return id, nil
	}
	return b.next(), nil
}

func (b *build) visit(e Element, parent rune.ID, index int) (rune.ID, error) {
	id, err := b.match(e, parent, index)
	if err != nil {
		return 0, err
	}
	if e.Key != "" {
		b.names[e.Key] = id
	}
	n := &node{id: id, parent: parent, kind: e.Kind, key: e.Key, props: e.Properties(), handle: e.handle}
	b.nodes[id] = n
	prior := b.current.nodes[id]
	if prior == nil {
		create := rune.Create(id, n.kind, n.props)
		if e.Key != "" {
			create["key"] = e.Key
		}
		b.patch = append(b.patch, create)
	} else {
		n.seq = prior.seq
		if n.kind == rune.TextInput && n.seq > 0 {
			n.props["ack_seq"] = n.seq
		}
		if op := n.update(prior.props); op != nil {
			b.patch = append(b.patch, op)
		}
	}
	if len(e.Children) == 0 && (prior == nil || len(prior.slots) == 0) {
		return id, nil
	}
	if n.kind != rune.Col && n.kind != rune.Row && n.kind != rune.Box {
		return 0, fmt.Errorf("rune: %s cannot contain children", n.kind)
	}
	// Optional children occupy a slot in Go, but never a node in Rune.
	// Showing a hint before an unkeyed field must not replace the editor.
	n.slots = make([]rune.ID, len(e.Children))
	for i, child := range e.Children {
		if child.Kind == "" {
			continue
		}
		cid, err := b.visit(child, id, i)
		if err != nil {
			return 0, err
		}
		n.slots[i] = cid
	}
	if prior == nil || !slices.Equal(prior.slots, n.slots) {
		if children := n.children(); !slices.Equal(prior.children(), children) {
			b.links = append(b.links, rune.SetChildren(id, children...))
		}
	}
	return id, nil
}

func (n *node) children() []rune.ID {
	if n == nil {
		return nil
	}
	if !slices.Contains(n.slots, 0) {
		return n.slots
	}
	return slices.DeleteFunc(slices.Clone(n.slots), func(id rune.ID) bool { return id == 0 })
}

// Edits and counters are common hot paths. Send just their value when
// formatting is unchanged. SetProps also resets removed modifiers.
func (n *node) update(old rune.Props) rune.Op {
	changed := false
	remaining := len(old)
	for key, value := range n.props {
		previous, found := old[key]
		if found {
			remaining--
			if equal(value, previous) {
				continue
			}
		}
		if (n.kind == rune.Text && key == "text" && n.props["spans"] == nil) ||
			(n.kind == rune.TextInput && (key == "value" || key == "ack_seq")) {
			changed = true
			continue
		}
		return rune.SetProps(n.id, n.props)
	}
	if remaining != 0 {
		return rune.SetProps(n.id, n.props)
	}
	if !changed {
		return nil
	}
	if n.kind == rune.Text {
		return rune.SetText(n.id, n.props["text"].(string))
	}
	return rune.SetValue(n.id, n.props["value"].(string), n.seq, nil)
}

func equal(a, b any) bool {
	if a == nil || reflect.TypeOf(a).Comparable() {
		return a == b
	}
	return reflect.DeepEqual(a, b)
}
