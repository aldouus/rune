//go:build cgo && !js

package rune

/*
#include "bridge.h"
extern void runeGoFile(uintptr_t, uint8_t, char *, char *, unsigned char *, size_t);
static inline void pickFile(const RuneHandle *h, bool photos, size_t limit, uintptr_t token) {
    rune_go_pick(h, photos, limit, token, runeGoFile);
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
	ErrPickerCancelled = errors.New("rune: selection cancelled")
	ErrPickerFailed    = errors.New("rune: cannot read the selection")
	ErrFileTooLarge    = errors.New("rune: the selection exceeds the byte limit")
)

// PickedFile contains a copy of the selection. Its name and MIME type
// come from the provider. Never use the name directly as a local path.
type PickedFile struct {
	Name, MIME string
	Data       []byte
	Err        error
}

// PickFile opens the system document picker for a single file. The byte
// limit applies even to streams with no known length. A worker reads the
// selection. The channel delivers exactly one result.
func (h *Host) PickFile(maxBytes int) <-chan PickedFile {
	return h.pickOne(false, maxBytes)
}

// PickPhoto uses the system photo library on iOS and Android.
func (h *Host) PickPhoto(maxBytes int) <-chan PickedFile {
	return h.pickOne(true, maxBytes)
}

func (h *Host) pickOne(photos bool, limit int) <-chan PickedFile {
	done := make(chan PickedFile, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case h.picker == nil:
		done <- PickedFile{Err: ErrClosed}
	case limit < 1 || limit > 1<<31-1:
		done <- PickedFile{Err: ErrFileTooLarge}
	default:
		h.picker(photos, limit, uintptr(cgo.NewHandle(done)))
	}
	return done
}

func startPicker(handle *C.RuneHandle, photos bool, limit int, token uintptr) {
	C.pickFile(handle, C.bool(photos), C.size_t(limit), C.uintptr_t(token))
}

//export runeGoFile
func runeGoFile(token C.uintptr_t, status C.uint8_t, name, mime *C.char, data *C.uchar, size C.size_t) {
	id := cgo.Handle(token)
	defer id.Delete()
	var file PickedFile
	switch status {
	case 0:
		file = PickedFile{Name: C.GoString(name), MIME: C.GoString(mime), Data: C.GoBytes(unsafe.Pointer(data), C.int(size))}
	case 1:
		file.Err = ErrPickerCancelled
	case 3:
		file.Err = ErrFileTooLarge
	default:
		file.Err = ErrPickerFailed
	}
	id.Value().(chan PickedFile) <- file
}

// ResolvePicker supplies a pathless in-memory file in Replay. Pass nil
// to cancel. The fixture never opens a real path or a system dialog.
func ResolvePicker(file *PickedFile) Step {
	return Step{run: func(rt *C.RuneRuntime) error {
		if file == nil {
			return result(C.rune_go_resolve_picker(rt, nil, nil, nil, 0))
		}
		if strings.ContainsRune(file.Name, 0) || strings.ContainsRune(file.MIME, 0) {
			return ErrPickerFailed
		}
		name, mime := C.CString(file.Name), C.CString(file.MIME)
		defer C.free(unsafe.Pointer(name))
		defer C.free(unsafe.Pointer(mime))
		return result(C.rune_go_resolve_picker(rt, name, mime, (*C.uchar)(unsafe.SliceData(file.Data)), C.size_t(len(file.Data))))
	}}
}
