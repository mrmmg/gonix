// Package summary writes the plain-words description of a change that the
// Review step shows before anything is applied. The TUI wizards and the web
// panel both call it, so they say the same thing. It never shows Nginx
// configuration: it says what will be different for the visitors.
package summary

import (
	"fmt"
	"strings"

	"github.com/mrmmg/gonix/internal/nginx"
)

// SSL is an HTTPS choice.
type SSL struct {
	Enabled bool
	// Certificate describes the chosen certificate ("example.com [GoNix] ..."),
	// empty when none exists yet.
	Certificate string
	// CertWarning is set when the certificate is expired or about to be.
	CertWarning string
	HTTP2       bool
	HTTP3       bool
	ForceHTTPS  bool
	// RedirectHost is true for a redirect-only host, where "force HTTPS"
	// has no meaning.
	RedirectHost bool
}

// SSLLines describes an SSL choice.
func SSLLines(s SSL) []string {
	if !s.Enabled {
		return []string{"Plain HTTP only: no HTTPS"}
	}
	out := []string{"Served over HTTPS"}
	if s.Certificate != "" {
		out[0] += " with " + s.Certificate
		if s.CertWarning != "" {
			out = append(out, "Warning: that certificate has "+s.CertWarning+"; renew it from the Certificates menu")
		}
	} else {
		out[0] += " with a certificate GoNix will look for in its own directory (none exists yet)"
	}
	if s.HTTP2 {
		out = append(out, "HTTP/2 is on")
	}
	if s.HTTP3 {
		out = append(out, "HTTP/3 is on (UDP port 443 must be open in the firewall)")
	}
	if s.ForceHTTPS && !s.RedirectHost {
		out = append(out, "Visitors using plain HTTP are sent to HTTPS")
	}
	return out
}

// RedirectLines describes where a redirect host sends visitors.
func RedirectLines(r nginx.RedirectConfig) []string {
	kind := "temporarily"
	if r.Code == 301 || r.Code == 308 {
		kind = "permanently"
	}
	line := fmt.Sprintf("Visitors are sent %s to %s", kind, r.Target)
	if r.PreservePath {
		line += ", keeping the page and query they asked for"
	} else {
		line += ", always landing on its front page"
	}
	return []string{line}
}

// ProxyLines describes a reverse proxy target. Group is an upstream group
// name; when empty the app is host:port.
func ProxyLines(group, host, port, scheme string, websocket, forwardHeaders bool) []string {
	target := fmt.Sprintf("the app at %s:%s", host, port)
	if group != "" {
		target = "the upstream group " + group + " (load balanced)"
	}
	out := []string{"Visitors are passed on to " + target + " (" + scheme + ")"}
	if websocket {
		out = append(out, "WebSocket connections are allowed")
	}
	if forwardHeaders {
		out = append(out, "The app learns the visitor's real address and the original host name")
	}
	return out
}

// StaticLines describes a static host.
func StaticLines(root string) []string {
	return []string{"Visitors get the files in " + root}
}

// CreateHostLine is the first line of an add-host review.
func CreateHostLine(name string, aliases []string) string {
	line := "Create the host " + name
	if len(aliases) > 0 {
		line += ", which also answers to " + strings.Join(aliases, ", ")
	}
	return line
}

// ErrorPagesLine says which error pages snippet a host uses; "" for none.
func ErrorPagesLine(snippet string) string {
	if snippet == "" || snippet == "(none)" {
		return ""
	}
	return "Error pages come from the snippet " + snippet
}

// AliasesLines describes a host's names.
func AliasesLines(name string, aliases []string) []string {
	if len(aliases) == 0 {
		return []string{name + " answers only to its own name"}
	}
	return []string{name + " also answers to " + strings.Join(aliases, ", ")}
}

// RedirectChangeLines describes a change of a host's redirect.
func RedirectChangeLines(name string, r nginx.RedirectConfig) []string {
	return append([]string{"Change where " + name + " sends its visitors"}, RedirectLines(r)...)
}

// SSLRemoved is the extra line shown when HTTPS is switched off on a host
// that had it.
const SSLRemoved = "Existing HTTPS settings are removed; visitors will only reach the site over plain HTTP"

// HostEnabledNow is the closing line of an add-host review.
const HostEnabledNow = "The host is switched on right away"
