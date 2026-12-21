//go:build cgo && !js

package rune

// #include "bridge.h"
import "C"

import (
	"errors"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

// Step is a headless test action. Replay keeps the runtime on one OS thread.
type Step struct {
	run     func(*C.RuneRuntime) error
	settle  bool
	ready   func() bool
	timeout time.Duration
}

// Await pumps the host and drains events until ready reports completion or
// the wall clock timeout expires. It never advances the animation clock.
// Synchronize any values that ready shares with background goroutines.
func Await(timeout time.Duration, ready func() bool) Step {
	if ready == nil {
		return Step{}
	}
	step := Frame(0)
	step.ready = ready
	step.timeout = timeout
	return step
}

// Check runs a synchronous assertion on the replay thread between steps.
func Check(check func() error) Step {
	if check == nil {
		return Step{}
	}
	return Step{run: func(*C.RuneRuntime) error { return check() }}
}

func Frame(seconds float64) Step {
	return Step{run: func(rt *C.RuneRuntime) error { return result(C.rune_go_frame(rt, C.double(seconds))) }}
}

// ChooseMenu triggers a registered command by ID or unique title. Frame
// or Settle then runs its callback through Rune's normal dispatch queue.
func ChooseMenu(id string) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		if id == "" || strings.ContainsRune(id, 0) {
			return errors.New("rune: invalid menu command")
		}
		key := C.CString(id)
		defer C.free(unsafe.Pointer(key))
		return result(C.rune_go_menu_command(rt, key))
	}}
}
func Click(id ID) Step {
	return Step{run: func(rt *C.RuneRuntime) error { return result(C.rune_go_click(rt, C.uint32_t(id))) }}
}
func Type(text string) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		if strings.IndexByte(text, 0) >= 0 {
			return errors.New("rune: invalid key text")
		}
		s := C.CString(text)
		defer C.free(unsafe.Pointer(s))
		return result(C.rune_go_key(rt, s))
	}}
}
func Enter() Step {
	return Step{run: func(rt *C.RuneRuntime) error { return result(C.rune_go_key(rt, nil)) }}
}

// PressKey and ReleaseKey take a DOM KeyboardEvent.key name, such as "Enter",
// "ArrowRight", or "k". Use Type to insert arbitrary text.
func PressKey(name string, mods Modifiers) Step   { return stroke(name, mods, false) }
func ReleaseKey(name string, mods Modifiers) Step { return stroke(name, mods, true) }
func stroke(name string, mods Modifiers, up bool) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		if name == "" || strings.IndexByte(name, 0) >= 0 {
			return errors.New("rune: invalid key name")
		}
		key := C.CString(name)
		defer C.free(unsafe.Pointer(key))
		return result(C.rune_go_stroke(rt, key, modifierMask(mods), C.bool(up)))
	}}
}

func modifierMask(mods Modifiers) C.uint8_t {
	var mask uint8
	for i, held := range [...]bool{mods.Cmd, mods.Shift, mods.Alt, mods.Ctrl, mods.Logo} {
		if held {
			mask |= 1 << i
		}
	}
	return C.uint8_t(mask)
}

// HoldModifiers changes the modifiers held during subsequent pointer actions.
// Pass Modifiers{} to release them.
func HoldModifiers(mods Modifiers) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		return result(C.rune_go_modifiers(rt, modifierMask(mods)))
	}}
}

// Wheel scrolls at a window position in points. Positive dy moves toward the top.
func Wheel(x, y, dx, dy float32) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		return result(C.rune_go_wheel(rt, C.float(x), C.float(y), C.float(dx), C.float(dy)))
	}}
}

// Back sends a committed system back gesture.
func Back() Step {
	return Step{run: func(rt *C.RuneRuntime) error { return result(C.rune_go_back(rt)) }}
}

// Touch sends one finger sample in points. Use the same id until End or
// Cancel. Seconds is a monotonic timestamp for velocity and gesture detection.
func Touch(id uint64, phase GesturePhase, x, y float32, seconds float64) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		var action C.uint8_t
		switch phase {
		case Start:
			action = 0
		case Move:
			action = 1
		case End:
			action = 2
		case Cancel:
			action = 3
		default:
			return errors.New("rune: unknown touch phase")
		}
		return result(C.rune_go_touch(rt, C.uint64_t(id), action, C.float(x), C.float(y), C.double(seconds)))
	}}
}

// Replay runs the app without a window or GPU. It draws the initial frame
// and delivers events after each step. Use Frame to commit handler updates.
func Replay(a App, steps ...Step) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	o := &a.Options
	if o.Width <= 0 {
		o.Width = 640
	}
	if o.Height <= 0 {
		o.Height = 480
	}
	n, err := a.prepare()
	if err != nil {
		return err
	}
	defer n.release()
	var rt *C.RuneRuntime
	if err := result(C.rune_go_headless(n.window, C.float(o.Width), C.float(o.Height), &rt)); err != nil {
		return err
	}
	defer C.rune_go_end(rt)
	for _, step := range append([]Step{Frame(0)}, steps...) {
		if step.run == nil {
			return errors.New("rune: empty replay step")
		}
		var deadline time.Time
		if step.ready != nil {
			deadline = time.Now().Add(step.timeout)
		}
		for frames := 0; ; frames++ {
			if step.settle && frames == 64 {
				return errors.New("rune: handlers did not settle in 64 frames")
			}
			if err := step.run(rt); err != nil {
				return err
			}
			received := false
		drain:
			for {
				select {
				case <-n.host.overflow:
					return ErrOverflow
				case data := <-n.host.events:
					if last, err := a.handle(n.host, data); last || err != nil {
						return err
					}
					received = true
				default:
					break drain
				}
			}
			if step.ready != nil {
				if step.ready() {
					break
				}
				if !time.Now().Before(deadline) {
					return errors.New("rune: replay timed out waiting for the app")
				}
				time.Sleep(time.Millisecond)
				continue
			}
			if !step.settle || !received {
				break
			}
		}
	}
	return nil
}
