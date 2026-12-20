package webauth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const goodPass = "correct-horse-battery"

func newStore(t *testing.T) *Store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "web")
	return Open(dir, false)
}

func addAdmin(t *testing.T, s *Store, name string) Enrollment {
	t.Helper()
	enr, err := s.Add(name, RoleAdmin, goodPass, true)
	if err != nil {
		t.Fatalf("Add %s: %v", name, err)
	}
	return enr
}

func codeNow(t *testing.T, s *Store, enr Enrollment) string {
	t.Helper()
	c, err := CodeAt(enr.TOTPSecret, s.Now())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTOTPRFC6238Vector(t *testing.T) {
	// RFC 6238 appendix B, SHA1, secret "12345678901234567890", T=59 -> 94287082 (8 digits); 6 digits: 287082.
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	got, err := CodeAt(secret, time.Unix(59, 0))
	if err != nil || got != "287082" {
		t.Fatalf("code = %q, %v; want 287082", got, err)
	}
}

func TestTOTPWindowAndReplay(t *testing.T) {
	secret, _ := NewTOTPSecret()
	now := time.Unix(1_700_000_000, 0)
	cur, _ := CodeAt(secret, now)
	prev, _ := CodeAt(secret, now.Add(-30*time.Second))
	far, _ := CodeAt(secret, now.Add(-120*time.Second))

	if _, ok := VerifyTOTP(secret, prev, now, 0); !ok {
		t.Fatal("previous step should be accepted")
	}
	if _, ok := VerifyTOTP(secret, far, now, 0); ok {
		t.Fatal("a code 4 steps old must be refused")
	}
	step, ok := VerifyTOTP(secret, cur, now, 0)
	if !ok {
		t.Fatal("current code refused")
	}
	if _, ok := VerifyTOTP(secret, cur, now, step); ok {
		t.Fatal("a replayed code must be refused")
	}
	if _, ok := VerifyTOTP(secret, prev, now, step); ok {
		t.Fatal("an older step than the last used one must be refused")
	}
	if _, ok := VerifyTOTP(secret, "12345", now, 0); ok {
		t.Fatal("a short code must be refused")
	}
}

func TestPasswordHashing(t *testing.T) {
	h, err := HashPassword("hunter2hunter2")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=2$") || strings.Contains(h, "hunter2") {
		t.Fatalf("hash = %s", h)
	}
	h2, _ := HashPassword("hunter2hunter2")
	if h == h2 {
		t.Fatal("two hashes of one password must use different salts")
	}
	if !CheckPassword("hunter2hunter2", h) || CheckPassword("hunter2hunter3", h) {
		t.Fatal("check failed")
	}
	for _, bad := range []string{"", "plain", "$argon2id$v=19$m=1,t=1,p=1$x", "$argon2id$v=19$m=4194304,t=3,p=2$AAAA$AAAA", "$bcrypt$x$y$z$w$q"} {
		if CheckPassword("x", bad) {
			t.Fatalf("malformed hash %q matched", bad)
		}
	}
}

func TestEncryptionWrongKeyAndTamper(t *testing.T) {
	key := make([]byte, 32)
	key[0] = 1
	other := make([]byte, 32)
	enc, err := Encrypt(key, "JBSWY3DPEHPK3PXP")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(enc, "JBSWY3DP") || !strings.HasPrefix(enc, "enc:v1:") {
		t.Fatalf("enc = %s", enc)
	}
	if got, err := Decrypt(key, enc); err != nil || got != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("round trip: %q %v", got, err)
	}
	if _, err := Decrypt(other, enc); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("wrong key: %v", err)
	}
	tampered := enc[:len(enc)-2] + map[bool]string{true: "AA", false: "BB"}[!strings.HasSuffix(enc, "AA")]
	if _, err := Decrypt(key, tampered); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("tampered: %v", err)
	}
	if _, err := Decrypt(key, "plain"); !errors.Is(err, ErrDecrypt) {
		t.Fatal("unprefixed data must fail")
	}
	if _, err := Encrypt(key[:16], "x"); err == nil {
		t.Fatal("a short key must be refused")
	}
}

