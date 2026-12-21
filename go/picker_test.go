//go:build cgo && !js

package rune

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPick(t *testing.T) {
	fixture := &PickedFile{Name: "rüne.png", MIME: "image/png", Data: []byte{5, 0, 7}}
	for _, tc := range []struct {
		name  string
		photo bool
		file  *PickedFile
		limit int
		want  error
	}{
		{"document", false, fixture, 3, nil},
		{"photo", true, fixture, 4, nil},
		{"cancel", true, nil, 4, ErrPickerCancelled},
		{"oversize", false, fixture, 2, ErrFileTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var done <-chan PickedFile
			var host *Host
			window := App{Initial: Patch{Create(1, Col, nil), SetRoot(1)}, OnReady: func(h *Host) error {
				host = h
				if tc.photo {
					done = h.PickPhoto(tc.limit)
				} else {
					done = h.PickFile(tc.limit)
				}
				return nil
			}}
			if err := Replay(window, Frame(0), ResolvePicker(tc.file), Settle()); err != nil {
				t.Fatal(err)
			}
			select {
			case f := <-done:
				if !errors.Is(f.Err, tc.want) {
					t.Fatal(f.Err)
				}
				if tc.want == nil && (f.Name != fixture.Name || f.MIME != fixture.MIME || !bytes.Equal(f.Data, fixture.Data)) {
					t.Fatal("selection changed")
				}
				if tc.want != nil && len(f.Data) != 0 {
					t.Fatal("unexpected bytes")
				}
			case <-time.After(time.Second):
				t.Fatal("selection lost")
			}
			if !errors.Is((<-host.PickFile(1)).Err, ErrClosed) {
				t.Fatal("closed window displayed a picker")
			}
		})
	}
}

func TestPickFolder(t *testing.T) {
	for _, path := range []string{"", "/a test/在这里"} {
		var done <-chan PickedFolder
		window := App{Initial: Patch{Create(1, Col, nil), SetRoot(1)}, OnReady: func(h *Host) error {
			done = h.PickFolder()
			return nil
		}}
		if err := Replay(window, Frame(0), ResolveFolder(path), Settle()); err != nil {
			t.Fatal(err)
		}
		select {
		case result := <-done:
			var want error
			if path == "" {
				want = ErrPickerCancelled
			}
			if result.Path != path || !errors.Is(result.Err, want) {
				t.Fatal(result)
			}
		case <-time.After(time.Second):
			t.Fatal("folder result lost")
		}
	}
}

func TestSaveFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "résumé.zip")
	if err := os.WriteFile(path, []byte("replace all these bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		path string
		data []byte
		want error
	}{
		{"replace", path, []byte{'a', 0, 'z'}, nil},
		{"empty", path, nil, nil},
		{"cancel", "", []byte("ignore"), ErrPickerCancelled},
		{"cannot write", dir, []byte("x"), ErrSaveFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var done <-chan error
			var host *Host
			window := App{Initial: Patch{Create(1, Col, nil), SetRoot(1)}, OnReady: func(h *Host) error {
				host = h
				for _, bad := range []string{"", ".", "..", "../export", "D:\\x", "x\x00x", "\xff"} {
					if err := <-h.SaveFile(bad, nil); !errors.Is(err, ErrSaveFailed) {
						t.Errorf("name %q: %v", bad, err)
					}
				}
				data := bytes.Clone(tc.data)
				done = h.SaveFile("文档.zip", data)
				clear(data)
				return nil
			}}
			if err := Replay(window, Frame(0), ResolveSaveFile(tc.path), Settle()); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-done:
				if !errors.Is(err, tc.want) {
					t.Fatal(err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("lost save result")
			}
			if tc.want == nil {
				data, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(data, tc.data) {
					t.Fatal(data, err)
				}
			}
			if err := <-host.SaveFile("after.txt", nil); !errors.Is(err, ErrClosed) {
				t.Fatal(err)
			}
		})
	}
}

func TestCloseWithSave(t *testing.T) {
	var done <-chan error
	window := App{Initial: Patch{Create(1, Col, nil), SetRoot(1)}, OnReady: func(h *Host) error {
		done = h.SaveFile("pending.txt", []byte("pending"))
		return nil
	}}
	if err := Replay(window, Frame(0)); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrPickerCancelled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("close lost the pending save")
	}
}

func TestCloseWithPicker(t *testing.T) {
	var done <-chan PickedFile
	window := App{Initial: Patch{Create(1, Col, nil), SetRoot(1)}, OnReady: func(h *Host) error {
		if err := (<-h.PickFile(0)).Err; !errors.Is(err, ErrFileTooLarge) {
			t.Error(err)
		}
		done = h.PickFile(1024)
		return nil
	}}
	if err := Replay(window, Frame(0)); err != nil {
		t.Fatal(err)
	}
	select {
	case f := <-done:
		if !errors.Is(f.Err, ErrPickerCancelled) {
			t.Error(f.Err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending request did not release its callback")
	}
}
