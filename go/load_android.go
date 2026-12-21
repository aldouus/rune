package rune

/*
#include "bridge.h"
extern void runeGoStart(void);
static inline int32_t loadRune(void *vm) { return rune_go_load(vm, runeGoStart); }
*/
import "C"

import (
	"log"
	"unsafe"
)

var androidApp func() App

// AndroidFilesDir returns the activity's private files directory. It is
// empty until RuneView binds the Android host, before makeApp runs.
func AndroidFilesDir() string { return androidDir(false) }

// AndroidCacheDir returns the directory for data Android can evict.
func AndroidCacheDir() string { return androidDir(true) }

func androidDir(cache bool) string {
	path := C.rune_go_android_dir(C.bool(cache))
	if path == nil {
		return ""
	}
	defer C.rune_go_free_string(path)
	return C.GoString(path)
}

// AndroidLoad registers RuneActivity's JNI bindings. Call it once from
// JNI_OnLoad. Rune calls makeApp on the Android UI thread for each new host.
func AndroidLoad(vm unsafe.Pointer, makeApp func() App) int32 {
	androidApp = makeApp
	return int32(C.loadRune(vm))
}

//export runeGoStart
func runeGoStart() {
	if err := Run(androidApp()); err != nil {
		log.Print(err)
	}
}
