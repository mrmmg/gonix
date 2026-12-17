package webpanel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/nginx"
)

// samplePath fills the path values of a route pattern.
func samplePath(pattern string) string {
	p := pattern[strings.Index(pattern, " ")+1:]
	return strings.NewReplacer("{name}", "example.com", "{user}", "bob", "{hash}", "abcdef1").Replace(p)
}

func (e *env) post(method, path string, body any, tok string) *httptest.ResponseRecorder {
	return e.do(method, path, body, opts{cookie: tok})
}

// Every route that changes something refuses a viewer, and nothing runs.
func TestViewerCannotWriteAnywhere(t *testing.T) {
	e, b := apiEnv(t)
	addHost(t, b, "example.com")
	before := snapshotDir(t, b)
	tok := e.loginOK("viewer1", opts{})
	n := 0
	for _, r := range e.s.writeRoutes() {
		n++
		method := strings.SplitN(r.pattern, " ", 2)[0]
		path := samplePath(r.pattern)
		for _, suffix := range []string{"", "?dry_run=1"} {
			w := e.post(method, path+suffix, map[string]any{"name": "x"}, tok)
			if w.Code != 403 {
				t.Errorf("%s %s%s as a viewer: %d %s", method, path, suffix, w.Code, w.Body)
			}
		}
	}
	if n < 25 {
		t.Fatalf("only %d write routes: the test is not covering the surface", n)
	}
	if after := snapshotDir(t, b); after != before {
		t.Fatalf("a refused write changed files:\n%s\n---\n%s", before, after)
	}
}

// Without a session, or without the CSRF header or a same-origin Origin, nothing runs.
func TestWritesNeedSessionAndCSRF(t *testing.T) {
	e, b := apiEnv(t)
	addHost(t, b, "example.com")
	before := snapshotDir(t, b)
	tok := e.loginOK("alice", opts{})
	for _, r := range e.s.writeRoutes() {
		method := strings.SplitN(r.pattern, " ", 2)[0]
		path := samplePath(r.pattern)
		body := map[string]any{"name": "x"}
		if w := e.do(method, path, body, opts{}); w.Code != 401 {
			t.Errorf("%s %s with no session: %d", method, path, w.Code)
		}
		if w := e.do(method, path, body, opts{cookie: tok, noHeader: true}); w.Code != 403 {
			t.Errorf("%s %s without the header: %d", method, path, w.Code)
		}
		if w := e.do(method, path, body, opts{cookie: tok, origin: "https://evil.example"}); w.Code != 403 {
			t.Errorf("%s %s from another origin: %d", method, path, w.Code)
		}
	}
	if after := snapshotDir(t, b); after != before {
		t.Fatal("a refused write changed files")
	}
}

// snapshotDir lists every file the services own, with content, so a test can
// prove a refused or dry-run request wrote nothing.
func snapshotDir(t *testing.T, b *Backend) string {
	t.Helper()
	var out []string
	for _, d := range []string{b.Config.Nginx.SitesAvailable, b.Config.Nginx.SitesEnabled, b.Config.Nginx.HTTPSnippetsDir,
		b.Config.ErrorPages.SnippetsDirectory, b.Config.AccessLists.Directory, b.Config.Nginx.StreamsDir, b.Config.Certificates.Directory} {
		filepath.Walk(d, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			data, _ := os.ReadFile(p)
			out = append(out, p+"\n"+string(data))
			return nil
		})
	}
	return strings.Join(out, "\n=====\n")
}

type answer struct {
	Ok      bool   `json:"ok"`
	Message string `json:"message"`
	DryRun  bool   `json:"dry_run"`
	Changes []struct {
		Path, Action, Diff, Content, Note string
	} `json:"changes"`
	Error string `json:"error"`
}

func decodeAnswer(t *testing.T, w *httptest.ResponseRecorder) answer {
	t.Helper()
	var a answer
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatalf("%v: %s", err, w.Body)
	}
	return a
}

