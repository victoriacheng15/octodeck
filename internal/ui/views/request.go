package views

import "context"

// Request is shared by model copies. Only the update loop replaces the cancel
// function. Commands capture their own context before Bubble Tea schedules them.
type Request struct {
	cancel context.CancelFunc
}

func (r *Request) Start() context.Context {
	r.Cancel()
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	return ctx
}

func (r *Request) Cancel() {
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
}
