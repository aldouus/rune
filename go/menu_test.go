//go:build cgo && !js

package rune

import (
	"slices"
	"testing"
)

func TestMenuCommand(t *testing.T) {
	var actions []string
	app := App{
		Menu: []MenuItem{
			{ID: "setup", Title: "Settings…", Shortcut: "mod+,"},
			{ID: "file-new", Title: "New", Menu: "File", Shortcut: "mod+n"},
			{ID: "show-\"α\"", Title: "Show", Menu: "Tools", Shortcut: "mod+shift+y"},
			{ID: "disabled", Title: "Unavailable", Disabled: true, Menu: "Tools"},
		},
		Initial: Patch{Create(1, Col, nil), SetRoot(1)},
		OnEvent: func(h *Host, e Event) error {
			if e.Type == MenuCommand {
				actions = append(actions, e.Target)
			}
			return nil
		},
	}
	if err := Replay(app, ChooseMenu("setup"), Settle(), ChooseMenu("New"), Settle(), ChooseMenu("show-\"α\""), Settle()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actions, []string{"setup", "file-new", "show-\"α\""}) {
		t.Fatal(actions)
	}
	for _, name := range []string{"disabled", "missing", "", "New\x00item"} {
		if err := Replay(app, ChooseMenu(name), Settle()); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if len(actions) != 3 {
		t.Fatal(actions)
	}
}

func TestBadMenu(t *testing.T) {
	for _, items := range [][]MenuItem{
		{{Title: "missing id"}},
		{{ID: "missing-title"}},
		{{ID: "item", Title: "a"}, {ID: "item", Title: "b"}},
		{{ID: "item", Title: "a", Shortcut: "mod+not-a-key"}},
		{{ID: "item\x00a", Title: "title"}},
		{{ID: "a", Title: "title", Menu: "a\x00b"}},
	} {
		if err := Replay(App{Menu: items, Initial: Patch{Create(1, Col, nil), SetRoot(1)}}); err == nil {
			t.Errorf("accepted %+v", items)
		}
	}
}
