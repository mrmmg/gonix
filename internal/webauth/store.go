// Package webauth holds the web panel's accounts: the users file, password
// hashing, TOTP, recovery codes and the key that encrypts TOTP secrets.
// There is no HTTP in this package; the CLI, the TUI and the panel all call it.
package webauth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Default locations. Directory is 0700, files are 0600, owner root.
const (
	DefaultDir  = "/etc/gonix/web"
	usersFile   = "users.yaml"
	keyFile     = "secret.key"
	dirMode     = 0o700
	fileMode    = 0o600
	MinPassword = 12
)

// Roles.
const (
	RoleAdmin  = "admin"
	RoleViewer = "viewer"
)

var (
	ErrNotFound     = errors.New("no such user")
	ErrExists       = errors.New("that user already exists")
	ErrLastAdmin    = errors.New("this is the last enabled admin; at least one must remain")
	ErrBadUsername  = errors.New("a username is 3 to 32 characters: lowercase letters, digits, '.', '_' and '-'")
	ErrBadRole      = errors.New("the role must be admin or viewer")
	ErrWeakPassword = fmt.Errorf("the password must be at least %d characters", MinPassword)
	ErrLooseMode    = errors.New("refusing to use a file or directory that other users can access")
	ErrNoKey        = errors.New("the encryption key is missing; run 'gonix web enable' or reset two-factor for every user that has it")
	usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)
)

// User is one account. Secrets are never exposed outside this package except
// through the functions that need them.
type User struct {
	Username           string    `yaml:"username"`
	Role               string    `yaml:"role"`
	Enabled            bool      `yaml:"enabled"`
	PasswordHash       string    `yaml:"password_hash"`
	TOTPSecret         string    `yaml:"totp_secret"` // enc:v1:...
	TOTPLastStep       int64     `yaml:"totp_last_step"`
	RecoveryCodes      []string  `yaml:"recovery_codes"`
	MustChangePassword bool      `yaml:"must_change_password"`
	PasswordChangedAt  time.Time `yaml:"password_changed_at"`
	CreatedAt          time.Time `yaml:"created_at"`
	LastLoginAt        time.Time `yaml:"last_login_at,omitempty"`
	LastLoginIP        string    `yaml:"last_login_ip,omitempty"`
}

// Info is what may be shown: a User without any secret.
type Info struct {
	Username           string    `json:"username"`
	Role               string    `json:"role"`
	Enabled            bool      `json:"enabled"`
	TwoFactor          bool      `json:"two_factor"`
	RecoveryCodesLeft  int       `json:"recovery_codes_left"`
	MustChangePassword bool      `json:"must_change_password"`
	CreatedAt          time.Time `json:"created_at"`
	LastLoginAt        time.Time `json:"last_login_at,omitempty"`
	LastLoginIP        string    `json:"last_login_ip,omitempty"`
}

func (u User) info() Info {
	return Info{u.Username, u.Role, u.Enabled, u.TOTPSecret != "", len(u.RecoveryCodes),
		u.MustChangePassword, u.CreatedAt, u.LastLoginAt, u.LastLoginIP}
}

type fileData struct {
	Users []User `yaml:"users"`
}

// Store reads and writes the users file. Writers (the CLI and TUI, as root)
// use Open; the panel opens it with ReadOnly and cannot change anything.
type Store struct {
	Dir      string
	ReadOnly bool
	// Now is replaceable in tests.
	Now func() time.Time

	mu sync.Mutex
}

// Open returns a Store for dir (DefaultDir when empty).
func Open(dir string, readOnly bool) *Store {
	if dir == "" {
		dir = DefaultDir
	}
	return &Store{Dir: dir, ReadOnly: readOnly, Now: time.Now}
}

func (s *Store) usersPath() string { return filepath.Join(s.Dir, usersFile) }
func (s *Store) keyPath() string   { return filepath.Join(s.Dir, keyFile) }

// ValidateUsername checks the name rules.
func ValidateUsername(name string) error {
	if !usernamePattern.MatchString(name) {
		return ErrBadUsername
	}
	return nil
}

