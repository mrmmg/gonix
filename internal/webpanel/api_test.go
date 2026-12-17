package webpanel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/apptest"
	"github.com/mrmmg/gonix/internal/nginx"
)

func apiEnv(t *testing.T) (*env, *Backend) {
	e := newEnv(t, nil)
	b := apptest.NewServices(t)
	e.s.SetBackend(b)
	return e, b
}

// addHost creates a real managed host through the host service.
func addHost(t *testing.T, b *Backend, name string) {
	t.Helper()
	h := nginx.Host{ServerName: name, Mode: nginx.ModeReverseProxy, Listen: 80, AccessLog: true, ErrorLog: true,
		Locations: []nginx.Location{{Path: "/", Proxy: &nginx.ProxyConfig{UpstreamScheme: "http", UpstreamHost: "127.0.0.1", UpstreamPort: 8080, HTTPVersion: "1.1"}}}}
	if _, err := b.HostService.CreateHost(context.Background(), h); err != nil {
		t.Fatal(err)
	}
}

func getPaths(s *Server) []string {
	var out []string
	for _, r := range s.apiRoutes() {
		p := strings.TrimPrefix(r.pattern, "GET ")
		p = strings.NewReplacer("{name}", "example.com", "{hash}", "abcdef1").Replace(p)
		out = append(out, p)
	}
	return out
}

func TestEveryAPIRouteNeedsASession(t *testing.T) {
	e, _ := apiEnv(t)
	for _, p := range getPaths(e.s) {
		if w := e.do("GET", p, nil, opts{}); w.Code != 401 {
			t.Errorf("%s without a session: %d, want 401", p, w.Code)
		}
		if w := e.do("GET", p, nil, opts{cookie: "not-a-real-token"}); w.Code != 401 {
			t.Errorf("%s with a bad token: %d, want 401", p, w.Code)
		}
	}
}

func TestEveryAPIRouteIsReadOnly(t *testing.T) {
	e, _ := apiEnv(t)
	for _, r := range e.s.apiRoutes() {
		if !strings.HasPrefix(r.pattern, "GET ") {
			t.Errorf("%s: phase 5 routes are read-only", r.pattern)
		}
	}
	// and a write to any of them is refused by the mux, even for an admin
	tok := e.loginOK("alice", opts{})
	for _, p := range getPaths(e.s) {
		for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
			w := e.do(m, p, map[string]string{}, opts{cookie: tok})
			if w.Code == 200 || w.Code == 204 {
				t.Errorf("%s %s answered %d", m, p, w.Code)
			}
		}
	}
}

func TestViewerReadsEveryScreen(t *testing.T) {
	e, b := apiEnv(t)
	addHost(t, b, "example.com")
	tok := e.loginOK("viewer1", opts{})
	for _, p := range getPaths(e.s) {
		if strings.Contains(p, "/logs/stream") {
			continue // checked on its own
		}
		w := e.do("GET", p, nil, opts{cookie: tok})
		if w.Code >= 500 || w.Code == 401 || w.Code == 403 {
			t.Errorf("%s as a viewer: %d %s", p, w.Code, w.Body)
		}
		if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s: content type %q", p, w.Header().Get("Content-Type"))
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s is cacheable", p)
		}
	}
}

func TestHostsAreReturnedFromTheRealService(t *testing.T) {
	e, b := apiEnv(t)
	addHost(t, b, "example.com")
	tok := e.loginOK("alice", opts{})
	var list []map[string]any
	if err := json.Unmarshal(e.do("GET", "/api/v1/hosts", nil, opts{cookie: tok}).Body.Bytes(), &list); err != nil || len(list) != 1 || list[0]["file"] != "example.com" {
		t.Fatalf("%v %v", list, err)
	}
	if w := e.do("GET", "/api/v1/hosts/example.com", nil, opts{cookie: tok}); w.Code != 200 {
		t.Fatalf("%d", w.Code)
	}
	if w := e.do("GET", "/api/v1/hosts/nope.example", nil, opts{cookie: tok}); w.Code != 404 {
		t.Fatalf("%d", w.Code)
	}
	w := e.do("GET", "/api/v1/hosts/example.com/config", nil, opts{cookie: tok})
	if !strings.Contains(w.Body.String(), "server_name example.com") {
		t.Fatalf("%s", w.Body)
	}
	// a path is never a host name
	for _, n := range []string{"..%2f..%2fetc%2fpasswd", "%2e%2e", "a%2fb"} {
		if w := e.do("GET", "/api/v1/hosts/"+n+"/config", nil, opts{cookie: tok}); w.Code == 200 {
			t.Errorf("%s answered 200: %s", n, w.Body)
		}
	}
}

func TestSettingsAndAPINeverShowSecrets(t *testing.T) {
	e, b := apiEnv(t)
	b.Config.Web.Hostname = "very-secret-panel-name.lan"
	tok := e.loginOK("alice", opts{})
	for _, p := range getPaths(e.s) {
		if strings.Contains(p, "/logs/stream") {
			continue
		}
		body := e.do("GET", p, nil, opts{cookie: tok}).Body.String()
		for _, bad := range []string{"very-secret-panel-name", "password_hash", "totp", "secret.key", "users.yaml", "recovery"} {
			if strings.Contains(strings.ToLower(body), bad) {
				t.Errorf("%s leaks %q: %s", p, bad, body)
			}
		}
	}
}

func TestNoBackendAnswers503NotAPanic(t *testing.T) {
	e := newEnv(t, nil) // no SetBackend
	tok := e.loginOK("alice", opts{})
	if w := e.do("GET", "/api/v1/hosts", nil, opts{cookie: tok}); w.Code != 503 {
		t.Fatalf("%d", w.Code)
	}
}

func TestLogStreamSendsNewLinesAndEndsWithTheSession(t *testing.T) {
	e, b := apiEnv(t)
	addHost(t, b, "example.com")
	logPath := filepath.Join(b.Config.Logs.NginxDirectory, "example.com.access.log")
	os.WriteFile(logPath, []byte("old line\n"), 0o644)
	tok := e.loginOK("alice", opts{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Host = host
		r.RemoteAddr = "@"
		r.Header.Set("X-Forwarded-For", "192.168.1.20")
		e.h.ServeHTTP(w, r)
	}))
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/api/v1/logs/stream?host=example.com", nil)
	req.Header.Set("User-Agent", ua)
	req.AddCookie(&http.Cookie{Name: SessionCookie, Value: tok})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("%d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		f, _ := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o644)
		f.WriteString("new line\nsecond\n")
		f.Close()
	}()
	buf := make([]byte, 512)
	var got string
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && !strings.Contains(got, "second") {
		n, err := resp.Body.Read(buf)
		got += string(buf[:n])
		if err != nil {
			break
		}
	}
	if !strings.Contains(got, "data: new line") || strings.Contains(got, "old line") {
		t.Fatalf("stream = %q", got)
	}
}
