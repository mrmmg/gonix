// Package hostedit turns a structured request (what the web panel's host
// forms send) into an nginx.Host, with every check the CLI's `host add` and
// `host set` make. It builds the host; the host service then writes it
// through the safety pipeline.
package hostedit

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/hosts"
	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/presets"
)

// Error is a mistake in the request; the message says what to fix.
type Error string

func (e Error) Error() string { return string(e) }

func bad(format string, a ...any) error { return Error(fmt.Sprintf(format, a...)) }

// ParseUpstream turns http://host:port into its parts.
func ParseUpstream(raw string) (scheme, host string, port int, err error) {
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || (u.Path != "" && u.Path != "/") {
		return "", "", 0, bad("upstream %q must look like http://127.0.0.1:3000", raw)
	}
	host = u.Hostname()
	if strings.ContainsAny(host, " ;{}\"'$") {
		return "", "", 0, bad("upstream host %q is invalid", host)
	}
	port = 80
	if u.Scheme == "https" {
		port = 443
	}
	if p := u.Port(); p != "" {
		port, err = strconv.Atoi(p)
		if err != nil || port < 1 || port > 65535 {
			return "", "", 0, bad("upstream port %q is invalid", p)
		}
	}
	return u.Scheme, host, port, nil
}

// Proxy is the proxy part of a request.
type Proxy struct {
	Upstream       string `json:"upstream"`
	Group          string `json:"group"`
	WebSocket      bool   `json:"websocket"`
	ConnectTimeout string `json:"connect_timeout"`
	ReadTimeout    string `json:"read_timeout"`
	SendTimeout    string `json:"send_timeout"`
	MaxBodySize    string `json:"max_body_size"`
}

// Request is what a host form sends. A nil pointer means "leave as it is" on
// an update, and "default" on a create.
type Request struct {
	Name     string    `json:"name"`
	Aliases  *[]string `json:"aliases"`
	Mode     string    `json:"mode"` // proxy, static, redirect (create only)
	Proxy    *Proxy    `json:"proxy"`
	Root     *string   `json:"root"`
	Redirect *struct {
		Target       string `json:"target"`
		Code         int    `json:"code"`
		PreservePath bool   `json:"preserve_path"`
	} `json:"redirect"`
	SSL *struct {
		Certificate string `json:"certificate"` // a name in the certificates directory; "" turns SSL off
		HTTP2       bool   `json:"http2"`
		HTTP3       bool   `json:"http3"`
		ForceHTTPS  bool   `json:"force_https"`
	} `json:"ssl"`
	AccessList  *string   `json:"access_list"`
	IPList      *string   `json:"ip_list"`
	RateLimit   *string   `json:"rate_limit"`
	CountryList *string   `json:"country_list"`
	ErrorPages  *string   `json:"error_pages"`
	SatisfyAny  *bool     `json:"satisfy_any"`
	Presets     *[]string `json:"presets"`
	AccessLog   *bool     `json:"access_log"`
	ErrorLog    *bool     `json:"error_log"`
	Disabled    bool      `json:"disabled"` // create only
}

func certPaths(s *app.Services, name string) (string, string, error) {
	if strings.ContainsAny(name, "/\\ ") || name == "." || name == ".." {
		return "", "", bad("certificate name %q must be a directory name in the certificates directory", name)
	}
	dir := filepath.Join(s.Config.Certificates.Directory, name)
	return filepath.Join(dir, "fullchain.pem"), filepath.Join(dir, "privkey.pem"), nil
}

func setUpstream(s *app.Services, p *nginx.ProxyConfig, in Proxy) error {
	if in.Group != "" {
		if !s.Upstreams.Exists(in.Group) {
			return bad("upstream group %q does not exist", in.Group)
		}
		p.UpstreamGroup, p.UpstreamHost, p.UpstreamPort = in.Group, "", 0
		return nil
	}
	scheme, host, port, err := ParseUpstream(in.Upstream)
	if err != nil {
		return err
	}
	p.UpstreamScheme, p.UpstreamHost, p.UpstreamPort, p.UpstreamGroup = scheme, host, port, ""
	return nil
}

