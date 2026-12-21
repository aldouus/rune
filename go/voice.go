//go:build cgo && !js

package rune

// #include "bridge.h"
import "C"

import (
	"errors"
	"sync"
	"unsafe"
)

type VoiceState uint8

const (
	VoiceStopped VoiceState = iota
	VoiceStarting
	VoiceRunning
	VoiceInterrupted
	VoiceFailed
)

// Voice is a mono duplex device. Samples are normalized float32 values.
// Its methods are safe to call concurrently. Close it to release the microphone.
type Voice struct{ *audioDevice }

type audioDevice struct {
	mu     sync.Mutex
	handle *C.RuneVoice
}

// OpenVoice starts the device asynchronously. Obtain microphone permission
// before this call. Check State for startup, interruption and failure.
func OpenVoice(sampleRate int) (*Voice, error) {
	return openVoice(sampleRate, false)
}

// OpenTestVoice connects to in-memory rings. It never touches a microphone,
// speaker or permission dialog.
func OpenTestVoice(sampleRate int) (*Voice, error) {
	return openVoice(sampleRate, true)
}

func openVoice(rate int, test bool) (*Voice, error) {
	if rate <= 0 || uint64(rate) > 1<<32-1 {
		return nil, errors.New("rune: invalid voice sample rate")
	}
	var device *C.RuneVoice
	if err := result(C.rune_go_voice_open(C.uint32_t(rate), C.bool(test), &device)); err != nil {
		return nil, err
	}
	return &Voice{&audioDevice{handle: device}}, nil
}

func (v *Voice) State() VoiceState {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.handle == nil {
		return VoiceStopped
	}
	return VoiceState(C.rune_go_voice_state(v.handle))
}

func (v *Voice) SetMuted(muted bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.handle != nil {
		C.rune_go_voice_mute(v.handle, C.bool(muted))
	}
}

// Capture copies available microphone samples without blocking.
func (v *Voice) Capture(dst []float32) int { return v.read(dst, false) }

// Play queues samples without blocking. Retry any unconsumed suffix later.
func (v *Voice) Play(samples []float32) int { return v.write(samples, false) }

// FeedMicrophone supplies samples to a test device. Real devices return zero.
func (v *Voice) FeedMicrophone(samples []float32) int { return v.write(samples, true) }

// DrainSpeaker consumes samples from a test device. Real devices return zero.
func (v *Voice) DrainSpeaker(dst []float32) int { return v.read(dst, true) }

func (v *Voice) read(data []float32, test bool) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(data) == 0 || v.handle == nil {
		return 0
	}
	return int(C.rune_go_voice_read(v.handle, (*C.float)(unsafe.Pointer(&data[0])), C.size_t(len(data)), C.bool(test)))
}

func (v *Voice) write(data []float32, test bool) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(data) == 0 || v.handle == nil {
		return 0
	}
	return int(C.rune_go_voice_write(v.handle, (*C.float)(unsafe.Pointer(&data[0])), C.size_t(len(data)), C.bool(test)))
}

// Queued reports the number of samples waiting for playback.
func (v *Voice) Queued() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.handle == nil {
		return 0
	}
	return int(C.rune_go_voice_queued(v.handle))
}

// ClearSpeaker drops queued output when the user interrupts playback.
func (v *Voice) ClearSpeaker() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.handle != nil {
		C.rune_go_voice_clear(v.handle)
	}
}

// Close stops both streams. Call it on a worker so teardown never blocks a frame.
func (v *Voice) Close() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.handle != nil {
		C.rune_go_voice_close(v.handle)
		v.handle = nil
	}
}
