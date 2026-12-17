package webpanel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/hosts"
	"github.com/mrmmg/gonix/internal/lint"
	"github.com/mrmmg/gonix/internal/lock"
	"github.com/mrmmg/gonix/internal/logs"
	"github.com/mrmmg/gonix/internal/view"
)

// Backend is what the panel's API reads. It is the same services the TUI
// and the CLI use: the panel never reaches nginx or the files any other way.
type Backend = app.Services

// SetBackend gives the API its services. Without one, the data routes answer
// 503 and only the login and session routes work.
func (s *Server) SetBackend(b *Backend) { s.be = b }

// route is one API route. Every route is behind authed(); a write route must
// also be marked, so the viewer rule and the CSRF checks apply.
type route struct {
	pattern string // "GET /api/v1/..."
	h       http.HandlerFunc
}

func (s *Server) apiRoutes() []route {
	rs := s.readRoutes()
	rs = append(rs, s.exportRoute())
	for _, wr := range s.writeRoutes() {
		rs = append(rs, route{wr.pattern, s.writeHandler(wr)})
	}
	return rs
}

// writeRoutes is every route that changes something.
func (s *Server) writeRoutes() []writeRoute {
	var all []writeRoute
	all = append(all, s.hostRoutes()...)
	all = append(all, s.certRoutes()...)
	all = append(all, s.resourceRoutes()...)
	all = append(all, s.systemRoutes()...)
	return all
}

func (s *Server) readRoutes() []route {
	return []route{
		{"GET /api/v1/hosts", s.getHosts},
		{"GET /api/v1/hosts/{name}", s.getHost},
		{"GET /api/v1/hosts/{name}/config", s.getHostConfig},
		{"GET /api/v1/hosts/{name}/logs", s.getHostLogs},
		{"GET /api/v1/certificates", s.listOf(func(b *Backend) (any, error) { return view.Certs(b) })},
		{"GET /api/v1/access-lists", s.listOf(func(b *Backend) (any, error) { return view.AccessLists(b) })},
		{"GET /api/v1/ip-lists", s.listOf(func(b *Backend) (any, error) { return view.IPLists(b) })},
		{"GET /api/v1/country-lists", s.listOf(func(b *Backend) (any, error) { return view.CountryLists(b) })},
		{"GET /api/v1/rate-limits", s.listOf(func(b *Backend) (any, error) { return view.RateLimits(b) })},
		{"GET /api/v1/upstreams", s.listOf(func(b *Backend) (any, error) { return view.Upstreams(b) })},
		{"GET /api/v1/streams", s.listOf(func(b *Backend) (any, error) { return view.StreamProxies(b) })},
		{"GET /api/v1/error-pages", s.listOf(func(b *Backend) (any, error) { return view.ErrorPageSets(b) })},
		{"GET /api/v1/real-ip", s.getRealIP},
		{"GET /api/v1/check", s.getCheck},
		{"GET /api/v1/history", s.getHistory},
		{"GET /api/v1/history/{hash}", s.getCommit},
		{"GET /api/v1/monitoring", s.getMonitoring},
		{"GET /api/v1/nginx", s.getNginx},
		{"GET /api/v1/settings", s.getSettings},
		{"GET /api/v1/logs/stream", s.streamLogs},
		{"GET /api/v1/updates", s.getUpdates},
		{"GET /api/v1/panel", s.getPanel},
		{"GET /api/v1/accounts", s.getAccounts},
		{"GET /api/v1/lab", s.getLab},
	}
}

// backend returns the services, or answers 503 itself.
func (s *Server) backend(w http.ResponseWriter) *Backend {
	if s.be == nil {
		writeErr(w, http.StatusServiceUnavailable, "the panel has no access to the server's data")
		return nil
	}
	return s.be
}