func TestUsernameValidation(t *testing.T) {
	for _, ok := range []string{"abc", "mehdi", "a.b_c-d", strings.Repeat("a", 32)} {
		if ValidateUsername(ok) != nil {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "ab", "Admin", "a b", "a/b", "../x", strings.Repeat("a", 33), "ünï", "a\nb"} {
		if ValidateUsername(bad) == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestFilesAndModes(t *testing.T) {
	s := newStore(t)
	addAdmin(t, s, "alice")
	for path, want := range map[string]os.FileMode{s.Dir: 0o700, s.usersPath(): 0o600, s.keyPath(): 0o600} {
		fi, err := os.Stat(path)
		if err != nil || fi.Mode().Perm() != want {
			t.Fatalf("%s: %v %v, want %o", path, fi, err, want)
		}
	}
	entries, _ := os.ReadDir(s.Dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
}

func TestLooseModeIsRefused(t *testing.T) {
	s := newStore(t)
	addAdmin(t, s, "alice")

	os.Chmod(s.usersPath(), 0o644)
	if _, err := s.List(); !errors.Is(err, ErrLooseMode) {
		t.Fatalf("loose users.yaml: %v", err)
	}
	os.Chmod(s.usersPath(), 0o600)

	os.Chmod(s.keyPath(), 0o640)
	if _, err := s.Key(); !errors.Is(err, ErrLooseMode) {
		t.Fatalf("loose key: %v", err)
	}
	os.Chmod(s.keyPath(), 0o600)

	os.Chmod(s.Dir, 0o755)
	if _, err := s.List(); !errors.Is(err, ErrLooseMode) {
		t.Fatalf("loose dir: %v", err)
	}
	if _, err := s.Authenticate("alice", goodPass, "000000", ""); !errors.Is(err, ErrLooseMode) {
		t.Fatalf("login must not work from a loose directory: %v", err)
	}
}

func TestMissingOrWrongKey(t *testing.T) {
	s := newStore(t)
	enr := addAdmin(t, s, "alice")

	// wrong key: a different 32-byte key in place of the real one
	good, _ := os.ReadFile(s.keyPath())
	bad := make([]byte, 32)
	os.WriteFile(s.keyPath(), bad, 0o600)
	if _, err := s.Authenticate("alice", goodPass, codeNow(t, s, enr), "1.1.1.1"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("wrong key: %v", err)
	}
	// missing key
	os.Remove(s.keyPath())
	if _, err := s.Authenticate("alice", goodPass, codeNow(t, s, enr), "1.1.1.1"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("missing key: %v", err)
	}
	if _, err := s.Key(); !errors.Is(err, ErrNoKey) {
		t.Fatalf("Key() = %v", err)
	}
	// restoring the key makes login work again
	os.WriteFile(s.keyPath(), good, 0o600)
	if _, err := s.Authenticate("alice", goodPass, codeNow(t, s, enr), "1.1.1.1"); err != nil {
		t.Fatalf("restored key: %v", err)
	}
}

func TestLoginAndReplay(t *testing.T) {
	s := newStore(t)
	enr := addAdmin(t, s, "alice")
	code := codeNow(t, s, enr)

	sess, err := s.Authenticate("alice", goodPass, code, "10.0.0.2")
	if err != nil || sess.Info.Username != "alice" || sess.Info.Role != RoleAdmin {
		t.Fatalf("login: %+v %v", sess, err)
	}
	if _, err := s.Authenticate("alice", goodPass, code, "10.0.0.2"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("replayed code accepted: %v", err)
	}
	info, _ := s.Get("alice")
	if info.LastLoginIP != "10.0.0.2" || info.LastLoginAt.IsZero() {
		t.Fatalf("last login not recorded: %+v", info)
	}
}

func TestAllLoginFailuresLookTheSame(t *testing.T) {
	s := newStore(t)
	enr := addAdmin(t, s, "alice")
	s.Add("viewer1", RoleViewer, goodPass, true)
	s.SetEnabled("viewer1", false)
	code := codeNow(t, s, enr)

	cases := map[string][3]string{
		"unknown user":   {"nobody", goodPass, code},
		"wrong password": {"alice", "wrong-password-x", code},
		"wrong code":     {"alice", goodPass, "000000"},
		"empty":          {"", "", ""},
		"disabled user":  {"viewer1", goodPass, code},
	}
	for name, c := range cases {
		_, err := s.Authenticate(c[0], c[1], c[2], "1.1.1.1")
		if err != ErrBadCredentials {
			t.Errorf("%s: err = %v, want exactly ErrBadCredentials", name, err)
		}
	}
	// none of the failures may have burned the real code
	if _, err := s.Authenticate("alice", goodPass, code, "1.1.1.1"); err != nil {
		t.Fatalf("real login after failures: %v", err)
	}
}

func TestRecoveryCodeIsSingleUse(t *testing.T) {
	s := newStore(t)
	enr := addAdmin(t, s, "alice")
	if len(enr.RecoveryCodes) != 10 {
		t.Fatalf("want 10 codes, got %d", len(enr.RecoveryCodes))
	}
	rc := enr.RecoveryCodes[3]
	if _, err := s.Authenticate("alice", goodPass, strings.ToUpper(rc), "1.1.1.1"); err != nil {
		t.Fatalf("recovery login: %v", err)
	}
	if _, err := s.Authenticate("alice", goodPass, rc, "1.1.1.1"); !errors.Is(err, ErrBadCredentials) {
		t.Fatal("a used recovery code must not work twice")
	}
	if info, _ := s.Get("alice"); info.RecoveryCodesLeft != 9 {
		t.Fatalf("codes left = %d", info.RecoveryCodesLeft)
	}
}

func TestLastAdminProtection(t *testing.T) {
	s := newStore(t)
	addAdmin(t, s, "alice")
	s.Add("bob", RoleViewer, goodPass, true)

	for name, f := range map[string]func() error{
		"remove":  func() error { return s.Remove("alice") },
		"disable": func() error { return s.SetEnabled("alice", false) },
		"demote":  func() error { return s.SetRole("alice", RoleViewer) },
	} {
		if err := f(); !errors.Is(err, ErrLastAdmin) {
			t.Errorf("%s the last admin: %v", name, err)
		}
	}
	// a viewer is not an admin, so removing it is fine
	if err := s.Remove("bob"); err != nil {
		t.Fatal(err)
	}
	// with a second admin, the first can go
	addAdmin(t, s, "carol")
	if err := s.Remove("alice"); err != nil {
		t.Fatalf("removing one of two admins: %v", err)
	}
	if err := s.SetRole("carol", RoleViewer); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("demote the remaining admin: %v", err)
	}
	// the file still holds carol
	if ok, _ := s.HasEnabledAdmin(); !ok {
		t.Fatal("no admin left")
	}
}

func TestAddValidation(t *testing.T) {
	s := newStore(t)
	if _, err := s.Add("Bad Name", RoleAdmin, goodPass, true); !errors.Is(err, ErrBadUsername) {
		t.Fatalf("bad name: %v", err)
	}
	if _, err := s.Add("alice", "root", goodPass, true); !errors.Is(err, ErrBadRole) {
		t.Fatalf("bad role: %v", err)
	}
	if _, err := s.Add("alice", RoleAdmin, "short", true); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("weak password: %v", err)
	}
	if _, err := os.Stat(s.usersPath()); !os.IsNotExist(err) {
		t.Fatal("a refused add must not create the file")
	}
	addAdmin(t, s, "alice")
	if _, err := s.Add("alice", RoleViewer, goodPass, true); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate: %v", err)
	}
}

func TestResetsEndOldSecrets(t *testing.T) {
	s := newStore(t)
	enr := addAdmin(t, s, "alice")
	oldRecovery := enr.RecoveryCodes[0]

	if err := s.ResetPassword("alice", "a-brand-new-password"); err != nil {
		t.Fatal(err)
	}
	if info, _ := s.Get("alice"); !info.MustChangePassword {
		t.Fatal("reset-password must set must_change_password")
	}
	if _, err := s.Authenticate("alice", goodPass, codeNow(t, s, enr), ""); err == nil {
		t.Fatal("the old password must stop working")
	}

	enr2, err := s.ResetTwoFactor("alice")
	if err != nil {
		t.Fatal(err)
	}
	if enr2.TOTPSecret == enr.TOTPSecret {
		t.Fatal("reset-2fa must make a new secret")
	}
	if _, err := s.Authenticate("alice", "a-brand-new-password", oldRecovery, ""); err == nil {
		t.Fatal("old recovery codes must stop working after reset-2fa")
	}
	if _, err := s.Authenticate("alice", "a-brand-new-password", codeNow(t, s, enr2), ""); err != nil {
		t.Fatalf("login with the new secret: %v", err)
	}
}

func TestChangeOwnPasswordOnReadOnlyStore(t *testing.T) {
	s := newStore(t)
	enr := addAdmin(t, s, "alice")
	s.ResetPassword("alice", "temporary-password")

	ro := Open(s.Dir, true)
	// the panel's store cannot manage accounts...
	if _, err := ro.Add("mallory", RoleAdmin, goodPass, true); err == nil {
		t.Fatal("a read-only store must not add users")
	}
	if err := ro.SetRole("alice", RoleViewer); err == nil {
		t.Fatal("a read-only store must not change roles")
	}
	// ...but a user can change their own password
	code := codeNow(t, s, enr)
	if err := ro.ChangeOwnPassword("alice", "wrong-current-pw", code, "my-new-password-1"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("wrong current password: %v", err)
	}
	if err := ro.ChangeOwnPassword("alice", "temporary-password", code, "my-new-password-1"); err != nil {
		t.Fatalf("change: %v", err)
	}
	if info, _ := s.Get("alice"); info.MustChangePassword {
		t.Fatal("must_change_password should be cleared")
	}
	if err := ro.ChangeOwnPassword("alice", "my-new-password-1", code, "another-new-pass-2"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("the same TOTP code must not be accepted twice: %v", err)
	}
	if _, err := ro.Authenticate("alice", "my-new-password-1", "000000", ""); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("%v", err)
	}
}

