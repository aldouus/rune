//go:build cgo && !js

package rune

/*
#cgo !android,!ios,!rune_custom LDFLAGS: -L${SRCDIR}/../target/debug
#cgo !ios LDFLAGS: -lrune_go
#cgo darwin,!ios LDFLAGS: -framework AppKit -framework ApplicationServices -framework AudioToolbox -framework AVFoundation -framework AVKit -framework Carbon -framework CoreAudio -framework CoreFoundation -framework CoreGraphics -framework CoreMedia -framework CoreServices -framework CoreText -framework CoreVideo -framework Foundation -framework ImageIO -framework IOKit -framework IOSurface -framework Metal -framework Network -framework QuartzCore -framework Security -framework ServiceManagement -framework UniformTypeIdentifiers -lobjc -liconv
#cgo android LDFLAGS: -llog -landroid -lunwind -ldl -lm
#cgo linux,!android LDFLAGS: -lutil -lrt -lpthread -lm -ldl
#cgo windows LDFLAGS: -static -lkernel32 -lntdll -luserenv -lws2_32 -ldbghelp -lsynchronization
#include "bridge.h"
static inline char *startRune(const char *title, float w, float h, bool transparent, bool fit,
                              uintptr_t token, RuneWindow **window, RuneHandle **host) {
    return rune_go_new(title, w, h, transparent, fit, token, runeGoEvent, window, host);
}
*/
import "C"

import (
	"errors"
	"log"
	"runtime"
	"runtime/cgo"
	"strings"
	"unsafe"
)

//export runeGoEvent
func runeGoEvent(token C.uintptr_t, data *C.uchar, size C.size_t) {
	id := cgo.Handle(token)
	h := id.Value().(*Host)
	if data == nil {
		id.Delete()
		close(h.events)
		return
	}
	h.enqueue(C.GoBytes(unsafe.Pointer(data), C.int(size)))
}

func result(message *C.char) error {
	if message == nil {
		return nil
	}
	defer C.rune_go_free_error(message)
	return errors.New(C.GoString(message))
}

type nativeApp struct {
	window *C.RuneWindow
	handle *C.RuneHandle
	host   *Host
}

func (a App) prepare() (*nativeApp, error) {
	o := a.Options
	if strings.IndexByte(o.Title, 0) >= 0 {
		return nil, errors.New("rune: invalid title")
	}
	title := C.CString(o.Title)
	defer C.free(unsafe.Pointer(title))
	h := newHost()
	var window *C.RuneWindow
	var handle *C.RuneHandle
	err := result(C.startRune(title, C.float(o.Width), C.float(o.Height),
		C.bool(o.Transparent), C.bool(o.FitContentHeight), C.uintptr_t(cgo.NewHandle(h)), &window, &handle))
	if err != nil {
		return nil, err
	}
	n := &nativeApp{window, handle, h}
	h.dispatch = func(data []byte) error {
		// Rust decodes the command before returning. No Go pointers escape.
		return result(C.rune_go_dispatch(handle, (*C.uchar)(unsafe.SliceData(data)), C.size_t(len(data))))
	}
	if err := h.Apply(a.Initial); err != nil {
		C.rune_go_cancel(window)
		n.release()
		return nil, err
	}
	return n, nil
}

func (n *nativeApp) release() {
	n.host.mu.Lock()
	defer n.host.mu.Unlock()
	n.host.stopLocked()
	C.rune_go_release(n.handle)
}

// Run starts Rune on the calling OS thread. On desktop, call it from main
// after locking the main goroutine in init. Android returns to RuneActivity
// after setup and continues processing events until the host shuts down.
func Run(a App) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	n, err := a.prepare()
	if err != nil {
		return err
	}
	if runtime.GOOS == "android" {
		if err := result(C.rune_go_run(n.window)); err != nil {
			n.release()
			return err
		}
		go a.mobileEvents(n)
		return nil
	}
	done := make(chan error, 1)
	go func() { done <- a.listen(n.host) }()
	runErr := result(C.rune_go_run(n.window))
	n.release()
	return errors.Join(runErr, <-done)
}

func (a App) mobileEvents(n *nativeApp) {
	defer n.release()
	if err := a.listen(n.host); err != nil {
		log.Print(err)
	}
}
