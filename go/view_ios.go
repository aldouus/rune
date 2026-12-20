package rune

// #include "bridge.h"
import "C"

import (
	"runtime"
	"unsafe"
)

// NewView returns a retained RuneView for Swift or UIKit. Call this on the
// UIKit main thread. The owner must call rune_ios_view_destroy once.
func NewView(a App) (unsafe.Pointer, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	n, err := a.prepare()
	if err != nil {
		return nil, err
	}
	installPresence(n.host)
	var view unsafe.Pointer
	if err := result(C.rune_go_view(n.window, &view)); err != nil {
		n.release()
		return nil, err
	}
	go a.mobileEvents(n)
	return view, nil
}
