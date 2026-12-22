package ui

import (
	"reflect"
	"testing"

	"github.com/anomalyco/rune/go"
)

func render(t *testing.T, r *Renderer, view Element) rune.Patch {
	t.Helper()
	patch, err := r.Render(view)
	if err != nil {
		t.Fatal(err)
	}
	return patch
}

func TestIncrementalView(t *testing.T) {
	var r Renderer
	screen := func(label string, click func()) Element {
		return Column(
			Text(label).Named("hello"),
			Button("Click", click).Named("panel"),
		)
	}
	calls := 0
	render(t, &r, screen("a", func() { t.Fatal("old callback ran") }))
	root, panel := r.Root(), r.ID("panel")
	next := screen("a", func() { calls++ })
	if p := render(t, &r, next); len(p) != 0 {
		t.Fatalf("a new callback changed the tree: %v", p)
	}
	if !r.Handle(rune.Event{ID: panel, Type: rune.Press}) || calls != 1 {
		t.Fatal("the latest callback did not run")
	}
	next.Children[0] = Text("b").Named("hello")
	if p := render(t, &r, next); !reflect.DeepEqual(p, rune.Patch{rune.SetText(r.ID("hello"), "b")}) {
		t.Fatalf("the counter must update only its text: %v", p)
	}
	for _, invalid := range []Element{
		{}, Column(Box().Named("bad"), Box().Named("bad")),
		{Kind: rune.Text, Children: []Element{Box()}},
	} {
		if _, err := r.Render(invalid); err == nil || r.Root() != root || r.ID("panel") != panel || r.Count() != 4 {
			t.Fatalf("invalid view changed the active tree: %v", err)
		}
	}
	p := render(t, &r, Column(next.Children[0]))
	want := rune.Patch{rune.SetChildren(root, r.ID("hello")), rune.Remove(panel, true)}
	if !reflect.DeepEqual(p, want) || r.Count() != 2 || r.ID("panel") != 0 || r.Handle(rune.Event{ID: panel, Type: rune.Press}) {
		t.Fatalf("removed subtree is still active: %v", p)
	}
}

func TestBoundField(t *testing.T) {
	var r Renderer
	var value, submitted string
	field := func() Element {
		return TextField("Name", &value).Named("name").OnSubmit(func() { submitted = value })
	}
	id := r.Reserve("name")
	render(t, &r, Column(field()))
	const seq = 1<<53 + 1
	if !r.Handle(rune.Event{Type: rune.Input, ID: id, Seq: seq, Value: "Rune"}) || value != "Rune" {
		t.Fatal("binding did not receive the edit")
	}
	for _, stale := range []uint64{seq - 1, seq} {
		if r.Handle(rune.Event{Type: rune.Input, ID: id, Seq: stale, Value: "stale"}) || value != "Rune" {
			t.Fatal("a stale edit replaced the current value")
		}
	}
	if p := render(t, &r, Column(field())); !reflect.DeepEqual(p, rune.Patch{rune.SetValue(id, value, seq, nil)}) {
		t.Fatalf("expected a single edit acknowledgement without a selection reset: %v", p)
	}
	if p := render(t, &r, Column(field())); len(p) != 0 {
		t.Fatalf("repeated acknowledgement: %v", p)
	}
	render(t, &r, Column(Row(field())))
	if r.ID("name") != id || !r.Handle(rune.Event{Type: rune.Submit, ID: id, Seq: seq, Value: "Final"}) || submitted != "Final" {
		t.Fatal("the field lost its identity or final value")
	}
}

func TestOptionalSibling(t *testing.T) {
	var r Renderer
	var value string
	layout := func(hint Element) Element { return Column(hint, TextField("Name", &value)) }
	initial := render(t, &r, layout(Element{}))
	id := initial[1]["id"].(rune.ID)
	for _, hint := range []Element{Text("Help"), {}} {
		p := render(t, &r, layout(hint))
		if !r.Handle(rune.Event{Type: rune.Input, ID: id, Value: "typing"}) {
			t.Fatalf("the optional hint replaced the field: %v", p)
		}
	}
}

func TestModifiersAndAccessibleButton(t *testing.T) {
	button := Button("Run", func() { t.Fatal("disabled button ran") }).Color("red")
	disabled := button.Color("blue").Bold().Disabled(true)
	p := disabled.Properties()
	if p["role"] != "button" || p["label"] != "Run" || p["focusable"] != true || p["on_press"] != true {
		t.Fatalf("button semantics: %v", p)
	}
	if p["color"] != nil || disabled.Children[0].Properties()["color"] != "blue" || button.Children[0].Properties()["color"] != "red" {
		t.Fatal("a text modifier changed the button or the source caption")
	}
	var r Renderer
	render(t, &r, disabled)
	if r.Handle(rune.Event{Type: rune.Press, ID: r.Root()}) {
		t.Fatal("the disabled button accepted a press")
	}
}

func TestResetModifierDuringEdit(t *testing.T) {
	var r Renderer
	var value string
	render(t, &r, TextField("Name", &value).Bold())
	r.Handle(rune.Event{Type: rune.Input, ID: r.Root(), Seq: 1, Value: "Go"})
	p := render(t, &r, TextField("Name", &value))
	if len(p) != 1 || p[0]["op"] != "set_props" {
		t.Fatalf("the edit did not clear the old weight: %v", p)
	}
	props := p[0]["props"].(rune.Props)
	if props["font_weight"] != nil || props["ack_seq"] != uint64(1) || props["value"] != "Go" {
		t.Fatalf("field properties: %v", props)
	}
}
