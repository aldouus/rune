// Package media connects Go apps to system capture devices. Applications
// choose when to request access and how to interpret the samples.
package media

import (
	"context"
	"errors"
	"slices"
	"sync"
)

var (
	ErrUnavailable = errors.New("capture device unavailable")
	ErrDenied      = errors.New("capture permission denied")
	ErrBusy        = errors.New("capture request already in progress")
)

// Frame owns a camera's 8-bit luminance plane. Each row starts Stride
// bytes after the previous row. Rotate clockwise by Rotation degrees for
// an upright preview. An error is terminal and carries no image.
type Frame struct {
	Width, Height, Stride, Rotation int
	Y                               []byte
	Err                             error
}

// Valid checks that the luminance plane covers every pixel. The last
// row does not need padding after its final pixel.
func (f Frame) Valid() bool {
	return f.Err == nil && f.Width > 0 && f.Height > 0 && f.Width <= 4096 && f.Height <= 4096 &&
		f.Stride >= f.Width && f.Stride <= 8192 && len(f.Y) <= 32<<20 &&
		len(f.Y) >= (f.Height-1)*f.Stride+f.Width &&
		f.Rotation >= 0 && f.Rotation < 360 && f.Rotation%90 == 0
}

// OpenCamera requests camera access on iOS and Android. Cancel ctx to
// release the camera. One consumer can capture at a time. A slow reader
// drops frames instead of queuing camera buffers.
func OpenCamera(ctx context.Context) <-chan Frame {
	return camera.open(ctx, setCamera)
}

var camera sensor

type sensor struct {
	mu     sync.Mutex
	id     uint64
	frames chan Frame
	done   chan struct{}
}

func (s *sensor) open(ctx context.Context, set func(uint64, bool) bool) <-chan Frame {
	frames := make(chan Frame, 1)
	s.mu.Lock()
	if ctx.Err() != nil || s.frames != nil {
		s.mu.Unlock()
		if ctx.Err() == nil {
			frames <- Frame{Err: ErrBusy}
		}
		close(frames)
		return frames
	}
	s.id++
	id := s.id
	done := make(chan struct{})
	s.frames, s.done = frames, done
	s.mu.Unlock()

	if !set(id, true) {
		s.finish(id, ErrUnavailable)
		return frames
	}
	go func() {
		select {
		case <-ctx.Done():
			s.finish(id, nil)
		case <-done:
		}
		set(id, false)
	}()
	return frames
}

// Native callbacks borrow the buffer for this call only. Copy after
// checking the request ID and capacity, while the platform still owns it.
func (s *sensor) send(id uint64, f Frame) {
	if !f.Valid() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.frames == nil || s.id != id || len(s.frames) != 0 {
		return
	}
	f.Y = slices.Clone(f.Y)
	s.frames <- f
}

func (s *sensor) finish(id uint64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.frames == nil || s.id != id {
		return
	}
	select {
	case <-s.frames:
	default:
	}
	if err != nil {
		s.frames <- Frame{Err: err}
	}
	close(s.frames)
	close(s.done)
	s.frames, s.done = nil, nil
}