// ValidateRole checks the role name.
func ValidateRole(role string) error {
	if role != RoleAdmin && role != RoleViewer {
		return ErrBadRole
	}
	return nil
}

// ValidatePassword enforces the minimum length.
func ValidatePassword(p string) error {
	if len([]rune(p)) < MinPassword {
		return ErrWeakPassword
	}
	return nil
}

// checkMode refuses a directory or file that group or others can reach.
func checkMode(path string, dir bool) error {
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if fi.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%w: %s has mode %04o (needs %04o)", ErrLooseMode, path, fi.Mode().Perm(), map[bool]os.FileMode{true: dirMode, false: fileMode}[dir])
	}
	return nil
}

// ensureDir creates the directory with mode 0700 and checks it.
func (s *Store) ensureDir() error {
	if err := os.MkdirAll(s.Dir, dirMode); err != nil {
		return err
	}
	return checkMode(s.Dir, true)
}

// load reads the file. A missing file is an empty list.
func (s *Store) load() ([]User, error) {
	if _, err := os.Stat(s.Dir); err == nil {
		if err := checkMode(s.Dir, true); err != nil {
			return nil, err
		}
	}
	if _, err := os.Stat(s.usersPath()); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err := checkMode(s.usersPath(), false); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(s.usersPath())
	if err != nil {
		return nil, err
	}
	var fd fileData
	if err := yaml.Unmarshal(data, &fd); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", s.usersPath(), err)
	}
	return fd.Users, nil
}

// save writes the file atomically: temp file, fsync, rename, fsync of the
// directory. A crash leaves either the old file or the new one.
func (s *Store) save(users []User) error {
	if s.ReadOnly {
		return errors.New("the users file is read-only here")
	}
	return s.write(users)
}

// write is save without the ReadOnly check; only mutateSelf calls it.
func (s *Store) write(users []User) error {
	if err := s.ensureDir(); err != nil {
		return err
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Username < users[j].Username })
	data, err := yaml.Marshal(fileData{Users: users})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.Dir, ".users-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	cleanup := func() { tmp.Close(); os.Remove(name) }
	if err := tmp.Chmod(fileMode); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, s.usersPath()); err != nil {
		os.Remove(name)
		return err
	}
	if d, err := os.Open(s.Dir); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

// Key returns the AES key, or ErrNoKey when the file does not exist.
func (s *Store) Key() ([]byte, error) {
	if err := checkMode(s.Dir, true); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNoKey
		}
		return nil, err
	}
	if _, err := os.Stat(s.keyPath()); errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoKey
	}
	if err := checkMode(s.keyPath(), false); err != nil {
		return nil, err
	}
	k, err := os.ReadFile(s.keyPath())
	if err != nil {
		return nil, err
	}
	if len(k) != 32 {
		return nil, fmt.Errorf("%s must hold exactly 32 bytes", s.keyPath())
	}
	return k, nil
}

// EnsureKey creates secret.key (32 random bytes, 0600) when it is missing.
func (s *Store) EnsureKey() error {
	if s.ReadOnly {
		return errors.New("the users file is read-only here")
	}
	if err := s.ensureDir(); err != nil {
		return err
	}
	if _, err := s.Key(); err == nil {
		return nil
	} else if !errors.Is(err, ErrNoKey) {
		return err
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return err
	}
	f, err := os.OpenFile(s.keyPath(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(k); err != nil {
		return err
	}
	return f.Sync()
}

// List returns every user without secrets.
func (s *Store) List() ([]Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	users, err := s.load()
	if err != nil {
		return nil, err
	}
	out := []Info{}
	for _, u := range users {
		out = append(out, u.info())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Username < out[j].Username })
	return out, nil
}

// Get returns one user without secrets.
func (s *Store) Get(name string) (Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	users, err := s.load()
	if err != nil {
		return Info{}, err
	}
	for _, u := range users {
		if u.Username == name {
			return u.info(), nil
		}
	}
	return Info{}, ErrNotFound
}

// HasEnabledAdmin reports whether at least one enabled admin exists.
func (s *Store) HasEnabledAdmin() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	users, err := s.load()
	return countEnabledAdmins(users) > 0, err
}

