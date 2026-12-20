package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/webauth"
)

func webHarness(t *testing.T) (*harness, string) {
	h := newHarness(t)
	old := webDir
	webDir = filepath.Join(t.TempDir(), "web")
	t.Cleanup(func() { webDir = old; stdin = os.Stdin })
	return h, webDir
}

func TestWebUserLifecycleAndSecrets(t *testing.T) {
	h, dir := webHarness(t)
	const pw = "a-long-test-password"

	stdin = strings.NewReader(pw + "\n")
	out := h.ok("--json", "web", "user", "add", "alice", "--role", "admin", "--2fa")
	var add struct {
		Enrollment webauth.Enrollment `json:"enrollment"`
	}
	if err := json.Unmarshal([]byte(out), &add); err != nil || len(add.Enrollment.RecoveryCodes) != 10 || add.Enrollment.TOTPSecret == "" {
		t.Fatalf("add output: %v\n%s", err, out)
	}

	// The text form draws a QR and prints the codes once.
	stdin = strings.NewReader(pw + "\n")
	text := h.ok("web", "user", "add", "bob", "--role", "viewer", "--2fa")
	if !strings.Contains(text, "Recovery codes") || !strings.Contains(text, "otpauth://totp/GoNix:bob") || !strings.ContainsAny(text, "█▀▄") {
		t.Fatalf("text enrollment:\n%s", text)
	}

	// list, show and --json never carry a secret.
	secrets := append([]string{pw, add.Enrollment.TOTPSecret, "argon2id", "enc:v1"}, add.Enrollment.RecoveryCodes...)
	for _, args := range [][]string{{"web", "user", "list"}, {"--json", "web", "user", "list"}, {"web", "user", "show", "alice"}, {"--json", "web", "user", "show", "alice"}} {
		o := h.ok(args...)
		for _, s := range secrets {
			if strings.Contains(o, s) {
				t.Fatalf("%v leaked %q:\n%s", args, s, o)
			}
		}
		if !strings.Contains(o, "alice") {
			t.Fatalf("%v: %s", args, o)
		}
	}

	// The password is never an argument: add without stdin fails.
	stdin = strings.NewReader("")
	if _, _, code := h.run("web", "user", "add", "carol", "--role", "viewer"); code == 0 {
		t.Fatal("add must fail without a password on stdin")
	}
	stdin = strings.NewReader("short\n")
	if out := h.fails(1, "web", "user", "add", "carol", "--role", "viewer"); !strings.Contains(out, "at least") {
		t.Fatalf("weak password: %s", out)
	}

	// Last-admin protection reaches the CLI.
	if out := h.fails(1, "web", "user", "disable", "alice"); !strings.Contains(out, "last enabled admin") {
		t.Fatalf("%s", out)
	}
	h.fails(1, "web", "user", "remove", "alice") // needs --yes anyway
	h.fails(1, "web", "user", "role", "alice", "viewer")

	h.ok("web", "user", "disable", "bob")
	h.ok("web", "user", "enable", "bob")
	h.ok("web", "user", "role", "bob", "admin")
	h.ok("web", "user", "remove", "alice", "--yes")
	h.fails(2, "web", "user", "add", "BAD NAME", "--role", "admin")

	// Files on disk have the right modes.
	for p, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, "users.yaml"): 0o600, filepath.Join(dir, "secret.key"): 0o600} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != want {
			t.Fatalf("%s: %v %v", p, fi, err)
		}
	}
}

func TestWebUserResetsAreAudited(t *testing.T) {
	h, _ := webHarness(t)
	h.svc.Config.Logs.AuditFile = filepath.Join(t.TempDir(), "audit.log")
	// accountAudit reads the config file; point it at one with this audit path.
	cfgFile := filepath.Join(t.TempDir(), "gonix.yaml")
	os.WriteFile(cfgFile, []byte("logs:\n  audit_file: "+h.svc.Config.Logs.AuditFile+"\n"), 0o644)

	stdin = strings.NewReader("a-long-test-password\n")
	h.ok("--config", cfgFile, "web", "user", "add", "alice", "--role", "admin")
	stdin = strings.NewReader("another-long-password\n")
	h.ok("--config", cfgFile, "web", "user", "reset-password", "alice")
	h.ok("--config", cfgFile, "web", "user", "reset-2fa", "alice")
	h.ok("--config", cfgFile, "web", "user", "recovery", "alice")

	log, _ := os.ReadFile(h.svc.Config.Logs.AuditFile)
	for _, want := range []string{"web_user_added", "web_user_password_reset", "web_user_2fa_reset", "web_user_recovery_codes_renewed", "actor=cli"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("audit log lacks %s:\n%s", want, log)
		}
	}
	for _, secret := range []string{"a-long-test-password", "another-long-password", "argon2id", "otpauth"} {
		if strings.Contains(string(log), secret) {
			t.Fatalf("audit log leaks %q", secret)
		}
	}
	_ = time.Now
}

// Two-factor is off unless --2fa: no secret, no codes, and it can be
// turned on and off later.
func TestWebUserTwoFactorOptional(t *testing.T) {
	h, _ := webHarness(t)
	stdin = strings.NewReader("a-long-test-password\n")
	out := h.ok("--json", "web", "user", "add", "alice", "--role", "admin")
	var add struct {
		Enrollment webauth.Enrollment `json:"enrollment"`
	}
	if err := json.Unmarshal([]byte(out), &add); err != nil || add.Enrollment.TOTPSecret != "" || len(add.Enrollment.RecoveryCodes) != 0 {
		t.Fatalf("add without --2fa: %v\n%s", err, out)
	}
	stdin = strings.NewReader("a-long-test-password\n")
	if text := h.ok("web", "user", "add", "bob", "--role", "viewer"); strings.Contains(text, "otpauth") || strings.Contains(text, "Recovery codes") {
		t.Fatalf("text add without --2fa:\n%s", text)
	}
	twoFA := func() bool {
		var u webauth.Info
		json.Unmarshal([]byte(h.ok("--json", "web", "user", "show", "alice")), &u)
		return u.TwoFactor
	}
	if twoFA() {
		t.Fatal("two-factor must be off by default")
	}
	if out := h.fails(1, "web", "user", "recovery", "alice"); !strings.Contains(out, "two-factor login is off") {
		t.Fatalf("recovery with 2FA off: %s", out)
	}
	h.fails(1, "web", "user", "disable-2fa", "alice", "--yes")
	if text := h.ok("web", "user", "reset-2fa", "alice"); !strings.Contains(text, "otpauth://totp/GoNix:alice") {
		t.Fatalf("reset-2fa must turn it on:\n%s", text)
	}
	if !twoFA() {
		t.Fatal("two-factor should be on after reset-2fa")
	}
	h.fails(1, "web", "user", "disable-2fa", "alice") // needs --yes
	h.ok("web", "user", "disable-2fa", "alice", "--yes")
	if twoFA() {
		t.Fatal("two-factor should be off after disable-2fa")
	}
}
