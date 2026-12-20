//go:build cgo && !js

package rune

/*
#include "bridge.h"
extern void runeGoPresence(uintptr_t, uint8_t);
static inline void requestPresence(const RuneHandle *h, const char *reason, bool fallback, uintptr_t token) {
    rune_go_presence(h, reason, fallback, token, runeGoPresence);
}
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"strings"
	"unsafe"
)

var (
	ErrPresenceUnavailable = errors.New("rune: identity verification is unavailable")
	ErrNotEnrolled         = errors.New("rune: no device credential is enrolled")
	ErrPresenceCancelled   = errors.New("rune: identity verification was cancelled")
	ErrLockedOut           = errors.New("rune: the device has locked identity verification")
	ErrPresenceFailed      = errors.New("rune: identity verification failed")
)

// RequestPresence asks the host to check the user's identity. The channel
// delivers exactly one result. Only a nil result confirms the user. Wait on
// a worker goroutine so the window can present and dismiss its prompt.
func (h *Host) RequestPresence(reason string, allowDeviceCredential bool) <-chan error {
	done := make(chan error, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case h.presence == nil:
		done <- ErrClosed
	case strings.TrimSpace(reason) == "" || strings.IndexByte(reason, 0) >= 0:
		done <- ErrPresenceFailed
	default:
		h.presence(reason, allowDeviceCredential, done)
	}
	return done
}

func startPresence(handle *C.RuneHandle, reason string, fallback bool, done chan error) {
	s := C.CString(reason)
	defer C.free(unsafe.Pointer(s))
	C.requestPresence(handle, s, C.bool(fallback), C.uintptr_t(cgo.NewHandle(done)))
}

//export runeGoPresence
func runeGoPresence(token C.uintptr_t, status C.uint8_t) {
	id := cgo.Handle(token)
	defer id.Delete()
	outcomes := [...]error{nil, ErrPresenceUnavailable, ErrNotEnrolled, ErrPresenceCancelled, ErrLockedOut, ErrPresenceFailed}
	id.Value().(chan error) <- outcomes[min(int(status), len(outcomes)-1)]
}

// ResolvePresence answers a pending prompt in a headless replay. The next
// frame delivers its result. This operation has no access to a native window.
func ResolvePresence(verified bool) Step {
	return Step{run: func(rt *C.RuneRuntime) error { return result(C.rune_go_resolve_presence(rt, C.bool(verified))) }}
}