func countEnabledAdmins(users []User) int {
	n := 0
	for _, u := range users {
		if u.Role == RoleAdmin && u.Enabled {
			n++
		}
	}
	return n
}

func find(users []User, name string) int {
	for i, u := range users {
		if u.Username == name {
			return i
		}
	}
	return -1
}

// mutate loads, lets f change the list, refuses a result with no enabled
// admin when there was one before (the last-admin rule), then saves.
func (s *Store) mutate(f func(users []User) ([]User, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	users, err := s.load()
	if err != nil {
		return err
	}
	had := countEnabledAdmins(users) > 0
	users, err = f(users)
	if err != nil {
		return err
	}
	if had && countEnabledAdmins(users) == 0 {
		return ErrLastAdmin
	}
	return s.save(users)
}

// Enrollment is what a new or reset account shows once and never again.
type Enrollment struct {
	Username      string   `json:"username"`
	TOTPSecret    string   `json:"totp_secret,omitempty"`
	OTPAuthURI    string   `json:"otpauth_uri,omitempty"`
	RecoveryCodes []string `json:"recovery_codes,omitempty"`
}

const issuer = "GoNix"

// Add creates a user with a password. With twoFactor it also makes a fresh
// TOTP secret and recovery codes; without it the password alone signs in,
// and two-factor can be turned on later with ResetTwoFactor.
func (s *Store) Add(name, role, password string, twoFactor bool) (Enrollment, error) {
	if err := ValidateUsername(name); err != nil {
		return Enrollment{}, err
	}
	if err := ValidateRole(role); err != nil {
		return Enrollment{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return Enrollment{}, err
	}
	if !s.ReadOnly {
		if err := s.EnsureKey(); err != nil {
			return Enrollment{}, err
		}
	}
	hash, err := HashPassword(password)
	if err != nil {
		return Enrollment{}, err
	}
	enr, u := Enrollment{Username: name}, User{}
	if twoFactor {
		if enr, u, err = s.newSecondFactor(name); err != nil {
			return Enrollment{}, err
		}
	}
	now := s.Now().UTC()
	u.Username, u.Role, u.Enabled, u.PasswordHash = name, role, true, hash
	u.PasswordChangedAt, u.CreatedAt = now, now
	err = s.mutate(func(users []User) ([]User, error) {
		if find(users, name) >= 0 {
			return nil, ErrExists
		}
		return append(users, u), nil
	})
	if err != nil {
		return Enrollment{}, err
	}
	return enr, nil
}

// newSecondFactor makes a TOTP secret (encrypted) and recovery codes.
func (s *Store) newSecondFactor(name string) (Enrollment, User, error) {
	key, err := s.Key()
	if err != nil {
		return Enrollment{}, User{}, err
	}
	secret, err := NewTOTPSecret()
	if err != nil {
		return Enrollment{}, User{}, err
	}
	enc, err := Encrypt(key, secret)
	if err != nil {
		return Enrollment{}, User{}, err
	}
	plain, hashes, err := NewRecoveryCodes()
	if err != nil {
		return Enrollment{}, User{}, err
	}
	return Enrollment{Username: name, TOTPSecret: secret, OTPAuthURI: OTPAuthURI(issuer, name, secret), RecoveryCodes: plain},
		User{TOTPSecret: enc, RecoveryCodes: hashes}, nil
}

// Remove deletes a user.
func (s *Store) Remove(name string) error {
	return s.mutate(func(users []User) ([]User, error) {
		i := find(users, name)
		if i < 0 {
			return nil, ErrNotFound
		}
		return append(users[:i:i], users[i+1:]...), nil
	})
}

// SetEnabled enables or disables a user.
func (s *Store) SetEnabled(name string, enabled bool) error {
	return s.mutate(func(users []User) ([]User, error) {
		i := find(users, name)
		if i < 0 {
			return nil, ErrNotFound
		}
		users[i].Enabled = enabled
		return users, nil
	})
}

// SetRole changes a user's role.
func (s *Store) SetRole(name, role string) error {
	if err := ValidateRole(role); err != nil {
		return err
	}
	return s.mutate(func(users []User) ([]User, error) {
		i := find(users, name)
		if i < 0 {
			return nil, ErrNotFound
		}
		users[i].Role = role
		return users, nil
	})
}

// ResetPassword sets a new password and forces a change at the next login.
func (s *Store) ResetPassword(name, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.mutate(func(users []User) ([]User, error) {
		i := find(users, name)
		if i < 0 {
			return nil, ErrNotFound
		}
		users[i].PasswordHash, users[i].MustChangePassword = hash, true
		users[i].PasswordChangedAt = s.Now().UTC()
		return users, nil
	})
}

// ChangeOwnPassword is the self-service change: it needs the current
// password and, when two-factor is on, a valid TOTP or recovery code, and clears must_change_password.
// It works on a ReadOnly store.
func (s *Store) ChangeOwnPassword(name, current, code, next string) error {
	if err := ValidatePassword(next); err != nil {
		return err
	}
	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	return s.mutateSelf(name, func(u *User) error {
		if !u.Enabled || !CheckPassword(current, u.PasswordHash) {
			return ErrBadCredentials
		}
		if err := s.checkSecondFactor(u, code); err != nil {
			return err
		}
		u.PasswordHash, u.MustChangePassword = hash, false
		u.PasswordChangedAt = s.Now().UTC()
		return nil
	})
}

// ResetTwoFactor makes a new TOTP secret and recovery codes. For an account
// without two-factor it turns it on.
func (s *Store) ResetTwoFactor(name string) (Enrollment, error) {
	if !s.ReadOnly {
		if err := s.EnsureKey(); err != nil {
			return Enrollment{}, err
		}
	}
	enr, nu, err := s.newSecondFactor(name)
	if err != nil {
		return Enrollment{}, err
	}
	err = s.mutate(func(users []User) ([]User, error) {
		i := find(users, name)
		if i < 0 {
			return nil, ErrNotFound
		}
		users[i].TOTPSecret, users[i].TOTPLastStep, users[i].RecoveryCodes = nu.TOTPSecret, 0, nu.RecoveryCodes
		return users, nil
	})
	return enr, err
}

// ErrNoTwoFactor is returned for a two-factor action on an account that has
// two-factor off.
var ErrNoTwoFactor = errors.New("two-factor login is off for this account; turn it on first")

// DisableTwoFactor removes the TOTP secret and the recovery codes, so the
// password alone signs in.
func (s *Store) DisableTwoFactor(name string) error {
	return s.mutate(func(users []User) ([]User, error) {
		i := find(users, name)
		if i < 0 {
			return nil, ErrNotFound
		}
		if users[i].TOTPSecret == "" {
			return nil, ErrNoTwoFactor
		}
		users[i].TOTPSecret, users[i].TOTPLastStep, users[i].RecoveryCodes = "", 0, nil
		return users, nil
	})
}

// NewRecovery regenerates the recovery codes only.
func (s *Store) NewRecovery(name string) ([]string, error) {
	plain, hashes, err := NewRecoveryCodes()
	if err != nil {
		return nil, err
	}
	err = s.mutate(func(users []User) ([]User, error) {
		i := find(users, name)
		if i < 0 {
			return nil, ErrNotFound
		}
		if users[i].TOTPSecret == "" {
			return nil, ErrNoTwoFactor
		}
		users[i].RecoveryCodes = hashes
		return users, nil
	})
	return plain, err
}

// IsSecretPath reports whether path is, or lies under, the directory that
// holds the accounts and the key (or is one of those files by name). Export,
// history and backups use it as a second line of defence: they never look
// there, and must refuse to copy anything that matches.
func IsSecretPath(path string) bool {
	clean := filepath.Clean(path)
	switch filepath.Base(clean) {
	case usersFile, keyFile:
		return true
	}
	for _, dir := range []string{DefaultDir} {
		if clean == dir || strings.HasPrefix(clean, dir+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
