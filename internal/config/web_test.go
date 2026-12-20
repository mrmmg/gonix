package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func web(f func(w *WebConfig)) WebConfig {
	w := defaultWeb()
	w.Hostname = "gonix.example.lan"
	f(&w)
	return w
}

func TestWebDefaultsAreSafe(t *testing.T) {
	d := Default().Web
	if d.Enabled || d.AlwaysOn || d.RequireOpenToken || d.Window != 15*time.Minute || d.Session != 15*time.Minute {
		t.Fatalf("defaults = %+v", d)
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("defaults must validate: %v", err)
	}
}

func TestWebLimitsFailInsteadOfClamping(t *testing.T) {
	for name, w := range map[string]WebConfig{
		"session 61m": web(func(w *WebConfig) { w.Session = 61 * time.Minute }),
		"window 61m":  web(func(w *WebConfig) { w.Window = 61 * time.Minute }),
		"window 0":    web(func(w *WebConfig) { w.Window = 0 }),
		"session 10s": web(func(w *WebConfig) { w.Session = 10 * time.Second }),
	} {
		if err := w.Validate(); err == nil {
			t.Errorf("%s must fail", name)
		}
	}
	for _, ok := range []time.Duration{time.Minute, 15 * time.Minute, 60 * time.Minute} {
		if err := web(func(w *WebConfig) { w.Session, w.Window = ok, ok }).Validate(); err != nil {
			t.Errorf("%s must pass: %v", ok, err)
		}
	}
}

func TestWebListenHardCheck(t *testing.T) {
	good := map[string]string{
		"unix:/run/gonix/web.sock": "unix", "127.0.0.1:7777": "tcp", "[::1]:7777": "tcp",
		"192.168.1.5:7777": "tcp", "10.1.2.3:80": "tcp", "172.16.0.9:9": "tcp", "[fd00::1]:7777": "tcp",
	}
	for l, net := range good {
		if n, _, err := ParseWebListen(l); err != nil || n != net {
			t.Errorf("%s: %v %v", l, n, err)
		}
	}
	for _, l := range []string{
		"0.0.0.0:7777", "[::]:7777", ":7777", "8.8.8.8:7777", "1.2.3.4:80", "[2001:db8::1]:80",
		"localhost:7777", "example.com:80", "127.0.0.1", "127.0.0.1:0", "127.0.0.1:70000",
		"unix:relative.sock", "unix:/run/../etc/x.sock", "[::ffff:8.8.8.8]:80", "[fe80::1%eth0]:80", "172.32.0.1:80",
	} {
		if _, _, err := ParseWebListen(l); err == nil {
			t.Errorf("%q must be refused", l)
		}
	}
}

func TestWebEnabledNeedsHostname(t *testing.T) {
	w := defaultWeb()
	w.Enabled = true
	if err := w.Validate(); err == nil {
		t.Fatal("enabled without a hostname must fail")
	}
	w.Hostname = "https://x.com"
	if err := w.Validate(); err == nil {
		t.Fatal("a URL is not a hostname")
	}
}

func TestLoadAppliesWebValidation(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) string {
		p := filepath.Join(dir, "g.yaml")
		os.WriteFile(p, []byte(body), 0o644)
		return p
	}
	if _, err := Load(write("web:\n  session: 61m\n")); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("session 61m: %v", err)
	}
	if _, err := Load(write("web:\n  listen: 0.0.0.0:7777\n")); err == nil {
		t.Fatal("0.0.0.0 must fail at load")
	}
	cfg, err := Load(write("web:\n  window: 30m\n  hostname: p.lan\n"))
	if err != nil || cfg.Web.Window != 30*time.Minute || cfg.Web.Session != 15*time.Minute {
		t.Fatalf("%+v %v", cfg.Web, err)
	}
}

func TestParsePrefixes(t *testing.T) {
	got, err := ParsePrefixes([]string{"192.168.0.0/16", "10.0.0.1", "::1"})
	if err != nil || len(got) != 3 || got[1].Bits() != 32 || got[2].Bits() != 128 {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := ParsePrefixes([]string{"nope"}); err == nil {
		t.Fatal("garbage must fail")
	}
}

func TestSaveWebKeepsTheRestOfTheFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "g.yaml")
	os.WriteFile(p, []byte("# my notes\nnginx:\n  service: nginx-custom # keep me\nlogs:\n  audit_file: /tmp/a.log\n"), 0o644)
	w := defaultWeb()
	w.Enabled, w.Hostname = true, "p.lan"
	if err := SaveWeb(p, w); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	for _, want := range []string{"# my notes", "service: nginx-custom # keep me", "audit_file: /tmp/a.log", "web:", "hostname: p.lan"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("lost %q:\n%s", want, b)
		}
	}
	cfg, err := Load(p)
	if err != nil || !cfg.Web.Enabled || cfg.Web.Hostname != "p.lan" || cfg.Nginx.Service != "nginx-custom" {
		t.Fatalf("%+v %v", cfg.Web, err)
	}
	// a second save replaces the section instead of adding another
	w.Hostname = "q.lan"
	SaveWeb(p, w)
	b, _ = os.ReadFile(p)
	if strings.Count(string(b), "web:") != 1 || !strings.Contains(string(b), "q.lan") {
		t.Fatalf("%s", b)
	}
	// an invalid section is never written
	bad := w
	bad.Session = 2 * time.Hour
	before, _ := os.ReadFile(p)
	if err := SaveWeb(p, bad); err == nil {
		t.Fatal("invalid web section was accepted")
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Fatal("the file changed after a refused save")
	}
	// a new file works too
	n := filepath.Join(t.TempDir(), "sub", "new.yaml")
	if err := SaveWeb(n, w); err != nil {
		t.Fatal(err)
	}
}

func TestPanelURL(t *testing.T) {
	w := WebConfig{Hostname: "panel.lan", Listen: "127.0.0.1:7777"}
	if got := w.PanelURL(); got != "https://panel.lan/" {
		t.Fatalf("got %q", got)
	}
	w.Direct = true
	if got := w.PanelURL(); got != "http://127.0.0.1:7777/" {
		t.Fatalf("got %q", got)
	}
	w.Listen = "10.0.0.5:7777"
	if err := w.Validate(); err == nil {
		t.Fatal("direct on a non-loopback address must fail")
	}
}
