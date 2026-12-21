//go:build cgo && !js

package rune

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func testVoice(t *testing.T) *Voice {
	t.Helper()
	v, err := OpenTestVoice(24000)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Close)
	deadline := time.Now().Add(time.Second)
	for v.State() != VoiceRunning {
		if time.Now().After(deadline) {
			t.Fatal("voice did not start")
		}
		time.Sleep(time.Millisecond)
	}
	return v
}

func TestVoice(t *testing.T) {
	for _, rate := range []int{-1, 0, 10, 250000} {
		if v, err := OpenTestVoice(rate); v != nil || err == nil {
			t.Fatal("invalid rate", rate)
		}
	}
	v := testVoice(t)
	input := []float32{-.25, 0, .75, -.5}
	dst := make([]float32, len(input))
	if v.FeedMicrophone(input) != 4 || v.Capture(dst) != 4 || !slices.Equal(input, dst) {
		t.Fatal("bad capture", dst)
	}
	if v.Play(dst) != 4 || v.Queued() != 4 || v.DrainSpeaker(dst) != 4 || !slices.Equal(input, dst) {
		t.Fatal("bad playback", dst)
	}
	v.SetMuted(true)
	if v.FeedMicrophone(input) != 4 || v.Capture(dst) != 4 || !slices.Equal(dst, make([]float32, 4)) {
		t.Fatal("microphone data escaped mute", dst)
	}
	data := make([]float32, 240000)
	if n := v.Play(data); n <= 0 || n >= len(data) || v.Play(input) != 0 {
		t.Fatal("speaker ring was not bounded", n)
	}
	v.ClearSpeaker()
	if v.Queued() != 0 || v.DrainSpeaker(dst) != 0 || v.Capture(nil) != 0 || v.Play(nil) != 0 {
		t.Fatal("audio remained after interruption")
	}
	v.Close()
	if v.State() != VoiceStopped || v.Play(input) > 0 || v.Capture(dst) > 0 {
		t.Fatal("closed device accepted samples")
	}
}

func TestVoiceConcurrentClose(t *testing.T) {
	v := testVoice(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dst := make([]float32, 480)
			for range 100 {
				v.Play(dst)
				v.Capture(dst)
				v.SetMuted(false)
			}
			v.Close()
		}()
	}
	wg.Wait()
}
