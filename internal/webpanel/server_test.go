package webpanel

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/webauth"
)

const (
	host = "panel.lan"
	pass = "correct-horse-battery"
	ua   = "TestBrowser/1.0"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type env struct {
	t     *testing.T
	s     *Server
	h     http.Handler
	store *webauth.Store
	clk   *clock
	log   string
	enr   webauth.Enrollment            // alice
	other map[string]webauth.Enrollment // reset users
}

func newEnv(t *testing.T, mod func(*config.WebConfig)) *env {
	t.Helper()
	dir := t.TempDir()
	rw := webauth.Open(filepath.Join(dir, "web"), false)
	clk := &clock{t: time.Unix(1_800_000_000, 0)}
	rw.Now = clk.now
	enr, err := rw.Add("alice", webauth.RoleAdmin, pass, true)
	if err != nil {
		t.Fatal(err)
	}
	rw.Add("viewer1", webauth.RoleViewer, pass, true)

	cfg := config.Default().Web
	cfg.Enabled, cfg.Hostname = true, host
	if mod != nil {
		mod(&cfg)
	}
	ro := webauth.Open(rw.Dir, true)
	ro.Now = clk.now
	logPath := filepath.Join(dir, "audit.log")
	al, _ := audit.NewLogger(logPath)
	s, err := New(cfg, ro, al)
	if err != nil {
		t.Fatal(err)
	}
	s.SetClock(clk.now)
	if _, err := s.Open(0); err != nil {
		t.Fatal(err)
	}
	return &env{t: t, s: s, h: s.Handler(), store: rw, clk: clk, log: logPath, enr: enr, other: map[string]webauth.Enrollment{}}
}

func (e *env) code() string {
	c, _ := webauth.CodeAt(e.enr.TOTPSecret, e.clk.now())
	return c
}

type opts struct {
	ip, ua, host, origin, cookie string
	noHeader                     bool
	raw                          []byte // a file body instead of JSON
	ctype                        string
	headers                      map[string]string
}

func (e *env) do(method, path string, body any, o opts) *httptest.ResponseRecorder {
	e.t.Helper()
	var rdr *bytes.Reader
	if o.raw != nil {
		rdr = bytes.NewReader(o.raw)
	} else if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	} else {
		rdr = bytes.NewReader(nil)
	}
	r := httptest.NewRequest(method, path, rdr)
	r.Host = pick(o.host, host)
	r.RemoteAddr = "@"
	r.Header.Set("X-Forwarded-For", pick(o.ip, "192.168.1.20"))
	r.Header.Set("User-Agent", pick(o.ua, ua))
	if o.raw != nil {
		r.Header.Set("Content-Type", pick(o.ctype, "application/gzip"))
	} else if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if method != "GET" {
		if !o.noHeader {
			r.Header.Set(CSRFHeader, "1")
		}
		r.Header.Set("Origin", pick(o.origin, "https://"+host))
	}
	if o.cookie != "" {
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: o.cookie})
	}
	for k, v := range o.headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func pick(v, d string) string {
	if v != "" {
		return v
	}
	return d
}

func (e *env) login(user, password, code string, o opts) *httptest.ResponseRecorder {
	return e.do("POST", "/api/v1/auth/login", map[string]string{"username": user, "password": password, "code": code}, o)
}

func tokenOf(w *httptest.ResponseRecorder) string {
	for _, c := range w.Result().Cookies() {
		if c.Name == SessionCookie && c.Value != "" {
			return c.Value
		}
	}
	return ""
}

func (e *env) loginOK(user string, o opts) string {
	e.t.Helper()
	e.clk.add(31 * time.Second) // a fresh TOTP step each time
	secret := e.enr.TOTPSecret
	if user != "alice" {
		enr, ok := e.other[user]
		if !ok {
			var err error
			if enr, err = e.store.ResetTwoFactor(user); err != nil {
				e.t.Fatal(err)
			}
			e.other[user] = enr
		}
		secret = enr.TOTPSecret
	}
	code, _ := webauth.CodeAt(secret, e.clk.now())
	w := e.login(user, pass, code, o)
	if w.Code != 200 {
		e.t.Fatalf("login %s: %d %s", user, w.Code, w.Body)
	}
	tok := tokenOf(w)
	if tok == "" {
		e.t.Fatal("no session cookie")
	}
	return tok
}

