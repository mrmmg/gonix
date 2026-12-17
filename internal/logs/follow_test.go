package logs

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type collector struct {
	mu    sync.Mutex
	lines []string
}

func (c *collector) add(s string) { c.mu.Lock(); c.lines = append(c.lines, s); c.mu.Unlock() }
func (c *collector) get() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.lines...)
}

func waitFor(t *testing.T, c *collector, n int) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if len(c.get()) >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("wanted %d lines, got %v", n, c.get())
}

func appendTo(t *testing.T, p, s string) {
	t.Helper()
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(s)
	f.Close()
}

func TestFollowNewLinesRotationAndPartialLine(t *testing.T) {
	p := filepath.Join(t.TempDir(), "access.log")
	appendTo(t, p, "old line\n")
	c := &collector{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { Follow(ctx, p, 10*time.Millisecond, c.add); close(done) }()
	time.Sleep(50 * time.Millisecond)

	appendTo(t, p, "one\ntw")
	waitFor(t, c, 1)
	appendTo(t, p, "o\n")
	waitFor(t, c, 2)

	if err := os.Rename(p, p+".1"); err != nil {
		t.Fatal(err)
	}
	appendTo(t, p, "after rotation\n")
	waitFor(t, c, 3)

	cancel()
	<-done
	want := []string{"one", "two", "after rotation"}
	got := c.get()
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("lines = %q, want %q", got, want)
		}
	}
}

func TestFollowStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	if err := Follow(ctx, filepath.Join(t.TempDir(), "missing.log"), 10*time.Millisecond, func(string) {}); err != nil {
		t.Fatal(err)
	}
}
