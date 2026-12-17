package summary

import (
	"strings"
	"testing"

	"github.com/mrmmg/gonix/internal/nginx"
)

func TestProxyLines(t *testing.T) {
	got := ProxyLines("", "127.0.0.1", "3000", "http", true, true)
	if got[0] != "Visitors are passed on to the app at 127.0.0.1:3000 (http)" || len(got) != 3 {
		t.Fatalf("%q", got)
	}
	if g := ProxyLines("pool", "", "", "https", false, false); !strings.Contains(g[0], "upstream group pool") || len(g) != 1 {
		t.Fatalf("%q", g)
	}
}

func TestSSLLines(t *testing.T) {
	if got := SSLLines(SSL{}); got[0] != "Plain HTTP only: no HTTPS" {
		t.Fatalf("%q", got)
	}
	got := SSLLines(SSL{Enabled: true, Certificate: "a.com", CertWarning: "expired", HTTP2: true, HTTP3: true, ForceHTTPS: true})
	if len(got) != 5 || !strings.Contains(got[1], "Warning") {
		t.Fatalf("%q", got)
	}
	if got := SSLLines(SSL{Enabled: true, ForceHTTPS: true, RedirectHost: true}); len(got) != 1 {
		t.Fatalf("force is meaningless on a redirect host: %q", got)
	}
}

func TestRedirectLines(t *testing.T) {
	g := RedirectLines(nginx.RedirectConfig{Target: "https://b.com", Code: 301, PreservePath: true})
	if g[0] != "Visitors are sent permanently to https://b.com, keeping the page and query they asked for" {
		t.Fatalf("%q", g)
	}
	if g := RedirectLines(nginx.RedirectConfig{Target: "x", Code: 302}); !strings.Contains(g[0], "temporarily") {
		t.Fatalf("%q", g)
	}
}