// fail turns a service error into a response. Messages are the services'
// own, which already say what is wrong in plain words; nothing here adds a
// path or a stack.
func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, lock.ErrBusy) {
		writeErr(w, http.StatusConflict, "Another change is in progress. Try again in a moment.")
		return
	}
	writeErr(w, http.StatusInternalServerError, err.Error())
}

func (s *Server) listOf(f func(*Backend) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b := s.backend(w)
		if b == nil {
			return
		}
		v, err := f(b)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

func (s *Server) getHosts(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	list, err := b.Manager.ListHosts()
	if err != nil {
		fail(w, err)
		return
	}
	out := make([]view.Host, 0, len(list))
	for _, h := range list {
		out = append(out, view.ToHost(h))
	}
	writeJSON(w, http.StatusOK, out)
}

// findHost looks a host up by the name in the URL: its domain or its file.
func findHost(b *Backend, name string) (view.Host, string, bool, error) {
	if err := hosts.ValidateDomain(name); err != nil && strings.ContainsAny(name, "/\\") {
		return view.Host{}, "", false, nil
	}
	list, err := b.Manager.ListHosts()
	if err != nil {
		return view.Host{}, "", false, err
	}
	for _, h := range list {
		if h.ServerName == name || h.FileName == name {
			return view.ToHost(h), h.FileName, true, nil
		}
	}
	return view.Host{}, "", false, nil
}

func (s *Server) getHost(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	h, _, ok, err := findHost(b, r.PathValue("name"))
	switch {
	case err != nil:
		fail(w, err)
	case !ok:
		writeErr(w, http.StatusNotFound, "no such host")
	default:
		writeJSON(w, http.StatusOK, h)
	}
}

func (s *Server) getHostConfig(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	_, file, ok, err := findHost(b, r.PathValue("name"))
	if err != nil {
		fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "no such host")
		return
	}
	content, err := b.Manager.RawConfig(file)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"file": file, "content": content})
}

func (s *Server) getHostLogs(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	h, _, ok, err := findHost(b, r.PathValue("name"))
	if err != nil {
		fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "no such host")
		return
	}
	n := 100
	if v, err := strconv.Atoi(r.URL.Query().Get("lines")); err == nil && v > 0 && v <= 1000 {
		n = v
	}
	path := logs.AccessLogPath(b.Config.Logs.NginxDirectory, h.Name)
	if r.URL.Query().Get("kind") == "error" {
		path = logs.ErrorLogPath(b.Config.Logs.NginxDirectory, h.Name)
	}
	lines, err := logs.Tail(path, n)
	if err != nil {
		lines = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": lines})
}

func (s *Server) getRealIP(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	set, on, err := b.RealIP.Get()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": on, "cloudflare": set.Cloudflare, "header": set.Header, "proxies": append([]string{}, set.Proxies...)})
}

func (s *Server) getCheck(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	c := &lint.Checker{
		Manager: b.Manager, ConfigDir: b.Config.Nginx.ConfigDir, HTTPDir: b.Config.Nginx.HTTPSnippetsDir,
		SnippetsDir: b.Config.ErrorPages.SnippetsDirectory, AccessListDir: b.Config.AccessLists.Directory,
		Naming: b.Manager.Naming, CheckUpstreams: r.URL.Query().Get("upstreams") != "0",
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	found, err := c.Run(ctx)
	if err != nil {
		fail(w, err)
		return
	}
	out := view.Findings(found)
	res, terr := b.HostService.Tester.Test(ctx)
	writeJSON(w, http.StatusOK, map[string]any{
		"findings":   out,
		"nginx_ok":   terr == nil && res.OK,
		"nginx_test": res.Output,
	})
}

func (s *Server) getHistory(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	if b.History == nil {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "commits": []any{}})
		return
	}
	n := 50
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 500 {
		n = v
	}
	commits, err := b.History.Log(r.Context(), n)
	if err != nil {
		fail(w, err)
		return
	}
	type commit struct {
		Hash    string    `json:"hash"`
		Time    time.Time `json:"time"`
		Message string    `json:"message"`
	}
	out := []commit{}
	for _, c := range commits {
		out = append(out, commit{c.Hash, c.Time, c.Message})
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": true, "commits": out})
}