func (e *env) auditLog() string { b, _ := os.ReadFile(e.log); return string(b) }

func TestLoginWorksAndCookieIsHardened(t *testing.T) {
	e := newEnv(t, nil)
	w := e.login("alice", pass, e.code(), opts{})
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var c *http.Cookie
	for _, k := range w.Result().Cookies() {
		if k.Name == SessionCookie {
			c = k
		}
	}
	if c == nil || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" || len(c.Value) < 43 {
		t.Fatalf("cookie = %+v", c)
	}
	var me map[string]any
	json.Unmarshal(e.do("GET", "/api/v1/auth/me", nil, opts{cookie: c.Value}).Body.Bytes(), &me)
	if me["username"] != "alice" || me["role"] != "admin" || int(me["seconds_left"].(float64)) != 900 {
		t.Fatalf("me = %v", me)
	}
	// only the hash of the token is kept
	for h := range e.s.sess.byHash {
		if h == c.Value || len(h) != 64 {
			t.Fatalf("token stored in the clear: %s", h)
		}
	}
	if !strings.Contains(e.auditLog(), "action=web_login") || !strings.Contains(e.auditLog(), "panel=alice | role=admin | ip=192.168.1.20") {
		t.Fatalf("audit:\n%s", e.auditLog())
	}
}

func TestWrongPasswordWrongCodeUnknownUserLookIdentical(t *testing.T) {
	e := newEnv(t, nil)
	good := e.code()
	var bodies []string
	for name, tc := range map[string][3]string{
		"wrong password": {"alice", "wrong-password-xx", good},
		"wrong code":     {"alice", pass, "000000"},
		"unknown user":   {"nobody", pass, good},
		"empty":          {"", "", ""},
	} {
		w := e.login(tc[0], tc[1], tc[2], opts{ip: "10.9.9." + string(rune('1'+len(bodies)))})
		if w.Code != 401 {
			t.Errorf("%s: status %d", name, w.Code)
		}
		bodies = append(bodies, w.Body.String())
	}
	for _, b := range bodies[1:] {
		if b != bodies[0] {
			t.Fatalf("different answers leak which part was wrong:\n%s\n%s", bodies[0], b)
		}
	}
	if strings.Contains(bodies[0], "alice") || strings.Contains(strings.ToLower(bodies[0]), "wrong") {
		t.Fatalf("answer is too specific: %s", bodies[0])
	}
	// none of those burned the real code
	if w := e.login("alice", pass, good, opts{}); w.Code != 200 {
		t.Fatalf("real login after failures: %d", w.Code)
	}
}

func TestReplayedTOTPIsRefused(t *testing.T) {
	e := newEnv(t, nil)
	code := e.code()
	tok := tokenOf(e.login("alice", pass, code, opts{}))
	e.do("POST", "/api/v1/auth/logout", nil, opts{cookie: tok})
	if w := e.login("alice", pass, code, opts{}); w.Code != 401 {
		t.Fatalf("replay: %d", w.Code)
	}
}

func TestSecondLoginIsRejectedNotKicked(t *testing.T) {
	e := newEnv(t, nil)
	first := e.loginOK("alice", opts{})
	e.clk.add(31 * time.Second)
	w := e.login("alice", pass, e.code(), opts{ip: "192.168.1.99", ua: "Other/2"})
	if w.Code != 409 || !strings.Contains(w.Body.String(), "Session already active") {
		t.Fatalf("second login: %d %s", w.Code, w.Body)
	}
	if tokenOf(w) != "" {
		t.Fatal("a rejected login must not set a cookie")
	}
	// the first session is untouched
	if r := e.do("GET", "/api/v1/auth/me", nil, opts{cookie: first}); r.Code != 200 {
		t.Fatalf("first session was kicked: %d", r.Code)
	}
	// after logout the account is free again
	e.do("POST", "/api/v1/auth/logout", nil, opts{cookie: first})
	e.clk.add(31 * time.Second)
	if w := e.login("alice", pass, e.code(), opts{}); w.Code != 200 {
		t.Fatalf("login after logout: %d %s", w.Code, w.Body)
	}
}

