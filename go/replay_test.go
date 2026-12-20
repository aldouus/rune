//go:build cgo && !js

package rune

import (
	"errors"
	"math"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestAwaitBackgroundUpdate(t *testing.T) {
	var changed bool
	a := App{Initial: Patch{Create(0, Col, nil), Create(1, Box, Props{"w": 10, "h": 20}), AppendChild(0, 1), SetRoot(0), WantRects(1)},
		OnReady: func(h *Host) error {
			go func() { _ = h.Apply(Patch{PatchProps(1, Props{"w": 50})}) }()
			return nil
		},
		OnEvent: func(_ *Host, e Event) error {
			if e.Type == LayoutRect && e.Rect[2] == 50 {
				changed = true
			}
			return nil
		}}
	stop := errors.New("assertion")
	if err := Replay(a, Await(time.Second, func() bool { return changed }), Check(func() error { return stop })); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if err := Replay(a, Await(0, func() bool { return false })); err == nil {
		t.Fatal("a never-ready condition did not time out")
	}
}

func TestRetainedTree(t *testing.T) {
	var events []Event
	var saved *Host
	a := App{Initial: Patch{
		Create(0, Col, Props{"w_full": true, "h_full": true}),
		Create(1, Text, Props{"text": "before"}),
		Create(2, Box, Props{"w": 100, "h": 44, "on_press": true}),
		SetKey(2, "go"), InsertChild(0, 1, 0), AppendChild(0, 2), MoveChild(0, 2, 0), SetRoot(0), WantRects(2),
	}, OnEvent: func(h *Host, e Event) error {
		saved = h
		events = append(events, e)
		if e.Type == Press {
			return h.Apply(Patch{SetText(1, "after"), PatchProps(2, Props{"w": 150})})
		}
		return nil
	}}
	if err := Replay(a, Frame(0), Click(2), Frame(0), Frame(0)); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[0].Rect != [4]float32{0, 0, 100, 44} || events[1].Type != Press || events[1].Key != "go" || events[2].Rect[2] != 150 {
		t.Fatalf("%+v", events)
	}
	if !errors.Is(saved.Apply(Patch{Clear()}), ErrClosed) {
		t.Fatal("The host accepted a late update")
	}
}

func TestStaleEcho(t *testing.T) {
	var edits []string
	var submitted Event
	a := App{Initial: Patch{Create(1, TextInput, Props{"w": 220, "h": 40, "label": "Name", "single_line": true, "on_input": true, "on_submit": true}), SetRoot(1)},
		OnEvent: func(h *Host, e Event) error {
			switch e.Type {
			case Input:
				edits = append(edits, e.Value)
				if e.Seq == 2 {
					return h.Apply(Patch{SetValue(1, "stale", 1, nil)})
				}
			case Submit:
				submitted = e
			case Error:
				return errors.New(e.Message)
			}
			return nil
		},
	}
	if err := Replay(a, Click(1), Type("a"), Frame(0), Type("é"), Frame(0), Frame(0), Enter(), Frame(0)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(edits, []string{"a", "aé"}) || submitted.Value != "aé" || submitted.Seq != 2 {
		t.Fatalf("%v %+v", edits, submitted)
	}
}

func TestKeyAcrossCachedAndLiveSubtrees(t *testing.T) {
	var presses int
	app := App{
		Initial: Patch{
			Create(1, Col, Props{"on_press": true}), SetKey(1, "screen"), SetRoot(1),
			Create(2, TextInput, Props{"label": "Name", "h": 36, "w": 100}),
		},
		OnEvent: func(h *Host, e Event) error {
			if e.Type != Press || e.ID != 1 || e.Key != "screen" {
				t.Fatalf("unexpected event %+v", e)
			}
			presses++
			switch presses {
			case 1:
				return h.Apply(Patch{AppendChild(1, 2)})
			case 2:
				return h.Apply(Patch{RemoveChild(1, 2)})
			}
			return nil
		},
	}
	if err := Replay(app, Click(1), Frame(0), Click(1), Frame(0), Click(1)); err != nil {
		t.Fatal(err)
	}
	if presses != 3 {
		t.Fatalf("presses=%d", presses)
	}
}

func TestRollbackAndReplace(t *testing.T) {
	var got []EventType
	a := App{Initial: Patch{Create(1, Box, Props{"w": 100, "h": 50, "on_press": true}), SetRoot(1)},
		OnEvent: func(h *Host, e Event) error {
			got = append(got, e.Type)
			switch len(got) {
			case 1:
				return h.Apply(Patch{Remove(1, true), SetText(404, "bad")})
			case 3:
				return h.ReplaceTree(Tree{ID: 3, Kind: Box, Props: Props{"on_press": true, "w": 90, "h": 40}})
			case 4:
				return h.Close()
			}
			return nil
		}}
	if err := Replay(a, Click(1), Frame(0), Click(1), Frame(0), Click(3)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []EventType{Press, Error, Press, Press, Unmounted}) {
		t.Fatal(got)
	}
}

func TestInvalidInitial(t *testing.T) {
	for _, p := range []Patch{{Create(1, "invalid", nil)}, {Create(1, Box, Props{"w": math.NaN()})}, {SetText(42, "unknown")}} {
		if err := Replay(App{Initial: p}); err == nil {
			t.Fatalf("Rune accepted %v", p)
		}
	}
}

func TestReadyAfterInitialFrame(t *testing.T) {
	var widths []float32
	ready := 0
	app := App{
		Initial: Patch{
			Create(0, Col, nil), Create(1, Box, Props{"w": 40, "h": 40, "want_rect": true}),
			AppendChild(0, 1), SetRoot(0),
		},
		OnReady: func(h *Host) error {
			ready++
			return h.Apply(Patch{PatchProps(1, Props{"w": 80})})
		},
		OnEvent: func(h *Host, e Event) error {
			if e.Type == LayoutRect {
				widths = append(widths, e.Rect[2])
			}
			return nil
		},
	}
	if err := Replay(app, Frame(0), Frame(0)); err != nil {
		t.Fatal(err)
	}
	if ready != 1 || !reflect.DeepEqual(widths, []float32{40, 80}) {
		t.Fatalf("ready=%d widths=%v", ready, widths)
	}
}

func TestReadyErrorReleasesHost(t *testing.T) {
	var saved *Host
	failure := errors.New("startup failed")
	err := Replay(App{OnReady: func(h *Host) error {
		saved = h
		return failure
	}})
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	select {
	case <-saved.Done():
	default:
		t.Fatal("The host did not close")
	}
	if !errors.Is(saved.ReplaceTree(Tree{ID: 1, Kind: Box}), ErrClosed) {
		t.Fatal("The host accepted an update after shutdown")
	}
}

func TestConcurrentApplyAndClose(t *testing.T) {
	var saved Host
	var unmounted int
	app := App{
		Initial: Patch{Create(1, Text, nil), SetRoot(1)},
		OnReady: func(h *Host) error {
			saved = *h
			var wg sync.WaitGroup
			for i := range 12 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if i%4 == 0 {
						if err := saved.Close(); err != nil {
							t.Error(err)
						}
						return
					}
					if err := h.Apply(Patch{SetText(1, "updated")}); err != nil && !errors.Is(err, ErrClosed) {
						t.Error(err)
					}
				}()
			}
			wg.Wait()
			return nil
		},
		OnEvent: func(h *Host, e Event) error {
			if e.Type == Unmounted {
				unmounted++
			}
			return nil
		},
	}
	if err := Replay(app); err != nil {
		t.Fatal(err)
	}
	if unmounted != 1 || !errors.Is(saved.Apply(Patch{Clear()}), ErrClosed) {
		t.Fatalf("unmounted=%d", unmounted)
	}
}

