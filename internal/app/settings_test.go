package app_test

import (
	"path/filepath"
	"testing"

	"github.com/mrmmg/gonix/internal/apptest"
	"github.com/mrmmg/gonix/internal/config"
)

// The web panel is a long-running process: a change made from the CLI must
// show up without restarting it.
func TestSettingsChangedOnDiskAreSeen(t *testing.T) {
	s := apptest.NewServices(t)
	s.ConfigPath = filepath.Join(t.TempDir(), "gonix.yaml")
	u := s.UpdateSettings()
	u.Check = !u.Check
	if err := config.SaveUpdate(s.ConfigPath, u); err != nil {
		t.Fatal(err)
	}
	m := s.Config.Monitoring
	m.ExcludeHosts = []string{"lb.test"}
	if err := config.SaveMonitoring(s.ConfigPath, m); err != nil {
		t.Fatal(err)
	}
	if got := s.UpdateSettings().Check; got != u.Check {
		t.Errorf("update.check = %v, want %v", got, u.Check)
	}
	s.RefreshSettings()
	if got := s.Config.Monitoring.ExcludeHosts; len(got) != 1 || got[0] != "lb.test" {
		t.Errorf("monitoring.exclude_hosts = %v", got)
	}
}