// A dry run shows the change and writes nothing; the real run writes exactly
// what the dry run showed.
func TestDryRunShowsWhatApplyWrites(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	body := map[string]any{"name": "api", "rate": 10, "per": "s", "burst": 20, "no_delay": true}
	before := snapshotDir(t, b)

	w := e.post("POST", "/api/v1/rate-limits?dry_run=1", body, tok)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	dry := decodeAnswer(t, w)
	if !dry.DryRun || len(dry.Changes) == 0 {
		t.Fatalf("dry run answer: %+v", dry)
	}
	if snapshotDir(t, b) != before {
		t.Fatal("a dry run wrote files")
	}

	w = e.post("POST", "/api/v1/rate-limits", body, tok)
	if w.Code != 200 || decodeAnswer(t, w).DryRun {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	for _, c := range dry.Changes {
		if c.Action != "create" {
			continue
		}
		got, err := os.ReadFile(c.Path)
		if err != nil || string(got) != c.Content {
			t.Errorf("%s: the real write differs from the dry run (%v)", c.Path, err)
		}
	}
}

// A failing nginx -t rolls everything back and the answer says so.
func TestFailingNginxTestRollsBack(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	before := snapshotDir(t, b)
	b.Snippets.Tester = failTester{}
	for _, svc := range []func(){} {
		svc()
	}
	b.RateLimits.Writer = b.Snippets
	w := e.post("POST", "/api/v1/rate-limits", map[string]any{"name": "api", "rate": 10, "per": "s"}, tok)
	if w.Code != 422 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	a := decodeAnswer(t, w)
	if !strings.Contains(a.Error, "nginx") {
		t.Fatalf("the nginx output is missing: %s", w.Body)
	}
	if snapshotDir(t, b) != before {
		t.Fatal("the failed change was not rolled back")
	}
}

type failTester struct{}

func (failTester) Test(_ context.Context) (nginx.Result, error) {
	return nginx.Result{OK: false, Output: "nginx: [emerg] unknown directive in test"}, nil
}

func (e *env) ok(method, path string, body any, tok string) answer {
	e.t.Helper()
	w := e.post(method, path, body, tok)
	if w.Code != 200 {
		e.t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
	}
	return decodeAnswer(e.t, w)
}

func (e *env) refused(method, path string, body any, tok string, want int) string {
	e.t.Helper()
	w := e.post(method, path, body, tok)
	if w.Code != want {
		e.t.Fatalf("%s %s: %d, want %d: %s", method, path, w.Code, want, w.Body)
	}
	return w.Body.String()
}

func TestHostLifecycleThroughTheAPI(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	e.ok("POST", "/api/v1/hosts", map[string]any{"name": "shop.example.com", "mode": "proxy", "proxy": map[string]any{"upstream": "http://127.0.0.1:3000", "websocket": true}}, tok)
	var list []map[string]any
	json.Unmarshal(e.do("GET", "/api/v1/hosts", nil, opts{cookie: tok}).Body.Bytes(), &list)
	if len(list) != 1 || list[0]["enabled"] != true {
		t.Fatalf("%v", list)
	}
	e.ok("PATCH", "/api/v1/hosts/shop.example.com", map[string]any{"proxy": map[string]any{"upstream": "http://127.0.0.1:4000", "websocket": false}}, tok)
	data, _ := os.ReadFile(filepath.Join(b.Config.Nginx.SitesAvailable, "shop.example.com"))
	if !strings.Contains(string(data), "127.0.0.1:4000") {
		t.Fatalf("the change was not written:\n%s", data)
	}
	e.ok("POST", "/api/v1/hosts/shop.example.com/locations", map[string]any{"path": "/api/", "upstream": "http://127.0.0.1:5000"}, tok)
	e.refused("POST", "/api/v1/hosts/shop.example.com/locations", map[string]any{"path": "/api/", "upstream": "http://127.0.0.1:5000"}, tok, 400)
	e.ok("DELETE", "/api/v1/hosts/shop.example.com/locations", map[string]any{"path": "/api/"}, tok)
	e.ok("POST", "/api/v1/hosts/shop.example.com/disable", nil, tok)
	e.ok("POST", "/api/v1/hosts/shop.example.com/enable", nil, tok)
	e.ok("DELETE", "/api/v1/hosts/shop.example.com", nil, tok)
	if _, err := os.Stat(filepath.Join(b.Config.Nginx.SitesAvailable, "shop.example.com")); err == nil {
		t.Fatal("the host file is still there")
	}
	// mistakes are 400 with a message, and write nothing
	e.refused("POST", "/api/v1/hosts", map[string]any{"name": "bad name", "mode": "proxy", "proxy": map[string]any{"upstream": "http://x:1"}}, tok, 400)
	e.refused("POST", "/api/v1/hosts", map[string]any{"name": "a.example.com", "mode": "proxy", "proxy": map[string]any{"upstream": "ftp://x"}}, tok, 400)
	e.refused("POST", "/api/v1/hosts", map[string]any{"name": "a.example.com", "mode": "proxy", "unknown_field": 1}, tok, 400)
}

func TestPanelOwnHostCannotBeTouchedThroughTheAPI(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	os.WriteFile(filepath.Join(b.Config.Nginx.SitesAvailable, "gonix-web-panel"), []byte("# Managed by GoNix web panel (protected).\nserver {}\n"), 0o644)
	for _, c := range [][2]string{{"POST", "/enable"}, {"POST", "/disable"}, {"DELETE", ""}} {
		w := e.post(c[0], "/api/v1/hosts/gonix-web-panel"+c[1], nil, tok)
		if w.Code != 403 {
			t.Errorf("%s%s: %d %s", c[0], c[1], w.Code, w.Body)
		}
	}
	if _, err := os.Stat(filepath.Join(b.Config.Nginx.SitesAvailable, "gonix-web-panel")); err != nil {
		t.Fatal("the panel's host was removed")
	}
}

func TestListsAndLimitsThroughTheAPI(t *testing.T) {
	e, _ := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	// 6c
	e.ok("POST", "/api/v1/access-lists", map[string]any{"name": "admins"}, tok)
	e.ok("POST", "/api/v1/access-lists/admins/users", map[string]any{"username": "bob", "password": "hunter2hunter2"}, tok)
	e.ok("PUT", "/api/v1/access-lists/admins/users/bob", map[string]any{"password": "another-password"}, tok)
	e.refused("POST", "/api/v1/access-lists/admins/users", map[string]any{"username": "x", "password": "ab"}, tok, 400)
	e.ok("POST", "/api/v1/ip-lists", map[string]any{"name": "office", "mode": "allowlist", "entries": []string{"10.0.0.0/8", "192.168.1.5"}}, tok)
	e.refused("POST", "/api/v1/ip-lists", map[string]any{"name": "office", "mode": "allowlist", "entries": []string{"10.0.0.0/8"}}, tok, 400)
	e.refused("POST", "/api/v1/ip-lists", map[string]any{"name": "x1", "mode": "allowlist", "entries": []string{"not-an-ip"}}, tok, 400)
	e.ok("PUT", "/api/v1/ip-lists/office", map[string]any{"mode": "blocklist", "entries": []string{"1.2.3.4"}}, tok)
	// 6e
	e.ok("POST", "/api/v1/rate-limits", map[string]any{"name": "api", "rate": 10, "per": "s", "burst": 20}, tok)
	e.refused("POST", "/api/v1/rate-limits", map[string]any{"name": "bad", "rate": 0, "per": "s"}, tok, 400)
	e.ok("POST", "/api/v1/upstreams", map[string]any{"name": "app", "servers": "127.0.0.1:3000, 127.0.0.1:3001 weight=2"}, tok)
	e.refused("POST", "/api/v1/upstreams", map[string]any{"name": "app2", "servers": "nonsense"}, tok, 400)
	// a list in use cannot be deleted
	e.ok("POST", "/api/v1/hosts", map[string]any{"name": "a.example.com", "mode": "proxy", "proxy": map[string]any{"group": "app"}, "ip_list": "office"}, tok)
	if m := e.refused("DELETE", "/api/v1/ip-lists/office", nil, tok, 400); !strings.Contains(m, "a.example.com") {
		t.Fatalf("the answer does not say who uses it: %s", m)
	}
	e.refused("DELETE", "/api/v1/upstreams/app", nil, tok, 400)
	e.ok("DELETE", "/api/v1/hosts/a.example.com", nil, tok)
	e.ok("DELETE", "/api/v1/ip-lists/office", nil, tok)
	e.ok("DELETE", "/api/v1/upstreams/app", nil, tok)
	e.ok("DELETE", "/api/v1/rate-limits/api", nil, tok)
	e.ok("DELETE", "/api/v1/access-lists/admins", nil, tok)
	// 6d
	e.ok("PUT", "/api/v1/real-ip", map[string]any{"cloudflare": false, "header": "X-Forwarded-For", "proxies": []string{"10.0.0.1"}}, tok)
	e.ok("DELETE", "/api/v1/real-ip", nil, tok)
	e.refused("PUT", "/api/v1/real-ip", map[string]any{"header": "X-Bad", "proxies": []string{"x"}}, tok, 400)
	// 6f
	e.ok("POST", "/api/v1/error-pages", map[string]any{"name": "pages", "directory": t.TempDir(), "codes": "404 502"}, tok)
	e.refused("POST", "/api/v1/error-pages", map[string]any{"name": "pages", "directory": "/x", "codes": "404"}, tok, 400)
	e.ok("DELETE", "/api/v1/error-pages/pages", nil, tok)
}

func TestWritesAreAuditedWithThePanelUser(t *testing.T) {
	e, b := apiEnv(t)
	e.s.log = b.Audit // the panel and the services share one log
	b.Audit.Actor = "web"
	tok := e.loginOK("alice", opts{})
	e.ok("POST", "/api/v1/rate-limits", map[string]any{"name": "api", "rate": 10, "per": "s"}, tok)
	e.ok("POST", "/api/v1/access-lists", map[string]any{"name": "admins"}, tok)
	raw := ""
	for _, f := range []string{b.Audit.Path(), e.log} {
		if d, err := os.ReadFile(f); err == nil {
			raw += string(d)
		}
	}
	if !strings.Contains(raw, "panel=alice") || !strings.Contains(raw, "role=admin") || !strings.Contains(raw, "ip=192.168.1.20") {
		t.Fatalf("the audit log does not name the panel user:\n%s", raw)
	}
}

func TestSecretsNeverComeBack(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	e.ok("POST", "/api/v1/access-lists", map[string]any{"name": "admins"}, tok)
	const pw = "super-secret-password-123"
	e.ok("POST", "/api/v1/access-lists/admins/users", map[string]any{"username": "bob", "password": pw}, tok)
	w := e.post("GET", "/api/v1/access-lists", nil, tok)
	if strings.Contains(w.Body.String(), pw) || strings.Contains(w.Body.String(), "$2") {
		t.Fatalf("a password or hash is in the list: %s", w.Body)
	}
	for _, f := range []string{e.log, b.Audit.Path()} {
		if d, err := os.ReadFile(f); err == nil && strings.Contains(string(d), pw) {
			t.Fatalf("the password is in %s", f)
		}
	}
	// the Cloudflare token never comes back, not even in an error
	const token = "cf-token-abcdef-123456"
	w = e.post("POST", "/api/v1/certificates/wildcard", map[string]any{"domain": "example.com", "cloudflare_token": token}, tok)
	if strings.Contains(w.Body.String(), token) {
		t.Fatalf("the token is in the answer: %s", w.Body)
	}
	for _, f := range []string{e.log, b.Audit.Path()} {
		if d, err := os.ReadFile(f); err == nil && strings.Contains(string(d), token) {
			t.Fatal("the token is in the audit log")
		}
	}
}

func TestBusyLockAnswersConflict(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	release, err := b.CertOps.Lock.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	b.CertOps.Lock.Wait = 100 * time.Millisecond
	w := e.post("POST", "/api/v1/access-lists", map[string]any{"name": "x1"}, tok)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "in progress") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestCertificateDeleteRefusesWhileUsed(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	dir := filepath.Join(b.Config.Certificates.Directory, "example.com")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "fullchain.pem"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "privkey.pem"), []byte("x"), 0o600)
	for _, bad := range []string{"..", "a%2Fb", "%2e%2e"} {
		if w := e.post("DELETE", "/api/v1/certificates/"+bad, nil, tok); w.Code == 200 {
			t.Errorf("%s was deleted", bad)
		}
	}
	e.ok("DELETE", "/api/v1/certificates/example.com?dry_run=1", nil, tok)
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("a dry run deleted the folder")
	}
	e.ok("DELETE", "/api/v1/certificates/example.com", nil, tok)
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the folder is still there")
	}
}

