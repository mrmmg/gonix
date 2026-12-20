package webauth

import "errors"

// ErrBadCredentials is the only error a login gives for a wrong username,
// password or code, so the answer never says which one was wrong.
var ErrBadCredentials = errors.New("invalid username, password or code")

// dummyHash is checked when the user does not exist, so an unknown name
// takes as long as a wrong password.
var dummyHash, _ = HashPassword("not-a-real-password")

// ErrCodeRequired means the username and password are right and the account
// has two-factor on, but no code was sent. The panel then asks for one.
var ErrCodeRequired = errors.New("a code from the authenticator app is required")

// Session is what a successful login yields.
type Session struct {
	Info Info
}

// checkSecondFactor accepts a TOTP code (never reused) or a recovery code
// (removed once used). It updates u in place; the caller saves. An account
// with two-factor off needs no code.
func (s *Store) checkSecondFactor(u *User, code string) error {
	if u.TOTPSecret == "" {
		return nil
	}
	if code == "" {
		return ErrBadCredentials
	}
	if looksLikeRecoveryCode(code) {
		rest, ok := UseRecoveryCode(u.RecoveryCodes, code)
		if !ok {
			return ErrBadCredentials
		}
		u.RecoveryCodes = rest
		return nil
	}
	key, err := s.Key()
	if err != nil {
		return ErrBadCredentials
	}
	secret, err := Decrypt(key, u.TOTPSecret)
	if err != nil {
		return ErrBadCredentials
	}
	step, ok := VerifyTOTP(secret, code, s.Now(), u.TOTPLastStep)
	if !ok {
		return ErrBadCredentials
	}
	u.TOTPLastStep = step
	return nil
}

// Authenticate checks username, password and, when the account has two-factor
// on, a TOTP or recovery code. With the right password and no code it returns
// ErrCodeRequired. On
// success it records the used code (so it cannot be replayed) and the login
// time. Every other failure is ErrBadCredentials. A disabled user fails the same
// way, after the same work.
func (s *Store) Authenticate(username, password, code, ip string) (Session, error) {
	var out Session
	err := s.mutateSelf(username, func(u *User) error {
		okPass := CheckPassword(password, u.PasswordHash)
		if !okPass || !u.Enabled {
			return ErrBadCredentials
		}
		if u.TOTPSecret != "" && code == "" {
			return ErrCodeRequired
		}
		if err := s.checkSecondFactor(u, code); err != nil {
			return err
		}
		u.LastLoginAt, u.LastLoginIP = s.Now().UTC(), ip
		out = Session{Info: u.info()}
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	return out, nil
}

// mutateSelf changes one user's own login state. The panel opens the store
// ReadOnly, which blocks every account-management method; this path is the
// exception because a login must record the replay guard and a user may
// change their own password. It refuses any change to the username, role,
// enabled flag or TOTP secret, and to every other user. An unknown user
// costs the same time as a wrong password.
func (s *Store) mutateSelf(name string, f func(u *User) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	users, err := s.load()
	if err != nil {
		return err
	}
	i := find(users, name)
	if i < 0 {
		CheckPassword("x", dummyHash)
		return ErrBadCredentials
	}
	before := users[i]
	if err := f(&users[i]); err != nil {
		return err
	}
	u := users[i]
	if u.Username != before.Username || u.Role != before.Role || u.Enabled != before.Enabled || u.TOTPSecret != before.TOTPSecret {
		return errors.New("internal error: a self-service change touched a protected field")
	}
	return s.write(users)
}
