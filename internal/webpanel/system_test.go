package webpanel

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/lab"
	"github.com/mrmmg/gonix/internal/update"
	"github.com/mrmmg/gonix/internal/webvhost"
)

// exportOf downloads an export through the API as an administrator.
func exportOf(t *testing.T, e *env, tok string) []byte {
	t.Helper()
	w := e.do("GET", "/api/v1/export", nil, opts{cookie: tok})
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/gzip" || !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("export: %d %v", w.Code, w.Header())
	}
	return w.Body.Bytes()
}

func archiveNames(t *testing.T, data []byte) map[string]string {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err != nil {
			return out
		}
		var b bytes.Buffer
		b.ReadFrom(tr)
		out[h.Name] = b.String()
	}
}

func TestExportHasNoSecretsAndAViewerCannotDownloadIt(t *testing.T) {
	e, b := apiEnv(t)
	addHost(t, b, "example.com")
	// the panel's own host and a stray file named like the secrets must not travel
	os.WriteFile(filepath.Join(b.Config.Nginx.SitesAvailable, webvhost.FileName), []byte(webvhost.Marker+"\nserver { listen 443; }\n"), 0o644)
	os.WriteFile(filepath.Join(b.Config.AccessLists.Directory, "users.yaml.htpasswd"), []byte("a:hash\n"), 0o640)
	tok := e.loginOK("alice", opts{})
	files := archiveNames(t, exportOf(t, e, tok))
	if _, ok := files["sites/example.com"]; !ok {
		t.Fatalf("the host is missing: %v", files)
	}
	for name, content := range files {
		l := strings.ToLower(name + content)
		for _, bad := range []string{"secret.key", "totp", "password_hash", "gonix-web-panel", "very-secret"} {
			if strings.Contains(l, bad) {
				t.Errorf("%s holds %q", name, bad)
			}
		}
	}
	if !strings.Contains(e.auditLog(), "action=config_exported") || !strings.Contains(e.auditLog(), "panel=alice") {
		t.Fatalf("the export was not audited:\n%s", e.auditLog())
	}
	// a viewer is refused
	vt := e.loginOK("viewer1", opts{})
	if w := e.do("GET", "/api/v1/export", nil, opts{cookie: vt}); w.Code != 403 {
		t.Fatalf("viewer export: %d", w.Code)
	}
}

