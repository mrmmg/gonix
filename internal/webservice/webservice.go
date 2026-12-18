// Package webservice runs the web panel server ('gonix web serve') as a
// systemd service, the same way the exporter does. The unit holds no
// setting: it starts "gonix web serve" with the configuration file, so the
// panel's settings stay in GoNix. Because systemd owns the process, an
// update can restart it onto the new binary.
package webservice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
)

// UnitName is the systemd unit of the panel server.
const UnitName = "gonix-web"

// Service manages the panel's unit.
type Service struct {
	ConfigPath string
	Binary     string // the gonix executable the unit starts
	UnitDir    string // normally /etc/systemd/system
	// Systemctl runs systemctl. Tests replace it.
	Systemctl func(ctx context.Context, args ...string) (string, error)
}

// New returns a Service that uses the running executable and systemd.
func New(cfgPath string) *Service {
	bin, err := os.Executable()
	if err != nil {
		bin = "/usr/local/bin/gonix"
	}
	if abs, err := filepath.Abs(cfgPath); err == nil {
		cfgPath = abs
	}
	return &Service{ConfigPath: cfgPath, Binary: bin, UnitDir: "/etc/systemd/system",
		Systemctl: func(ctx context.Context, args ...string) (string, error) {
			out, err := exec.CommandContext(ctx, "systemctl", args...).CombinedOutput()
			return strings.TrimSpace(string(out)), err
		}}
}

func (s *Service) unitPath() string { return filepath.Join(s.UnitDir, UnitName+".service") }

var unitTmpl = template.Must(template.New("unit").Parse(`# Managed by GoNix. Change settings with "gonix web enable", not here.
[Unit]
Description=GoNix web panel
After=network.target

[Service]
ExecStart={{ .Binary }} --config {{ .Config }} web serve
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`))

// Unit renders the systemd unit.
func (s *Service) Unit() string {
	var b bytes.Buffer
	_ = unitTmpl.Execute(&b, map[string]string{"Binary": s.Binary, "Config": s.ConfigPath})
	return b.String()
}

func (s *Service) systemctl(ctx context.Context, args ...string) error {
	out, err := s.Systemctl(ctx, args...)
	if err != nil {
		return fmt.Errorf("systemctl %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return nil
}

func (s *Service) ensureUnit(ctx context.Context) error {
	want := s.Unit()
	if have, err := os.ReadFile(s.unitPath()); err == nil && string(have) == want {
		return nil
	}
	if err := os.MkdirAll(s.UnitDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(s.unitPath(), []byte(want), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", s.unitPath(), err)
	}
	return s.systemctl(ctx, "daemon-reload")
}

// Status describes the panel service.
type Status struct {
	Unit      string `json:"unit"`
	Installed bool   `json:"installed"`
	UnitStale bool   `json:"unit_stale"` // the unit differs from what GoNix would write now
	Active    bool   `json:"running"`
	Enabled   bool   `json:"enabled_at_boot"`
}

// Status asks systemd about the panel service.
func (s *Service) Status(ctx context.Context) Status {
	have, err := os.ReadFile(s.unitPath())
	st := Status{Unit: UnitName, Installed: err == nil}
	st.UnitStale = st.Installed && string(have) != s.Unit()
	out, _ := s.Systemctl(ctx, "is-active", UnitName)
	st.Active = strings.TrimSpace(out) == "active"
	out, _ = s.Systemctl(ctx, "is-enabled", UnitName)
	st.Enabled = strings.TrimSpace(out) == "enabled"
	return st
}

// Install writes the unit, then starts the panel now and at every boot.
// It is safe to run again: an outdated unit is rewritten and the server restarted.
func (s *Service) Install(ctx context.Context) error {
	if err := s.ensureUnit(ctx); err != nil {
		return err
	}
	if err := s.systemctl(ctx, "enable", UnitName); err != nil {
		return err
	}
	return s.systemctl(ctx, "restart", UnitName)
}

// Restart restarts the panel server, rewriting an outdated unit first.
func (s *Service) Restart(ctx context.Context) error {
	if err := s.ensureUnit(ctx); err != nil {
		return err
	}
	return s.systemctl(ctx, "restart", UnitName)
}

// Uninstall stops the panel server and removes its unit. The settings stay.
func (s *Service) Uninstall(ctx context.Context) error {
	if _, err := os.Stat(s.unitPath()); err != nil {
		return nil
	}
	if err := s.systemctl(ctx, "disable", "--now", UnitName); err != nil {
		return err
	}
	if err := os.Remove(s.unitPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.systemctl(ctx, "daemon-reload")
}
