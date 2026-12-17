// Package webvhost writes the nginx server block that fronts the web panel:
// TLS, HSTS, an allow/deny list, and a proxy_pass to the panel's socket.
// Every change goes through the safety pipeline (snippet.Writer: write,
// nginx -t, reload or restore). The file carries its own marker and is
// "protected": the host service refuses to edit, disable or delete it, so
// the web panel (which only reaches the host service) can not cut off its
// own door. Only the CLI and the TUI change it, through this package.
package webvhost

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/snippet"
)

// FileName is the file in sites-available (and the link in sites-enabled).
const FileName = "gonix-web-panel"

// Marker is the first line. It is how the host service recognises the file.
const Marker = "# Managed by GoNix web panel (protected)."

// IsProtected reports whether a host file name or content is the panel's
// vhost. Both are checked: a rename must not unprotect it.
func IsProtected(fileName, content string) bool {
	return fileName == FileName || strings.HasPrefix(strings.TrimLeft(content, " \t\r\n"), Marker)
}

// ErrProtected is returned when something tries to change the panel vhost
// through the ordinary host operations.
var ErrProtected = errors.New("this is the web panel's own host; change it with 'gonix web enable' or 'gonix web disable' from the terminal")

// TLS says where the certificate comes from.
type TLS struct {
	CertFile string
	KeyFile  string
}

// Settings is everything the vhost depends on.
type Settings struct {
	Hostname string
	// Socket is the panel's Unix socket, or TCPAddr a loopback/private "IP:port".
	Socket  string
	TCPAddr string
	// Allow is the client allowlist; the generated block ends with `deny all`.
	Allow []string
	TLS   TLS
	// HTTPPort and HTTPSPort are the ports nginx listens on (80 and 443 by default).
	HTTPPort, HTTPSPort int
	// HTTP2Directive selects `http2 on;` (nginx 1.25.1+) over `listen ... http2`.
	HTTP2Directive bool
}

// FromConfig builds Settings from the web section.
func FromConfig(w config.WebConfig, tls TLS, httpPort, httpsPort int, http2Directive bool) (Settings, error) {
	network, addr, err := config.ParseWebListen(w.Listen)
	if err != nil {
		return Settings{}, err
	}
	allow := w.Allow
	if len(allow) == 0 {
		allow = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}
	}
	s := Settings{Hostname: w.Hostname, Allow: allow, TLS: tls, HTTPPort: httpPort, HTTPSPort: httpsPort, HTTP2Directive: http2Directive}
	if network == "unix" {
		s.Socket = addr
	} else {
		s.TCPAddr = addr
	}
	return s, s.Validate()
}

// unsafe characters in anything that is written into the file.
const unsafeChars = " \t\r\n;{}\"'$#\\`"

// Validate checks every value that is rendered, so no setting can break the
// syntax of the file or inject a directive.
func (s Settings) Validate() error {
	if s.Hostname == "" || strings.ContainsAny(s.Hostname, unsafeChars) {
		return fmt.Errorf("the host name %q is not valid", s.Hostname)
	}
	if (s.Socket == "") == (s.TCPAddr == "") {
		return errors.New("exactly one of a socket path or a TCP address is needed")
	}
	if s.Socket != "" && (!filepath.IsAbs(s.Socket) || strings.ContainsAny(s.Socket, unsafeChars)) {
		return fmt.Errorf("the socket path %q is not valid", s.Socket)
	}
	if s.TCPAddr != "" {
		if network, _, err := config.ParseWebListen(s.TCPAddr); err != nil || network != "tcp" {
			return fmt.Errorf("the panel address %q is not valid", s.TCPAddr)
		}
	}
	if len(s.Allow) == 0 {
		return errors.New("the client allowlist is empty")
	}
	for _, a := range s.Allow {
		if _, err := config.ParsePrefixes([]string{a}); err != nil || strings.ContainsAny(a, unsafeChars) {
			return fmt.Errorf("the allowed address %q is not valid", a)
		}
	}
	for _, p := range []string{s.TLS.CertFile, s.TLS.KeyFile} {
		if !filepath.IsAbs(p) || strings.ContainsAny(p, unsafeChars) {
			return fmt.Errorf("the certificate path %q is not valid", p)
		}
	}
	for _, p := range []int{s.HTTPPort, s.HTTPSPort} {
		if p < 1 || p > 65535 {
			return fmt.Errorf("the port %d is not valid", p)
		}
	}
	return nil
}

func (s Settings) upstream() string {
	if s.Socket != "" {
		return "http://unix:" + s.Socket
	}
	return "http://" + s.TCPAddr
}