func ref(name string, v *string, dst *string, exists func(string) bool, what string) error {
	if v == nil {
		return nil
	}
	if *v != "" && !exists(*v) {
		return bad("%s %q does not exist", what, *v)
	}
	*dst = *v
	return nil
}

// Create builds a new host from r.
func Create(s *app.Services, r Request) (nginx.Host, error) {
	if err := hosts.ValidateDomain(r.Name); err != nil {
		return nginx.Host{}, Error(err.Error())
	}
	h := nginx.Host{ServerName: r.Name, Listen: s.Config.Nginx.HTTPPort, ListenSSL: s.Config.Nginx.HTTPSPort, AccessLog: true, ErrorLog: true}
	if r.Aliases != nil {
		a, err := hosts.ParseAliases(strings.Join(*r.Aliases, " "), h.ServerName)
		if err != nil {
			return h, Error(err.Error())
		}
		h.ServerAlias = a
	}
	switch r.Mode {
	case "static":
		if r.Root == nil || *r.Root == "" {
			return h, bad("give the folder to serve")
		}
		h.Mode, h.Root = nginx.ModeStatic, *r.Root
	case "redirect":
		if r.Redirect == nil || r.Redirect.Target == "" {
			return h, bad("give the address to redirect to")
		}
		code := r.Redirect.Code
		if code == 0 {
			code = 301
		}
		h.Mode = nginx.ModeRedirect
		h.Redirect = nginx.RedirectConfig{Target: nginx.NormalizeRedirectTarget(r.Redirect.Target), Code: code, PreservePath: r.Redirect.PreservePath}
	case "proxy", "":
		if r.Proxy == nil {
			return h, bad("give an upstream address or an upstream group")
		}
		if (r.Proxy.Upstream == "") == (r.Proxy.Group == "") {
			return h, bad("give exactly one of an upstream address or an upstream group")
		}
		h.Mode = nginx.ModeReverseProxy
		p := &nginx.ProxyConfig{UpstreamScheme: "http", HTTPVersion: "1.1", WebSocket: r.Proxy.WebSocket, BufferingEnabled: true,
			ForwardHost: true, ForwardFor: true, ForwardProto: true,
			ConnectTimeout: or(r.Proxy.ConnectTimeout, "60s"), ReadTimeout: or(r.Proxy.ReadTimeout, "60s"),
			SendTimeout: or(r.Proxy.SendTimeout, "60s"), MaxBodySize: r.Proxy.MaxBodySize}
		if err := setUpstream(s, p, *r.Proxy); err != nil {
			return h, err
		}
		h.Locations = []nginx.Location{{Path: "/", Proxy: p}}
	default:
		return h, bad("mode must be proxy, static or redirect")
	}
	return h, common(s, &h, r)
}

