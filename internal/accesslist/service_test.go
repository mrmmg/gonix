package accesslist

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/lock"
)

func TestServiceAuditsWithoutPasswordsAndLocks(t *testing.T) {
	dir := t.TempDir()
	st, err := NewStore(filepath.Join(dir, "al"), "")
	if err != nil {
		t.Fatal(err)
	}
	al, _ := audit.NewLogger(filepath.Join(dir, "audit.log"))
	lk := filepath.Join(dir, "w.lock")
	svc := &Service{Store: st, Audit: al, Lock: lock.New(lk, 30*time.Millisecond)}
	ctx := audit.WithWho(context.Background(), audit.Who{Panel: "alice", Role: "admin", IP: "10.0.0.1"})

	if err := svc.Create(ctx, "team"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddUser(ctx, "team", "bob", "s3cret-pass-word"); err != nil {
		t.Fatal(err)
	}
	log, _ := os.ReadFile(al.Path())
	if strings.Contains(string(log), "s3cret-pass-word") {
		t.Fatalf("password leaked into the audit log:\n%s", log)
	}
	if !strings.Contains(string(log), "action=accesslist_user_added | target=team/bob") || !strings.Contains(string(log), "panel=alice") {
		t.Fatalf("audit log:\n%s", log)
	}
	if err := svc.AddUser(ctx, "team", "bob", "x"); err == nil || !strings.Contains(string(mustRead(al.Path())), "result=failure") {
		t.Fatal("a failed change must be audited as a failure")
	}

	held, _ := lock.New(lk, 0).Acquire(ctx)
	defer held()
	if err := svc.Create(ctx, "other"); !errors.Is(err, lock.ErrBusy) {
		t.Fatalf("want ErrBusy, got %v", err)
	}
	if st.Exists("other") {
		t.Fatal("refused write created the list")
	}
}

func mustRead(p string) []byte { b, _ := os.ReadFile(p); return b }
