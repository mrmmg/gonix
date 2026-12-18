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

	enr, err := st.Add("alice", "admin", "a-long-test-password")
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
	us.dispatch(1) // make viewer
	if info, _ := st.Get("alice"); info.Role != "admin" {
		t.Fatal("the last admin was demoted")
	}
	if _, err := st.Add("bob", "viewer", "another-long-password"); err != nil {
		t.Fatal(err)
	}
	newWebUserScreen(deps, "bob").dispatch(0) // disable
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
	if f := webSetupFields(deps, true); !has(f, "user") || !has(f, "password") || !has(f, "hostname") {
		t.Fatal("a fresh setup must ask for the admin")
	}
	webStore(deps).Add("alice", "admin", "a-long-test-password")
	if f := webSetupFields(deps, false); has(f, "user") || !has(f, "hostname") {
		t.Fatal("an existing admin must not be asked again")
	}
	if v := newWebSetupWizard(deps).View(100, 30); v == "" {
		t.Fatal("wizard rendered nothing")
	}
}