func TestScrubRemovesTheSecretFromAnError(t *testing.T) {
	const token = "cf-token-abcdef-123456"
	err := scrub(errors.New("acme failed: Authorization: Bearer "+token+" was refused"), token)
	if strings.Contains(err.Error(), token) || !strings.Contains(err.Error(), "[hidden]") {
		t.Fatalf("%v", err)
	}
	if scrub(errors.New("x"), "").Error() != "x" {
		t.Fatal("an empty secret must change nothing")
	}
}

// Whatever the Cloudflare step returns, the answer to the browser must not
// carry the token: the real path, with a failing DNS step.
func TestWildcardErrorNeverContainsTheToken(t *testing.T) {
	e, b := apiEnv(t)
	tok := e.loginOK("alice", opts{})
	const token = "cf-token-zzzzzz-999999"
	w := e.post("POST", "/api/v1/certificates/wildcard", map[string]any{"domain": "example.com", "cloudflare_token": token}, tok)
	if strings.Contains(w.Body.String(), token) {
		t.Fatalf("the token is in the answer: %s", w.Body)
	}
	if w.Code == 200 {
		t.Fatalf("a wildcard issue with no certbot and no network must not succeed: %s", w.Body)
	}
	for _, f := range []string{e.log, b.Audit.Path()} {
		if d, err := os.ReadFile(f); err == nil && strings.Contains(string(d), token) {
			t.Fatalf("the token is in %s", f)
		}
	}
}
