package webpanel

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/mrmmg/gonix/internal/config"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/webauth"
)

const (
	maxBody       = 16 << 10 // every API body is tiny
	maxUsernameIn = 64
)

type ctxKey int

const (
	keySession ctxKey = iota
	keyToken
	keyIP
)

// Handler returns the whole HTTP surface of the panel.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	mux.Handle("POST /api/v1/auth/logout", s.authed(http.HandlerFunc(s.handleLogout), true))
	mux.Handle("GET /api/v1/auth/me", s.authed(http.HandlerFunc(s.handleMe), true))
	mux.Handle("POST /api/v1/auth/password", s.authed(http.HandlerFunc(s.handlePassword), true))
	for _, rt := range s.apiRoutes() {
		mux.Handle(rt.pattern, s.authed(rt.h, false))
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { writeErr(w, 404, "not found") })
	mux.Handle("/", staticHandler())
	return s.secure(s.guard(mux))
}

// secure sets the headers and the size and time limits on every response.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if strings.HasPrefix(r.URL.Path, "/api/") || !s.isOpen() {
			h.Set("Cache-Control", "no-store")
		}
		if _, raw := rawBodies[r.Method+" "+r.URL.Path]; !raw {
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		}
		next.ServeHTTP(w, r)
	})
}

// guard runs before anything else: the Host header, the client address and
// the window. A closed panel serves one page and nothing more.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, ok := s.clientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
		if !ok || !s.allowed(ip) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if !s.Dev && !s.hostOK(r.Host) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if !s.isOpen() {
			s.closedPage(w, r)
			return
		}
		if s.needsOpenToken() && !s.openTokenGate(w, r) {
			return
		}
		ctx := context.WithValue(r.Context(), keyIP, ip.String())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// hostOK is the DNS rebinding defence: only the configured name is served.
func (s *Server) hostOK(host string) bool {
	if s.cfg.Direct {
		_, addr, _ := config.ParseWebListen(s.cfg.Listen)
		return strings.EqualFold(host, addr)
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.EqualFold(host, s.cfg.Hostname) && s.cfg.Hostname != ""
}

func (s *Server) closedPage(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "closed", "message": "The panel is closed."})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte(closedHTML))
}

// openTokenGate lets a browser through only after it used the one-time link.
func (s *Server) openTokenGate(w http.ResponseWriter, r *http.Request) bool {
	if c, err := r.Cookie(s.openCookieName()); err == nil && s.hasOpenCookie(c.Value) {
		return true
	}
	if tok := r.URL.Query().Get("open"); tok != "" && r.Method == http.MethodGet && s.burnOpenToken(tok) {
		if c, err := s.grantOpenCookie(); err == nil {
			http.SetCookie(w, &http.Cookie{Name: s.openCookieName(), Value: c, Path: "/", HttpOnly: true, Secure: !s.plainCookies(), SameSite: http.SameSiteStrictMode, MaxAge: int(s.cfg.Window.Seconds())})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return false
		}
	}
	s.closedPage(w, r)
	return false
}