func (s *Server) getCommit(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	hash := r.PathValue("hash")
	if b.History == nil || len(hash) < 7 || len(hash) > 64 || strings.Trim(hash, "0123456789abcdef") != "" {
		writeErr(w, http.StatusNotFound, "no such change")
		return
	}
	diff, err := b.History.Show(r.Context(), hash)
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such change")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"hash": hash, "diff": diff})
}

func (s *Server) getMonitoring(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	st := b.Exporter.Status(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"unit": st.Unit, "installed": st.Installed, "running": st.Active, "state": st.State,
		"enabled_at_boot": st.Enabled, "url": st.URL, "settings": b.Config.Monitoring,
	})
}

func (s *Server) getNginx(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	st, err := b.SystemSvc.GetStatus(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	bi := b.Manager.Renderer.Build
	writeJSON(w, http.StatusOK, map[string]any{
		"running": st.Active, "enabled_at_boot": st.Enabled,
		"version": fmt.Sprintf("%d.%d.%d", bi.Major, bi.Minor, bi.Patch), "http3": bi.SupportsHTTP3(),
	})
}

// getSettings shows the settings that explain how GoNix is set up. The web
// section is left out on purpose: the panel never shows how it is secured.
func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	c := b.Config
	writeJSON(w, http.StatusOK, map[string]any{
		"nginx": map[string]any{
			"config_dir": c.Nginx.ConfigDir, "sites_available": c.Nginx.SitesAvailable, "sites_enabled": c.Nginx.SitesEnabled,
			"http_port": c.Nginx.HTTPPort, "https_port": c.Nginx.HTTPSPort,
		},
		"certificates": map[string]any{"directory": c.Certificates.Directory, "letsencrypt_dir": c.Certificates.LetsEncryptDir},
		"backup":       map[string]any{"directory": filepath.Clean(c.Backup.Directory), "keep_count": c.Backup.KeepCount},
		"history":      map[string]any{"enabled": c.History.Enabled},
		"update":       map[string]any{"check": b.UpdateSettings().Check, "restart_exporter": b.UpdateSettings().RestartExporter},
	})
}

// streamLogs sends new access log lines as Server-Sent Events.
func (s *Server) streamLogs(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	h, _, ok, err := findHost(b, r.URL.Query().Get("host"))
	if err != nil {
		fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "no such host")
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming is not supported")
		return
	}
	path := logs.AccessLogPath(b.Config.Logs.NginxDirectory, h.Name)
	if r.URL.Query().Get("kind") == "error" {
		path = logs.ErrorLogPath(b.Config.Logs.NginxDirectory, h.Name)
	}
	token, _ := r.Context().Value(keyToken).(string)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fl.Flush()

	// The stream ends with the request, with the session, and after a
	// fixed time, so no connection outlives what the person signed in for.
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Minute)
	defer cancel()
	lines := make(chan string, 256)
	go func() {
		_ = logs.Follow(ctx, path, 500*time.Millisecond, func(l string) {
			select {
			case lines <- l:
			default: // a slow reader loses lines rather than memory
			}
		})
		close(lines)
	}()
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	rc := http.NewResponseController(w)
	for {
		select {
		case <-ctx.Done():
			return
		case l, open := <-lines:
			if !open {
				return
			}
			_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := fmt.Fprintf(w, "data: %s\n\n", sseClean(l)); err != nil {
				return
			}
			fl.Flush()
		case <-tick.C:
			if !s.sess.alive(token, s.now()) {
				_, _ = fmt.Fprint(w, "event: end\ndata: session\n\n")
				fl.Flush()
				return
			}
			_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := fmt.Fprint(w, ": keep-alive\n\n"); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

// sseClean keeps a log line on one SSE line.
func sseClean(l string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(l)
}
