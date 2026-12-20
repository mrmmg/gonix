// Package websetup turns the web panel on. 'gonix web enable', 'gonix web
// setup' and the TUI wizard all go through Enable, so the rules (admin
// needed, validation, TLS lookup, safe vhost write, rollback) are the same
// everywhere.
package websetup

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/certificates"
	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/snippet"
	"github.com/mrmmg/gonix/internal/webauth"
	"github.com/mrmmg/gonix/internal/webvhost"
)

// ErrUsage marks a mistake in the input (as opposed to a system failure).
type ErrUsage struct{ Msg string }

func (e ErrUsage) Error() string { return e.Msg }

// ErrNoAdmin is returned when the panel is turned on before any admin exists.
var ErrNoAdmin = errors.New("there is no enabled admin account; create one first: gonix web user add <name> --role admin")

func usage(format string, a ...any) error { return ErrUsage{fmt.Sprintf(format, a...)} }

// Input is one 'web enable' request. A nil field keeps the current value.
type Input struct {
	Hostname, Listen, Window, Session *string
	Allow                             *[]string
	AlwaysOn, RequireOpenToken        *bool
	NoVhost                           bool
	TLSCert, TLSKey                   string
}

// ParseDuration reads a window or session length such as "15m".
func ParseDuration(name, v string) (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(v))
	if err != nil {
		return 0, usage("%s: %v", name, err)
	}
	return d, nil
}

// SplitList splits "a, b,c" into its non-empty parts.
func SplitList(v string) []string {
	return strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' })
}

// Merge applies the input on top of the current settings and validates.
func (in Input) Merge(cur config.WebConfig) (config.WebConfig, error) {
	w := cur
	if in.Hostname != nil {
		w.Hostname = *in.Hostname
	}
	if in.Listen != nil {
		w.Listen = *in.Listen
	}
	if in.Allow != nil {
		w.Allow = *in.Allow
	}
	var err error
	if in.Window != nil {
		if w.Window, err = ParseDuration("window", *in.Window); err != nil {
			return w, err
		}
	}
	if in.Session != nil {
		if w.Session, err = ParseDuration("session", *in.Session); err != nil {
			return w, err
		}
	}
	if in.AlwaysOn != nil {
		w.AlwaysOn = *in.AlwaysOn
	}
	if in.RequireOpenToken != nil {
		w.RequireOpenToken = *in.RequireOpenToken
	}
	w.Enabled = true
	w.Direct = false
	if in.NoVhost {
		// No Nginx host: reach the panel on its own loopback address. With a
		// Unix socket the user's own proxy is in front, so the host name stays.
		if network, addr, err := config.ParseWebListen(w.Listen); err == nil && network == "tcp" {
			if host, _, _ := net.SplitHostPort(addr); net.ParseIP(host).IsLoopback() {
				w.Direct = true
			}
		}
	}
	if err := w.Validate(); err != nil {
		return w, usage("%v", err)
	}
	if (in.TLSCert == "") != (in.TLSKey == "") {
		return w, usage("--tls-cert and --tls-key go together")
	}
	return w, nil
}

// Enable validates, writes the panel's nginx host (unless NoVhost) through
// the safety pipeline, then saves the web: section. cur is the web: section
// as it is now and cfgPath the file to save into. A dry run is whatever svc.Snippets.DryRun says; nothing is
// written then, and dry is the plan to note the change in.
func Enable(ctx context.Context, svc *app.Services, cfgPath string, cur config.WebConfig, in Input, dry *snippet.Plan) (config.WebConfig, error) {
	w, err := in.Merge(cur)
	if err != nil {
		return w, err
	}
	store := webauth.Open(w.Dir, false)
	if ok, err := store.HasEnabledAdmin(); err != nil {
		return w, err
	} else if !ok {
		return w, ErrNoAdmin
	}
	if dry != nil {
		dry.RecordNote("turn the web panel on for " + w.Hostname + " (listening on " + w.Listen + ")")
	} else if err := store.EnsureKey(); err != nil {
		return w, err
	}
	if !in.NoVhost {
		if err := ApplyVhost(ctx, svc, w, in.TLSCert, in.TLSKey); err != nil {
			return w, err
		}
	}
	if dry != nil {
		return w, nil
	}
	if err := config.SaveWeb(cfgPath, w); err != nil {
		if !in.NoVhost {
			_ = RemoveVhost(ctx, svc)
		}
		return w, err
	}
	return w, nil
}

func vhostService(svc *app.Services) *webvhost.Service {
	n := svc.Config.Nginx
	return &webvhost.Service{SitesAvailable: n.SitesAvailable, SitesEnabled: n.SitesEnabled, Writer: svc.Snippets}
}

// ApplyVhost writes the panel host. Without a certificate file it uses a
// stored certificate that covers the host name.
func ApplyVhost(ctx context.Context, svc *app.Services, w config.WebConfig, certFile, keyFile string) error {
	tls := webvhost.TLS{CertFile: certFile, KeyFile: keyFile}
	if certFile == "" {
		c, ok := CertificateFor(svc.Config, w.Hostname)
		if !ok {
			return usage("no stored certificate covers %s; pass --tls-cert and --tls-key, get one with 'gonix cert', or use --no-vhost", w.Hostname)
		}
		tls = webvhost.TLS{CertFile: c.CertPath, KeyFile: c.KeyPath}
	}
	set, err := webvhost.FromConfig(w, tls, svc.Config.Nginx.HTTPPort, svc.Config.Nginx.HTTPSPort, svc.Manager.Renderer.Build.HTTP2Directive())
	if err != nil {
		return usage("%v", err)
	}
	return vhostService(svc).Apply(ctx, set)
}

// RemoveVhost removes the panel host if it exists.
func RemoveVhost(ctx context.Context, svc *app.Services) error {
	vh := vhostService(svc)
	if !vh.Exists() && !vh.Enabled() {
		return nil
	}
	return vh.Remove(ctx)
}

// CertificateFor finds a stored, valid certificate that covers host.
func CertificateFor(cfg *config.Config, host string) (certificates.Certificate, bool) {
	for _, c := range certificates.All(cfg.Certificates.Directory, cfg.Certificates.LetsEncryptDir) {
		if c.ParseError != "" || !c.KeyMatches || c.Status == certificates.StatusExpired {
			continue
		}
		for _, n := range append([]string{c.Domain}, c.SANs...) {
			if n == host || (strings.HasPrefix(n, "*.") && strings.Count(host, ".") == strings.Count(n, ".") && strings.HasSuffix(host, n[1:])) {
				return c, true
			}
		}
	}
	return certificates.Certificate{}, false
}
