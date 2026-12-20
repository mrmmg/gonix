package webpanel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/lab"
	"github.com/mrmmg/gonix/internal/transfer"
	"github.com/mrmmg/gonix/internal/update"
	"github.com/mrmmg/gonix/internal/webauth"
)

// importMax is the largest export file the panel accepts. A real export is a
// few hundred KB; anything near this is not one.
const importMax = 32 << 20

// refreshGap is how often "Check now" may really ask GitHub.
const refreshGap = 30 * time.Second

// adminOnly answers 403 to a viewer and reports whether the handler must stop.
// Writes are already refused for viewers by authed(); this is for the reads
// that show accounts, sessions or secrets-adjacent files.
func adminOnly(w http.ResponseWriter, r *http.Request) (Session, bool) {
	ss := r.Context().Value(keySession).(Session)
	if ss.Role != webauth.RoleAdmin {
		writeErr(w, http.StatusForbidden, "Only administrators can see this.")
		return ss, false
	}
	return ss, true
}

// --- export ---

// exportRoute downloads everything GoNix manages as one archive. It holds the
// access lists' password hashes, so it is for administrators and is audited.
// Panel accounts and the encryption key are never in it (transfer drops them).
func (s *Server) exportRoute() route {
	return route{"GET " + api + "/export", func(w http.ResponseWriter, r *http.Request) {
		b := s.backend(w)
		if b == nil {
			return
		}
		ss, ok := adminOnly(w, r)
		if !ok {
			return
		}
		var buf bytes.Buffer
		m, err := transfer.Export(&buf, b.TransferDirs(), b.Manager)
		if err != nil {
			s.auditEvent(s.whoCtx(ss), "config_export_failed", "web", audit.ResultFailure, err)
			writeErr(w, http.StatusInternalServerError, "The export failed: "+err.Error())
			return
		}
		s.auditEvent(s.whoCtx(ss), "config_exported", fmt.Sprintf("%d enabled host(s)", len(m.Enabled)), audit.ResultSuccess, nil)
		name := "gonix-export-" + m.Created.Format("20060102-150405") + ".tar.gz"
		w.Header().Set("Content-Type", "application/gzip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		w.Header().Set("Content-Length", itoa(buf.Len()))
		_, _ = w.Write(buf.Bytes())
	}}
}

// --- the routes that change something ---

func (s *Server) systemRoutes() []writeRoute {
	return []writeRoute{
		{"POST " + api + "/import", "", importArchive},
		{"PATCH " + api + "/settings", "", settingsSave},
		{"POST " + api + "/nginx/start", "", s.nginxAction("start")},
		{"POST " + api + "/nginx/stop", "", s.nginxAction("stop")},
		{"POST " + api + "/nginx/restart", "", s.nginxAction("restart")},
		{"POST " + api + "/nginx/reload", "", s.nginxAction("reload")},
		{"POST " + api + "/nginx/test", "", s.nginxAction("test")},
		{"POST " + api + "/lab", "", s.labSetup},
		{"DELETE " + api + "/lab", "", s.labRemove},
		{"POST " + api + "/lab/start", "", s.labPower(true)},
		{"POST " + api + "/lab/stop", "", s.labPower(false)},
		{"POST " + api + "/lab/hosts", "", s.labAddHost},
	}
}

// importArchive reads an export and writes its files through the shared
// pipeline (backup, write, nginx -t, reload or roll back). The body is the
// archive itself; ?overwrite=1 replaces files that already differ.
func importArchive(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	if len(body) == 0 {
		return "", bad("Choose an export file first.")
	}
	plan, err := transfer.Read(bytes.NewReader(body), s.TransferDirs())
	if err != nil {
		return "", bad(err.Error())
	}
	overwrite := pv(ctx, "overwrite") == "1"
	if c := plan.Conflicts(); len(c) > 0 && !overwrite {
		return "", bad("These files already exist with different content:\n  " + strings.Join(c, "\n  ") + "\nTick \"Replace files that differ\" to overwrite them.")
	}
	if err := s.Importer().Apply(ctx, plan, overwrite); err != nil {
		return "", err
	}
	return fmt.Sprintf("Imported %d file(s) from %s; %d host(s) enabled.", len(plan.Files), plan.Manifest.Hostname, len(plan.Enable)), nil
}

func settingsSave(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		UpdateCheck     *bool `json:"update_check"`
		RestartExporter *bool `json:"restart_exporter"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	if in.UpdateCheck == nil && in.RestartExporter == nil {
		return "", bad("Nothing to change.")
	}
	u := s.UpdateSettings()
	if in.UpdateCheck != nil {
		u.Check = *in.UpdateCheck
	}
	if in.RestartExporter != nil {
		u.RestartExporter = *in.RestartExporter
	}
	note := fmt.Sprintf("set update.check=%v and update.restart_exporter=%v in %s", u.Check, u.RestartExporter, s.ConfigPath)
	if noteOnly(ctx, s, note) {
		return "", nil
	}
	if err := s.SaveUpdateSettings(u); err != nil {
		return "", opFailed(err.Error())
	}
	_ = s.Audit.Log(audit.NewEntry(ctx, "settings_changed", fmt.Sprintf("update.check=%v restart_exporter=%v", u.Check, u.RestartExporter), audit.ResultSuccess, nil))
	return "Settings saved.", nil
}

// --- the lab ---

func (s *Server) labFor() (*lab.Lab, error) {
	if !lab.Enabled() {
		return nil, bad("The lab is off on this server. Start the panel with " + lab.EnvVar + "=1 to use it.")
	}
	return s.newLab(), nil
}

func (s *Server) labSetup(ctx context.Context, svc *app.Services, body json.RawMessage) (string, error) {
	l, err := s.labFor()
	if err != nil {
		return "", err
	}
	var in struct {
		Dir       string `json:"dir"`
		HTTPPort  int    `json:"http_port"`
		HTTPSPort int    `json:"https_port"`
		Include   string `json:"include"`
		Samples   bool   `json:"samples"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	o := lab.Options{Dir: in.Dir, HTTPPort: in.HTTPPort, HTTPSPort: in.HTTPSPort, Include: in.Include, Samples: in.Samples}
	if err := o.Validate(); err != nil {
		return "", bad(err.Error())
	}
	if noteOnly(ctx, svc, "set up the lab in "+o.Dir+" and start its nginx") {
		return "", nil
	}
	st, err := l.Setup(ctx, o)
	if err != nil {
		return "", opFailed(err.Error())
	}
	s.auditEvent(ctx, "lab_setup", st.Dir, audit.ResultSuccess, nil)
	return fmt.Sprintf("The lab is running in %s on ports %d/%d with %d test host(s).", st.Dir, st.HTTPPort, st.HTTPSPort, len(st.Hosts)), nil
}

func (s *Server) labRemove(ctx context.Context, svc *app.Services, _ json.RawMessage) (string, error) {
	l, err := s.labFor()
	if err != nil {
		return "", err
	}
	if noteOnly(ctx, svc, "stop the lab and delete everything it created") {
		return "", nil
	}
	if err := l.Remove(ctx); err != nil {
		return "", opFailed(err.Error())
	}
	s.auditEvent(ctx, "lab_removed", "lab", audit.ResultSuccess, nil)
	return "The lab was removed.", nil
}

func (s *Server) labPower(start bool) writeFunc {
	return func(ctx context.Context, svc *app.Services, _ json.RawMessage) (string, error) {
		l, err := s.labFor()
		if err != nil {
			return "", err
		}
		if st, err := l.Load(); err != nil || st == nil {
			return "", bad("There is no lab yet. Set one up first.")
		}
		word := map[bool]string{true: "start", false: "stop"}[start]
		if noteOnly(ctx, svc, word+" the lab's nginx") {
			return "", nil
		}
		if start {
			err = l.Start(ctx)
		} else {
			err = l.Stop(ctx)
		}
		if err != nil {
			return "", opFailed(err.Error())
		}
		s.auditEvent(ctx, "lab_"+word, "lab", audit.ResultSuccess, nil)
		return "The lab's nginx was " + word + "ed.", nil
	}
}

func (s *Server) labAddHost(ctx context.Context, svc *app.Services, body json.RawMessage) (string, error) {
	l, err := s.labFor()
	if err != nil {
		return "", err
	}
	var in struct {
		Scenario string `json:"scenario"`
		Domain   string `json:"domain"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	sc, ok := lab.ScenarioByID(in.Scenario)
	if !ok {
		return "", bad("Choose one of the listed kinds of test host.")
	}
	if in.Domain == "" {
		in.Domain = sc.DefaultDomain
	}
	st, err := l.Load()
	if err != nil {
		return "", opFailed(err.Error())
	}
	if st == nil {
		return "", bad("There is no lab yet. Set one up first.")
	}
	if noteOnly(ctx, svc, "add the test host "+sc.Title+" ("+in.Domain+") to the lab") {
		return "", nil
	}
	h, err := l.AddHost(ctx, st, sc.ID, in.Domain)
	if err != nil {
		// A bad domain or an existing file is the person's to fix; the rest is not.
		if strings.Contains(err.Error(), "domain") || strings.Contains(err.Error(), "already exists") {
			return "", bad(err.Error())
		}
		return "", opFailed(err.Error())
	}
	s.auditEvent(ctx, "lab_host_added", h.File, audit.ResultSuccess, nil)
	return "Wrote and enabled " + h.File + ". When adopted: " + sc.Adopt + ".", nil
}

// --- reads ---

func (s *Server) getLab(w http.ResponseWriter, r *http.Request) {
	st := lab.Status{Enabled: lab.Enabled(), Hosts: []lab.Host{}}
	if st.Enabled {
		var err error
		if st, err = s.newLab().Status(r.Context()); err != nil {
			fail(w, err)
			return
		}
	}
	type scenario struct {
		ID            string `json:"id"`
		Title         string `json:"title"`
		DefaultDomain string `json:"default_domain"`
		NeedsDomain   bool   `json:"needs_domain"`
	}
	sc := []scenario{}
	for _, x := range lab.Scenarios {
		sc = append(sc, scenario{x.ID, x.Title, x.DefaultDomain, x.NeedsDomain()})
	}
	type choice struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	inc := []choice{}
	for _, c := range lab.IncludeChoices {
		inc = append(inc, choice{c.ID, c.Title})
	}
	writeJSON(w, http.StatusOK, map[string]any{"lab": st, "scenarios": sc, "includes": inc,
		"defaults": map[string]any{"dir": lab.DefaultDir, "http_port": lab.DefaultHTTPPort, "https_port": lab.DefaultHTTPSPort}})
}

// getUpdates tells whether a newer GoNix exists. It only reads: replacing the
// program is done from the terminal (`sudo gonix update`), never from a page
// served by the very process that would be replaced. ?refresh=1 asks GitHub
// again (at most every 30 seconds); otherwise a check from the last day is reused.
func (s *Server) getUpdates(w http.ResponseWriter, r *http.Request) {
	b := s.backend(w)
	if b == nil {
		return
	}
	cur := s.Version
	out := map[string]any{"current": cur, "checking_enabled": b.UpdateSettings().Check}
	cache := update.CachePath(b.Config.Logs.AuditFile)
	if rel, _, ok := update.ReadCache(cache); ok {
		fill(out, rel, cur)
	}
	if r.URL.Query().Get("refresh") == "1" {
		s.mu.Lock()
		wait := s.refreshAt.Sub(s.now())
		if wait <= 0 {
			s.refreshAt = s.now().Add(refreshGap)
		}
		s.mu.Unlock()
		if wait > 0 {
			writeErr(w, http.StatusTooManyRequests, "Checked a moment ago. Try again in a few seconds.")
			return
		}
		rel, err := s.updateClient().Check(r.Context(), cache, true)
		if err != nil {
			out["error"] = "Could not reach GitHub."
		} else {
			fill(out, rel, cur)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func fill(out map[string]any, rel update.Release, cur string) {
	out["latest"], out["notes"], out["url"], out["published"] = rel.Version, rel.Notes, rel.URL, rel.Published
	out["update_available"] = update.Newer(rel.Tag, cur)
}

// getPanel is the panel's own status. The sessions (with addresses) are for administrators.
func (s *Server) getPanel(w http.ResponseWriter, r *http.Request) {
	ss := r.Context().Value(keySession).(Session)
	st := s.Status()
	out := map[string]any{"state": st.State, "always_on": st.AlwaysOn, "hostname": st.Hostname, "listen": st.Listen,
		"session_minutes": int(s.cfg.Session.Minutes()), "sessions": []Session{}}
	if !st.Until.IsZero() {
		out["until"] = st.Until
	}
	if ss.Role == webauth.RoleAdmin {
		out["sessions"] = st.Sessions
	}
	writeJSON(w, http.StatusOK, out)
}

// getAccounts lists the accounts without any secret. They are created and
// changed from the terminal only; this screen never offers to.
func (s *Server) getAccounts(w http.ResponseWriter, r *http.Request) {
	if _, ok := adminOnly(w, r); !ok {
		return
	}
	infos, err := s.store.List()
	if err != nil {
		fail(w, err)
		return
	}
	if infos == nil {
		infos = []webauth.Info{}
	}
	writeJSON(w, http.StatusOK, infos)
}
