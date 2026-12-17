package snippet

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
	"github.com/mrmmg/gonix/internal/nginx"
)

type fakeTester struct{ ok bool }

func (f fakeTester) Test(context.Context) (nginx.Result, error) {
	return nginx.Result{OK: f.ok, Output: "nginx: [emerg] test"}, nil
}

type countingReloader struct{ n int }

func (r *countingReloader) Reload(context.Context) error { r.n++; return nil }

func TestWriteAndRemove(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.conf")
	rl := &countingReloader{}
	w := &Writer{Tester: fakeTester{ok: true}, Reloader: rl}

	if err := w.Write(context.Background(), "test", "a", path, "allow all;\n"); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "allow all;\n" {
		t.Errorf("content = %q", data)
	}
	if err := w.Remove(context.Background(), "test", "a", path); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected file removed, err=%v", err)
	}
	if err := w.Remove(context.Background(), "test", "a", path); err != nil {
		t.Errorf("removing a missing file should succeed: %v", err)
	}
	if rl.n != 3 {
		t.Errorf("reloads = %d, want 3", rl.n)
	}
}

func TestApplyRestoresEveryFileOnFailedTest(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.conf")
	created := filepath.Join(dir, "created.conf")
	removed := filepath.Join(dir, "removed.conf")
	for path, content := range map[string]string{existing: "old\n", removed: "keep me\n"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	rl := &countingReloader{}
	w := &Writer{Tester: fakeTester{ok: false}, Reloader: rl}
	newContent := "new\n"
	err := w.Apply(context.Background(), "test", "x",
		File{Path: existing, Content: &newContent},
		File{Path: created, Content: &newContent},
		File{Path: removed},
	)
	if err == nil {
		t.Fatal("expected an error from the failed nginx -t")
	}
	if data, _ := os.ReadFile(existing); string(data) != "old\n" {
		t.Errorf("existing file not restored: %q", data)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Errorf("newly created file should be removed on rollback, err=%v", err)
	}
	if data, _ := os.ReadFile(removed); string(data) != "keep me\n" {
		t.Errorf("removed file not restored: %q", data)
	}
	if rl.n != 0 {
		t.Errorf("nginx must not be reloaded after a failed test, reloads = %d", rl.n)
	}
}

func TestDryRunRecordsWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.conf")
	os.WriteFile(existing, []byte("old\n"), 0o644)
	plan := &Plan{}
	rl := &countingReloader{}
	w := &Writer{Tester: fakeTester{ok: false}, Reloader: rl, DryRun: plan}
	newContent, same := "new\n", "old\n"
	err := w.Apply(context.Background(), "test", "x",
		File{Path: existing, Content: &newContent},
		File{Path: filepath.Join(dir, "created.conf"), Content: &newContent},
		File{Path: filepath.Join(dir, "missing.conf")}, // removing nothing is not a change
	)
	if err != nil {
		t.Fatal(err)
	}
	w.Apply(context.Background(), "test", "x", File{Path: existing, Content: &same})
	if len(plan.Changes) != 2 || plan.Changes[0].Old != "old\n" || plan.Changes[1].Existed {
		t.Errorf("changes = %+v", plan.Changes)
	}
	if data, _ := os.ReadFile(existing); string(data) != "old\n" {
		t.Error("dry run modified a file")
	}
	if _, err := os.Stat(filepath.Join(dir, "created.conf")); !os.IsNotExist(err) {
		t.Error("dry run created a file")
	}
	if rl.n != 0 {
		t.Error("dry run reloaded nginx")
	}
}

func TestDryRunReturnsDiffMatchingApply(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.conf")
	_ = os.WriteFile(path, []byte("one\ntwo\n"), 0o644)

	plan := &Plan{}
	dry := &Writer{Tester: fakeTester{ok: true}, DryRun: plan}
	if err := dry.Write(context.Background(), "t", "a", path, "one\nthree\n"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "one\ntwo\n" {
		t.Fatalf("dry run changed the file: %q", data)
	}
	ch := plan.Planned()
	if len(ch) != 1 || ch[0].Action != "modify" || !strings.Contains(ch[0].Diff, "-two") || !strings.Contains(ch[0].Diff, "+three") {
		t.Fatalf("planned = %+v", ch)
	}

	w := &Writer{Tester: fakeTester{ok: true}}
	if err := w.Write(context.Background(), "t", "a", path, "one\nthree\n"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != plan.Changes[0].New {
		t.Fatalf("apply wrote %q, plan said %q", data, plan.Changes[0].New)
	}
}

func TestSecondWriterGetsBusy(t *testing.T) {
	dir := t.TempDir()
	lk := filepath.Join(dir, "w.lock")
	held, err := lock.New(lk, 0).Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer held()
	w := &Writer{Tester: fakeTester{ok: true}, Lock: lock.New(lk, 50*time.Millisecond)}
	path := filepath.Join(dir, "a.conf")
	if err := w.Write(context.Background(), "t", "a", path, "x\n"); !errors.Is(err, lock.ErrBusy) {
		t.Fatalf("want ErrBusy, got %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("a refused write must not touch the file")
	}
}

func TestAuditNamesPanelUser(t *testing.T) {
	dir := t.TempDir()
	al, _ := audit.NewLogger(filepath.Join(dir, "audit.log"))
	w := &Writer{Tester: fakeTester{ok: true}, Audit: al}
	ctx := audit.WithWho(context.Background(), audit.Who{Panel: "bob", Role: "admin", IP: "10.1.1.1"})
	if err := w.Write(ctx, "snippet_written", "a", filepath.Join(dir, "a.conf"), "x\n"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(al.Path())
	if !strings.Contains(string(data), "panel=bob | role=admin | ip=10.1.1.1") {
		t.Fatalf("audit log = %s", data)
	}
}
