//go:build cgo && (darwin || android)

package media

/*
#cgo darwin LDFLAGS: -framework AVFoundation -framework Foundation
#cgo ios LDFLAGS: -framework CoreMedia -framework CoreVideo -framework UIKit
#include <stdint.h>
int runeMediaSetCamera(uint64_t id, int start);
int runeMediaAskMicrophone(uint64_t id);
*/
import "C"

import "unsafe"

func setCamera(id uint64, on bool) bool {
	var start C.int
	if on {
		start = 1
	}
	return C.runeMediaSetCamera(C.uint64_t(id), start) != 0
}

func askMicrophone(id uint64) bool {
	return C.runeMediaAskMicrophone(C.uint64_t(id)) != 0
}

//export runeMediaMicrophoneResult
func runeMediaMicrophoneResult(id C.uint64_t, granted C.int) {
	microphone.reply(uint64(id), granted != 0)
}

//export runeMediaCameraError
func runeMediaCameraError(id C.uint64_t, denied C.int) {
	err := ErrUnavailable
	if denied != 0 {
		err = ErrDenied
	}
	camera.finish(uint64(id), err)
}

//export runeMediaCameraFrame
func runeMediaCameraFrame(id C.uint64_t, width, height, stride, rotation C.int, data unsafe.Pointer, n C.int) {
	if data == nil || n <= 0 || n > 32<<20 {
		return
	}
	camera.send(uint64(id), Frame{Width: int(width), Height: int(height), Stride: int(stride),
		Rotation: int(rotation), Y: unsafe.Slice((*byte)(data), int(n))})
}