func TestImportRoundTripAndDryRun(t *testing.T) {
	src, sb := apiEnv(t)
	addHost(t, sb, "example.com")
	archive := exportOf(t, src, src.loginOK("alice", opts{}))

	dst, db := apiEnv(t)
	tok := dst.loginOK("alice", opts{})
	before := snapshotDir(t, db)
	w := dst.do("POST", "/api/v1/import?dry_run=1", nil, opts{cookie: tok, raw: archive})
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"dry_run":true`) || !strings.Contains(w.Body.String(), "example.com") {
		t.Fatalf("dry run: %d %s", w.Code, w.Body)
	}
	if snapshotDir(t, db) != before {
		t.Fatal("the dry run wrote files")
	}
	w = dst.do("POST", "/api/v1/import", nil, opts{cookie: tok, raw: archive})
	if w.Code != 200 {
		t.Fatalf("import: %d %s", w.Code, w.Body)
	}
	if _, err := os.Stat(filepath.Join(db.Config.Nginx.SitesAvailable, "example.com")); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(db.Audit.Path()); !strings.Contains(string(data), "config_imported") || !strings.Contains(string(data), "panel=alice") {
		t.Fatalf("not audited with the panel user:\n%s", data)
	}

	// A second import finds identical files: nothing to refuse. A changed file is refused
	// until overwrite is asked for.
	p := filepath.Join(db.Config.Nginx.SitesAvailable, "example.com")
	os.WriteFile(p, []byte("# edited\n"), 0o644)
	if w := dst.do("POST", "/api/v1/import", nil, opts{cookie: tok, raw: archive}); w.Code != 400 || !strings.Contains(w.Body.String(), "already exist") {
		t.Fatalf("conflict: %d %s", w.Code, w.Body)
	}
	if got, _ := os.ReadFile(p); string(got) != "# edited\n" {
		t.Fatal("a refused import changed the file")
	}
	if w := dst.do("POST", "/api/v1/import?overwrite=1", nil, opts{cookie: tok, raw: archive}); w.Code != 200 {
		t.Fatalf("overwrite: %d %s", w.Code, w.Body)
	}
}

func TestImportRefusesBadInput(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	before := snapshotDir(t, b)
	for name, o := range map[string]opts{
		"not an archive": {cookie: tok, raw: []byte("hello")},
		"wrong type":     {cookie: tok, raw: []byte("x"), ctype: "text/plain"},
	} {
		if w := e.do("POST", "/api/v1/import", nil, o); w.Code != 400 && w.Code != 415 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	// bigger than the cap
	if w := e.do("POST", "/api/v1/import", nil, opts{cookie: tok, raw: make([]byte, importMax+1)}); w.Code != 413 {
		t.Errorf("huge file: %d", w.Code)
	}
	if snapshotDir(t, b) != before {
		t.Fatal("a refused import changed files")
	}
}

// An archive can carry any file name and a decompression bomb; neither may get through.
func TestImportCannotEscapeOrCarryThePanelHost(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	build := func(entries map[string]string) []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		add := func(name, content string) {
			tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content)), Typeflag: tar.TypeReg})
			tw.Write([]byte(content))
		}
		add("manifest.json", `{"version":1,"hostname":"evil","dirs":{}}`)
		for n, c := range entries {
			add(n, c)
		}
		tw.Close()
		gz.Close()
		return buf.Bytes()
	}
	w := e.do("POST", "/api/v1/import", nil, opts{cookie: tok, raw: build(map[string]string{
		"sites/../../../../tmp/pwned": "x",
		"sites/" + webvhost.FileName:  "server { listen 80; }\n",
		"sites/innocent":              webvhost.Marker + "\nserver { listen 80; }\n",
		"snippets/gonix-ok.conf":      "# ok\n",
		"secrets/users.yaml":          "x",
	})})
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	for _, f := range []string{webvhost.FileName, "innocent"} {
		if _, err := os.Stat(filepath.Join(b.Config.Nginx.SitesAvailable, f)); err == nil {
			t.Errorf("%s was imported", f)
		}
	}
	if _, err := os.Stat("/tmp/pwned"); err == nil {
		t.Error("escaped the directory")
	}
	if _, err := os.Stat(filepath.Join(b.Config.ErrorPages.SnippetsDirectory, "gonix-ok.conf")); err != nil {
		t.Errorf("the ordinary file was not imported: %v", err)
	}
}

func TestSettingsSaveAndViewerRefused(t *testing.T) {
	e, b := apiEnv(t)
	b.ConfigPath = filepath.Join(t.TempDir(), "gonix.yaml")
	tok := e.loginOK("alice", opts{})
	if w := e.do("PATCH", "/api/v1/settings?dry_run=1", map[string]any{"update_check": false}, opts{cookie: tok}); w.Code != 200 || !strings.Contains(w.Body.String(), "update.check=false") {
		t.Fatalf("dry run: %d %s", w.Code, w.Body)
	}
	if !b.UpdateSettings().Check {
		t.Fatal("the dry run changed the setting")
	}
	if w := e.do("PATCH", "/api/v1/settings", map[string]any{"update_check": false}, opts{cookie: tok}); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if b.UpdateSettings().Check {
		t.Fatal("not applied")
	}
	if data, _ := os.ReadFile(b.ConfigPath); !strings.Contains(string(data), "check: false") {
		t.Fatalf("not saved:\n%s", data)
	}
	if w := e.do("PATCH", "/api/v1/settings", map[string]any{"nginx": "x"}, opts{cookie: tok}); w.Code != 400 {
		t.Fatalf("unknown field: %d", w.Code)
	}
	if w := e.do("PATCH", "/api/v1/settings", map[string]any{}, opts{cookie: tok}); w.Code != 400 {
		t.Fatalf("empty: %d", w.Code)
	}
}

func TestAccountsAreListedWithoutSecretsToAdminsOnly(t *testing.T) {
	e, _ := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	w := e.do("GET", "/api/v1/accounts", nil, opts{cookie: tok})
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	var list []map[string]any
	json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) < 2 {
		t.Fatalf("%s", w.Body)
	}
	for _, a := range list {
		for k := range a {
			if strings.Contains(k, "hash") || strings.Contains(k, "secret") || k == "totp" || k == "recovery_codes" {
				t.Errorf("account shows %q", k)
			}
		}
	}
	// there is no way to create or change an account from the web
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		if w := e.do(m, "/api/v1/accounts", map[string]any{"username": "x"}, opts{cookie: tok}); w.Code != 404 && w.Code != 405 {
			t.Errorf("%s /accounts: %d", m, w.Code)
		}
	}
}

func TestPanelStatusHidesSessionsFromViewers(t *testing.T) {
	e, _ := apiEnv(t)
	e.loginOK("alice", opts{})
	vt := e.loginOK("viewer1", opts{})
	w := e.do("GET", "/api/v1/panel", nil, opts{cookie: vt})
	var st struct {
		Sessions []any  `json:"sessions"`
		State    string `json:"state"`
	}
	json.Unmarshal(w.Body.Bytes(), &st)
	if w.Code != 200 || st.State != "open" || len(st.Sessions) != 0 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestUpdatesReportsAndThrottles(t *testing.T) {
	var asked atomic.Int32
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		w.Write([]byte(`{"tag_name":"v9.9.9","body":"notes","html_url":"https://github.com/x/y/releases/v9.9.9","published_at":"2026-01-01T00:00:00Z"}`))
	}))
	defer gh.Close()
	e, _ := apiEnv(t)
	e.s.Version = "1.0.0"
	e.s.updateClient = func() *update.Client { return &update.Client{HTTP: gh.Client(), API: gh.URL, Base: gh.URL} }
	tok := e.loginOK("alice", opts{})
	vt := e.loginOK("viewer1", opts{})

	// without refresh, nothing is asked
	w := e.do("GET", "/api/v1/updates", nil, opts{cookie: tok})
	if w.Code != 200 || asked.Load() != 0 || !strings.Contains(w.Body.String(), `"current":"1.0.0"`) {
		t.Fatalf("%d %s asked=%d", w.Code, w.Body, asked.Load())
	}
	// a viewer may look and ask again
	w = e.do("GET", "/api/v1/updates?refresh=1", nil, opts{cookie: vt})
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"update_available":true`) || !strings.Contains(w.Body.String(), `"latest":"9.9.9"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	// the second refresh within the gap is refused and does not reach GitHub
	if w := e.do("GET", "/api/v1/updates?refresh=1", nil, opts{cookie: tok}); w.Code != 429 || asked.Load() != 1 {
		t.Fatalf("%d asked=%d", w.Code, asked.Load())
	}
	e.clk.add(time.Minute)
	if w := e.do("GET", "/api/v1/updates?refresh=1", nil, opts{cookie: tok}); w.Code != 200 || asked.Load() != 2 {
		t.Fatalf("%d asked=%d", w.Code, asked.Load())
	}
}

func TestUpdatesWhenGitHubIsUnreachable(t *testing.T) {
	e, _ := apiEnv(t)
	e.s.updateClient = func() *update.Client {
		return &update.Client{HTTP: http.DefaultClient, API: "http://127.0.0.1:1/x", Base: "http://127.0.0.1:1"}
	}
	tok := e.loginOK("alice", opts{})
	w := e.do("GET", "/api/v1/updates?refresh=1", nil, opts{cookie: tok})
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"error":"Could not reach GitHub."`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// fakeLab is a lab in a temp dir with a recorded systemctl.
func fakeLab(t *testing.T) *lab.Lab {
	t.Helper()
	root := t.TempDir()
	l := lab.New()
	l.InstanceFile = filepath.Join(root, "instances", "lab.yaml")
	l.UnitDir = filepath.Join(root, "systemd")
	l.RequireRoot = false
	l.PortFree = func(int) bool { return true }
	l.WorkerGroup = func(context.Context) string { return "nobody" }
	l.TestConfig = func(context.Context, string) (string, error) { return "ok", nil }
	active := false
	l.Systemctl = func(_ context.Context, args ...string) (string, error) {
		switch args[0] {
		case "start":
			active = true
		case "stop":
			active = false
		case "is-active":
			if active {
				return "active", nil
			}
			return "inactive", os.ErrNotExist
		}
		return "", nil
	}
	return l
}

func TestLabIsOffUnlessSwitchedOn(t *testing.T) {
	t.Setenv(lab.EnvVar, "")
	e, _ := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	w := e.do("GET", "/api/v1/lab", nil, opts{cookie: tok})
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"enabled":false`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	for _, p := range []string{"/api/v1/lab", "/api/v1/lab/start", "/api/v1/lab/stop", "/api/v1/lab/hosts"} {
		if w := e.do("POST", p, map[string]any{"dir": "/srv/x/y"}, opts{cookie: tok}); w.Code != 400 {
			t.Errorf("%s with the lab off: %d %s", p, w.Code, w.Body)
		}
	}
	if w := e.do("DELETE", "/api/v1/lab", nil, opts{cookie: tok}); w.Code != 400 {
		t.Errorf("remove with the lab off: %d", w.Code)
	}
}

func TestLabLifecycleThroughTheAPI(t *testing.T) {
	t.Setenv(lab.EnvVar, "1")
	e, _ := apiEnv(t)
	l := fakeLab(t)
	e.s.newLab = func() *lab.Lab { return l }
	tok := e.loginOK("alice", opts{})
	dir := filepath.Join(t.TempDir(), "lab")

	// bad input is the person's mistake
	if w := e.do("POST", "/api/v1/lab", map[string]any{"dir": "relative", "http_port": 8080, "https_port": 8443}, opts{cookie: tok}); w.Code != 400 {
		t.Fatalf("relative dir: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", "/api/v1/lab", map[string]any{"dir": dir, "http_port": 8080, "https_port": 8080}, opts{cookie: tok}); w.Code != 400 {
		t.Fatalf("same ports: %d", w.Code)
	}
	// a dry run writes nothing
	body := map[string]any{"dir": dir, "http_port": 18080, "https_port": 18443, "samples": true}
	if w := e.do("POST", "/api/v1/lab?dry_run=1", body, opts{cookie: tok}); w.Code != 200 || !strings.Contains(w.Body.String(), "set up the lab") {
		t.Fatalf("dry run: %d %s", w.Code, w.Body)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the dry run created the lab")
	}
	if w := e.do("POST", "/api/v1/lab", body, opts{cookie: tok}); w.Code != 200 {
		t.Fatalf("setup: %d %s", w.Code, w.Body)
	}
	var st struct {
		Lab struct {
			Exists, Active bool
			Hosts          []any
		}
	}
	json.Unmarshal(e.do("GET", "/api/v1/lab", nil, opts{cookie: tok}).Body.Bytes(), &st)
	if !st.Lab.Exists || !st.Lab.Active || len(st.Lab.Hosts) != len(lab.Scenarios) {
		t.Fatalf("%+v", st)
	}
	if w := e.do("POST", "/api/v1/lab/stop", nil, opts{cookie: tok}); w.Code != 200 {
		t.Fatalf("stop: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", "/api/v1/lab/start", nil, opts{cookie: tok}); w.Code != 200 {
		t.Fatalf("start: %d", w.Code)
	}
	if w := e.do("POST", "/api/v1/lab/hosts", map[string]any{"scenario": "nope"}, opts{cookie: tok}); w.Code != 400 {
		t.Fatalf("unknown scenario: %d", w.Code)
	}
	if w := e.do("POST", "/api/v1/lab/hosts", map[string]any{"scenario": "proxy", "domain": "not a domain"}, opts{cookie: tok}); w.Code != 400 {
		t.Fatalf("bad domain: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", "/api/v1/lab/hosts", map[string]any{"scenario": "proxy", "domain": "extra.lab.test"}, opts{cookie: tok}); w.Code != 200 {
		t.Fatalf("add host: %d %s", w.Code, w.Body)
	}
	if w := e.do("DELETE", "/api/v1/lab", nil, opts{cookie: tok}); w.Code != 200 {
		t.Fatalf("remove: %d %s", w.Code, w.Body)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the lab directory is still there")
	}
	for _, a := range []string{"lab_setup", "lab_stop", "lab_start", "lab_host_added", "lab_removed"} {
		if !strings.Contains(e.auditLog(), "action="+a) {
			t.Errorf("%s is not in the audit log", a)
		}
	}
}

func TestLabFailureIsNotCalledARollback(t *testing.T) {
	t.Setenv(lab.EnvVar, "1")
	e, _ := apiEnv(t)
	l := fakeLab(t)
	l.TestConfig = func(context.Context, string) (string, error) { return "nginx: bad", os.ErrInvalid }
	e.s.newLab = func() *lab.Lab { return l }
	tok := e.loginOK("alice", opts{})
	w := e.do("POST", "/api/v1/lab", map[string]any{"dir": filepath.Join(t.TempDir(), "lab"), "http_port": 18080, "https_port": 18443}, opts{cookie: tok})
	if w.Code != 500 || !strings.Contains(w.Body.String(), `"rolled_back":false`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
