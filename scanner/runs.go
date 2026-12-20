package scanner

import (
	"context"
	"sync"
)

// Runs tracks the scans this process is working on. The app runs as one server
// process, so this is also what stops a retry from starting a second scan.
type Runs struct {
	mu     sync.Mutex
	active map[int64]*Run
}

type Run struct {
	runs     *Runs
	scanID   int64
	scanning bool
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
}

func NewRuns() *Runs {
	return &Runs{active: map[int64]*Run{}}
}

// Start claims a scan. It fails when that scan is already being worked on or, for
// scanning, when the printer is in use by any scan.
func (r *Runs) Start(scanID int64, scanning bool) (*Run, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active[scanID] != nil {
		return nil, false
	}
	if scanning {
		for _, run := range r.active {
			if run.scanning {
				return nil, false
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &Run{runs: r, scanID: scanID, scanning: scanning, ctx: ctx, cancel: cancel, done: make(chan struct{})}
	r.active[scanID] = run
	return run, true
}

func (r *Runs) Running(scanID int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active[scanID] != nil
}

// Cancel stops a scan's work and returns a channel that closes once it has stopped,
// or nil when nothing was running.
func (r *Runs) Cancel(scanID int64) <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	run := r.active[scanID]
	if run == nil {
		return nil
	}
	run.cancel()
	return run.done
}

// Context derives a context from ctx that also ends when the run is cancelled.
func (run *Run) Context(ctx context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(run.ctx, cancel)
	return ctx, func() { stop(); cancel() }
}

func (run *Run) Cancelled() bool { return run.ctx.Err() != nil }

func (run *Run) Finish() {
	run.runs.mu.Lock()
	defer run.runs.mu.Unlock()
	if run.runs.active[run.scanID] == run {
		delete(run.runs.active, run.scanID)
		close(run.done)
	}
}
