//go:build cgo && darwin

package rune

/*
#cgo LDFLAGS: -framework LocalAuthentication
#include "bridge.h"
void *runeAppleVerify(const char *, bool, uintptr_t);
void runeAppleEndVerification(void *);
*/
import "C"

import (
	"runtime/cgo"
	"sync/atomic"
	"unsafe"
)

// Only native Apple windows install this presenter. Replay always uses
// the runtime's pending request, even on a computer with Touch ID.
func installPresence(h *Host) {
	var active atomic.Bool
	h.presence = func(reason string, fallback bool, done chan error) {
		if !active.CompareAndSwap(false, true) {
			done <- ErrPresenceFailed
			return
		}
		response := make(chan error, 1)
		prompt := C.CString(reason)
		context := C.runeAppleVerify(prompt, C.bool(fallback), C.uintptr_t(cgo.NewHandle(response)))
		C.free(unsafe.Pointer(prompt))
		go func() {
			var result error
			select {
			case result = <-response:
			case <-h.Done():
				result = ErrPresenceCancelled
			}
			C.runeAppleEndVerification(context)
			active.Store(false)
			done <- result
		}()
	}
}
