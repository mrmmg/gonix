package webservice

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fake(t *testing.T) (*Service, *[]string) {
	var calls []string
	dir := t.TempDir()
	s := &Service{ConfigPath: "/etc/gonix/gonix.yaml", Binary: "/usr/local/bin/gonix", UnitDir: dir,
		Systemctl: func(_ context.Context, a ...string) (string, error) {
			calls = append(calls, strings.Join(a, " "))
			switch a[0] {
			case "is-active":
				return "active", nil
			case "is-enabled":
				return "enabled", nil
			}
			return "", nil
		}}
	return s, &calls
}

func TestInstallWritesUnitAndStarts(t *testing.T) {
	s, calls := fake(t)
	if err := s.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.UnitDir, "gonix-web.service"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "ExecStart=/usr/local/bin/gonix --config /etc/gonix/gonix.yaml web serve") {
		t.Errorf("unit:\n%s", b)
	}
	want := "daemon-reload,enable gonix-web,restart gonix-web"
	if got := strings.Join(*calls, ","); got != want {
		t.Errorf("calls %q, want %q", got, want)
	}
	if st := s.Status(context.Background()); !st.Installed || st.UnitStale || !st.Active || !st.Enabled {
		t.Errorf("status %+v", st)
	}
}

func TestUninstallRemovesUnitAndIsQuietWhenMissing(t *testing.T) {
	s, calls := fake(t)
	if err := s.Uninstall(context.Background()); err != nil || len(*calls) != 0 {
		t.Fatalf("missing unit should be a no-op: %v %v", err, *calls)
	}
	_ = s.Install(context.Background())
	*calls = nil
	if err := s.Uninstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.UnitDir, "gonix-web.service")); err == nil {
		t.Error("unit should be gone")
	}
	if got := strings.Join(*calls, ","); got != "disable --now gonix-web,daemon-reload" {
		t.Errorf("calls %q", got)
	}
}

func TestStaleUnitIsReported(t *testing.T) {
	s, _ := fake(t)
	_ = s.Install(context.Background())
	s.Binary = "/opt/gonix/bin/gonix"
	if !s.Status(context.Background()).UnitStale {
		t.Error("a changed binary path should make the unit stale")
	}
}