// authed requires a valid session, applies the role rule and the CSRF
// checks. selfService marks the routes a user may call on their own
// account, which stay open to a viewer and to a user who must change the
// password.
func (s *Server) authed(next http.Handler, selfService bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _ := r.Context().Value(keyIP).(string)
		var token string
		if c, err := r.Cookie(s.sessionCookieName()); err == nil {
			token = c.Value
		}
		ss, res := s.sess.lookup(token, ip, r.UserAgent(), s.now())
		switch res {
		case lookupExpired:
			s.auditEvent(s.whoCtx(ss), "web_session_expired", ss.User, audit.ResultSuccess, nil)
		case lookupBound:
			s.auditEvent(s.whoCtx(ss), "web_session_ended", ss.User+": client address or browser changed", audit.ResultFailure, nil)
		}
		if res != lookupOK {
			s.clearCookie(w)
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		// An account that was disabled, removed or demoted loses the session now.
		info, err := s.store.Get(ss.User)
		if err != nil || !info.Enabled {
			s.sess.endToken(token)
			s.auditEvent(s.whoCtx(ss), "web_session_ended", ss.User+": the account is gone or disabled", audit.ResultSuccess, nil)
			s.clearCookie(w)
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if info.Role != ss.Role {
			s.sess.setRole(token, info.Role)
			ss.Role = info.Role
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !s.csrfOK(r) {
				writeErr(w, http.StatusForbidden, "request refused")
				return
			}
			if ss.Role != webauth.RoleAdmin && !selfService {
				writeErr(w, http.StatusForbidden, "Viewers cannot change settings")
				return
			}
		}
		if ss.MustChange && !selfService {
			writeErr(w, http.StatusForbidden, "password change required")
			return
		}
		ctx := context.WithValue(r.Context(), keySession, ss)
		ctx = context.WithValue(ctx, keyToken, token)
		ctx = audit.WithWho(ctx, audit.Who{Panel: ss.User, Role: ss.Role, IP: ss.IP})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// csrfOK: SameSite=Strict is the first layer; this adds an Origin check and
// a header a cross-site form cannot set.
func (s *Server) csrfOK(r *http.Request) bool {
	if r.Header.Get(CSRFHeader) != "1" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if s.Dev {
		return true
	}
	if s.cfg.Direct {
		_, addr, _ := config.ParseWebListen(s.cfg.Listen)
		return u.Scheme == "http" && strings.EqualFold(u.Host, addr)
	}
	return u.Scheme == "https" && strings.EqualFold(u.Hostname(), s.cfg.Hostname)
}

// --- handlers ---

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

const genericLoginError = "Invalid username, password or code."

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip, _ := r.Context().Value(keyIP).(string)
	if !s.csrfOK(r) {
		writeErr(w, http.StatusForbidden, "request refused")
		return
	}
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	user := strings.ToLower(strings.TrimSpace(req.Username))
	if len(user) > maxUsernameIn {
		user = user[:maxUsernameIn]
	}
	now := s.now()
	ipKey, userKey := "ip:"+ip, "user:"+user
	if wait := max(s.ipLim.blocked(ipKey, now), s.userLim.blocked(userKey, now)); wait > 0 {
		w.Header().Set("Retry-After", itoa(int(wait.Seconds())+1))
		writeErr(w, http.StatusTooManyRequests, "Too many attempts. Try again later.")
		return
	}

	sess, err := s.store.Authenticate(user, req.Password, req.Code, ip)
	if errors.Is(err, webauth.ErrCodeRequired) {
		// The password was right and the account has two-factor on: ask for
		// the code. Not a failure, so it does not count toward a lockout.
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Enter the code from your authenticator app.", "code_required": true})
		return
	}
	if err != nil {
		lockedIP := s.ipLim.fail(ipKey, now)
		lockedUser := s.userLim.fail(userKey, now)
		ctx := audit.WithWho(context.Background(), audit.Who{Panel: user, IP: ip})
		s.auditEvent(ctx, "web_login_failed", "login", audit.ResultFailure, errors.New("rejected"))
		if lockedIP || lockedUser {
			s.auditEvent(ctx, "web_lockout", user, audit.ResultFailure, nil)
		}
		if !errors.Is(err, webauth.ErrBadCredentials) {
			// Something is wrong on the server (a loose file mode, say); the
			// caller still gets the same answer.
			s.auditEvent(ctx, "web_login_error", "login", audit.ResultFailure, err)
		}
		writeErr(w, http.StatusUnauthorized, genericLoginError)
		return
	}

	// One session per user: a second login is rejected, never kicks the first.
	if s.sess.live(sess.Info.Username, now) {
		ctx := audit.WithWho(context.Background(), audit.Who{Panel: sess.Info.Username, Role: sess.Info.Role, IP: ip})
		s.auditEvent(ctx, "web_login_rejected", "session already active", audit.ResultFailure, nil)
		writeErr(w, http.StatusConflict, "Session already active.")
		return
	}
	token, err := newToken()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server error")
		return
	}
	ss := Session{
		User: sess.Info.Username, Role: sess.Info.Role, IP: ip, Created: now,
		Expires: s.sessionLifetime(), MustChange: sess.Info.MustChangePassword, TwoFactor: sess.Info.TwoFactor, ua: uaHash(r.UserAgent()),
	}
	s.sess.create(ss, token)
	s.ipLim.success(ipKey)
	s.userLim.success(userKey)
	http.SetCookie(w, &http.Cookie{
		Name: s.sessionCookieName(), Value: token, Path: "/", HttpOnly: true, Secure: !s.plainCookies(),
		SameSite: http.SameSiteStrictMode, Expires: ss.Expires, MaxAge: int(ss.Expires.Sub(now).Seconds()),
	})
	s.auditEvent(s.whoCtx(ss), "web_login", ss.User, audit.ResultSuccess, nil)
	writeJSON(w, http.StatusOK, meBody(ss, now))
}

func meBody(ss Session, now time.Time) map[string]any {
	return map[string]any{
		"username": ss.User, "role": ss.Role, "expires_at": ss.Expires, "server_time": now,
		"seconds_left": int(ss.Expires.Sub(now).Seconds()), "must_change_password": ss.MustChange,
		"two_factor": ss.TwoFactor,
	}
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	ss := r.Context().Value(keySession).(Session)
	writeJSON(w, http.StatusOK, meBody(ss, s.now()))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	ss := r.Context().Value(keySession).(Session)
	s.sess.endToken(r.Context().Value(keyToken).(string))
	s.auditEvent(s.whoCtx(ss), "web_logout", ss.User, audit.ResultSuccess, nil)
	s.clearCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type passwordRequest struct {
	Current string `json:"current_password"`
	Code    string `json:"code"`
	New     string `json:"new_password"`
}

func (s *Server) handlePassword(w http.ResponseWriter, r *http.Request) {
	ss := r.Context().Value(keySession).(Session)
	var req passwordRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	now := s.now()
	key := "pw:" + ss.User
	if wait := s.userLim.blocked(key, now); wait > 0 {
		w.Header().Set("Retry-After", itoa(int(wait.Seconds())+1))
		writeErr(w, http.StatusTooManyRequests, "Too many attempts. Try again later.")
		return
	}
	err := s.store.ChangeOwnPassword(ss.User, req.Current, req.Code, req.New)
	switch {
	case errors.Is(err, webauth.ErrWeakPassword):
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	case err != nil:
		s.userLim.fail(key, now)
		s.auditEvent(r.Context(), "web_password_change_failed", ss.User, audit.ResultFailure, errors.New("rejected"))
		writeErr(w, http.StatusUnauthorized, "The current password or the code is wrong.")
		return
	}
	s.userLim.success(key)
	s.sess.setMustChange(r.Context().Value(keyToken).(string), false)
	s.auditEvent(r.Context(), "web_password_changed", ss.User, audit.ResultSuccess, nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- helpers ---

func decodeJSON(r *http.Request, v any) error {
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		return errors.New("content type")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: s.sessionCookieName(), Value: "", Path: "/", HttpOnly: true, Secure: !s.plainCookies(), SameSite: http.SameSiteStrictMode, MaxAge: -1})
}

func itoa(n int) string { return strconv.Itoa(n) }

const closedHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Panel closed</title></head><body style="font-family:system-ui,sans-serif;display:grid;place-items:center;min-height:100vh;margin:0;background:#f5f6fa;color:#1f2430"><main style="text-align:center;padding:24px"><h1 style="font-size:20px">This panel is closed</h1><p>Ask an administrator to open it from the terminal.</p></main></body></html>`

// plainCookies: direct mode and the loopback dev server run on plain http,
// so their cookies drop Secure and the __Host- prefix.
func (s *Server) plainCookies() bool { return s.cfg.Direct || s.Dev }

// The __Host- prefix needs the Secure flag, which a browser may refuse on
// plain http; in direct mode the cookies drop both.
func (s *Server) sessionCookieName() string {
	if s.plainCookies() {
		return strings.TrimPrefix(SessionCookie, "__Host-")
	}
	return SessionCookie
}

func (s *Server) openCookieName() string {
	if s.plainCookies() {
		return strings.TrimPrefix(openCookie, "__Host-")
	}
	return openCookie
}