func TestPatchVocabulary(t *testing.T) {
	// Include the empty list, nil property and optional ID paths in the Rust decoder.
	app := App{Initial: Patch{
		Create(1, Row, nil), Create(2, Spacer, nil), Create(3, Col, Props{"scroll": "vertical"}),
		Create(4, TextInput, Props{"label": "Name", "w": 100, "h": 32}), Create(5, Text, nil),
		SetKey(5, "old"), ClearKey(5), SetProps(5, nil), SetText(5, "x"),
		SetValue(4, "é", 0, &[2]uint32{0, 2}), PatchProps(4, Props{"w": nil, "read_only": false}),
		AppendChild(1, 2), InsertChild(1, 3, 0), MoveChild(1, 2, 0),
		SetChildren(3, 4, 5), SetRoot(1), ClearRoot(), SetRoot(1),
		WantRects(4), WantRects(), RemoveChild(1, 2), Remove(2, false),
		SetChildren(3), SetChildren(3, 4, 5),
		Focus(4, true), Blur(), ScrollTo(3, 0, 15, true), ScrollIntoView(5),
	}, OnReady: func(h *Host) error {
		return h.Apply(Patch{Clear()})
	}}
	if err := Replay(app, Frame(0)); err != nil {
		t.Fatal(err)
	}
}

func TestOverflowStopsTheSession(t *testing.T) {
	h := newHost()
	h.dispatch = func([]byte) error { return nil }
	for range cap(h.events) + 1 {
		h.enqueue([]byte(`{"type":"press","id":1}`))
	}
	if err := (App{}).listen(h); !errors.Is(err, ErrOverflow) {
		t.Fatal(err)
	}
	if !errors.Is(h.Apply(Patch{Clear()}), ErrClosed) {
		t.Fatal("The host accepted an update after overflow")
	}
}

func TestEndOfNativeEventsUnmountsOnce(t *testing.T) {
	for _, delivered := range []bool{false, true} {
		h := newHost()
		h.dispatch = func([]byte) error { return nil }
		var events []EventType
		app := App{OnEvent: func(h *Host, e Event) error {
			events = append(events, e.Type)
			if e.Type == Unmounted && !errors.Is(h.Apply(Patch{Clear()}), ErrClosed) {
				t.Fatal("The unmounted host accepted an update")
			}
			return nil
		}}
		h.enqueue([]byte(`{"type":"layout_rect","id":1}`))
		if delivered {
			h.enqueue([]byte(`{"type":"unmounted"}`))
		}
		// The native sink closes the stream after its last active callback.
		close(h.events)
		if err := app.listen(h); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(events, []EventType{LayoutRect, Unmounted}) {
			t.Errorf("delivered=%v events=%v", delivered, events)
		}
	}
}