func normalizeAllow(list []string) []string {
	var out []string
	for _, a := range list {
		if p, err := netip.ParsePrefix(a); err == nil {
			out = append(out, p.Masked().String())
		} else if ip, err := netip.ParseAddr(a); err == nil {
			out = append(out, ip.Unmap().String())
		}
	}
	return out
}

var tmpl = template.Must(template.New("vhost").Parse(Marker + `
# Edit it with "gonix web enable" / "gonix web disable". The web panel can not change this file.

server {
    listen {{ .HTTPPort }};
    listen [::]:{{ .HTTPPort }};
    server_name {{ .Hostname }};
    return 301 https://$host$request_uri;
}

server {
    listen {{ .HTTPSPort }} ssl{{ if not .HTTP2Directive }} http2{{ end }};
    listen [::]:{{ .HTTPSPort }} ssl{{ if not .HTTP2Directive }} http2{{ end }};
{{- if .HTTP2Directive }}
    http2 on;
{{- end }}
    server_name {{ .Hostname }};

    ssl_certificate {{ .TLS.CertFile }};
    ssl_certificate_key {{ .TLS.KeyFile }};
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:gonix_panel:1m;
    ssl_session_tickets off;

    add_header Strict-Transport-Security "max-age=31536000" always;
    server_tokens off;

    # Only these clients reach the panel; everybody else is refused here.
{{- range .Allow }}
    allow {{ . }};
{{- end }}
    deny all;

    # A request body is small: login forms and settings.
    client_max_body_size 1m;

    location / {
        proxy_pass {{ .Upstream }};
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        # The panel believes the client address only from this header, and
        # only because the proxy is its peer. Overwrite, never append.
        proxy_set_header X-Forwarded-For $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Connection "";
        # Live logs are Server-Sent Events: do not buffer them.
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 1h;
        proxy_connect_timeout 5s;
    }
}
`))

// Render returns the file content.
func Render(s Settings) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	data := struct {
		Settings
		Allow    []string
		Upstream string
	}{s, normalizeAllow(s.Allow), s.upstream()}
	var b strings.Builder
	if err := tmpl.Execute(&b, data); err != nil {
		return "", err
	}
	return b.String(), nil
}

// Service writes, enables and removes the panel vhost.
type Service struct {
	SitesAvailable string
	SitesEnabled   string
	Writer         *snippet.Writer
}

// Path is the sites-available file.
func (s *Service) Path() string { return filepath.Join(s.SitesAvailable, FileName) }

func (s *Service) link() string { return filepath.Join(s.SitesEnabled, FileName) }

// Exists reports whether the vhost file exists.
func (s *Service) Exists() bool {
	_, err := os.Stat(s.Path())
	return err == nil
}

// Enabled reports whether the vhost is linked into sites-enabled.
func (s *Service) Enabled() bool {
	_, err := os.Lstat(s.link())
	return err == nil
}

// Apply writes the vhost and makes sure it is enabled, then tests and
// reloads. If nginx -t fails, the file and the link are put back as they
// were, so a broken change never takes the panel's door away.
func (s *Service) Apply(ctx context.Context, set Settings) error {
	content, err := Render(set)
	if err != nil {
		return err
	}
	if s.Writer.DryRun != nil {
		s.Writer.DryRun.RecordFile(s.Path(), &content)
		if !s.Enabled() {
			s.Writer.DryRun.RecordNote("enable " + FileName)
		}
		return nil
	}
	wasEnabled := s.Enabled()
	if !wasEnabled {
		if err := os.MkdirAll(s.SitesEnabled, 0o755); err != nil {
			return err
		}
		if err := os.Symlink(s.Path(), s.link()); err != nil && !os.IsExist(err) {
			return fmt.Errorf("enabling %s: %w", FileName, err)
		}
	}
	if err := s.Writer.Write(ctx, "web_vhost_written", FileName, s.Path(), content); err != nil {
		if !wasEnabled {
			_ = os.Remove(s.link())
		}
		return err
	}
	return nil
}

// Remove deletes the vhost and its link, then tests and reloads. A failed
// test puts both back.
func (s *Service) Remove(ctx context.Context) error {
	if !s.Exists() && !s.Enabled() {
		return nil
	}
	if s.Writer.DryRun != nil {
		s.Writer.DryRun.RecordFile(s.Path(), nil)
		return nil
	}
	existed := s.Exists()
	wasEnabled := s.Enabled()
	_ = os.Remove(s.link())
	if err := s.Writer.Remove(ctx, "web_vhost_removed", FileName, s.Path()); err != nil {
		if wasEnabled && existed {
			_ = os.Symlink(s.Path(), s.link())
		}
		return err
	}
	return nil
}
