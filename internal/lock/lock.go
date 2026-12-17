// Package lock lets one writer at a time change the Nginx configuration.
// The lock is a flock(2) on a file, so it also holds between processes: a
// CLI command, the TUI and the web panel cannot interleave their changes.
package lock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// ErrBusy means another writer held the lock for the whole wait.
var ErrBusy = errors.New("another change is in progress; try again in a moment")

// Lock is a named write lock. The zero value and a nil *Lock never block.
type Lock struct {
	Path string
	// Wait is how long Acquire waits for the current writer; 0 fails at once.
	Wait time.Duration

	mu sync.Mutex // flock is per open file, this covers goroutines in one process
}

// New returns a lock stored at path that waits up to wait.
func New(path string, wait time.Duration) *Lock {
	return &Lock{Path: path, Wait: wait}
}

// Acquire takes the lock and returns the function that releases it. It
// returns ErrBusy when the wait runs out.
func (l *Lock) Acquire(ctx context.Context) (release func(), err error) {
	if l == nil || l.Path == "" {
		return func() {}, nil
	}
	deadline := time.Now().Add(l.Wait)
	if err := l.lockMutex(ctx, deadline); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(l.Path), 0o755); err != nil {
		l.mu.Unlock()
		return nil, fmt.Errorf("creating lock directory: %w", err)
	}
	f, err := os.OpenFile(l.Path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		l.mu.Unlock()
		return nil, fmt.Errorf("opening lock file: %w", err)
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EINTR {
			f.Close()
			l.mu.Unlock()
			return nil, fmt.Errorf("locking %s: %w", l.Path, err)
		}
		if !time.Now().Before(deadline) {
			f.Close()
			l.mu.Unlock()
			return nil, ErrBusy
		}
		select {
		case <-ctx.Done():
			f.Close()
			l.mu.Unlock()
			return nil, ctx.Err()
		case <-time.After(25 * time.Millisecond):
		}
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
		l.mu.Unlock()
	}, nil
}

// lockMutex is mu.Lock with a deadline.
func (l *Lock) lockMutex(ctx context.Context, deadline time.Time) error {
	for {
		if l.mu.TryLock() {
			return nil
		}
		if !time.Now().Before(deadline) {
			return ErrBusy
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}
