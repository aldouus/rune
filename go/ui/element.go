// Package ui builds declarative Go views on Rune's retained tree.
// Return an Element from a Go function. NewApp calls that function again
// after a handler runs and submits only the changes to Rune.
package ui

import (
	"slices"

	"github.com/anomalyco/rune/go"
)

// Element describes one node. A zero Element is an optional child.
// Modifiers return a new value. Use Add while constructing a dynamic list.
// Treat the children and content slices as read-only after publication.
type Element struct {
	Kind     rune.Kind
	Key      string
	Children []Element
	props    *property
	handle   func(rune.Event) bool
	binding  *string
	caption  bool
}

// A persistent list lets composed views share defaults without modifying
// their source or copying a map for each modifier.
type property struct {
	prev  *property
	name  string
	value any
}

func (e Element) set(name string, value any) Element {
	e.props = &property{e.props, name, value}
	return e
}

// Properties returns a snapshot of the wire properties for inspection.
func (e Element) Properties() rune.Props {
	props := rune.Props{}
	for p := e.props; p != nil; p = p.prev {
		if _, set := props[p.name]; !set {
			props[p.name] = p.value
		}
	}
	return props
}

// Named gives an element a unique identity within the view. A named
// element keeps its ID when it moves, even between different parents.
func (e Element) Named(key string) Element { e.Key = key; return e }

// Style applies a reusable group of modifiers.
func (e Element) Style(style func(Element) Element) Element { return style(e) }

// Add appends children to a container during construction.
func (e *Element) Add(children ...Element) { e.Children = append(e.Children, children...) }

func Column(children ...Element) Element { return Element{Kind: rune.Col, Children: children} }
func Row(children ...Element) Element    { return Element{Kind: rune.Row, Children: children} }
func Box(children ...Element) Element    { return Element{Kind: rune.Box, Children: children} }
func Spacer() Element                    { return Element{Kind: rune.Spacer}.Grow(1).MinWidth(0).MinHeight(0) }

func Text(text string) Element { return Element{Kind: rune.Text}.set("text", text) }

// Image takes an immutable pixel buffer. Reuse the pointer across frames.
func Image(pixels *rune.Pixels) Element { return Element{Kind: rune.Image}.set("pixels", pixels) }
func Vector(w, h float32, paths ...rune.Path) Element {
	return Element{Kind: rune.Vector}.set("view_box", [2]float32{w, h}).set("paths", paths)
}

// Button centers its caption and supplies keyboard and accessibility defaults.
func Button(label string, press func()) Element {
	e := Row(Text(label)).Center().Label(label).OnPress(press)
	e.caption = true
	return e
}

// A button's text modifiers apply to its caption. Layout, accessibility
// and event handlers belong to the entire hit target.
func (e Element) typography(name string, value any) Element {
	if !e.caption || len(e.Children) == 0 {
		return e.set(name, value)
	}
	e.Children = slices.Clone(e.Children)
	e.Children[0] = e.Children[0].set(name, value)
	return e
}

// TextField binds a single-line field to a string owned by the view model.
// The binding updates before the view renders again.
func TextField(placeholder string, value *string) Element {
	field := Input(placeholder, *value, func(text string) { *value = text }).SingleLine(true)
	field.binding = value
	return field
}

// Input is the controlled form of TextField. Use it for custom editing
// logic or a multiline editor. The supplied value is the current model text.
func Input(placeholder, value string, change func(string)) Element {
	e := Element{Kind: rune.TextInput}.Label(placeholder).
		set("placeholder", placeholder).set("value", value)
	if change == nil {
		return e.ReadOnly(true)
	}
	return e.on(rune.Input, "on_input", func(event rune.Event) { change(event.Value) })
}

// Handle dispatches an event to this element. Apps normally use Renderer.Handle
// to select the live element and reject stale input events first.
func (e Element) Handle(event rune.Event) bool {
	return e.handle != nil && e.Properties()["disabled"] != true && e.handle(event)
}

func (e Element) on(kind rune.EventType, flag string, fn func(rune.Event)) Element {
	if flag != "" {
		e = e.set(flag, true)
	}
	prev := e.handle
	e.handle = func(event rune.Event) bool {
		if event.Type == kind {
			fn(event)
			return true
		}
		return prev != nil && prev(event)
	}
	return e
}

func (e Element) action(kind rune.EventType, flag string, fn func()) Element {
	if fn == nil {
		return e
	}
	return e.on(kind, flag, func(rune.Event) { fn() })
}

func (e Element) OnPress(fn func()) Element {
	e = e.set("role", "button").set("cursor", "pointer").set("focusable", true)
	if fn == nil {
		return e.Disabled(true)
	}
	return e.action(rune.Press, "on_press", fn)
}

// OnPointerPress exposes the pointer position and keyboard modifiers.
func (e Element) OnPointerPress(fn func(rune.PointerData)) Element {
	if fn == nil {
		return e.OnPress(nil)
	}
	e = e.set("role", "button").set("cursor", "pointer").set("focusable", true)
	return e.on(rune.Press, "on_press", func(event rune.Event) { fn(event.Pointer) })
}
func (e Element) OnLongPress(fn func()) Element { return e.action(rune.LongPress, "on_long_press", fn) }
func (e Element) OnSecondaryPress(fn func()) Element {
	return e.action(rune.SecondaryPress, "on_secondary_press", fn)
}

// OnSubmit passes the final editor value to a TextField binding before fn runs.
func (e Element) OnSubmit(fn func()) Element {
	if binding := e.binding; binding != nil && fn != nil {
		return e.on(rune.Submit, "on_submit", func(event rune.Event) {
			*binding = event.Value
			fn()
		})
	}
	return e.action(rune.Submit, "on_submit", fn)
}

func (e Element) OnDismiss(fn func()) Element { return e.action(rune.Dismiss, "", fn) }
func (e Element) OnDrag(fn func(rune.PointerData)) Element {
	if fn == nil {
		return e
	}
	return e.on(rune.Drag, "on_drag", func(event rune.Event) { fn(event.Pointer) })
}
