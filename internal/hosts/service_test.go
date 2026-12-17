package hosts

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/backup"
	"github.com/mrmmg/gonix/internal/lock"
	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/snippet"
)

// fakeTester lets tests control the outcome of `nginx -t` without a real
// Nginx installation.
type fakeTester struct {
	ok     bool
	output string
}

func (f fakeTester) Test(ctx context.Context) (nginx.Result, error) {
	return nginx.Result{OK: f.ok, Output: f.output}, nil
}

type fakeReloader struct {
	called bool
	err    error
}

func (f *fakeReloader) Reload(ctx context.Context) error {
	f.called = true
	return f.err
}

func newTestService(t *testing.T, ok bool) (*Service, string, string) {
	t.Helper()
	available := t.TempDir()
	enabled := t.TempDir()
	backupDir := t.TempDir()

	renderer, err := nginx.NewRenderer(t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	mgr := nginx.NewManager(available, enabled, renderer)
	auditLogger, err := audit.NewLogger(filepath.Join(t.TempDir(), "audit.log"))
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	svc := &Service{
		Manager:  mgr,
		Tester:   fakeTester{ok: ok},
		Reloader: &fakeReloader{},
		Backups:  backup.New(backupDir, 0),
		Audit:    auditLogger,
	}
	return svc, available, enabled
}

func testHost(name string) nginx.Host {
	return nginx.Host{
		ServerName: name,
		Mode:       nginx.ModeReverseProxy,
		Listen:     80,
		AccessLog:  true,
		ErrorLog:   true,
		Locations: []nginx.Location{
			{Path: "/", Proxy: &nginx.ProxyConfig{UpstreamScheme: "http", UpstreamHost: "127.0.0.1", UpstreamPort: 8080, HTTPVersion: "1.1"}},
		},
	}
}

func TestCreateHostSuccess(t *testing.T) {
	svc, available, _ := newTestService(t, true)
	_, err := svc.CreateHost(context.Background(), testHost("example.com"))
	if err != nil {
		t.Fatalf("CreateHost: %v", err)
	}
	if _, err := os.Stat(filepath.Join(available, "example.com")); err != nil {
		t.Fatalf("expected config file to be written: %v", err)
	}
}

func TestCreateHostRejectsInvalidDomain(t *testing.T) {
	svc, _, _ := newTestService(t, true)
	h := testHost("not a domain")
	if _, err := svc.CreateHost(context.Background(), h); err == nil {
		t.Fatal("expected validation error for invalid domain")
	}
}

func TestCreateHostRollsBackOnValidationFailure(t *testing.T) {
	svc, available, _ := newTestService(t, true)

	// First, successfully create a host.
	if _, err := svc.CreateHost(context.Background(), testHost("example.com")); err != nil {
		t.Fatalf("initial CreateHost: %v", err)
	}
	originalData, err := os.ReadFile(filepath.Join(available, "example.com"))
	if err != nil {
		t.Fatalf("reading original config: %v", err)
	}

	// Now attempt an update that will fail `nginx -t`.
	svc.Tester = fakeTester{ok: false, output: "nginx: [emerg] test failure"}
	h := testHost("example.com")
	h.Locations[0].Proxy.UpstreamPort = 9090

	result, err := svc.UpdateHost(context.Background(), h)
	if err == nil {
		t.Fatal("expected error from failed validation")
	}
	if !result.RolledBack {
		t.Fatal("expected configuration to be rolled back")
	}

	restored, err := os.ReadFile(filepath.Join(available, "example.com"))
	if err != nil {
		t.Fatalf("reading restored config: %v", err)
	}
	if string(restored) != string(originalData) {
		t.Fatal("expected restored config to match original after rollback")
	}
}

func TestEnableDisableHost(t *testing.T) {
	svc, _, enabled := newTestService(t, true)
	if _, err := svc.CreateHost(context.Background(), testHost("example.com")); err != nil {
		t.Fatalf("CreateHost: %v", err)
	}

	if err := svc.EnableHost(context.Background(), "example.com"); err != nil {
		t.Fatalf("EnableHost: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(enabled, "example.com")); err != nil {
		t.Fatalf("expected symlink to be created: %v", err)
	}

	if err := svc.DisableHost(context.Background(), "example.com"); err != nil {
		t.Fatalf("DisableHost: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(enabled, "example.com")); !os.IsNotExist(err) {
		t.Fatalf("expected symlink to be removed, got err=%v", err)
	}
}

func TestDeleteHostNeverDeletesOnDisableAlone(t *testing.T) {
	svc, available, enabled := newTestService(t, true)
	if _, err := svc.CreateHost(context.Background(), testHost("example.com")); err != nil {
		t.Fatalf("CreateHost: %v", err)
	}
	if err := svc.EnableHost(context.Background(), "example.com"); err != nil {
		t.Fatalf("EnableHost: %v", err)
	}
	if err := svc.DisableHost(context.Background(), "example.com"); err != nil {
		t.Fatalf("DisableHost: %v", err)
	}
	if _, err := os.Stat(filepath.Join(available, "example.com")); err != nil {
		t.Fatalf("config file must survive disable: %v", err)
	}
	_ = enabled
}

func TestCreateRedirectHost(t *testing.T) {
	svc, available, _ := newTestService(t, true)
	h := nginx.Host{
		ServerName:  "domain.net",
		ServerAlias: []string{"www.domain.net"},
		Mode:        nginx.ModeRedirect,
		Listen:      80,
		Redirect:    nginx.RedirectConfig{Target: "https://domain.com", Code: 301, PreservePath: true},
	}
	if _, err := svc.CreateHost(context.Background(), h); err != nil {
		t.Fatalf("CreateHost: %v", err)
	}
	got, err := svc.Manager.GetHost("domain.net")
	if err != nil {
		t.Fatalf("GetHost: %v", err)
	}
	if got.Mode != nginx.ModeRedirect || got.Redirect != h.Redirect {
		t.Errorf("parsed host = %+v, want redirect %+v", got, h.Redirect)
	}
	if _, err := os.Stat(filepath.Join(available, "domain.net")); err != nil {
		t.Fatalf("expected config file: %v", err)
	}

	h.ServerAlias = []string{"not valid"}
	if _, err := svc.UpdateHost(context.Background(), h); err == nil {
		t.Error("expected UpdateHost to reject an invalid alias")
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	svc, available, enabled := newTestService(t, true)
	if _, err := svc.CreateHost(context.Background(), testHost("example.com")); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(available, "example.com"))

	plan := &snippet.Plan{}
	svc.DryRun = plan
	h := testHost("example.com")
	h.Locations[0].Proxy.UpstreamPort = 9999
	if _, err := svc.UpdateHost(context.Background(), h); err != nil {
		t.Fatal(err)
	}
	if err := svc.EnableHost(context.Background(), "example.com"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteHost(context.Background(), "example.com"); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(available, "example.com"))
	if string(before) != string(after) {
		t.Error("dry run modified the host file")
	}
	if _, err := os.Lstat(filepath.Join(enabled, "example.com")); !os.IsNotExist(err) {
		t.Error("dry run enabled the host")
	}
	if len(plan.Changes) != 4 || !strings.Contains(plan.Changes[0].New, "9999") || plan.Changes[1].Note != "enable host example.com" || !plan.Changes[3].Removed {
		t.Errorf("changes = %+v", plan.Changes)
	}
}

func TestCreateHostUsesNginxFileSuffix(t *testing.T) {
	svc, available, enabled := newTestService(t, true)
	svc.Manager.Naming = nginx.HostNaming{Known: true, Patterns: []string{"*.conf"}, Suffix: ".conf"}
	if _, err := svc.CreateHost(context.Background(), testHost("a.example.com")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(available, "a.example.com.conf")); err != nil {
		t.Fatalf("file without suffix: %v", err)
	}
	if err := svc.EnableHost(context.Background(), svc.Manager.FileFor(testHost("a.example.com"))); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(enabled, "a.example.com.conf")); err != nil {
		t.Fatalf("link without suffix: %v", err)
	}
}

func TestFixNames(t *testing.T) {
	svc, available, enabled := newTestService(t, true)
	svc.Manager.Naming = nginx.HostNaming{Known: true, Patterns: []string{"*.conf", "*.service"}, Suffix: ".conf"}
	svc.Manager.Naming.Patterns = []string{"*.conf", "*.service"}
	m := svc.Manager
	managed := nginx.Host{}
	_ = managed
	write := func(name, body string, enable bool) {
		_ = os.WriteFile(filepath.Join(available, name), []byte(body), 0o644)
		if enable {
			_ = m.Enable(name)
		}
	}
	svc.Manager.Naming = nginx.HostNaming{}
	if _, err := svc.CreateHost(context.Background(), testHost("m.test")); err != nil { // managed, no suffix
		t.Fatal(err)
	}
	_ = m.Enable("m.test")
	write("hand.test", "server { server_name hand.test; }\n", true)
	write("ok.service", "server { server_name ok.test; }\n", true)
	svc.Manager.Naming = nginx.HostNaming{Known: true, Patterns: []string{"*.conf", "*.service"}, Suffix: ".conf"}

	res, err := svc.FixNames(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Renamed) != 1 || res.Renamed[0][1] != "m.test.conf" || len(res.Skipped) != 1 {
		t.Fatalf("result = %+v", res)
	}
	for _, f := range []string{"m.test.conf", "hand.test", "ok.service"} {
		if _, err := os.Stat(filepath.Join(available, f)); err != nil {
			t.Errorf("%s missing: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(enabled, "m.test.conf")); err != nil {
		t.Errorf("link not moved: %v", err)
	}
	if res, _ := svc.FixNames(context.Background(), true); len(res.Renamed) != 1 || res.Renamed[0][0] != "hand.test" {
		t.Errorf("include-unmanaged result = %+v", res)
	}
}

func TestFixNamesRollsBackWhenNginxRejects(t *testing.T) {
	svc, available, _ := newTestService(t, false)
	svc.Manager.Naming = nginx.HostNaming{}
	_ = os.WriteFile(filepath.Join(available, "h.test"), []byte("server {}\n"), 0o644)
	_ = svc.Manager.Enable("h.test")
	svc.Manager.Naming = nginx.HostNaming{Known: true, Patterns: []string{"*.conf"}, Suffix: ".conf"}
	if _, err := svc.FixNames(context.Background(), true); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Stat(filepath.Join(available, "h.test")); err != nil || !svc.Manager.IsEnabled("h.test") {
		t.Fatal("rename was not rolled back")
	}
}

func TestHostWriteIsRefusedWhileAnotherWriterHoldsTheLock(t *testing.T) {
	svc, available, _ := newTestService(t, true)
	path := filepath.Join(t.TempDir(), "w.lock")
	held, err := lock.New(path, 0).Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	svc.Lock = lock.New(path, 50*time.Millisecond)

	if _, err := svc.CreateHost(context.Background(), testHost("example.com")); !errors.Is(err, lock.ErrBusy) {
		t.Fatalf("want ErrBusy, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(available, "example.com")); !os.IsNotExist(err) {
		t.Fatal("a refused write must not create the file")
	}
	held()
	if _, err := svc.CreateHost(context.Background(), testHost("example.com")); err != nil {
		t.Fatalf("after release: %v", err)
	}
}

func TestHostAuditNamesPanelUser(t *testing.T) {
	svc, _, _ := newTestService(t, true)
	ctx := audit.WithWho(context.Background(), audit.Who{Panel: "alice", Role: "admin", IP: "10.0.0.9"})
	if _, err := svc.CreateHost(ctx, testHost("example.com")); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(svc.Audit.Path())
	if !strings.Contains(string(data), "action=host_created") || !strings.Contains(string(data), "panel=alice | role=admin | ip=10.0.0.9") {
		t.Fatalf("audit log: %s", data)
	}
}
