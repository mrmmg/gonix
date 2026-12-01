package nginx

import (
	"os"
	"path/filepath"
	"testing"
)

func setup(t *testing.T, conf string) (dir, enabled string) {
	t.Helper()
	dir = t.TempDir()
	enabled = filepath.Join(dir, "sites-enabled")
	conf = os.Expand(conf, func(k string) string { return map[string]string{"E": enabled, "D": dir}[k] })
	if err := os.WriteFile(filepath.Join(dir, "nginx.conf"), []byte(conf), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, enabled
}

func TestResolveNaming(t *testing.T) {
	cases := []struct {
		name, conf, override, suffix string
		known, unbuildable           bool
		loaded                       map[string]bool
	}{
		{"plain star", "http {\n include ${E}/*; \n}", "", "", true, false, map[string]bool{"a.com": true}},
		{"conf", "http {\n include ${E}/*.conf; \n}", "", ".conf", true, false, map[string]bool{"a.com": false, "a.com.conf": true}},
		{"several", "http {\n include ${E}/*.conf;\n include ${E}/*.service;\n}", "", ".conf", true, false,
			map[string]bool{"a.com": false, "a.service": true, "a.conf": true}},
		{"custom", "http {\n include ${E}/*.domain; \n}", "", ".domain", true, false, map[string]bool{"a.domain": true, "a.com": false}},
		{"prefix", "http {\n include ${E}/site-*; \n}", "", "", true, true, map[string]bool{"site-a": true, "a": false}},
		{"star and conf", "http {\n include ${E}/*.conf;\n include ${E}/*; \n}", "", "", true, false, map[string]bool{"a.com": true}},
		{"none", "http {\n}", "", "", false, false, map[string]bool{"a.com": true}},
		{"commented", "http {\n # include ${E}/*.conf;\n }", "", "", false, false, map[string]bool{"a.com": true}},
		{"override", "http {\n include ${E}/*; \n}", ".host", ".host", true, false, nil},
		{"nested", "http {\n include ${D}/main.d/*.conf; \n}", "", ".host", true, false, map[string]bool{"a.host": true, "a": false}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, enabled := setup(t, c.conf)
			if c.name == "nested" {
				_ = os.MkdirAll(filepath.Join(dir, "main.d"), 0o755)
				_ = os.WriteFile(filepath.Join(dir, "main.d", "s.conf"), []byte("include "+enabled+"/*.host;"), 0o644)
			}
			n := ResolveNaming(dir, "", enabled, c.override)
			if n.Suffix != c.suffix || n.Known != c.known || n.Unbuildable != c.unbuildable {
				t.Fatalf("got %+v", n)
			}
			for f, want := range c.loaded {
				if got := n.Loaded(f); got != want {
					t.Errorf("Loaded(%q) = %v, want %v", f, got, want)
				}
			}
		})
	}
}

func TestResolveNamingUnreadable(t *testing.T) {
	n := ResolveNaming(t.TempDir(), "", "/x/sites-enabled", "")
	if n.Known || n.Suffix != "" || !n.Loaded("anything") {
		t.Fatalf("an unreadable nginx.conf must change nothing: %+v", n)
	}
}

func TestManagerFileForAndRename(t *testing.T) {
	avail, en := t.TempDir(), t.TempDir()
	m := NewManager(avail, en, nil)
	m.Naming = HostNaming{Known: true, Patterns: []string{"*.conf"}, Suffix: ".conf"}
	if got := m.FileFor(Host{ServerName: "a.com"}); got != "a.com.conf" {
		t.Fatalf("new host = %q", got)
	}
	_ = os.WriteFile(filepath.Join(avail, "a.com"), []byte("x"), 0o644)
	if got := m.FileFor(Host{ServerName: "a.com"}); got != "a.com" {
		t.Fatalf("existing file must keep its name, got %q", got)
	}
	if err := m.Enable("a.com"); err != nil {
		t.Fatal(err)
	}
	if err := m.Rename("a.com", "a.com.conf"); err != nil {
		t.Fatal(err)
	}
	if !m.IsEnabled("a.com.conf") || m.IsEnabled("a.com") {
		t.Fatal("symlink was not moved")
	}
	if _, err := os.Stat(filepath.Join(en, "a.com.conf")); err != nil {
		t.Fatal("link target broken:", err)
	}
}

func TestSuffixChoices(t *testing.T) {
	dir, enabled := setup(t, "http {\n include ${E}/*.conf;\n include ${E}/*.service;\n}")
	n := ResolveNaming(dir, "", enabled, "")
	got := n.Suffixes()
	if len(got) != 2 || got[0] != ".conf" || got[1] != ".service" {
		t.Fatalf("Suffixes = %q", got)
	}
	if n.ValidSuffix(".service") != nil || n.ValidSuffix(".host") == nil || n.ValidSuffix("conf") == nil || n.ValidSuffix("") == nil {
		t.Error("ValidSuffix wrong")
	}
	m := NewManager(t.TempDir(), t.TempDir(), nil)
	m.Naming = n
	if f := m.FileFor(Host{ServerName: "a.com", FileSuffix: ".service"}); f != "a.com.service" {
		t.Errorf("chosen suffix ignored: %q", f)
	}
	if f := m.FileFor(Host{ServerName: "a.com"}); f != "a.com.conf" {
		t.Errorf("default = %q", f)
	}
	one := ResolveNaming(setupDir(t, "http {\n include ${E}/*;\n}"), "", "", "")
	if len(one.Suffixes()) > 1 {
		t.Error("a single style must not ask")
	}
}

func setupDir(t *testing.T, conf string) string {
	d, _ := setup(t, conf)
	return d
}
