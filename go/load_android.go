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
