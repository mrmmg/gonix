package lock

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestSecondWriterFailsClearly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.lock")
	a := New(path, 0)
	rel, err := a.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// A second Lock value on the same file stands for another process.
	b := New(path, 100*time.Millisecond)
	if _, err := b.Acquire(context.Background()); !errors.Is(err, ErrBusy) {
		t.Fatalf("want ErrBusy, got %v", err)
	}
	rel()
	rel2, err := b.Acquire(context.Background())
	if err != nil {
		t.Fatalf("after release: %v", err)
	}
	rel2()
}

func TestSecondWriterWaitsThenGoesOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.lock")
	a, b := New(path, time.Second), New(path, 2*time.Second)
	rel, err := a.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	go func() { time.Sleep(150 * time.Millisecond); rel() }()
	start := time.Now()
	rel2, err := b.Acquire(context.Background())
	if err != nil {
		t.Fatalf("waiter should get the lock: %v", err)
	}
	defer rel2()
	if time.Since(start) < 100*time.Millisecond {
		t.Fatal("waiter did not wait")
	}
}

func TestSameLockTwoGoroutines(t *testing.T) {
	l := New(filepath.Join(t.TempDir(), "w.lock"), 0)
	rel, _ := l.Acquire(context.Background())
	defer rel()
	if _, err := l.Acquire(context.Background()); !errors.Is(err, ErrBusy) {
		t.Fatalf("want ErrBusy, got %v", err)
	}
}

func TestNilLockNeverBlocks(t *testing.T) {
	var l *Lock
	rel, err := l.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	rel()
}
