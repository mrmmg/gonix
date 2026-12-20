package config

import (
	"fmt"
	"net"
	"net/netip"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Limits of the web panel. They are enforced in code: a larger value in
// gonix.yaml fails validation, it is never silently clamped.
const (
	WebMinDuration = time.Minute
	WebMaxDuration = 60 * time.Minute
)

// Default locations of the panel's sockets and accounts.
const (
	DefaultWebSocket  = "/run/gonix/web.sock"
	DefaultWebControl = "/run/gonix/web-ctl.sock"
	DefaultWebDir     = "/etc/gonix/web"
)

// WebConfig is the `web:` section of gonix.yaml.
type WebConfig struct {
	// Enabled is false by default: nothing listens until an admin enables it.
	Enabled bool `yaml:"enabled"`
	// AlwaysOn skips the window (run as a service). Session limits still apply.
	AlwaysOn bool `yaml:"always_on"`
	// Window is how long the panel accepts logins after `gonix web open`.
	Window time.Duration `yaml:"window"`
	// Session is the absolute lifetime of one login.
	Session time.Duration `yaml:"session"`
	// Listen is "unix:/path" or "IP:port" (loopback or private only).
	Listen string `yaml:"listen"`
	// SocketGroup, when set, owns the Unix socket (mode 0660) so the nginx
	// worker group can reach it. Empty keeps it root-only (0600).
	SocketGroup string `yaml:"socket_group,omitempty"`
	// Hostname is the only Host header the panel answers to.
	Hostname string `yaml:"hostname"`
	// Direct means no Nginx host in front (--no-vhost on a loopback TCP
	// listen address): the panel is reached at http://<listen>/ and answers
	// to that address instead of Hostname.
	Direct bool `yaml:"direct,omitempty"`
	// Allow lists the client CIDRs. Empty means loopback and private ranges.
	Allow []string `yaml:"allow"`
	// TrustedProxies are TCP peers whose X-Forwarded-For is believed.
	// Empty means loopback. A Unix socket peer is always the proxy.
	TrustedProxies []string `yaml:"trusted_proxies,omitempty"`
	// RequireOpenToken adds a single-use link printed by `gonix web open`.
	RequireOpenToken bool `yaml:"require_open_token"`
	// ControlSocket is the root-only socket `gonix web ...` talks to.
	ControlSocket string `yaml:"control_socket"`
	// Dir holds the accounts and the encryption key.
	Dir string `yaml:"dir"`
}

func defaultWeb() WebConfig {
	return WebConfig{
		Window: 15 * time.Minute, Session: 15 * time.Minute,
		Listen: "unix:" + DefaultWebSocket, ControlSocket: DefaultWebControl, Dir: DefaultWebDir,
	}
}

var reHostname = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$`)

// Validate checks every rule that does not need the accounts file.
func (w WebConfig) Validate() error {
	for _, d := range []struct {
		name string
		v    time.Duration
	}{{"window", w.Window}, {"session", w.Session}} {
		switch {
		case d.v > WebMaxDuration:
			return fmt.Errorf("web.%s is %s, over the %d minute limit", d.name, d.v, int(WebMaxDuration.Minutes()))
		case d.v < WebMinDuration:
			return fmt.Errorf("web.%s is %s, under the 1 minute minimum", d.name, d.v)
		}
	}
	if _, _, err := ParseWebListen(w.Listen); err != nil {
		return fmt.Errorf("web.listen: %w", err)
	}
	if _, err := ParsePrefixes(w.Allow); err != nil {
		return fmt.Errorf("web.allow: %w", err)
	}
	if _, err := ParsePrefixes(w.TrustedProxies); err != nil {
		return fmt.Errorf("web.trusted_proxies: %w", err)
	}
	if w.Direct {
		network, addr, err := ParseWebListen(w.Listen)
		if err != nil {
			return fmt.Errorf("web.listen: %w", err)
		}
		if host, _, _ := net.SplitHostPort(addr); network != "tcp" || !net.ParseIP(host).IsLoopback() {
			return fmt.Errorf("web.direct needs a loopback listen address such as 127.0.0.1:7777")
		}
	}
	if w.Hostname != "" && !reHostname.MatchString(w.Hostname) {
		return fmt.Errorf("web.hostname %q must be a plain lower-case host name (no port, no scheme)", w.Hostname)
	}
	if w.Enabled && w.Hostname == "" && !w.Direct {
		return fmt.Errorf("web.hostname is required when the panel is enabled")
	}
	for _, p := range []string{w.ControlSocket, w.Dir} {
		if !filepath.IsAbs(p) {
			return fmt.Errorf("web paths must be absolute: %q", p)
		}
	}
	return nil
}

// ParseWebListen is the hard check on where the panel may listen. It
// returns the network ("unix" or "tcp") and the address. 0.0.0.0, :: and
// public addresses are refused, and so are host names.
func ParseWebListen(listen string) (network, addr string, err error) {
	if listen == "" {
		listen = "unix:" + DefaultWebSocket
	}
	if p, ok := strings.CutPrefix(listen, "unix:"); ok {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p {
			return "", "", fmt.Errorf("a socket path must be absolute and clean, got %q", p)
		}
		return "unix", p, nil
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "", "", fmt.Errorf("%q is not unix:/path or IP:port", listen)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return "", "", fmt.Errorf("%q is not an IP address (host names are not accepted)", host)
	}
	ip = ip.Unmap()
	switch {
	case ip.Zone() != "":
		return "", "", fmt.Errorf("a zone in %q is not accepted", host)
	case ip.IsUnspecified():
		return "", "", fmt.Errorf("%s would listen on every interface; use 127.0.0.1 or a private address", host)
	case !ip.IsLoopback() && !ip.IsPrivate():
		return "", "", fmt.Errorf("%s is a public address; the panel only listens on loopback and private ranges", host)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return "", "", fmt.Errorf("port %q must be 1 to 65535", port)
	}
	return "tcp", net.JoinHostPort(ip.String(), port), nil
}

// ParsePrefixes parses CIDRs; a bare address means a single host.
func ParsePrefixes(list []string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, s := range list {
		s = strings.TrimSpace(s)
		if p, err := netip.ParsePrefix(s); err == nil {
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(s)
		if err != nil {
			return nil, fmt.Errorf("%q is not an address or CIDR", s)
		}
		a = a.Unmap()
		out = append(out, netip.PrefixFrom(a, a.BitLen()))
	}
	return out, nil
}

// PanelURL is where a browser reaches the panel: the listen address when
// Direct, otherwise https on the host name (through the Nginx host).
func (w WebConfig) PanelURL() string {
	if w.Direct {
		if _, addr, err := ParseWebListen(w.Listen); err == nil {
			return "http://" + addr + "/"
		}
	}
	return "https://" + w.Hostname + "/"
}
