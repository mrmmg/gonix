package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/webauth"
)

func webCLI(t *testing.T) (*harness, string) {
	h, dir := webHarness(t)
	root := t.TempDir()
	cfgFile := filepath.Join(root, "gonix.yaml")
	body := "# keep\nlogs:\n  audit_file: " + filepath.Join(root, "audit.log") + "\nweb:\n  dir: " + dir +
		"\n  control_socket: " + filepath.Join(root, "ctl.sock") + "\n  listen: unix:" + filepath.Join(root, "web.sock") + "\n"
	os.WriteFile(cfgFile, []byte(body), 0o644)
	return h, cfgFile
}

func TestWebEnableRules(t *testing.T) {
	h, cfg := webCLI(t)
	// no admin yet
	if out := h.fails(1, "--config", cfg, "web", "enable", "--hostname", "panel.lan"); !strings.Contains(out, "no enabled admin") {
		t.Fatalf("%s", out)
	}
	stdin = strings.NewReader("a-long-test-password\n")
	h.ok("--config", cfg, "web", "user", "add", "alice", "--role", "admin")

	for name, args := range map[string][]string{
		"window 61m":     {"--hostname", "panel.lan", "--window", "61m"},
		"session 2h":     {"--hostname", "panel.lan", "--session", "2h"},
		"0.0.0.0":        {"--hostname", "panel.lan", "--listen", "0.0.0.0:7777"},
		"public address": {"--hostname", "panel.lan", "--listen", "8.8.8.8:7777"},
		"no hostname":    {},
		"bad hostname":   {"--hostname", "https://x"},
		"bad CIDR":       {"--hostname", "panel.lan", "--allow", "nope"},
	} {
		h.fails(2, append([]string{"--config", cfg, "web", "enable"}, args...)...)
		if c, _ := config.Load(cfg); c.Web.Enabled {
			t.Fatalf("%s: a refused enable changed the file", name)
		}
	}
	if out := h.ok("--config", cfg, "--dry-run", "web", "enable", "--no-vhost", "--hostname", "panel.lan"); !strings.Contains(out, "panel.lan") {
		t.Fatalf("dry run: %s", out)
	}
	if c, _ := config.Load(cfg); c.Web.Enabled {
		t.Fatal("a dry run changed the file")
	}

	h.ok("--config", cfg, "web", "enable", "--no-vhost", "--hostname", "panel.lan", "--window", "10m", "--allow", "192.168.0.0/16,10.0.0.0/8")
	c, err := config.Load(cfg)
	if err != nil || !c.Web.Enabled || c.Web.Hostname != "panel.lan" || c.Web.Window.Minutes() != 10 || len(c.Web.Allow) != 2 {
		t.Fatalf("%+v %v", c.Web, err)
	}
	if b, _ := os.ReadFile(cfg); !strings.Contains(string(b), "# keep") {
		t.Fatal("enable dropped a comment")
	}
	if _, err := os.Stat(filepath.Join(c.Web.Dir, "secret.key")); err != nil {
		t.Fatalf("enable must create the key: %v", err)
	}

	// status without a running server: enabled, closed, no sessions
	out := h.ok("--config", cfg, "--json", "web", "status")
	for _, want := range []string{`"enabled": true`, `"running": false`, `"state": "closed"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("status lacks %s:\n%s", want, out)
		}
	}
	if out := h.ok("--config", cfg, "web", "close"); !strings.Contains(out, "closed already") {
		t.Fatalf("%s", out)
	}
	h.ok("--config", cfg, "web", "disable")
	if c, _ := config.Load(cfg); c.Web.Enabled {
		t.Fatal("disable left the panel enabled")
	}
	if _, err := os.Stat(filepath.Join(c.Web.Dir, "users.yaml")); err != nil {
		t.Fatal("disable must keep the accounts")
	}
	// serve and open refuse while disabled
	h.fails(1, "--config", cfg, "web", "serve")
	h.fails(1, "--config", cfg, "web", "open")
	h.fails(2, "--config", cfg, "web", "open", "--for", "61m")
	if log, _ := os.ReadFile(c.Logs.AuditFile); !strings.Contains(string(log), "web_panel_enabled") || !strings.Contains(string(log), "web_panel_disabled") {
		t.Fatalf("audit:\n%s", log)
	}
}

func TestWebEnableWritesAndDisableRemovesTheVhost(t *testing.T) {
	h, cfg := webCLI(t)
	stdin = strings.NewReader("a-long-test-password\n")
	h.ok("--config", cfg, "web", "user", "add", "alice", "--role", "admin")
	avail := h.svc.Config.Nginx.SitesAvailable
	vhost := filepath.Join(avail, "gonix-web-panel")
	enabled := filepath.Join(h.svc.Config.Nginx.SitesEnabled, "gonix-web-panel")

	// no certificate covers the name: refused, nothing written
	h.fails(2, "--config", cfg, "web", "enable", "--hostname", "panel.lan")
	if c, _ := config.Load(cfg); c.Web.Enabled {
		t.Fatal("a refused enable changed the file")
	}
	// a dry run shows the file and writes nothing
	if out := h.ok("--config", cfg, "--dry-run", "web", "enable", "--hostname", "panel.lan", "--tls-cert", "/c/f.pem", "--tls-key", "/c/k.pem"); !strings.Contains(out, "gonix-web-panel") {
		t.Fatalf("dry run: %s", out)
	}
	if _, err := os.Stat(vhost); err == nil {
		t.Fatal("a dry run wrote the vhost")
	}

	h.ok("--config", cfg, "web", "enable", "--hostname", "panel.lan", "--tls-cert", "/c/f.pem", "--tls-key", "/c/k.pem", "--allow", "10.0.0.0/8")
	data, err := os.ReadFile(vhost)
	if err != nil || !strings.Contains(string(data), "allow 10.0.0.0/8;") || !strings.Contains(string(data), "server_name panel.lan;") {
		t.Fatalf("%v\n%s", err, data)
	}
	if _, err := os.Lstat(enabled); err != nil {
		t.Fatal("the vhost is not enabled")
	}

	h.ok("--config", cfg, "web", "disable")
	for _, p := range []string{vhost, enabled} {
		if _, err := os.Lstat(p); err == nil {
			t.Fatalf("%s is still there", p)
		}
	}
}

func TestWebSetupOneStep(t *testing.T) {
	h, cfg := webCLI(t)
	stdin = strings.NewReader("a-long-test-password\n")
	out := h.ok("--config", cfg, "web", "setup", "--hostname", "panel.lan", "--no-vhost")
	if !strings.Contains(out, "Account admin created") || !strings.Contains(out, "enabled for panel.lan") {
		t.Fatalf("%s", out)
	}
	// second run: the admin is kept, no password is asked
	stdin = strings.NewReader("")
	out = h.ok("--config", cfg, "web", "setup", "--hostname", "panel.lan", "--no-vhost")
	if strings.Contains(out, "created") {
		t.Fatalf("admin recreated: %s", out)
	}
	if got, _ := config.Load(cfg); !got.Web.Enabled {
		t.Fatal("not enabled")
	}
}

func TestWebSetupNoCertificateCreatesNoAccount(t *testing.T) {
	h, cfg := webCLI(t)
	stdin = strings.NewReader("a-long-test-password\n")
	out := h.fails(2, "--config", cfg, "web", "setup", "--hostname", "panel.lan")
	if !strings.Contains(out, "no stored certificate") || strings.Contains(out, "created") {
		t.Fatalf("%s", out)
	}
	got, _ := config.Load(cfg)
	if ok, _ := webauth.Open(got.Web.Dir, false).HasEnabledAdmin(); ok {
		t.Fatal("an account was created although setup failed")
	}
}