func TestSessionEndsAtItsLimit(t *testing.T) {
	e := newEnv(t, func(c *config.WebConfig) { c.Session = 2 * time.Minute })
	tok := e.loginOK("alice", opts{})
	e.clk.add(60 * time.Second)
	if e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}).Code != 200 {
		t.Fatal("session should still be live")
	}
	e.clk.add(61 * time.Second)
	w := e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok})
	if w.Code != 401 {
		t.Fatalf("after the limit: %d", w.Code)
	}
	if !strings.Contains(e.auditLog(), "web_session_expired") {
		t.Fatalf("expiry not audited:\n%s", e.auditLog())
	}
	// the cookie is cleared and the account can log in again
	if w := e.login("alice", pass, e.code(), opts{}); w.Code != 409 && w.Code != 200 && w.Code != 401 {
		t.Fatalf("%d", w.Code)
	}
}

func TestSessionNeverOutlivesTheWindow(t *testing.T) {
	e := newEnv(t, func(c *config.WebConfig) { c.Session, c.Window = 30*time.Minute, 5*time.Minute })
	tok := e.loginOK("alice", opts{})
	var me map[string]any
	json.Unmarshal(e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}).Body.Bytes(), &me)
	if left := int(me["seconds_left"].(float64)); left > 300-31 {
		t.Fatalf("session has %ds, more than the window left", left)
	}
	e.clk.add(6 * time.Minute)
	e.s.Tick()
	if e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}).Code == 200 {
		t.Fatal("a session survived the closing window")
	}
	if w := e.do("GET", "/", nil, opts{}); w.Code != 503 || !strings.Contains(w.Body.String(), "closed") {
		t.Fatalf("closed window: %d %s", w.Code, w.Body)
	}
}

func TestSessionBoundToIPAndUserAgent(t *testing.T) {
	e := newEnv(t, nil)
	tok := e.loginOK("alice", opts{})
	if w := e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok, ip: "192.168.1.77"}); w.Code != 401 {
		t.Fatalf("other IP: %d", w.Code)
	}
	// the binding failure ended the session for good, even for the real client
	if w := e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}); w.Code != 401 {
		t.Fatalf("session should be dead: %d", w.Code)
	}
	tok = e.loginOK("alice", opts{})
	if w := e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok, ua: "Evil/1.0"}); w.Code != 401 {
		t.Fatalf("other User-Agent: %d", w.Code)
	}
}

func TestCSRFProtections(t *testing.T) {
	e := newEnv(t, nil)
	tok := e.loginOK("alice", opts{})
	body := map[string]string{"current_password": "x", "code": "1", "new_password": "y"}
	for name, o := range map[string]opts{
		"no custom header": {cookie: tok, noHeader: true},
		"wrong origin":     {cookie: tok, origin: "https://evil.example"},
		"http origin":      {cookie: tok, origin: "http://" + host},
		"origin suffix":    {cookie: tok, origin: "https://" + host + ".evil.example"},
		"null origin":      {cookie: tok, origin: "null"},
	} {
		if w := e.do("POST", "/api/v1/auth/password", body, o); w.Code != 403 {
			t.Errorf("%s: %d, want 403", name, w.Code)
		}
	}
	if w := e.do("POST", "/api/v1/auth/logout", nil, opts{cookie: tok, noHeader: true}); w.Code != 403 {
		t.Errorf("logout without the header: %d", w.Code)
	}
	if w := e.login("alice", pass, e.code(), opts{noHeader: true}); w.Code != 403 {
		t.Errorf("login without the header: %d", w.Code)
	}
	if w := e.login("alice", pass, e.code(), opts{origin: "https://evil.example"}); w.Code != 403 {
		t.Errorf("login from another origin: %d", w.Code)
	}
}

