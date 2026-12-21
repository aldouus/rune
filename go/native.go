//go:build cgo && !js

package rune

/*
#cgo !android,!ios,!rune_custom LDFLAGS: -L${SRCDIR}/../target/debug
#cgo !ios LDFLAGS: -lrune_go
#cgo darwin,!ios LDFLAGS: -framework AppKit -framework ApplicationServices -framework AudioToolbox -framework AVFoundation -framework AVKit -framework Carbon -framework CoreAudio -framework CoreFoundation -framework CoreGraphics -framework CoreMedia -framework CoreServices -framework CoreText -framework CoreVideo -framework Foundation -framework ImageIO -framework IOKit -framework IOSurface -framework Metal -framework Network -framework QuartzCore -framework Security -framework ServiceManagement -framework UniformTypeIdentifiers -lobjc -liconv
#cgo android LDFLAGS: -llog -landroid -laaudio -lunwind -ldl -lm
#cgo linux,!android LDFLAGS: -lutil -lrt -lpthread -lm -ldl
#cgo windows LDFLAGS: -static -lkernel32 -lntdll -luserenv -lws2_32 -ldbghelp -lsynchronization
#include "bridge.h"
static inline char *startRune(const char *title, const char *menu, RuneWindowOptions options,
                              uintptr_t token, RuneWindow **window, RuneHandle **host) {
    return rune_go_new_with_menu(title, menu, options, token, runeGoEvent, window, host);
}
*/
import "C"

import (
	"encoding/json"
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
	defer C.rune_go_free_string(message)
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
	var menu *C.char
	if len(a.Menu) > 0 {
		items, err := json.Marshal(a.Menu)
		if err != nil {
			return nil, err
		}
		menu = C.CString(string(items))
		defer C.free(unsafe.Pointer(menu))
	}
	h := newHost()
	var window *C.RuneWindow
	var handle *C.RuneHandle
	options := C.RuneWindowOptions{
		width: C.float(o.Width), height: C.float(o.Height),
		min_width: C.float(o.MinWidth), min_height: C.float(o.MinHeight),
		titlebar: C.float(o.TitlebarHeight), transparent: C.bool(o.Transparent),
		fit: C.bool(o.FitContentHeight), disable_font_smoothing: C.bool(o.DisableFontSmoothing),
	}
	err := result(C.startRune(title, menu, options, C.uintptr_t(cgo.NewHandle(h)), &window, &handle))
	if err != nil {
		return nil, err
	}
	n := &nativeApp{window, handle, h}
	h.picker = func(kind uint8, limit int, token uintptr) {
		startPicker(handle, kind, limit, token)
	}
	h.save = func(name string, data []byte, token uintptr) {
		startSave(handle, name, data, token)
	}
	h.presence = func(reason string, fallback bool, done chan error) {
		startPresence(handle, reason, fallback, done)
	}
	h.native = func(command uint8, value string) error {
		arg := C.CString(value)
		defer C.free(unsafe.Pointer(arg))
		return result(C.rune_go_window(handle, C.uint8_t(command), arg))
	}
	h.dispatch = func(data []byte) error {
		// Rust decodes the command before returning. No Go pointers escape.
		return result(C.rune_go_dispatch(handle, (*C.uchar)(unsafe.SliceData(data)), C.size_t(len(data))))
	}
	if o.SansFamily != "" || o.MonoFamily != "" {
		err = h.SetFontFamilies(o.SansFamily, o.MonoFamily)
	}
	if err == nil {
		err = h.Apply(a.Initial)
	}
	if err != nil {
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
	installPresence(n.host)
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
