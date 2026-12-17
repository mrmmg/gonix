package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/certificates"
	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/webauth"
	"github.com/mrmmg/gonix/internal/webpanel"
	"github.com/mrmmg/gonix/internal/webvhost"
)

func init() {
	register(
		command{path: "web enable", write: true, args: "--hostname NAME [--listen ADDR] [--allow CIDR,...] [--window 15m] [--session 15m] [--always-on] [--require-open-token]",
			summary: "Turn the web panel on (it stays closed until 'web open'); needs an enabled admin", run: webEnable},
		command{path: "web disable", write: true, summary: "Close the panel and turn it off; accounts are kept", run: webDisable},
		command{path: "web serve", args: "[--dev]", summary: "Run the panel server in the foreground (started by 'web open')", run: webServe},
		command{path: "web open", write: true, args: "[--for 15m]", summary: "Accept logins for a window (max 60m) and print the URL", run: webOpen},
		command{path: "web close", write: true, summary: "Stop accepting logins and end every session", run: webClose},
		command{path: "web status", summary: "State, window end and live sessions", run: webStatus},
		command{path: "web sessions", write: true, args: "[kill <user>]", summary: "List live sessions, or end one", run: webSessions},
	)
}

func (e *env) webCfg() (*config.Config, error) { return config.Load(e.cfgPath) }

func (e *env) client(cfg *config.Config) *webpanel.Client {
	return webpanel.NewClient(cfg.Web.ControlSocket)
}

func parseDur(name, v string) (time.Duration, error) {
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, usageErr("--%s: %v", name, err)
	}
	return d, nil
}

func webEnable(e *env, args []string) error {
	fs := flag.NewFlagSet("web enable", flag.ContinueOnError)
	hostname := fs.String("hostname", "", "the only host name the panel answers to")
	listen := fs.String("listen", "", "unix:/path (default) or IP:port on loopback or a private range")
	allow := fs.String("allow", "", "client CIDRs, comma separated (default: loopback and private ranges)")
	window := fs.String("window", "", "how long 'web open' accepts logins (1m to 60m)")
	session := fs.String("session", "", "how long one login lasts (1m to 60m)")
	always := fs.Bool("always-on", false, "skip the window (run as a service)")
	token := fs.Bool("require-open-token", false, "print a single-use link with 'web open'")
	noVhost := fs.Bool("no-vhost", false, "do not write the nginx host (you proxy the panel yourself)")
	certFile := fs.String("tls-cert", "", "certificate file for the nginx host (default: a stored certificate that covers the host name)")
	keyFile := fs.String("tls-key", "", "private key file for --tls-cert")
	if _, err := parseFlags(fs, args); err != nil {
		return err
	}
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	w := cfg.Web
	set := setFlags(fs)
	if set["hostname"] {
		w.Hostname = *hostname
	}
	if set["listen"] {
		w.Listen = *listen
	}
	if set["allow"] {
		w.Allow = splitList(*allow)
	}
	for name, dst := range map[string]*time.Duration{"window": &w.Window, "session": &w.Session} {
		v := map[string]string{"window": *window, "session": *session}[name]
		if set[name] {
			if *dst, err = parseDur(name, v); err != nil {
				return err
			}
		}
	}
	if set["always-on"] {
		w.AlwaysOn = *always
	}
	if set["require-open-token"] {
		w.RequireOpenToken = *token
	}
	w.Enabled = true
	if err := w.Validate(); err != nil {
		return usageErr("%v", err)
	}
	store := webauth.Open(w.Dir, false)
	if ok, err := store.HasEnabledAdmin(); err != nil {
		return err
	} else if !ok {
		return fmt.Errorf("there is no enabled admin account; create one first: gonix web user add <name> --role admin")
	}
	if e.DryRun {
		e.plan.RecordNote("turn the web panel on for " + w.Hostname + " (listening on " + w.Listen + ")")
		if !*noVhost {
			if err := e.applyPanelVhost(cfg, w, *certFile, *keyFile); err != nil {
				return err
			}
		}
		return e.done("")
	}
	if err := store.EnsureKey(); err != nil {
		return err
	}
	if !*noVhost {
		if err := e.applyPanelVhost(cfg, w, *certFile, *keyFile); err != nil {
			return err
		}
	}
	if err := config.SaveWeb(e.cfgPath, w); err != nil {
		if !*noVhost {
			_ = e.removePanelVhost(cfg)
		}
		return err
	}
	e.accountAudit("web_panel_enabled", w.Hostname, nil)
	return e.done("Web panel enabled for " + w.Hostname + ". It is closed until you run: gonix web open")
}

