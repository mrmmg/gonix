package cli

import (
	"os"
	"strings"
	"testing"
)

func TestAccessListAndErrorPagesCommands(t *testing.T) {
	h := newHarness(t)
	h.ok("accesslist", "create", "team")
	if !strings.Contains(h.ok("--json", "accesslist", "list"), `"team"`) {
		t.Fatal("list should show the new access list")
	}

	// A password is read from stdin, never from an argument.
	stdin = strings.NewReader("s3cret-pass-word\n")
	t.Cleanup(func() { stdin = os.Stdin })
	h.ok("accesslist", "user", "add", "team", "bob")
	if out := h.ok("--json", "accesslist", "list"); !strings.Contains(out, `"bob"`) || strings.Contains(out, "s3cret") {
		t.Fatalf("list = %s", out)
	}
	stdin = strings.NewReader("")
	if _, _, code := h.run("accesslist", "user", "add", "team", "eve"); code == 0 {
		t.Fatal("a missing password on stdin must fail")
	}

	h.ok("accesslist", "user", "remove", "team", "bob")
	if _, _, code := h.run("accesslist", "delete", "team"); code == 0 {
		t.Fatal("delete needs --yes")
	}
	h.ok("accesslist", "delete", "team", "--yes")

	dir := t.TempDir()
	dry := h.ok("--json", "--dry-run", "errorpages", "create", "site", "--dir", dir, "--codes", "404 502")
	if !strings.Contains(dry, `"dry_run": true`) {
		t.Fatalf("dry run = %s", dry)
	}
	if strings.Contains(h.ok("--json", "errorpages", "list"), `"site"`) {
		t.Fatal("dry run must not create the snippet")
	}
	h.ok("errorpages", "create", "site", "--dir", dir, "--codes", "404 502")
	if !strings.Contains(h.ok("--json", "errorpages", "list"), `"site"`) {
		t.Fatal("snippet should exist")
	}
	h.ok("errorpages", "delete", "site", "--yes")
}

func TestCertRenewUnknownName(t *testing.T) {
	h := newHarness(t)
	if _, errOut, code := h.run("cert", "renew", "nope.example"); code == 0 || !strings.Contains(errOut, "no certbot certificate") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
}