func TestDisabledUserCannotChangePassword(t *testing.T) {
	s := newStore(t)
	addAdmin(t, s, "alice")
	enr := addAdmin(t, s, "bob")
	s.SetEnabled("bob", false)
	if err := s.ChangeOwnPassword("bob", goodPass, codeNow(t, s, enr), "my-new-password-1"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("%v", err)
	}
}

// Nothing secret may come out of the read functions or their JSON.
func TestSecretsNeverInListShowOrJSON(t *testing.T) {
	s := newStore(t)
	enr := addAdmin(t, s, "alice")
	s.Add("bob", RoleViewer, "another-long-password", true)

	list, _ := s.List()
	one, _ := s.Get("alice")
	var all strings.Builder
	for _, v := range []any{list, one} {
		b, _ := json.Marshal(v)
		all.Write(b)
		all.WriteString(fmt.Sprintf("%+v %v", v, v))
	}
	raw, _ := os.ReadFile(s.usersPath())
	hashes := []string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if i := strings.Index(line, "$argon2id"); i >= 0 {
			hashes = append(hashes, strings.Trim(line[i:], `",' -`))
		}
	}
	secrets := append([]string{goodPass, "another-long-password", enr.TOTPSecret, "enc:v1:", "argon2id", "password_hash", "totp_secret"}, enr.RecoveryCodes...)
	secrets = append(secrets, hashes...)
	for _, sec := range secrets {
		if sec != "" && strings.Contains(all.String(), sec) {
			t.Fatalf("secret %q leaked into the read output", sec)
		}
	}
	if len(hashes) == 0 {
		t.Fatal("test bug: no hashes found in the file")
	}
	// the file itself must not hold plaintext secrets either
	for _, sec := range append([]string{goodPass, enr.TOTPSecret}, enr.RecoveryCodes...) {
		if strings.Contains(string(raw), sec) {
			t.Fatalf("plaintext %q found in users.yaml", sec)
		}
	}
}

