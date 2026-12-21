package media

import (
	"context"
	"sync"
)

// RequestMicrophone asks the user for recording permission on Android,
// iOS or macOS. Call it from a worker and start audio only on success.
// Cancelling ctx discards the result even if the system prompt stays open.
func RequestMicrophone(ctx context.Context) error {
	return microphone.request(ctx, askMicrophone)
}

var microphone permission

// System prompts can outlive an activity or its request. Never reuse a
// callback ID or keep a Go pointer in an OS completion handler.
type permission struct {
	mu      sync.Mutex
	id      uint64
	pending chan bool
}

func (p *permission) request(ctx context.Context, ask func(uint64) bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	if p.pending != nil {
		p.mu.Unlock()
		return ErrBusy
	}
	p.id++
	id := p.id
	answer := make(chan bool, 1)
	p.pending = answer
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		p.pending = nil
		p.mu.Unlock()
	}()

	if !ask(id) {
		return ErrUnavailable
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case granted := <-answer:
		if err := ctx.Err(); err != nil {
			return err
		}
		if !granted {
			return ErrDenied
		}
		return nil
	}
}

func (p *permission) reply(id uint64, granted bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.id == id && p.pending != nil {
		select {
		case p.pending <- granted:
		default:
		}
	}
}
