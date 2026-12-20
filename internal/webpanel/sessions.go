// Package webpanel is the HTTP server of the web panel: sessions, the
// security middleware, the login API and the control socket. It calls the
// same service layer as the TUI and CLI and adds no Nginx logic of its own.
package webpanel

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"sort"
	"sync"
	"time"
)

// MaxSession is the hard cap of one login, enforced in code on top of the
// configuration check.
const MaxSession = 60 * time.Minute

const tokenBytes = 32 // 256 bits

// Session is one logged-in user. Only the hash of the token is kept.
type Session struct {
	User       string    `json:"user"`
	Role       string    `json:"role"`
	IP         string    `json:"ip"`
	Created    time.Time `json:"created"`
	Expires    time.Time `json:"expires"`
	MustChange bool      `json:"must_change_password"`
	TwoFactor  bool      `json:"-"` // the account asks for a code; shown on /auth/me

	hash string // sha256 of the token, hex
	ua   string // sha256 of the User-Agent
}

type sessions struct {
	mu     sync.Mutex
	byHash map[string]*Session
	byUser map[string]string
}

func newSessions() *sessions {
	return &sessions{byHash: map[string]*Session{}, byUser: map[string]string{}}
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func uaHash(ua string) string {
	h := sha256.Sum256([]byte(ua))
	return hex.EncodeToString(h[:])
}

// newToken returns a random token for the cookie.
func newToken() (string, error) {
	b := make([]byte, tokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// live reports whether user has a session that has not expired.
func (s *sessions) live(user string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.byUser[user]
	if !ok {
		return false
	}
	if ss := s.byHash[h]; ss != nil && now.Before(ss.Expires) {
		return true
	}
	s.dropLocked(h)
	return false
}

// create stores a session and returns its token. The caller has already
// checked that the user has no live session.
func (s *sessions) create(ss Session, token string) {
	ss.hash = hashToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byHash[ss.hash] = &ss
	s.byUser[ss.User] = ss.hash
}

// lookupResult says why a lookup failed, so the caller can audit it.
type lookupResult int

const (
	lookupOK lookupResult = iota
	lookupNone
	lookupExpired
	lookupBound // IP or User-Agent changed
)

// lookup finds the session for a token and checks expiry and binding. An
// expired or mismatched session is removed.
func (s *sessions) lookup(token, ip, ua string, now time.Time) (Session, lookupResult) {
	if token == "" {
		return Session{}, lookupNone
	}
	h := hashToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.byHash[h]
	if ss == nil {
		return Session{}, lookupNone
	}
	if !now.Before(ss.Expires) {
		out := *ss
		s.dropLocked(h)
		return out, lookupExpired
	}
	if subtle.ConstantTimeCompare([]byte(ss.ua), []byte(uaHash(ua))) != 1 || ss.IP != ip {
		out := *ss
		s.dropLocked(h)
		return out, lookupBound
	}
	return *ss, lookupOK
}

func (s *sessions) dropLocked(hash string) {
	if ss := s.byHash[hash]; ss != nil {
		delete(s.byUser, ss.User)
	}
	delete(s.byHash, hash)
}

// endToken ends the session of a token. It returns it for the audit entry.
func (s *sessions) endToken(token string) (Session, bool) {
	h := hashToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.byHash[h]
	if ss == nil {
		return Session{}, false
	}
	out := *ss
	s.dropLocked(h)
	return out, true
}

// endUser ends a user's session.
func (s *sessions) endUser(user string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.byUser[user]
	if !ok {
		return Session{}, false
	}
	out := *s.byHash[h]
	s.dropLocked(h)
	return out, true
}

// endAll ends every session and returns them.
func (s *sessions) endAll() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Session
	for _, ss := range s.byHash {
		out = append(out, *ss)
	}
	s.byHash, s.byUser = map[string]*Session{}, map[string]string{}
	return out
}

// sweep removes expired sessions and returns them.
func (s *sessions) sweep(now time.Time) []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Session
	for h, ss := range s.byHash {
		if !now.Before(ss.Expires) {
			out = append(out, *ss)
			s.dropLocked(h)
		}
	}
	return out
}

// setMustChange updates the flag of a live session.
func (s *sessions) setMustChange(token string, v bool) {
	h := hashToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	if ss := s.byHash[h]; ss != nil {
		ss.MustChange = v
	}
}

// setRole updates the role of a live session after a change of account.
func (s *sessions) setRole(token, role string) {
	h := hashToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	if ss := s.byHash[h]; ss != nil {
		ss.Role = role
	}
}

// list returns the live sessions, sorted by user.
func (s *sessions) list(now time.Time) []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Session{}
	for _, ss := range s.byHash {
		if now.Before(ss.Expires) {
			out = append(out, *ss)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].User < out[j].User })
	return out
}

// capExpiry shortens every session that would outlive end.
func (s *sessions) capExpiry(end time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ss := range s.byHash {
		if ss.Expires.After(end) {
			ss.Expires = end
		}
	}
}

// alive reports whether the token still names a session that has not
// expired. It does not remove anything; lookup does that on the next request.
func (s *sessions) alive(token string, now time.Time) bool {
	if token == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.byHash[hashToken(token)]
	return ss != nil && now.Before(ss.Expires)
}
