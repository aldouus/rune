//go:build cgo && ios

package rune

/*
#cgo LDFLAGS: -framework Foundation
#include <stdlib.h>
char *runeIOSRelease(void);
*/
import "C"

import (
	"syscall"
	"unsafe"
)

func hostSystem() (release, model string) {
	version := C.runeIOSRelease()
	defer C.free(unsafe.Pointer(version))
	model, _ = syscall.Sysctl("hw.machine")
	return C.GoString(version), model
}
