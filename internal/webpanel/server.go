package webpanel

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/lab"
	"github.com/mrmmg/gonix/internal/update"
	"github.com/mrmmg/gonix/internal/webauth"
)

// Cookie and header names.
const (
	SessionCookie = "__Host-gonix_session"
	openCookie    = "__Host-gonix_open"
	CSRFHeader    = "X-GoNix-Request"

	openTokenLife = 5 * time.Minute
)

// Server holds the panel's state: whether the window is open, the sessions
// and the counters. It does not own a listener; Run does.
type Server struct {
	cfg   config.WebConfig
	store *webauth.Store // opened read-only
	log   *audit.Logger
	now   func() time.Time

	// Dev relaxes the Host and Origin checks for a loopback dev server.
	Dev bool
	// network is "unix" or "tcp": a Unix socket peer is always the proxy.
	network string

	sess    *sessions
	ipLim   *limiter
	userLim *limiter

	mu         sync.Mutex
	open       bool
	windowEnd  time.Time
	tokenHash  string // single-use open link, hashed
	tokenUntil time.Time
	openCookie map[string]time.Time // hashed cookie -> expiry
	shutdownCh chan struct{}
	shutOnce   sync.Once

	allow, trusted []netip.Prefix

	// be is the data behind the API; nil leaves only the session routes.
	be *Backend

	// Version is the running GoNix version, shown on the Updates screen.
	Version string
	// newLab and updateClient are replaced by tests.
	refreshAt    time.Time
	newLab       func() *lab.Lab
	updateClient func() *update.Client
}

// New creates a Server. store should be opened ReadOnly.
func New(cfg config.WebConfig, store *webauth.Store, log *audit.Logger) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	network, _, err := config.ParseWebListen(cfg.Listen)
	if err != nil {
		return nil, err
	}
	allow, _ := config.ParsePrefixes(cfg.Allow)
	if len(allow) == 0 {
		allow = defaultAllow()
	}
	trusted, _ := config.ParsePrefixes(cfg.TrustedProxies)
	if len(trusted) == 0 {
		trusted, _ = config.ParsePrefixes([]string{"127.0.0.0/8", "::1"})
	}
	s := &Server{
		cfg: cfg, store: store, log: log, now: time.Now, network: network,
		sess: newSessions(), ipLim: newLimiter(), userLim: newLimiter(),
		openCookie: map[string]time.Time{}, shutdownCh: make(chan struct{}),
		allow: allow, trusted: trusted, newLab: lab.New, updateClient: update.NewClient,
	}
	if cfg.AlwaysOn {
		s.open = true
	}
	return s, nil
}

func defaultAllow() []netip.Prefix {
	p, _ := config.ParsePrefixes([]string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"})
	return p
}

// SetClock replaces the clock (tests).
func (s *Server) SetClock(now func() time.Time) { s.now = now }

// Shutdown returns a channel that closes when the server should exit: the
// control socket asked it to stop or close, or the login window ended.
func (s *Server) Shutdown() <-chan struct{} { return s.shutdownCh }

// stop makes Run return. Nothing listens outside a login window.
func (s *Server) stop() { s.shutOnce.Do(func() { close(s.shutdownCh) }) }

func (s *Server) auditEvent(ctx context.Context, action, target string, res audit.Result, err error) {
	if s.log == nil {
		return
	}
	e := audit.NewEntry(ctx, action, target, res, err)
	e.Actor = "web"
	_ = s.log.Log(e)
}

func (s *Server) whoCtx(ss Session) context.Context {
	return audit.WithWho(context.Background(), audit.Who{Panel: ss.User, Role: ss.Role, IP: ss.IP})
}

// Status is what `gonix web status` shows.
type Status struct {
	State    string    `json:"state"` // closed or open
	Until    time.Time `json:"until,omitempty"`
	AlwaysOn bool      `json:"always_on"`
	Listen   string    `json:"listen"`
	Hostname string    `json:"hostname"`
	Sessions []Session `json:"sessions"`
}

// Status reports the current state.
func (s *Server) Status() Status {
	s.mu.Lock()
	open, end := s.open, s.windowEnd
	s.mu.Unlock()
	st := Status{State: "closed", AlwaysOn: s.cfg.AlwaysOn, Listen: s.cfg.Listen, Hostname: s.cfg.Hostname, Sessions: s.sess.list(s.now())}
	if open {
		st.State = "open"
		if !s.cfg.AlwaysOn {
			st.Until = end
		}
	}
	return st
}

// OpenResult is what `gonix web open` prints.
type OpenResult struct {
	Until time.Time `json:"until"`
	// Token is the single-use link secret, set only when
	// web.require_open_token is on. It is shown once.
	Token string `json:"token,omitempty"`
}

// Open starts (or restarts) the login window. d == 0 uses web.window.
func (s *Server) Open(d time.Duration) (OpenResult, error) {
	if d == 0 {
		d = s.cfg.Window
	}
	if d > config.WebMaxDuration {
		return OpenResult{}, fmt.Errorf("the window is capped at %d minutes", int(config.WebMaxDuration.Minutes()))
	}
	if d < config.WebMinDuration {
		return OpenResult{}, errors.New("the window must be at least 1 minute")
	}
	now := s.now()
	res := OpenResult{Until: now.Add(d)}
	s.mu.Lock()
	s.open, s.windowEnd = true, res.Until
	if s.cfg.RequireOpenToken {
		tok, err := newToken()
		if err != nil {
			s.mu.Unlock()
			return OpenResult{}, err
		}
		s.tokenHash, s.tokenUntil, res.Token = hashToken(tok), now.Add(openTokenLife), tok
		s.openCookie = map[string]time.Time{}
	}
	s.mu.Unlock()
	// A shorter window must not leave a session outliving it.
	s.sess.capExpiry(res.Until)
	s.auditEvent(context.Background(), "web_panel_opened", "until "+res.Until.Format("15:04:05"), audit.ResultSuccess, nil)
	return res, nil
}

// Close stops accepting logins and ends every session.
func (s *Server) Close(reason string) {
	s.mu.Lock()
	was := s.open
	s.open, s.tokenHash = false, ""
	s.openCookie = map[string]time.Time{}
	s.mu.Unlock()
	ended := s.sess.endAll()
	for _, ss := range ended {
		s.auditEvent(s.whoCtx(ss), "web_session_ended", ss.User+": "+reason, audit.ResultSuccess, nil)
	}
	if was {
		s.auditEvent(context.Background(), "web_panel_closed", reason, audit.ResultSuccess, nil)
	}
}

// Kill ends one user's session.
func (s *Server) Kill(user string) bool {
	ss, ok := s.sess.endUser(user)
	if ok {
		s.auditEvent(s.whoCtx(ss), "web_session_ended", user+": killed from the terminal", audit.ResultSuccess, nil)
	}
	return ok
}

// Tick closes an expired window and removes expired sessions. Run calls it
// every second.
func (s *Server) Tick() {
	now := s.now()
	s.mu.Lock()
	over := s.open && !s.cfg.AlwaysOn && !now.Before(s.windowEnd)
	s.mu.Unlock()
	if over {
		s.Close("the window ended")
		s.stop()
		return
	}
	for _, ss := range s.sess.sweep(now) {
		s.auditEvent(s.whoCtx(ss), "web_session_expired", ss.User, audit.ResultSuccess, nil)
	}
}

func (s *Server) isOpen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open
}

