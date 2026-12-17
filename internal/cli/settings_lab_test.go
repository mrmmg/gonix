package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrmmg/gonix/internal/lab"
)

func TestSettingsSetAndShow(t *testing.T) {
	h := newHarness(t)
	if out := h.ok("settings", "show"); !strings.Contains(out, "Check for updates:                    on") {
		t.Fatal(out)
	}
	out := h.ok("settings", "set", "--update-check=false", "--dry-run")
	if !strings.Contains(out, "update.check=false") || !h.svc.Config.Update.Check {
		t.Fatalf("dry run: %s", out)
	}
	h.ok("settings", "set", "--update-check=false")
	if h.svc.Config.Update.Check || !h.svc.Config.Update.RestartExporter {
		t.Fatalf("%+v", h.svc.Config.Update)
	}
	if data, _ := os.ReadFile(h.svc.ConfigPath); !strings.Contains(string(data), "check: false") {
		t.Fatalf("not saved: %s", data)
	}
	if data, _ := os.ReadFile(h.svc.Audit.Path()); !strings.Contains(string(data), "settings_changed") {
		t.Fatal("not audited")
	}
	if _, _, code := h.run("settings", "set"); code == 0 {
		t.Fatal("an empty change was accepted")
	}
}

func TestLabCommands(t *testing.T) {
	h := newHarness(t)
	t.Setenv(lab.EnvVar, "")
	if _, errOut, code := h.run("lab", "status"); code == 0 || !strings.Contains(errOut, lab.EnvVar) {
		t.Fatalf("the lab must be off by default: %d %s", code, errOut)
	}
	t.Setenv(lab.EnvVar, "1")
	root := t.TempDir()
	old := newLab
	t.Cleanup(func() { newLab = old })
	newLab = func() *lab.Lab {
		l := lab.New()
		l.InstanceFile, l.UnitDir, l.RequireRoot = filepath.Join(root, "inst", "lab.yaml"), filepath.Join(root, "unit"), false
		l.PortFree = func(int) bool { return true }
		l.WorkerGroup = func(context.Context) string { return "nobody" }
		l.TestConfig = func(context.Context, string) (string, error) { return "ok", nil }
		l.Systemctl = func(context.Context, ...string) (string, error) { return "", nil }
		return l
	}
	dir := filepath.Join(root, "lab")
	if _, _, code := h.run("lab", "setup", "--dir", "relative"); code == 0 {
		t.Fatal("a relative directory was accepted")
	}
	h.ok("lab", "setup", "--dir", dir, "--http-port", "18080", "--https-port", "18443", "--no-samples")
	if out := h.ok("lab", "status"); !strings.Contains(out, dir) || !strings.Contains(out, "certbot-proxy") {
		t.Fatal(out)
	}
	h.ok("lab", "add-host", "proxy", "extra.lab.test")
	if _, _, code := h.run("lab", "remove"); code == 0 {
		t.Fatal("remove without --yes")
	}
	h.ok("lab", "remove", "--yes")
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the directory is still there")
	}
}
