//go:build cgo && !js

package rune

// #include "bridge.h"
import "C"

import (
	"errors"
	"unsafe"
)

// SetViewport changes the next frame's size and display settings. Width,
// height and the insets use logical points. SafeArea is top, right, bottom, left.
func SetViewport(v Viewport) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		return result(C.rune_go_viewport(rt, C.float(v.Width), C.float(v.Height),
			C.float(v.Scale), C.bool(v.Dark), C.float(v.SafeArea[0]), C.float(v.SafeArea[1]),
			C.float(v.SafeArea[2]), C.float(v.SafeArea[3]), C.float(v.Keyboard)))
	}}
}

// Settle commits pending changes and finishes layout and motion without sleeping.
func Settle() Step {
	return Step{settle: true, run: func(rt *C.RuneRuntime) error { return result(C.rune_go_settle(rt)) }}
}

// Bounds describes the last presented rectangle, in points. A node outside a
// virtual list's mounted range has Mounted false.
type Bounds struct {
	Rect    [4]float32
	Mounted bool
}

func Inspect(id ID, dst *Bounds) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		if dst == nil {
			return errors.New("rune: nil bounds destination")
		}
		var rect [4]C.float
		var mounted C.bool
		if err := result(C.rune_go_bounds(rt, C.uint32_t(id), &rect[0], &mounted)); err != nil {
			return err
		}
		*dst = Bounds{Rect: [4]float32{float32(rect[0]), float32(rect[1]), float32(rect[2]), float32(rect[3])}, Mounted: bool(mounted)}
		return nil
	}}
}

// Capture copies a node and its visible descendants as an RGBA PNG.
// Use the root ID to capture the screen. The CPU painter needs no window or GPU.
func Capture(id ID, dst *[]byte) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		if dst == nil {
			return errors.New("rune: nil PNG destination")
		}
		var data *C.uchar
		var size C.size_t
		if err := result(C.rune_go_capture(rt, C.uint32_t(id), &data, &size)); err != nil {
			return err
		}
		defer C.rune_go_free_png(data, size)
		*dst = append([]byte(nil), unsafe.Slice((*byte)(unsafe.Pointer(data)), int(size))...)
		return nil
	}}
}

// PointerAction selects a primary or secondary mouse operation during replay.
type PointerAction uint8

const (
	MovePointer PointerAction = iota
	PressPointer
	ReleasePointer
	PressSecondary
	ReleaseSecondary
)

// Pointer sends a pointer action at a window position in logical points.
func Pointer(action PointerAction, x, y float32) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		return result(C.rune_go_pointer(rt, C.uint8_t(action), C.float(x), C.float(y)))
	}}
}