// burnOpenToken reports whether tok is the live single-use token, and burns
// it either way once it matches.
func (s *Server) burnOpenToken(tok string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tokenHash == "" || !s.now().Before(s.tokenUntil) {
		return false
	}
	ok := subtle.ConstantTimeCompare([]byte(hashToken(tok)), []byte(s.tokenHash)) == 1
	if ok {
		s.tokenHash = ""
	}
	return ok
}

// grantOpenCookie remembers a browser that presented the token.
func (s *Server) grantOpenCookie() (string, error) {
	c, err := newToken()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.openCookie[hashToken(c)] = s.now().Add(s.cfg.Window)
	s.mu.Unlock()
	return c, nil
}

func (s *Server) hasOpenCookie(c string) bool {
	if c == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.openCookie[hashToken(c)]
	return ok && s.now().Before(exp)
}

// needsOpenToken is true when a browser must come through the single-use link.
func (s *Server) needsOpenToken() bool { return s.cfg.RequireOpenToken }

// sessionLifetime is the absolute lifetime of a new login: the configured
// session, never past the window and never past the hard cap.
func (s *Server) sessionLifetime() time.Time {
	d := s.cfg.Session
	if d > MaxSession {
		d = MaxSession
	}
	end := s.now().Add(d)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.cfg.AlwaysOn && s.windowEnd.Before(end) {
		end = s.windowEnd
	}
	return end
}

// clientIP works out the real client address. A Unix socket peer is the
// proxy by definition; a TCP peer is believed only when it is a trusted
// proxy. X-Forwarded-For is read from the right, where the proxy wrote it.
func (s *Server) clientIP(peer string, xff string) (netip.Addr, bool) {
	trusted := s.network == "unix"
	var peerAddr netip.Addr
	if !trusted {
		host, _, err := net.SplitHostPort(peer)
		if err != nil {
			return netip.Addr{}, false
		}
		a, err := netip.ParseAddr(host)
		if err != nil {
			return netip.Addr{}, false
		}
		peerAddr = a.Unmap()
		for _, p := range s.trusted {
			if p.Contains(peerAddr) {
				trusted = true
			}
		}
		if !trusted {
			return peerAddr, true
		}
	}
	parts := strings.Split(xff, ",")
	last := strings.TrimSpace(parts[len(parts)-1])
	if a, err := netip.ParseAddr(last); err == nil && last != "" {
		return a.Unmap(), true
	}
	if s.network == "tcp" {
		return peerAddr, true
	}
	return netip.Addr{}, false // a proxy that sent no client address
}

func (s *Server) allowed(a netip.Addr) bool {
	for _, p := range s.allow {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