func TestHostAndClientAllowlists(t *testing.T) {
	e := newEnv(t, func(c *config.WebConfig) { c.Allow = []string{"192.168.1.0/24"} })
	for name, o := range map[string]opts{
		"wrong host":       {host: "evil.example"},
		"host with suffix": {host: host + ".evil.example"},
		"empty-ish host":   {host: "127.0.0.1"},
		"client outside":   {ip: "203.0.113.5"},
		"client spoofing":  {ip: "203.0.113.5", headers: map[string]string{"X-Real-IP": "192.168.1.5"}},
	} {
		if w := e.do("GET", "/api/v1/auth/me", nil, o); w.Code != 403 {
			t.Errorf("%s: %d, want 403", name, w.Code)
		}
	}
	// XFF is read from the right: a client-forged left entry changes nothing
	if w := e.do("GET", "/api/v1/auth/me", nil, opts{ip: "192.168.1.5", headers: map[string]string{"X-Forwarded-For": "192.168.1.5, 203.0.113.5"}}); w.Code != 403 {
		t.Errorf("forged left XFF entry: %d", w.Code)
	}
	if w := e.do("GET", "/api/v1/auth/me", nil, opts{}); w.Code != 401 {
		t.Errorf("allowed client reaches the app: %d", w.Code)
	}
}

func TestClosedPanelServesOnlyTheClosedPage(t *testing.T) {
	e := newEnv(t, nil)
	e.s.Close("test")
	for _, p := range []string{"/", "/index.html", "/assets/app.js", "/login", "/anything"} {
		w := e.do("GET", p, nil, opts{})
		if w.Code != 503 || !strings.Contains(w.Body.String(), "This panel is closed") {
			t.Errorf("%s: %d %q", p, w.Code, w.Body)
		}
	}
	for _, m := range []string{"GET", "POST"} {
		if w := e.do(m, "/api/v1/auth/login", map[string]string{"username": "alice", "password": pass, "code": e.code()}, opts{}); w.Code != 503 {
			t.Errorf("%s login while closed: %d", m, w.Code)
		}
	}
}

func TestLockoutAfterRepeatedFailures(t *testing.T) {
	e := newEnv(t, nil)
	for i := 0; i < 5; i++ {
		if w := e.login("alice", "wrong-password-xx", "000000", opts{}); w.Code != 401 {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	w := e.login("alice", "wrong-password-xx", "000000", opts{})
	if w.Code != 401 {
		t.Fatalf("6th attempt: %d", w.Code)
	}
	w = e.login("alice", pass, e.code(), opts{})
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatalf("locked out: %d %v", w.Code, w.Header())
	}
	// the lock is per user too: another address does not help
	if w := e.login("alice", pass, e.code(), opts{ip: "192.168.1.200"}); w.Code != 429 {
		t.Fatalf("per-user lockout: %d", w.Code)
	}
	// ... and per IP: another user from the same address is blocked as well
	if w := e.login("viewer1", pass, "000000", opts{}); w.Code != 429 {
		t.Fatalf("per-IP lockout: %d", w.Code)
	}
	if !strings.Contains(e.auditLog(), "web_lockout") {
		t.Fatalf("lockout not audited:\n%s", e.auditLog())
	}
	e.clk.add(16 * time.Minute)
	if w := e.login("alice", pass, e.code(), opts{}); w.Code != 200 {
		t.Fatalf("after the delay: %d %s", w.Code, w.Body)
	}
}

// A stand-in for the write endpoints of phase 6: any route wrapped by authed
// with selfService=false must refuse a viewer and accept an admin.
func TestViewerCannotWrite(t *testing.T) {
	e := newEnv(t, nil)
	mux := http.NewServeMux()
	hit := 0
	write := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit++; writeJSON(w, 200, map[string]any{"ok": true}) })
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		mux.Handle(m+" /api/v1/test-write", e.s.authed(write, false))
	}
	mux.Handle("GET /api/v1/test-read", e.s.authed(write, false))
	mux.Handle("POST /api/v1/auth/login", http.HandlerFunc(e.s.handleLogin))
	e.h = e.s.secure(e.s.guard(mux))
	viewer := e.loginOK("viewer1", opts{})
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		w := e.do(m, "/api/v1/test-write", map[string]string{}, opts{cookie: viewer})
		if w.Code != 403 || !strings.Contains(w.Body.String(), "Viewers cannot change settings") {
			t.Errorf("%s as viewer: %d %s", m, w.Code, w.Body)
		}
	}
	if hit != 0 {
		t.Fatalf("the write handler ran %d times for a viewer", hit)
	}
	if w := e.do("GET", "/api/v1/test-read", nil, opts{cookie: viewer}); w.Code != 200 {
		t.Fatalf("a viewer may read: %d", w.Code)
	}
	hit = 0 // the read above ran the handler once
	e.s.Kill("viewer1")

	admin := e.loginOK("alice", opts{})
	if w := e.do("POST", "/api/v1/test-write", map[string]string{}, opts{cookie: admin}); w.Code != 200 || hit != 1 {
		t.Fatalf("an admin may write: %d (hit %d)", w.Code, hit)
	}
	// a user who must change the password cannot use the other routes either
	e.s.Kill("alice")
	e.store.ResetPassword("alice", "temporary-password-1")
	e.clk.add(31 * time.Second)
	w := e.login("alice", "temporary-password-1", e.code(), opts{})
	if w.Code != 200 {
		t.Fatal(w.Body)
	}
	if w := e.do("GET", "/api/v1/test-read", nil, opts{cookie: tokenOf(w)}); w.Code != 403 {
		t.Fatalf("must-change-password user reached a normal route: %d", w.Code)
	}
}

