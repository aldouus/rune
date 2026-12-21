package media

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestCameraLifetime(t *testing.T) {
	var s sensor
	stopped := make(chan uint64, 2)
	var active uint64
	set := func(id uint64, start bool) bool {
		if start {
			active = id
		} else {
			stopped <- id
		}
		return true
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := s.open(ctx, set)
	old := active
	if err := (<-s.open(ctx, set)).Err; err != ErrBusy {
		t.Fatal(err)
	}
	f := Frame{Width: 2, Height: 2, Stride: 3, Rotation: 90, Y: []byte{1, 2, 0, 3, 4}}
	s.send(old, f)
	f.Y[0] = 42
	s.send(old, f)
	if got := <-first; !slices.Equal(got.Y, []byte{1, 2, 0, 3, 4}) || got.Rotation != 90 || len(first) != 0 {
		t.Fatal("did not copy the first frame or the queue grew")
	}
	s.send(old, f)
	cancel()
	select {
	case id := <-stopped:
		if id != old {
			t.Fatal("closed another camera")
		}
	case <-time.After(time.Second):
		t.Fatal("camera did not close")
	}
	if _, ok := <-first; ok {
		t.Fatal("retained a buffer after cancellation")
	}

	next := s.open(context.Background(), set)
	s.finish(old, ErrDenied)
	s.send(old, f)
	s.send(active, Frame{Width: 2, Height: 2, Stride: 2, Y: []byte{1}})
	if len(next) != 0 {
		t.Fatal("late or invalid frame reached the next reader")
	}
	s.send(active, f)
	s.finish(active, ErrDenied)
	if err := (<-next).Err; err != ErrDenied {
		t.Fatalf("terminal error: %v", err)
	}
	if _, ok := <-next; ok {
		t.Fatal("still open after failure")
	}
}

func TestUnavailableCamera(t *testing.T) {
	var s sensor
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := <-s.open(ctx, func(uint64, bool) bool { t.Fatal("requested permission after cancellation"); return true }); ok {
		t.Fatal("canceled stream produced a frame")
	}
	for range 2 {
		frames := s.open(context.Background(), func(uint64, bool) bool { return false })
		if err := (<-frames).Err; err != ErrUnavailable {
			t.Fatal(err)
		}
		if _, ok := <-frames; ok {
			t.Fatal("source did not close")
		}
	}
}

func TestCaptureRaces(t *testing.T) {
	var s sensor
	for range 25 {
		var g sync.WaitGroup
		ctx, cancel := context.WithCancel(context.Background())
		frames := s.open(ctx, func(id uint64, start bool) bool {
			if start {
				g.Add(2)
				go func() { defer g.Done(); s.send(id, Frame{Width: 1, Height: 1, Stride: 1, Y: []byte{1}}) }()
				go func() { defer g.Done(); s.finish(id, ErrUnavailable) }()
			}
			return true
		})
		cancel()
		for range frames {
		}
		g.Wait()
	}
}

func TestMicrophoneLifetime(t *testing.T) {
	var p permission
	ctx, cancel := context.WithCancel(context.Background())
	var old uint64
	err := p.request(ctx, func(id uint64) bool {
		old = id
		if err := p.request(ctx, nil); err != ErrBusy {
			t.Fatal(err)
		}
		cancel()
		return true
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	err = p.request(context.Background(), func(id uint64) bool {
		p.reply(old, true)
		p.reply(id, false)
		p.reply(id, true)
		return true
	})
	if err != ErrDenied {
		t.Fatal("accepted a stale grant", err)
	}
	err = p.request(context.Background(), func(id uint64) bool { p.reply(id, true); return true })
	if err != nil {
		t.Fatal(err)
	}
	err = p.request(context.Background(), func(uint64) bool { return false })
	if err != ErrUnavailable {
		t.Fatal(err)
	}
}