func TestOTPAuthURI(t *testing.T) {
	u := OTPAuthURI("GoNix", "alice", "ABC234")
	for _, want := range []string{"otpauth://totp/GoNix:alice?", "secret=ABC234", "issuer=GoNix", "digits=6", "period=30"} {
		if !strings.Contains(u, want) {
			t.Errorf("%s missing %q", u, want)
		}
	}
}

// Two-factor is optional: without it the password alone signs in, and it can
// be turned on and off.
func TestTwoFactorOptional(t *testing.T) {
	s := newStore(t)
	enr, err := s.Add("alice", RoleAdmin, goodPass, false)
	if err != nil || enr.TOTPSecret != "" || len(enr.RecoveryCodes) != 0 {
		t.Fatalf("add without 2FA: %+v %v", enr, err)
	}
	if info, _ := s.Get("alice"); info.TwoFactor || info.RecoveryCodesLeft != 0 {
		t.Fatalf("info: %+v", info)
	}
	if _, err := s.Authenticate("alice", goodPass, "", "1.1.1.1"); err != nil {
		t.Fatalf("password-only login: %v", err)
	}
	if _, err := s.Authenticate("alice", "wrong-password-x", "", "1.1.1.1"); err != ErrBadCredentials {
		t.Fatalf("wrong password: %v", err)
	}
	if _, err := s.NewRecovery("alice"); !errors.Is(err, ErrNoTwoFactor) {
		t.Fatalf("recovery without 2FA: %v", err)
	}
	if err := s.DisableTwoFactor("alice"); !errors.Is(err, ErrNoTwoFactor) {
		t.Fatalf("disable without 2FA: %v", err)
	}
	if err := s.ChangeOwnPassword("alice", goodPass, "", "a-brand-new-password"); err != nil {
		t.Fatalf("password change without 2FA: %v", err)
	}

	// Turn it on: now a code is needed, and its absence says so.
	enr, err = s.ResetTwoFactor("alice")
	if err != nil || enr.TOTPSecret == "" || len(enr.RecoveryCodes) != 10 {
		t.Fatalf("turn on: %+v %v", enr, err)
	}
	if _, err := s.Authenticate("alice", "a-brand-new-password", "", "1.1.1.1"); !errors.Is(err, ErrCodeRequired) {
		t.Fatalf("no code with 2FA on: %v", err)
	}
	if _, err := s.Authenticate("alice", "wrong-password-x", "", "1.1.1.1"); err != ErrBadCredentials {
		t.Fatalf("wrong password, no code: %v", err)
	}
	if _, err := s.Authenticate("alice", "a-brand-new-password", codeNow(t, s, enr), "1.1.1.1"); err != nil {
		t.Fatalf("login with code: %v", err)
	}

	// Turn it off again.
	if err := s.DisableTwoFactor("alice"); err != nil {
		t.Fatal(err)
	}
	if info, _ := s.Get("alice"); info.TwoFactor || info.RecoveryCodesLeft != 0 {
		t.Fatalf("after disable: %+v", info)
	}
	if _, err := s.Authenticate("alice", "a-brand-new-password", "", "1.1.1.1"); err != nil {
		t.Fatalf("password-only login after disable: %v", err)
	}
}

// An account without two-factor needs no key file.
func TestNoTwoFactorNeedsNoKeyUntilTurnedOn(t *testing.T) {
	s := newStore(t)
	if _, err := s.Add("alice", RoleAdmin, goodPass, false); err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(s.Dir, "secret.key"))
	if _, err := s.Authenticate("alice", goodPass, "", "1.1.1.1"); err != nil {
		t.Fatalf("login without key: %v", err)
	}
	if _, err := s.ResetTwoFactor("alice"); err != nil {
		t.Fatalf("turning 2FA on must create the key: %v", err)
	}
}