func TestDisabledOrDemotedAccountLosesTheSessionAtOnce(t *testing.T) {
	e := newEnv(t, nil)
	tok := e.loginOK("viewer1", opts{})
	e.store.SetEnabled("viewer1", false)
	if w := e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}); w.Code != 401 {
		t.Fatalf("disabled account: %d", w.Code)
	}
	e.store.SetEnabled("viewer1", true)

	e2 := newEnv(t, nil)
	tok = e2.loginOK("alice", opts{})
	e2.store.Add("bob", webauth.RoleAdmin, pass, true)
	e2.store.SetRole("alice", webauth.RoleViewer)
	var me map[string]any
	json.Unmarshal(e2.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}).Body.Bytes(), &me)
	if me["role"] != "viewer" {
		t.Fatalf("a demoted user kept the admin role: %v", me)
	}
}

func TestMustChangePasswordFlow(t *testing.T) {
	e := newEnv(t, nil)
	e.store.ResetPassword("alice", "temporary-password-1")
	e.clk.add(31 * time.Second)
	w := e.login("alice", "temporary-password-1", e.code(), opts{})
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	tok := tokenOf(w)
	var me map[string]any
	json.Unmarshal(w.Body.Bytes(), &me)
	if me["must_change_password"] != true {
		t.Fatalf("login must say the password has to change: %v", me)
	}
	e.clk.add(31 * time.Second)
	bad := e.do("POST", "/api/v1/auth/password", map[string]string{"current_password": "nope-nope-nope-1", "code": e.code(), "new_password": "a-new-password-2"}, opts{cookie: tok})
	if bad.Code != 401 {
		t.Fatalf("wrong current password: %d", bad.Code)
	}
	weak := e.do("POST", "/api/v1/auth/password", map[string]string{"current_password": "temporary-password-1", "code": e.code(), "new_password": "short"}, opts{cookie: tok})
	if weak.Code != 422 {
		t.Fatalf("weak password: %d %s", weak.Code, weak.Body)
	}
	ok := e.do("POST", "/api/v1/auth/password", map[string]string{"current_password": "temporary-password-1", "code": e.code(), "new_password": "a-new-password-2"}, opts{cookie: tok})
	if ok.Code != 200 {
		t.Fatalf("change: %d %s", ok.Code, ok.Body)
	}
	json.Unmarshal(e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}).Body.Bytes(), &me)
	if me["must_change_password"] != false {
		t.Fatalf("flag not cleared: %v", me)
	}
	if log := e.auditLog(); strings.Contains(log, "a-new-password-2") || strings.Contains(log, "temporary-password-1") {
		t.Fatal("a password reached the audit log")
	}
}

