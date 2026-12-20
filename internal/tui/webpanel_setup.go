package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mrmmg/gonix/internal/webauth"
	"github.com/mrmmg/gonix/internal/websetup"
)

// The setup wizard asks for the same things as 'gonix web setup' (and its
// flags) and calls the same websetup.Enable, so both ways behave alike.

func webSetupFields(deps Deps, needAdmin bool) []wizardField {
	w := deps.Config.Web
	notEmpty := func(v string) error {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("this is required")
		}
		return nil
	}
	advanced := func(v map[string]string) bool { return v["advanced"] == "yes" }
	var f []wizardField
	if needAdmin {
		f = append(f,
			wizardField{Key: "user", Label: "First admin user name:", Kind: fieldText, Default: "admin", Validate: webauth.ValidateUsername},
			wizardField{Key: "password", Label: "Admin password (at least 12 characters):", Kind: fieldText, Sensitive: true, Validate: webauth.ValidatePassword},
			wizardField{Key: "twofa", Label: "Turn on two-factor login (authenticator app) for this admin?", Kind: fieldBool},
		)
	}
	f = append(f,
		wizardField{Key: "hostname", Label: "Host name of the panel (--hostname):", Kind: fieldText, Default: w.Hostname, Placeholder: "panel.example.lan", Validate: notEmpty},
		wizardField{Key: "vhost", Label: "Write the nginx host for it? (No = --no-vhost, you proxy it yourself)", Kind: fieldBool, BoolDefault: true},
		wizardField{Key: "advanced", Label: "Change advanced settings?", Kind: fieldBool},
		wizardField{Key: "listen", Label: "Listen (--listen):", Kind: fieldText, Default: w.Listen, ShowIf: advanced},
		wizardField{Key: "allow", Label: "Allowed client CIDRs, comma separated (--allow; empty = loopback and private):", Kind: fieldText, Default: strings.Join(w.Allow, ","), ShowIf: advanced},
		wizardField{Key: "window", Label: "Login window (--window, 1m to 60m):", Kind: fieldText, Default: w.Window.String(), ShowIf: advanced},
		wizardField{Key: "session", Label: "Session length (--session, 1m to 60m):", Kind: fieldText, Default: w.Session.String(), ShowIf: advanced},
		wizardField{Key: "token", Label: "Require a single-use link to open (--require-open-token)?", Kind: fieldBool, BoolDefault: w.RequireOpenToken, ShowIf: advanced},
		wizardField{Key: "open", Label: "Open the panel now?", Kind: fieldBool, BoolDefault: true},
	)
	return f
}

func newWebSetupWizard(deps Deps) *wizardScreen {
	needAdmin := true
	if ok, err := webStore(deps).HasEnabledAdmin(); err == nil && ok {
		needAdmin = false
	}
	back := func() (screen, tea.Cmd) { return newWebPanelScreen(deps), nil }
	return newWizard("Set up the web panel", webSetupFields(deps, needAdmin), func(v map[string]string) (screen, tea.Cmd) {
		fail := func(err error) (screen, tea.Cmd) {
			return newResultScreen(deps, "Set up the web panel", false, err.Error(), newWebPanelScreen(deps)), nil
		}
		var enrollment string
		if needAdmin {
			enr, err := webStore(deps).Add(v["user"], "admin", v["password"], v["twofa"] == "yes")
			webAudit(deps, "web_user_added", v["user"]+" (admin)", err)
			if err != nil {
				return fail(err)
			}
			enrollment = enrollmentText("Account "+v["user"]+" created.", enr)
		}
		in := websetup.Input{Hostname: ptr(v["hostname"]), NoVhost: v["vhost"] != "yes"}
		if v["advanced"] == "yes" {
			allow := websetup.SplitList(v["allow"])
			tok := v["token"] == "yes"
			in.Listen, in.Allow, in.Window, in.Session, in.RequireOpenToken = ptr(v["listen"]), &allow, ptr(v["window"]), ptr(v["session"]), &tok
		}
		w, err := websetup.Enable(context.Background(), &deps, deps.ConfigPath, deps.Config.Web, in, nil)
		webAudit(deps, "web_panel_enabled", v["hostname"], err)
		if err != nil {
			if enrollment != "" {
				err = fmt.Errorf("%w\n\nThe admin account was created; run setup again to finish.", err)
			}
			return fail(err)
		}
		deps.Config.Web = w
		msg := "The web panel is enabled for " + w.Hostname + ". It is closed until you open it."
		if v["open"] == "yes" {
			res, oerr := webClient(deps).Open(w.Window)
			webAudit(deps, "web_panel_opened", w.Hostname, oerr)
			switch {
			case oerr != nil:
				msg += "\nCould not open it now: " + oerr.Error() + "\nStart the server (sudo gonix web service install, or: gonix web serve), then open it."
			default:
				msg += "\nOpen until " + res.Until.Format("15:04:05") + ": " + w.PanelURL()
				if res.Token != "" {
					msg += "?open=" + res.Token
				}
			}
		}
		next := newWebPanelScreen(deps)
		if enrollment != "" {
			return newViewerScreen("Web panel set up", enrollment+"\n"+msg, next), nil
		}
		return newResultScreen(deps, "Set up the web panel", true, msg, next), nil
	}, back).withReview(func(v map[string]string) []string {
		out := []string{"Host name → " + v["hostname"]}
		if needAdmin {
			tf := "two-factor off"
			if v["twofa"] == "yes" {
				tf = "two-factor on"
			}
			out = append(out, "Create admin → "+v["user"]+" ("+tf+")")
		}
		if v["vhost"] == "yes" {
			out = append(out, "Write the nginx host (tested with nginx -t, rolled back on failure)")
		} else {
			out = append(out, "No nginx host (you proxy the panel yourself)")
		}
		if v["open"] == "yes" {
			out = append(out, "Open the panel now")
		}
		return out
	})
}

func ptr[T any](v T) *T { return &v }
