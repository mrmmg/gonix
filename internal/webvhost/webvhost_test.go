package webvhost

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/nginxtest"
	"github.com/mrmmg/gonix/internal/snippet"
)

type tester struct {
	t *testing.T
	p *nginxtest.Prefix
}

func (x tester) Test(context.Context) (nginx.Result, error) {
	out, ok := x.p.Run(x.t)
	return nginx.Result{OK: ok, Output: out}, nil
}

func setup(t *testing.T) (*Service, Settings, *nginxtest.Prefix) {
	p := nginxtest.New(t)
	cert, key := p.SelfSignedCert(t, "panel.example.com")
	avail := filepath.Join(t.TempDir(), "available")
	if err := os.MkdirAll(avail, 0o755); err != nil {
		t.Fatal(err)
	}
	svc := &Service{SitesAvailable: avail, SitesEnabled: p.SitesDir, Writer: &snippet.Writer{Tester: tester{t, p}}}
	set := Settings{
		Hostname: "panel.example.com", Socket: "/run/gonix/web.sock",
		Allow: []string{"127.0.0.1", "10.0.0.0/8"}, TLS: TLS{cert, key},
		HTTPPort: p.Port(t, 80), HTTPSPort: p.Port(t, 443), HTTP2Directive: true,
	}
	return svc, set, p
}

func TestApplyPassesRealNginxTest(t *testing.T) {
	svc, set, p := setup(t)
	if err := svc.Apply(context.Background(), set); err != nil {
		t.Fatal(err)
	}
	p.Test(t)
	data, _ := os.ReadFile(svc.Path())
	for _, want := range []string{Marker, "allow 127.0.0.1;", "allow 10.0.0.0/8;", "deny all;", "proxy_pass http://unix:/run/gonix/web.sock;", "proxy_buffering off;", "Strict-Transport-Security"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("missing %q", want)
		}
	}
	if !svc.Enabled() || !IsProtected(FileName, string(data)) {
		t.Fatal("not enabled or not protected")
	}
}

func TestBrokenChangeRollsBack(t *testing.T) {
	svc, set, _ := setup(t)
	ctx := context.Background()
	if err := svc.Apply(ctx, set); err != nil {
		t.Fatal(err)
	}
	good, _ := os.ReadFile(svc.Path())
	set.TLS.CertFile = filepath.Join(t.TempDir(), "missing.pem") // valid syntax, nginx -t fails
	if err := svc.Apply(ctx, set); err == nil {
		t.Fatal("expected nginx -t failure")
	}
	now, _ := os.ReadFile(svc.Path())
	if string(now) != string(good) {
		t.Fatal("the file was not restored")
	}
}

func TestFirstApplyFailureLeavesNothing(t *testing.T) {
	svc, set, _ := setup(t)
	set.TLS.CertFile = filepath.Join(t.TempDir(), "missing.pem")
	if err := svc.Apply(context.Background(), set); err == nil {
		t.Fatal("expected failure")
	}
	if svc.Exists() || svc.Enabled() {
		t.Fatal("file or link left behind")
	}
}

func TestRemoveAndRollback(t *testing.T) {
	svc, set, _ := setup(t)
	ctx := context.Background()
	if err := svc.Apply(ctx, set); err != nil {
		t.Fatal(err)
	}
	if err := svc.Remove(ctx); err != nil {
		t.Fatal(err)
	}
	if svc.Exists() || svc.Enabled() {
		t.Fatal("not removed")
	}
}

func TestValidateRejectsInjection(t *testing.T) {
	_, set, _ := setup(t)
	for name, mut := range map[string]func(*Settings){
		"host":  func(s *Settings) { s.Hostname = "a.com; return 200" },
		"allow": func(s *Settings) { s.Allow = []string{"1.2.3.4; allow all"} },
		"sock":  func(s *Settings) { s.Socket = "/run/x.sock;\nlocation" },
		"cert":  func(s *Settings) { s.TLS.CertFile = "/a b;" },
		"empty": func(s *Settings) { s.Allow = nil },
	} {
		s := set
		mut(&s)
		if _, err := Render(s); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestProtectedDetection(t *testing.T) {
	if !IsProtected("renamed", Marker+"\nserver{}") || !IsProtected(FileName, "") || IsProtected("x", "# Managed by GoNix.\n") {
		t.Fatal("protection detection wrong")
	}
}

func TestNginxRefusesClientsOutsideAllow(t *testing.T) {
	status := func(allow []string) int {
		svc, set, p := setup(t)
		set.Allow = allow
		if err := svc.Apply(context.Background(), set); err != nil {
			t.Fatal(err)
		}
		// rebuild the prefix's site from the written file (the helper remaps ports)
		data, _ := os.ReadFile(svc.Path())
		os.Remove(filepath.Join(p.SitesDir, FileName))
		p.AddSite(t, FileName, string(data))
		p.Start(t)
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, Timeout: 5 * time.Second}
		resp, err := client.Get(fmt.Sprintf("https://127.0.0.1:%d/", set.HTTPSPort))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if got := status([]string{"10.0.0.0/8"}); got != http.StatusForbidden {
		t.Fatalf("a client outside the allowlist got %d, want 403", got)
	}
	// inside the list nginx lets the request through; the socket is not there, so 502
	if got := status([]string{"127.0.0.1"}); got != http.StatusBadGateway {
		t.Fatalf("an allowed client got %d, want 502 (allowed, but no panel behind it)", got)
	}
}
