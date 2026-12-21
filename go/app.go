package rune

import (
	"encoding/json"
	"errors"
	"sync"
)

type Options struct {
	Title            string  `json:"-"`
	Width            float32 `json:"width,omitempty"`
	Height           float32 `json:"height,omitempty"`
	Transparent      bool    `json:"transparent,omitempty"`
	FitContentHeight bool    `json:"fit_content_height,omitempty"`
	CanvasID         string  `json:"-"`
	// Native window sizes use logical points. A zero title bar height
	// keeps platform decorations. Set both minimum dimensions together.
	MinWidth, MinHeight  float32 `json:"-"`
	TitlebarHeight       float32 `json:"-"`
	DisableFontSmoothing bool    `json:"-"`
	// Native CSS font family lists. Empty values keep Rune's defaults.
	SansFamily, MonoFamily string `json:"-"`
}

type EventType string

const (
	Press           EventType = "press"
	MenuCommand     EventType = "menu_command"
	Link            EventType = "link"
	DoublePress     EventType = "double_press"
	Input           EventType = "input"
	Submit          EventType = "submit"
	FocusChanged    EventType = "focus"
	Hover           EventType = "hover"
	LayoutRect      EventType = "layout_rect"
	ViewportChanged EventType = "viewport"
	Scroll          EventType = "scroll"
	KeyDown         EventType = "key_down"
	KeyUp           EventType = "key_up"
	PointerMove     EventType = "pointer_move"
	Drag            EventType = "drag"
	LongPress       EventType = "long_press"
	SecondaryPress  EventType = "secondary_press"
	BackGesture     EventType = "back"
	Dismiss         EventType = "dismiss"
	WindowFocus     EventType = "window_focus"
	Visibility      EventType = "visibility"
	Network         EventType = "network"
	OpenURL         EventType = "open_url"
	ActionError     EventType = "action_error"
	Error           EventType = "error"
	Unmounted       EventType = "unmounted"
)

// Event contains the fields for Type. Rect is [x, y, width, height].
type Event struct {
	Type             EventType
	ID               ID
	Key              string
	Value            string
	Seq              uint64
	Anchor, Focus    uint32
	Focused, Hovered bool
	Rect             [4]float32
	Scale            float32
	Viewport         Viewport
	Position         ScrollPosition
	Stroke           KeyStroke
	Pointer          PointerData
	Gesture          BackData
	Active           bool
	Message          string
	Target           string
}

// MenuItem registers a native command at startup. Menu names a top-level
// menu, or the application menu when empty. ID is unique within the app.
// Shortcut accepts Rune accelerators such as "mod+shift+p".
type MenuItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Menu     string `json:"menu,omitempty"`
	Shortcut string `json:"shortcut,omitempty"`
	Disabled bool   `json:"disabled,omitempty"`
}

// App submits Initial once. OnReady can launch workers after Rune's first frame.
// OnReady and OnEvent run serially outside Rune's UI callbacks.
// An error from either handler ends the session.
type App struct {
	Options Options
	Menu    []MenuItem
	Initial Patch
	OnReady func(*Host) error
	OnEvent func(*Host, Event) error
}

var ErrClosed = errors.New("rune: host is closed")
var ErrOverflow = errors.New("rune: event queue is full")

// Host accepts commands from any goroutine. Rune reports tree validation
// failures as Error events. Encoding and transport errors return directly.
type Host struct{ *session }

// Copies of a Host must share the lock and lifetime of its native handle.
type session struct {
	mu       sync.Mutex
	dispatch func([]byte) error
	native   func(uint8, string) error
	presence func(string, bool, chan error)
	picker   func(uint8, int, uintptr)
	save     func(string, []byte, uintptr)
	events   chan []byte
	overflow chan struct{}
	done     chan struct{}
}

func newHost() *Host {
	return &Host{&session{
		events:   make(chan []byte, 256),
		overflow: make(chan struct{}, 1),
		done:     make(chan struct{}),
	}}
}

// Done closes when the host stops accepting updates.
func (h *Host) Done() <-chan struct{} { return h.done }

// Never block the platform thread or invoke app code inside a Rust callback.
func (h *Host) enqueue(data []byte) {
	select {
	case h.events <- data:
	default:
		select {
		case h.overflow <- struct{}{}:
		default:
		}
	}
}

func (h *Host) send(data []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.dispatch == nil {
		return ErrClosed
	}
	return h.dispatch(data)
}

func (h *Host) Apply(patch Patch) error {
	if len(patch) == 0 {
		return nil
	}
	data, err := json.Marshal(struct {
		Cmd string `json:"cmd"`
		Ops Patch  `json:"ops"`
	}{"patch", patch})
	if err != nil {
		return err
	}
	return h.send(data)
}

func (h *Host) ReplaceTree(tree Tree) error {
	data, err := json.Marshal(struct {
		Cmd  string `json:"cmd"`
		Tree Tree   `json:"tree"`
	}{"replace_tree", tree})
	if err != nil {
		return err
	}
	return h.send(data)
}

// Close requests unmount. Repeated calls are safe.
func (h *Host) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.dispatch == nil {
		return nil
	}
	err := h.dispatch([]byte(`{"cmd":"unmount"}`))
	h.stopLocked()
	return err
}

func (h *Host) stopLocked() {
	if h.dispatch != nil {
		h.dispatch = nil
		h.native = nil
		h.presence = nil
		h.picker = nil
		h.save = nil
		close(h.done)
	}
}

func (a App) handle(h *Host, data []byte) (bool, error) {
	var e Event
	// The native sink closes the channel after all in-flight callbacks.
	// If Close races a layout callback, Rune can buffer Unmounted on the
	// Rust side. End of stream is then the authoritative shutdown signal.
	// An explicit Unmounted already ends the loop, so we report it once.
	if data == nil {
		e.Type = Unmounted
	} else if err := json.Unmarshal(data, &e); err != nil {
		return false, err
	}
	if e.Type == "ready" {
		if a.OnReady != nil {
			return false, a.OnReady(h)
		}
		return false, nil
	}
	last := e.Type == Unmounted
	if last {
		h.mu.Lock()
		h.stopLocked()
		h.mu.Unlock()
	}
	if a.OnEvent != nil {
		return last, a.OnEvent(h, e)
	}
	if e.Type == Error {
		return false, errors.New(e.Message)
	}
	return last, nil
}

func (a App) listen(h *Host) error {
	defer h.Close()
	for {
		select {
		case <-h.overflow:
			return ErrOverflow
		case data := <-h.events:
			if last, err := a.handle(h, data); last || err != nil {
				return err
			}
		}
	}
}