func splitList(v string) []string {
	var out []string
	for _, p := range splitComma(v) {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitComma(v string) []string {
	var out []string
	cur := ""
	for _, r := range v {
		if r == ',' || r == ' ' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(r)
	}
	return append(out, cur)
}

func webDisable(e *env, args []string) error {
	if err := noFlags("web disable", args); err != nil {
		return err
	}
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	if e.DryRun {
		e.plan.RecordNote("close the web panel and turn it off")
		if err := e.removePanelVhost(cfg); err != nil {
			return err
		}
		return e.done("")
	}
	if err := e.removePanelVhost(cfg); err != nil {
		return err
	}
	c := e.client(cfg)
	if err := c.Close(); err != nil && !errors.Is(err, webpanel.ErrNotRunning) {
		return err
	}
	if err := c.Stop(); err != nil && !errors.Is(err, webpanel.ErrNotRunning) {
		return err
	}
	w := cfg.Web
	w.Enabled, w.AlwaysOn = false, false
	if err := config.SaveWeb(e.cfgPath, w); err != nil {
		return err
	}
	e.accountAudit("web_panel_disabled", w.Hostname, nil)
	return e.done("Web panel disabled. Accounts were kept.")
}

func webServe(e *env, args []string) error {
	fs := flag.NewFlagSet("web serve", flag.ContinueOnError)
	dev := fs.Bool("dev", false, "development server: loopback TCP only, no Host or Origin pinning")
	if _, err := parseFlags(fs, args); err != nil {
		return err
	}
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	if !cfg.Web.Enabled {
		return fmt.Errorf("the web panel is disabled; run: gonix web enable --hostname NAME")
	}
	srv, err := newWebServer(cfg, e.cfgPath, *dev)
	if err != nil {
		return err
	}
	// The same services the TUI and the CLI use, so the panel never has a
	// second way to read or change nginx.
	svc, err := mcpBuild(e.cfgPath)
	if err != nil {
		return err
	}
	svc.Audit.Actor = "web"
	srv.SetBackend(svc)
	srv.Version = Version
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return srv.Run(ctx)
}

func newWebServer(cfg *config.Config, cfgPath string, dev bool) (*webpanel.Server, error) {
	w := cfg.Web
	if dev {
		if network, _, _ := config.ParseWebListen(w.Listen); network != "tcp" {
			return nil, fmt.Errorf("--dev needs web.listen to be a loopback address such as 127.0.0.1:7777")
		}
	}
	logger, err := audit.NewLogger(cfg.Logs.AuditFile)
	if err != nil {
		return nil, err
	}
	srv, err := webpanel.New(w, webauth.Open(w.Dir, true), logger)
	if err != nil {
		return nil, err
	}
	srv.Dev = dev
	return srv, nil
}

func webOpen(e *env, args []string) error {
	fs := flag.NewFlagSet("web open", flag.ContinueOnError)
	forFlag := fs.String("for", "", "window length, 1m to 60m (default web.window)")
	if _, err := parseFlags(fs, args); err != nil {
		return err
	}
	var d time.Duration
	if *forFlag != "" {
		var err error
		if d, err = parseDur("for", *forFlag); err != nil {
			return err
		}
	}
	if d > config.WebMaxDuration {
		return usageErr("a window is at most %d minutes", int(config.WebMaxDuration.Minutes()))
	}
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	if !cfg.Web.Enabled {
		return fmt.Errorf("the web panel is disabled; run: gonix web enable --hostname NAME")
	}
	if e.DryRun {
		e.plan.RecordNote("open the web panel for logins")
		return e.done("")
	}
	c := e.client(cfg)
	res, err := c.Open(d)
	if errors.Is(err, webpanel.ErrNotRunning) {
		if err := startServer(e, cfg); err != nil {
			return err
		}
		res, err = c.Open(d)
	}
	if err != nil {
		return err
	}
	url := "https://" + cfg.Web.Hostname + "/"
	if res.Token != "" {
		url += "?open=" + res.Token
	}
	if e.JSON {
		return writeJSON(e.out, map[string]any{"ok": true, "until": res.Until, "url": url})
	}
	fmt.Fprintf(e.out, "Panel is open until %s (%d minutes).\nURL:  %s\nClose early with: gonix web close\n",
		res.Until.Local().Format("15:04"), int(time.Until(res.Until).Round(time.Minute).Minutes()), url)
	return nil
}

// startServer runs `gonix web serve` in the background, detached from this
// terminal, and waits for the control socket to answer.
func startServer(e *env, cfg *config.Config) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{}
	if e.cfgPath != "" {
		args = append(args, "--config", e.cfgPath)
	}
	args = append(args, "web", "serve")
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting the panel server: %w", err)
	}
	go cmd.Wait()
	c := e.client(cfg)
	for i := 0; i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
		if _, err := c.Status(); err == nil {
			return nil
		}
	}
	return fmt.Errorf("the panel server did not start; run 'gonix web serve' to see why")
}

func webClose(e *env, args []string) error {
	if err := noFlags("web close", args); err != nil {
		return err
	}
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	if e.DryRun {
		e.plan.RecordNote("close the web panel and end every session")
		return e.done("")
	}
	if err := e.client(cfg).Close(); err != nil {
		if errors.Is(err, webpanel.ErrNotRunning) {
			return e.done("The panel is not running, so it is closed already.")
		}
		return err
	}
	return e.done("Panel closed; every session ended.")
}

