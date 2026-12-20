package tui

import (
	"os"
	"strings"
	"testing"
)

func TestWebPanelScreensManageUsers(t *testing.T) {
	deps := testDeps(t)
	deps.Config.Web.Dir = t.TempDir()
	if err := os.Chmod(deps.Config.Web.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	deps.Config.Web.ControlSocket = t.TempDir() + "/none.sock"
	st := webStore(deps)

	enr, err := st.Add("alice", "admin", "a-long-test-password", true)
	if err != nil {
		t.Fatal(err)
	}
	text := enrollmentText("done", enr)
	if !strings.Contains(text, enr.TOTPSecret) || !strings.Contains(text, enr.RecoveryCodes[0]) {
		t.Fatal("the one-time secrets are not shown")
	}

	// the screens render without a running panel, and show a note not a crash
	for _, sc := range []screen{newWebPanelScreen(deps), newWebUsersScreen(deps), newWebUserScreen(deps, "alice"), newWebSessionsScreen(deps)} {
		if v := sc.View(100, 30); v == "" {
			t.Fatalf("%T rendered nothing", sc)
		}
	}
	if v := newWebPanelScreen(deps).View(100, 30); !strings.Contains(v, "off") {
		t.Fatalf("a disabled panel must say so:\n%s", v)
	}

	// each action goes through the same store as the CLI
	us := newWebUserScreen(deps, "alice")
	us.dispatch(wuRole) // make viewer
	if info, _ := st.Get("alice"); info.Role != "admin" {
		t.Fatal("the last admin was demoted")
	}
	if _, err := st.Add("bob", "viewer", "another-long-password", true); err != nil {
		t.Fatal(err)
	}
	newWebUserScreen(deps, "bob").dispatch(wuToggle) // disable
	if info, _ := st.Get("bob"); info.Enabled {
		t.Fatal("bob is still enabled")
	}
}

func TestWebSetupWizardAsksForAdminOnlyWhenNeeded(t *testing.T) {
	deps := testDeps(t)
	deps.Config.Web.Dir = t.TempDir()
	os.Chmod(deps.Config.Web.Dir, 0o700)
	deps.Config.Web.ControlSocket = t.TempDir() + "/none.sock"
	has := func(f []wizardField, k string) bool {
		for _, x := range f {
			if x.Key == k {
				return true
			}
		}
		return false
	}
	if f := webSetupFields(deps, true); !has(f, "user") || !has(f, "password") || !has(f, "twofa") || !has(f, "hostname") {
		t.Fatal("a fresh setup must ask for the admin")
	}
	webStore(deps).Add("alice", "admin", "a-long-test-password", true)
	if f := webSetupFields(deps, false); has(f, "user") || !has(f, "hostname") {
		t.Fatal("an existing admin must not be asked again")
	}
	if v := newWebSetupWizard(deps).View(100, 30); v == "" {
		t.Fatal("wizard rendered nothing")
	}
}

// Two-factor is optional: the user screen offers to turn it on when it is
// off, and to reset or turn it off when it is on.
func TestWebUserScreenTwoFactorOptional(t *testing.T) {
	deps := testDeps(t)
	deps.Config.Web.Dir = t.TempDir()
	os.Chmod(deps.Config.Web.Dir, 0o700)
	deps.Config.Web.ControlSocket = t.TempDir() + "/none.sock"
	st := webStore(deps)
	enr, err := st.Add("alice", "admin", "a-long-test-password", false)
	if err != nil || enr.TOTPSecret != "" {
		t.Fatalf("%+v %v", enr, err)
	}
	if text := enrollmentText("done", enr); strings.Contains(text, "authenticator") || strings.Contains(text, "Recovery") {
		t.Fatalf("no secrets to show:\n%s", text)
	}
	us := newWebUserScreen(deps, "alice")
	v := us.View(100, 30)
	if !strings.Contains(v, "Two-factor: off") || !strings.Contains(v, "Turn on two-factor") || strings.Contains(v, "New recovery codes") {
		t.Fatalf("2FA off view:\n%s", v)
	}
	sc, _ := us.dispatch(wuTwoFactorOn)
	if out := sc.View(100, 60); !strings.Contains(out, "Two-factor login is on") {
		t.Fatalf("turn on:\n%s", out)
	}
	if info, _ := st.Get("alice"); !info.TwoFactor {
		t.Fatal("2FA was not turned on")
	}
	us = newWebUserScreen(deps, "alice")
	if v := us.View(100, 30); !strings.Contains(v, "Turn off two-factor") || !strings.Contains(v, "Reset two-factor") {
		t.Fatalf("2FA on view:\n%s", v)
	}
	if err := st.DisableTwoFactor("alice"); err != nil {
		t.Fatal(err)
	}
	if info, _ := st.Get("alice"); info.TwoFactor {
		t.Fatal("2FA still on")
	}
}

func TestAddUserWizardHasTwoFactorOffByDefault(t *testing.T) {
	deps := testDeps(t)
	w := newWebAddUserWizard(deps)
	for _, f := range w.fields {
		if f.Key == "twofa" {
			if f.Kind != fieldBool || f.BoolDefault {
				t.Fatal("two-factor must be a yes/no question that defaults to no")
			}
			return
		}
	}
	t.Fatal("the add-user wizard must ask about two-factor")
}