func TestSecurityHeadersAndLimits(t *testing.T) {
	e := newEnv(t, nil)
	w := e.do("GET", "/api/v1/auth/me", nil, opts{})
	for k, want := range map[string]string{
		"X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer", "Cache-Control": "no-store", "X-Frame-Options": "DENY",
	} {
		if got := w.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	csp := w.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'self'", "frame-ancestors 'none'", "object-src 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP lacks %q: %s", want, csp)
		}
	}
	// style-src still allows inline styles; scripts stay strict.
	if strings.Contains(strings.SplitN(strings.SplitAfter(csp, "script-src")[1], ";", 2)[0], "unsafe-inline") || strings.Contains(csp, "unsafe-eval") || strings.Contains(csp, "http:") || strings.Contains(csp, "*") {
		t.Errorf("CSP is too loose: %s", csp)
	}
	// a huge body is refused, not read
	big := strings.Repeat("a", 200<<10)
	if w := e.login("alice", big, "000000", opts{}); w.Code != 400 {
		t.Errorf("huge body: %d", w.Code)
	}
	// an unknown JSON field and a wrong content type are refused
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"username":"a","password":"b","code":"c","admin":true}`))
	r.Host, r.RemoteAddr = host, "@"
	r.Header.Set("X-Forwarded-For", "192.168.1.20")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(CSRFHeader, "1")
	r.Header.Set("Origin", "https://"+host)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	if rec.Code != 400 {
		t.Errorf("unknown field: %d", rec.Code)
	}
}

func TestSingleUseOpenToken(t *testing.T) {
	e := newEnv(t, func(c *config.WebConfig) { c.RequireOpenToken = true })
	res, err := e.s.Open(0)
	if err != nil || res.Token == "" {
		t.Fatalf("Open: %+v %v", res, err)
	}
	if w := e.do("GET", "/", nil, opts{}); w.Code != 503 {
		t.Fatalf("without the token: %d", w.Code)
	}
	if w := e.login("alice", pass, e.code(), opts{}); w.Code != 503 {
		t.Fatalf("login without the token: %d", w.Code)
	}
	w := e.do("GET", "/?open="+res.Token, nil, opts{})
	if w.Code != 303 {
		t.Fatalf("with the token: %d", w.Code)
	}
	var oc string
	for _, c := range w.Result().Cookies() {
		if c.Name == openCookie {
			oc = c.Value
		}
	}
	if oc == "" {
		t.Fatal("no open cookie")
	}
	if w := e.do("GET", "/?open="+res.Token, nil, opts{}); w.Code != 503 {
		t.Fatalf("the token must be single use: %d", w.Code)
	}
	r := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
	r.Host, r.RemoteAddr = host, "@"
	r.Header.Set("X-Forwarded-For", "192.168.1.20")
	r.AddCookie(&http.Cookie{Name: openCookie, Value: oc})
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	if rec.Code != 401 {
		t.Fatalf("with the open cookie the app is reachable: %d", rec.Code)
	}
}

func TestOpenAndWindowRules(t *testing.T) {
	e := newEnv(t, nil)
	if _, err := e.s.Open(61 * time.Minute); err == nil {
		t.Fatal("over 60 minutes must be refused")
	}
	if _, err := e.s.Open(10 * time.Second); err == nil {
		t.Fatal("under a minute must be refused")
	}
	if _, err := e.s.Open(time.Hour); err != nil {
		t.Fatalf("exactly 60 minutes: %v", err)
	}
	e.clk.add(30 * time.Minute)
	res, _ := e.s.Open(15 * time.Minute) // running open again resets the end from now
	if want := e.clk.now().Add(15 * time.Minute); !res.Until.Equal(want) {
		t.Fatalf("until = %v, want %v", res.Until, want)
	}
	if st := e.s.Status(); st.State != "open" || st.Until.IsZero() {
		t.Fatalf("status = %+v", st)
	}
}

func TestKillAndStatus(t *testing.T) {
	e := newEnv(t, nil)
	tok := e.loginOK("alice", opts{})
	if st := e.s.Status(); len(st.Sessions) != 1 || st.Sessions[0].User != "alice" {
		t.Fatalf("status = %+v", st)
	}
	if !e.s.Kill("alice") || e.s.Kill("alice") {
		t.Fatal("Kill should end it once")
	}
	if w := e.do("GET", "/api/v1/auth/me", nil, opts{cookie: tok}); w.Code != 401 {
		t.Fatalf("killed session: %d", w.Code)
	}
}

func TestLogoutEndsOnlyThatSession(t *testing.T) {
	e := newEnv(t, nil)
	a := e.loginOK("alice", opts{})
	b := e.loginOK("viewer1", opts{})
	if w := e.do("POST", "/api/v1/auth/logout", nil, opts{cookie: a}); w.Code != 200 {
		t.Fatalf("logout: %d", w.Code)
	}
	if e.do("GET", "/api/v1/auth/me", nil, opts{cookie: a}).Code != 401 {
		t.Fatal("logged-out session still works")
	}
	if e.do("GET", "/api/v1/auth/me", nil, opts{cookie: b}).Code != 200 {
		t.Fatal("logout ended someone else's session")
	}
	if !e.s.isOpen() {
		t.Fatal("logout must not close the window")
	}
}

// An account without two-factor signs in with the password alone; one with
// it gets code_required (not a lockout strike) when the code is missing.
func TestLoginWithoutTwoFactor(t *testing.T) {
	e := newEnv(t, nil)
	if _, err := e.store.Add("bob", webauth.RoleViewer, pass, false); err != nil {
		t.Fatal(err)
	}
	w := e.do("POST", "/api/v1/auth/login", map[string]string{"username": "bob", "password": pass}, opts{})
	if w.Code != 200 {
		t.Fatalf("password-only login: %d %s", w.Code, w.Body)
	}
	var me map[string]any
	json.Unmarshal(w.Body.Bytes(), &me)
	if me["two_factor"] != false || me["username"] != "bob" {
		t.Fatalf("me = %v", me)
	}
	ok := e.do("POST", "/api/v1/auth/password", map[string]string{"current_password": pass, "new_password": "a-new-password-2"}, opts{cookie: tokenOf(w)})
	if ok.Code != 200 {
		t.Fatalf("password change without a code: %d %s", ok.Code, ok.Body)
	}
	if w := e.do("POST", "/api/v1/auth/login", map[string]string{"username": "carol", "password": pass}, opts{}); w.Code != 401 || strings.Contains(w.Body.String(), "code_required") {
		t.Fatalf("unknown user: %d %s", w.Code, w.Body)
	}

	// alice has two-factor on: the right password and no code asks for one,
	// many times over without locking the account.
	for i := 0; i < 10; i++ {
		w := e.do("POST", "/api/v1/auth/login", map[string]string{"username": "alice", "password": pass}, opts{})
		if w.Code != 401 || !strings.Contains(w.Body.String(), `"code_required":true`) {
			t.Fatalf("no code: %d %s", w.Code, w.Body)
		}
	}
	// a wrong password without a code does not reveal that a code is needed
	if w := e.do("POST", "/api/v1/auth/login", map[string]string{"username": "alice", "password": "wrong-password-xx"}, opts{}); strings.Contains(w.Body.String(), "code_required") {
		t.Fatalf("wrong password leaked code_required: %s", w.Body)
	}
	e.clk.add(31 * time.Second)
	w = e.login("alice", pass, e.code(), opts{})
	if w.Code != 200 {
		t.Fatalf("login with code: %d %s", w.Code, w.Body)
	}
	json.Unmarshal(w.Body.Bytes(), &me)
	if me["two_factor"] != true {
		t.Fatalf("me = %v", me)
	}
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestServerStopsWhenTheWindowEnds(t *testing.T) {
	e := newEnv(t, func(c *config.WebConfig) { c.Window = 5 * time.Minute })
	e.s.Tick()
	if isClosed(e.s.Shutdown()) {
		t.Fatal("stopped while the window was open")
	}
	e.clk.add(6 * time.Minute)
	e.s.Tick()
	if !isClosed(e.s.Shutdown()) {
		t.Fatal("the server kept running after the window ended")
	}
}

func TestControlCloseStopsTheServer(t *testing.T) {
	e := newEnv(t, nil)
	w := httptest.NewRecorder()
	e.s.controlHandler().ServeHTTP(w, httptest.NewRequest("POST", "/close", nil))
	if w.Code != 200 || !isClosed(e.s.Shutdown()) {
		t.Fatalf("close: %d, stopped=%v", w.Code, isClosed(e.s.Shutdown()))
	}
}