func webStatus(e *env, args []string) error {
	if err := noFlags("web status", args); err != nil {
		return err
	}
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	st, err := e.client(cfg).Status()
	running := err == nil
	if err != nil && !errors.Is(err, webpanel.ErrNotRunning) {
		return err
	}
	if !running {
		st = webpanel.Status{State: "closed", Listen: cfg.Web.Listen, Hostname: cfg.Web.Hostname, Sessions: []webpanel.Session{}}
	}
	out := map[string]any{"enabled": cfg.Web.Enabled, "running": running, "state": st.State, "until": st.Until,
		"listen": st.Listen, "hostname": st.Hostname, "sessions": st.Sessions}
	return e.show(out, func(w io.Writer) {
		switch {
		case !cfg.Web.Enabled:
			fmt.Fprintln(w, "Web panel: disabled (turn it on with: gonix web enable --hostname NAME)")
		case st.State == "open" && !st.Until.IsZero():
			fmt.Fprintf(w, "Web panel: open until %s\n", st.Until.Local().Format("15:04:05"))
		case st.State == "open":
			fmt.Fprintln(w, "Web panel: open (always on)")
		default:
			fmt.Fprintln(w, "Web panel: closed (open it with: gonix web open)")
		}
		fmt.Fprintf(w, "Listening: %s  Host: %s\n", st.Listen, st.Hostname)
		writeSessions(w, st.Sessions)
	})
}

func writeSessions(w io.Writer, list []webpanel.Session) {
	if len(list) == 0 {
		fmt.Fprintln(w, "No live sessions.")
		return
	}
	var rows [][]string
	for _, s := range list {
		rows = append(rows, []string{s.User, s.Role, s.IP, s.Expires.Local().Format("15:04:05")})
	}
	table(w, "USER\tROLE\tIP\tEXPIRES", rows)
}

func webSessions(e *env, args []string) error {
	pos, err := parseFlags(flag.NewFlagSet("web sessions", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	c := e.client(cfg)
	if len(pos) == 2 && pos[0] == "kill" {
		if e.DryRun {
			e.plan.RecordNote("end the session of " + pos[1])
			return e.done("")
		}
		ok, err := c.Kill(pos[1])
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%s has no live session", pos[1])
		}
		return e.done("Session of " + pos[1] + " ended.")
	}
	if len(pos) != 0 {
		return usageErr("expected: web sessions [kill <user>]")
	}
	st, err := c.Status()
	if errors.Is(err, webpanel.ErrNotRunning) {
		st = webpanel.Status{Sessions: []webpanel.Session{}}
	} else if err != nil {
		return err
	}
	return e.show(st.Sessions, func(w io.Writer) { writeSessions(w, st.Sessions) })
}

// panelVhost returns the vhost service on top of freshly built services, so
// the write goes through the same lock, nginx -t and rollback as every other.
func (e *env) panelVhost() (*webvhost.Service, *app.Services, error) {
	svc, err := mcpBuild(e.cfgPath)
	if err != nil {
		return nil, nil, err
	}
	svc.Audit.Actor = "cli"
	if e.DryRun {
		svc.Snippets.DryRun = e.plan
	}
	n := svc.Config.Nginx
	return &webvhost.Service{SitesAvailable: n.SitesAvailable, SitesEnabled: n.SitesEnabled, Writer: svc.Snippets}, svc, nil
}

func (e *env) applyPanelVhost(cfg *config.Config, w config.WebConfig, certFile, keyFile string) error {
	vh, svc, err := e.panelVhost()
	if err != nil {
		return err
	}
	cfg = svc.Config
	tls := webvhost.TLS{CertFile: certFile, KeyFile: keyFile}
	if (certFile == "") != (keyFile == "") {
		return usageErr("--tls-cert and --tls-key go together")
	}
	if certFile == "" {
		c, ok := certificateFor(cfg, w.Hostname)
		if !ok {
			return usageErr("no stored certificate covers %s; pass --tls-cert and --tls-key, get one with 'gonix cert', or use --no-vhost", w.Hostname)
		}
		tls = webvhost.TLS{CertFile: c.CertPath, KeyFile: c.KeyPath}
	}
	set, err := webvhost.FromConfig(w, tls, cfg.Nginx.HTTPPort, cfg.Nginx.HTTPSPort, svc.Manager.Renderer.Build.HTTP2Directive())
	if err != nil {
		return usageErr("%v", err)
	}
	return vh.Apply(context.Background(), set)
}

func (e *env) removePanelVhost(cfg *config.Config) error {
	vh, _, err := e.panelVhost()
	if err != nil {
		return err
	}
	if !vh.Exists() && !vh.Enabled() {
		return nil
	}
	return vh.Remove(context.Background())
}

// certificateFor finds a stored, valid certificate that covers host.
func certificateFor(cfg *config.Config, host string) (certificates.Certificate, bool) {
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
