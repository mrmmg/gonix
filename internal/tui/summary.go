package tui

import (
	"strings"

	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/summary"
)

// The summaries below describe a change in plain words, one line each, for
// the review step that comes before anything is applied. They never show
// Nginx configuration: they say what will be different for the people
// visiting the site.

func yes(v map[string]string, key string) bool { return v[key] == "yes" }

// addHostSummary describes what the Add New Host answers will create. The
// wording lives in internal/summary, which the web panel shares.
func addHostSummary(certs certChoices) func(map[string]string) []string {
	return func(v map[string]string) []string {
		out := []string{summary.CreateHostLine(v["domain"], strings.Fields(v["aliases"]))}
		switch v["mode"] {
		case modeStatic:
			out = append(out, summary.StaticLines(v["root"])...)
		case modeRedirect:
			out = append(out, redirectSummary(v)...)
		default:
			out = append(out, summary.ProxyLines(upstreamGroupChoice(v), v["upstream_host"], v["upstream_port"],
				v["upstream_scheme"], yes(v, "websocket"), yes(v, "forward_headers"))...)
		}
		out = append(out, sslSummary(v, "ssl_enable", "ssl_cert", "ssl_force", "ssl_http2", "ssl_http3", certs, v["mode"] == modeRedirect)...)
		if l := summary.ErrorPagesLine(v["error_pages"]); l != "" {
			out = append(out, l)
		}
		return append(out, summary.HostEnabledNow)
	}
}

// sslSummary describes an SSL choice; the keys differ between the Add New
// Host wizard and the SSL Configuration one.
func sslSummary(v map[string]string, enable, cert, force, http2, http3 string, certs certChoices, redirectHost bool) []string {
	s := summary.SSL{
		Enabled: yes(v, enable), HTTP2: yes(v, http2), HTTP3: yes(v, http3),
		ForceHTTPS: yes(v, force), RedirectHost: redirectHost,
	}
	if ch, ok := certs.By[v[cert]]; ok {
		s.Certificate = ch.Describe()
		if ch.Cert != nil && ch.Cert.NeedsAttention() {
			s.CertWarning = ch.Cert.Short()
		}
	}
	return summary.SSLLines(s)
}

func redirectSummary(v map[string]string) []string {
	return summary.RedirectLines(redirectFromValues(v))
}

func sslConfigSummary(h nginx.ListedHost, certs certChoices) func(map[string]string) []string {
	return func(v map[string]string) []string {
		out := sslSummary(v, "enable", "cert", "force", "http2", "http3", certs, h.Mode == nginx.ModeRedirect)
		if !yes(v, "enable") && h.SSL.Enabled {
			out = append(out, summary.SSLRemoved)
		}
		return out
	}
}

func aliasesSummary(h nginx.ListedHost) func(map[string]string) []string {
	return func(v map[string]string) []string {
		return summary.AliasesLines(h.ServerName, strings.Fields(v["aliases"]))
	}
}

func redirectConfigSummary(h nginx.ListedHost) func(map[string]string) []string {
	return func(v map[string]string) []string {
		return summary.RedirectChangeLines(h.ServerName, redirectFromValues(v))
	}
}
