//go:build cgo && !js

package rune

// #include "bridge.h"
import "C"

import (
	"errors"
	"runtime"
	"strings"
	"unsafe"
)

// Step is a headless test action. Replay keeps the runtime on one OS thread.
type Step struct {
	run    func(*C.RuneRuntime) error
	settle bool
}

func Frame(seconds float64) Step {
	return Step{run: func(rt *C.RuneRuntime) error { return result(C.rune_go_frame(rt, C.double(seconds))) }}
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
		for frames := 0; ; frames++ {
			if frames == 64 {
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
			if !step.settle || !received {
				break
			}
		}
	}
	return nil
}