func or(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

// Update applies r to an existing host h (the fields r leaves nil stay).
func Update(s *app.Services, h nginx.Host, r Request) (nginx.Host, error) {
	if r.Aliases != nil {
		a, err := hosts.ParseAliasesKeeping(strings.Join(*r.Aliases, " "), h.ServerName, h.ServerAlias)
		if err != nil {
			return h, Error(err.Error())
		}
		h.ServerAlias = a
	}
	if r.Redirect != nil {
		if h.Mode != nginx.ModeRedirect {
			return h, bad("%s is not a redirect host", h.ServerName)
		}
		if r.Redirect.Target != "" {
			h.Redirect.Target = nginx.NormalizeRedirectTarget(r.Redirect.Target)
		}
		if r.Redirect.Code != 0 {
			h.Redirect.Code = r.Redirect.Code
		}
		h.Redirect.PreservePath = r.Redirect.PreservePath
	}
	if r.Root != nil {
		if h.Mode != nginx.ModeStatic {
			return h, bad("%s is not a static host", h.ServerName)
		}
		h.Root = *r.Root
	}
	if r.Proxy != nil {
		var p *nginx.ProxyConfig
		for i := range h.Locations {
			if h.Locations[i].Path == "/" && h.Locations[i].Proxy != nil {
				p = h.Locations[i].Proxy
			}
		}
		if p == nil {
			return h, bad("this host has no reverse proxy at /")
		}
		if r.Proxy.Upstream != "" || r.Proxy.Group != "" {
			if r.Proxy.Upstream != "" && r.Proxy.Group != "" {
				return h, bad("give either an upstream address or an upstream group")
			}
			if err := setUpstream(s, p, *r.Proxy); err != nil {
				return h, err
			}
		}
		p.WebSocket = r.Proxy.WebSocket
		for dst, v := range map[*string]string{&p.ConnectTimeout: r.Proxy.ConnectTimeout, &p.ReadTimeout: r.Proxy.ReadTimeout, &p.SendTimeout: r.Proxy.SendTimeout} {
			if v != "" {
				*dst = v
			}
		}
		p.MaxBodySize = r.Proxy.MaxBodySize
	}
	if r.AccessLog != nil {
		h.AccessLog = *r.AccessLog
	}
	if r.ErrorLog != nil {
		h.ErrorLog = *r.ErrorLog
	}
	return h, common(s, &h, r)
}

// common applies what a create and an update share.
func common(s *app.Services, h *nginx.Host, r Request) error {
	if r.SSL != nil {
		if r.SSL.Certificate == "" {
			h.SSL = nginx.SSLConfig{}
			h.Presets = presets.KeepApplicable(*h)
		} else {
			cert, key, err := certPaths(s, r.SSL.Certificate)
			if err != nil {
				return err
			}
			h.SSL = nginx.SSLConfig{Enabled: true, CertFile: cert, KeyFile: key, HTTP2: r.SSL.HTTP2, HTTP3: r.SSL.HTTP3, ForceHTTPS: r.SSL.ForceHTTPS}
			if h.ListenSSL == 0 {
				h.ListenSSL = s.Config.Nginx.HTTPSPort
			}
		}
	}
	if h.SSL.HTTP3 && !s.Manager.Renderer.Build.SupportsHTTP3() {
		return bad("the installed Nginx does not support HTTP/3")
	}
	if r.Presets != nil {
		var names []string
		for _, n := range *r.Presets {
			if n = strings.TrimSpace(n); n == "" {
				continue
			}
			if _, ok := presets.Get(n); !ok {
				return bad("unknown preset %q", n)
			}
			names = append(names, n)
		}
		h.Presets = presets.Sort(names)
		allowed := map[string]bool{}
		for _, p := range presets.Applicable(*h) {
			allowed[p.Name] = true
		}
		for _, n := range h.Presets {
			if !allowed[n] {
				return bad("preset %q does not apply to this host", n)
			}
		}
	}
	for _, c := range []struct {
		v      *string
		dst    *string
		exists func(string) bool
		what   string
	}{
		{r.IPList, &h.IPListName, s.IPLists.Store.Exists, "IP list"},
		{r.RateLimit, &h.RateLimit, s.RateLimits.Exists, "rate limit"},
		{r.CountryList, &h.CountryList, s.GeoBlock.Exists, "country list"},
		{r.AccessList, &h.AccessListName, s.AccessLists.Exists, "access list"},
		{r.ErrorPages, &h.ErrorPagesSnippet, s.ErrorPages.Store.Exists, "error pages"},
	} {
		if err := ref(c.what, c.v, c.dst, c.exists, c.what); err != nil {
			return err
		}
	}
	if r.SatisfyAny != nil {
		h.SatisfyAny = *r.SatisfyAny
	}
	return nil
}
