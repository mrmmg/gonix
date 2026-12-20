package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/webauth"
	"github.com/mrmmg/gonix/internal/webpanel"
)

// The web panel screen controls the panel and its accounts. It calls the same
// functions as 'gonix web ...' (internal/webauth and the control socket); it
// holds no state of its own. Accounts are created here and in the CLI only,
// never from the web.

func webStore(deps Deps) *webauth.Store { return webauth.Open(deps.Config.Web.Dir, false) }

func webClient(deps Deps) *webpanel.Client { return webpanel.NewClient(deps.Config.Web.ControlSocket) }

// webAudit records an account or window change, with no secrets in it.
func webAudit(deps Deps, action, target string, err error) {
	l, lerr := audit.NewLogger(deps.Config.Logs.AuditFile)
	if lerr != nil {
		return
	}
	en := audit.Entry{Timestamp: time.Now(), User: audit.CurrentUser(), Action: action, Target: target, Result: audit.ResultSuccess, Actor: "tui"}
	if err != nil {
		en.Result, en.Error = audit.ResultFailure, err.Error()
	}
	_ = l.Log(en)
}

// enrollmentText is what is shown once after an account is created or its
// second factor is reset.
func enrollmentText(headline string, enr webauth.Enrollment) string {
	var b strings.Builder
	b.WriteString(headline + "\n")
	if enr.OTPAuthURI != "" {
		b.WriteString("\nScan this with an authenticator app (shown once):\n")
		if q, err := qrcode.New(enr.OTPAuthURI, qrcode.Medium); err == nil {
			b.WriteString(q.ToSmallString(false))
		}
		fmt.Fprintf(&b, "\nOr enter the secret by hand: %s\n", enr.TOTPSecret)
	}
	if len(enr.RecoveryCodes) > 0 {
		b.WriteString("\nRecovery codes (each works once; they are not shown again):\n")
		for _, c := range enr.RecoveryCodes {
			b.WriteString("  " + c + "\n")
		}
	}
	return b.String()
}

type webPanelScreen struct {
	deps Deps
	menu *simpleMenu
	st   *webpanel.Status
	note string
}

const (
	wpOpen = iota
	wpClose
	wpSessions
	wpUsers
	wpSetup
)

func newWebPanelScreen(deps Deps) *webPanelScreen {
	s := &webPanelScreen{deps: deps}
	s.reload()
	return s
}

func (s *webPanelScreen) reload() {
	s.st, s.note = nil, ""
	w := s.deps.Config.Web
	switch {
	case !w.Enabled:
		s.note = "The web panel is off. Choose \"Set up the web panel\" below (same as: gonix web setup --hostname NAME)"
	default:
		if st, err := webClient(s.deps).Status(); err == nil {
			s.st = &st
		} else {
			s.note = "The panel is enabled but not running. Start it: sudo gonix web service install (or: gonix web serve)"
		}
	}
	items := []menuItem{
		{title: "Open the login window", desc: fmt.Sprintf("accept logins for %s", w.Window)},
		{title: "Close the panel", desc: "stop logins and end every session"},
		{title: "Live sessions", desc: "see who is signed in; end a session"},
		{title: "Users", desc: "add, disable, reset passwords and two-factor"},
		{title: "Set up the web panel", desc: "first admin, host name and nginx host; safe to run again"},
	}
	s.menu = newSimpleMenu(items)
}

func (s *webPanelScreen) Init() tea.Cmd { return nil }

func (s *webPanelScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	if s.menu.HandleKey(km) {
		return s, nil
	}
	switch km.String() {
	case "esc", "q":
		return s, navPop()
	case "enter":
		switch s.menu.Selected() {
		case wpUsers:
			return s, navPush(newWebUsersScreen(s.deps))
		case wpSetup:
			return s, navPush(newWebSetupWizard(s.deps))
		case wpOpen:
			res, err := webClient(s.deps).OpenOrStart(s.deps.ConfigPath, s.deps.Config.Web.Window)
			webAudit(s.deps, "web_panel_opened", s.deps.Config.Web.Hostname, err)
			if err != nil {
				return newResultScreen(s.deps, "Open the login window", false, err.Error(), newWebPanelScreen(s.deps)), nil
			}
			msg := "The panel accepts logins until " + res.Until.Format("15:04:05") + "."
			if res.Token != "" {
				msg += "\nOne-time link: " + s.deps.Config.Web.PanelURL() + "?open=" + res.Token
			}
			return newResultScreen(s.deps, "Open the login window", true, msg, newWebPanelScreen(s.deps)), nil
		case wpClose:
			err := webClient(s.deps).Close()
			webAudit(s.deps, "web_panel_closed", s.deps.Config.Web.Hostname, err)
			if err != nil {
				return newResultScreen(s.deps, "Close the panel", false, err.Error(), newWebPanelScreen(s.deps)), nil
			}
			return newResultScreen(s.deps, "Close the panel", true, "The panel is closed, every session ended and the server stopped.", newWebPanelScreen(s.deps)), nil
		case wpSessions:
			return s, navPush(newWebSessionsScreen(s.deps))
		}
	}
	return s, nil
}

func (s *webPanelScreen) View(width, height int) string {
	body := headerStyle.Render("Web panel") + "\n\n"
	w := s.deps.Config.Web
	body += fmt.Sprintf("Host name: %s\nListening: %s\n", orDash(w.Hostname), orDash(w.Listen))
	if s.st != nil {
		line := "State: " + s.st.State
		if s.st.State == "open" && !s.st.AlwaysOn {
			line += " until " + s.st.Until.Format("15:04:05")
		}
		body += line + fmt.Sprintf("\nLive sessions: %d\n", len(s.st.Sessions))
	}
	if s.note != "" {
		body += "\n" + mutedStyle.Render(s.note) + "\n"
	}
	body += "\n" + s.menu.ViewFit(body, height)
	return renderFrame(width, height, "GONIX", body, [][2]string{{"↑↓", "Navigate"}, {"Enter", "Select"}, {"Esc", "Back"}})
}

// --- sessions ---

type webSessionsScreen struct {
	deps     Deps
	sessions []webpanel.Session
	menu     *simpleMenu
	err      string
}

func newWebSessionsScreen(deps Deps) *webSessionsScreen {
	s := &webSessionsScreen{deps: deps}
	st, err := webClient(deps).Status()
	if err != nil {
		s.err = "The panel is not running."
		return s
	}
	s.sessions = st.Sessions
	items := make([]menuItem, 0, len(st.Sessions))
	for _, x := range st.Sessions {
		items = append(items, menuItem{title: x.User, desc: fmt.Sprintf("%s from %s", x.Role, x.IP)})
	}
	if len(items) == 0 {
		s.err = "Nobody is signed in."
		return s
	}
	s.menu = newSimpleMenu(items)
	return s
}

func (s *webSessionsScreen) Init() tea.Cmd { return nil }

func (s *webSessionsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	if s.menu != nil && s.menu.HandleKey(km) {
		return s, nil
	}
	switch km.String() {
	case "esc", "q":
		return s, navPop()
	case "enter":
		if s.menu == nil {
			return s, nil
		}
		user := s.sessions[s.menu.Selected()].User
		return newConfirmScreen("End session", "End the session of "+user+"?", func() (screen, tea.Cmd) {
			_, err := webClient(s.deps).Kill(user)
			webAudit(s.deps, "web_session_ended", user, err)
			if err != nil {
				return newResultScreen(s.deps, "End session", false, err.Error(), newWebSessionsScreen(s.deps)), nil
			}
			return newResultScreen(s.deps, "End session", true, "The session ended.", newWebSessionsScreen(s.deps)), nil
		}, func() (screen, tea.Cmd) { return s, nil }), nil
	}
	return s, nil
}

func (s *webSessionsScreen) View(width, height int) string {
	body := headerStyle.Render("Live sessions") + "\n\n"
	if s.menu == nil {
		body += mutedStyle.Render(s.err)
	} else {
		body += s.menu.ViewFit(body, height)
	}
	return renderFrame(width, height, "GONIX", body, [][2]string{{"↑↓", "Navigate"}, {"Enter", "End session"}, {"Esc", "Back"}})
}

// --- users ---

type webUsersScreen struct {
	deps  Deps
	users []webauth.Info
	menu  *simpleMenu
	err   string
}

func newWebUsersScreen(deps Deps) *webUsersScreen {
	s := &webUsersScreen{deps: deps}
	users, err := webStore(deps).List()
	if err != nil {
		s.err = err.Error()
	}
	s.users = users
	items := []menuItem{{title: "+ Add user", pinned: true}}
	for _, u := range users {
		state := u.Role
		if !u.Enabled {
			state += ", disabled"
		}
		items = append(items, menuItem{title: u.Username, desc: state})
	}
	s.menu = newSearchMenu(items, "user name")
	return s
}

func (s *webUsersScreen) Init() tea.Cmd { return nil }

func (s *webUsersScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	if s.menu.HandleKey(km) {
		return s, nil
	}
	switch km.String() {
	case "esc", "q":
		return s, navPop()
	case "enter":
		i := s.menu.Selected()
		if i < 0 {
			return s, nil
		}
		if i == 0 {
			return s, navPush(newWebAddUserWizard(s.deps))
		}
		return s, navPush(newWebUserScreen(s.deps, s.users[i-1].Username))
	}
	return s, nil
}

func (s *webUsersScreen) View(width, height int) string {
	body := headerStyle.Render("Web panel users") + "\n"
	if s.err != "" {
		body += errorBoxStyle.Render(s.err)
	} else {
		body += s.menu.ViewFit(body, height)
	}
	return renderFrame(width, height, "GONIX", body, searchHelp(s.menu, [][2]string{{"↑↓", "Navigate"}, {"Enter", "Select"}, {"Esc", "Back"}}))
}

func newWebAddUserWizard(deps Deps) *wizardScreen {
	fields := []wizardField{
		{Key: "name", Label: "User name:", Kind: fieldText, Validate: webauth.ValidateUsername},
		{Key: "role", Label: "Role:", Kind: fieldChoice, Options: []string{"viewer", "admin"}},
		{Key: "password", Label: "Password (at least 12 characters):", Kind: fieldText, Sensitive: true, Validate: webauth.ValidatePassword},
		{Key: "twofa", Label: "Turn on two-factor login (authenticator app)?", Kind: fieldBool},
	}
	return newWizard("Add web panel user", fields, func(v map[string]string) (screen, tea.Cmd) {
		enr, err := webStore(deps).Add(v["name"], v["role"], v["password"], v["twofa"] == "yes")
		webAudit(deps, "web_user_added", v["name"]+" ("+v["role"]+")", err)
		if err != nil {
			return newResultScreen(deps, "Add web panel user", false, err.Error(), newWebUsersScreen(deps)), nil
		}
		return newViewerScreen("Account "+v["name"]+" created", enrollmentText("Account "+v["name"]+" created.", enr), newWebUsersScreen(deps)), nil
	}, func() (screen, tea.Cmd) { return newWebUsersScreen(deps), nil })
}

type webUserScreen struct {
	deps    Deps
	name    string
	info    webauth.Info
	menu    *simpleMenu
	actions []webUserAction
}

type webUserAction int

const (
	wuToggle webUserAction = iota
	wuRole
	wuPassword
	wuTwoFactorOn
	wuTwoFactorReset
	wuTwoFactorOff
	wuRecovery
	wuRemove
)

func newWebUserScreen(deps Deps, name string) *webUserScreen {
	s := &webUserScreen{deps: deps, name: name}
	s.info, _ = webStore(deps).Get(name)
	toggle := "Disable account"
	if !s.info.Enabled {
		toggle = "Enable account"
	}
	role := "Make admin"
	if s.info.Role == "admin" {
		role = "Make viewer"
	}
	items := []menuItem{{title: toggle}, {title: role}, {title: "Reset password"}}
	s.actions = []webUserAction{wuToggle, wuRole, wuPassword}
	if s.info.TwoFactor {
		items = append(items,
			menuItem{title: "Reset two-factor", desc: "new QR code and recovery codes"},
			menuItem{title: "Turn off two-factor", desc: "the password alone signs in"},
			menuItem{title: "New recovery codes"})
		s.actions = append(s.actions, wuTwoFactorReset, wuTwoFactorOff, wuRecovery)
	} else {
		items = append(items, menuItem{title: "Turn on two-factor", desc: "authenticator app and recovery codes"})
		s.actions = append(s.actions, wuTwoFactorOn)
	}
	items = append(items, menuItem{title: "Remove account"})
	s.actions = append(s.actions, wuRemove)
	s.menu = newSimpleMenu(items)
	return s
}

func (s *webUserScreen) Init() tea.Cmd { return nil }

func (s *webUserScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	if s.menu.HandleKey(km) {
		return s, nil
	}
	switch km.String() {
	case "esc", "q":
		return s, navPop()
	case "enter":
		if i := s.menu.Selected(); i >= 0 && i < len(s.actions) {
			return s.dispatch(s.actions[i])
		}
	}
	return s, nil
}

func (s *webUserScreen) done(title, action string, err error, okMsg string) (screen, tea.Cmd) {
	webAudit(s.deps, action, s.name, err)
	if err != nil {
		return newResultScreen(s.deps, title, false, err.Error(), newWebUserScreen(s.deps, s.name)), nil
	}
	return newResultScreen(s.deps, title, true, okMsg, newWebUserScreen(s.deps, s.name)), nil
}

func (s *webUserScreen) dispatch(choice webUserAction) (screen, tea.Cmd) {
	st := webStore(s.deps)
	back := newWebUsersScreen(s.deps)
	switch choice {
	case wuToggle:
		err := st.SetEnabled(s.name, !s.info.Enabled)
		return s.done("Account", "web_user_enabled_changed", err, "Done. A disabled account's sessions end at once.")
	case wuRole:
		role := "admin"
		if s.info.Role == "admin" {
			role = "viewer"
		}
		return s.done("Role", "web_user_role_changed", st.SetRole(s.name, role), "The role is now "+role+".")
	case wuPassword:
		fields := []wizardField{{Key: "password", Label: "New password (at least 12 characters):", Kind: fieldText, Sensitive: true, Validate: webauth.ValidatePassword}}
		return newWizard("Reset password — "+s.name, fields, func(v map[string]string) (screen, tea.Cmd) {
			return s.done("Reset password", "web_user_password_reset", st.ResetPassword(s.name, v["password"]), "The password was reset. The user must change it at the next login.")
		}, func() (screen, tea.Cmd) { return s, nil }), nil
	case wuTwoFactorOn:
		enr, err := st.ResetTwoFactor(s.name)
		webAudit(s.deps, "web_user_2fa_enabled", s.name, err)
		if err != nil {
			return newResultScreen(s.deps, "Turn on two-factor", false, err.Error(), s), nil
		}
		return newViewerScreen("Two-factor on", enrollmentText("Two-factor login is on for "+s.name+".", enr), newWebUserScreen(s.deps, s.name)), nil
	case wuTwoFactorOff:
		return newConfirmScreen("Turn off two-factor", "Turn off two-factor for "+s.name+"? The password alone will sign in, and the recovery codes stop working.", func() (screen, tea.Cmd) {
			return s.done("Turn off two-factor", "web_user_2fa_disabled", st.DisableTwoFactor(s.name), "Two-factor login is off. The password alone signs in.")
		}, func() (screen, tea.Cmd) { return s, nil }), nil
	case wuTwoFactorReset:
		return newConfirmScreen("Reset two-factor", "Make a new secret for "+s.name+"? The old authenticator stops working.", func() (screen, tea.Cmd) {
			enr, err := st.ResetTwoFactor(s.name)
			webAudit(s.deps, "web_user_2fa_reset", s.name, err)
			if err != nil {
				return newResultScreen(s.deps, "Reset two-factor", false, err.Error(), s), nil
			}
			return newViewerScreen("Two-factor reset", enrollmentText("Two-factor reset for "+s.name+".", enr), newWebUserScreen(s.deps, s.name)), nil
		}, func() (screen, tea.Cmd) { return s, nil }), nil
	case wuRecovery:
		codes, err := st.NewRecovery(s.name)
		webAudit(s.deps, "web_user_recovery_codes", s.name, err)
		if err != nil {
			return newResultScreen(s.deps, "Recovery codes", false, err.Error(), s), nil
		}
		return newViewerScreen("Recovery codes", "New recovery codes for "+s.name+" (the old ones no longer work; not shown again):\n\n  "+strings.Join(codes, "\n  "), s), nil
	case wuRemove:
		return newConfirmScreen("Remove account", "Remove "+s.name+"? The account and its sessions are gone for good.", func() (screen, tea.Cmd) {
			err := st.Remove(s.name)
			webAudit(s.deps, "web_user_removed", s.name, err)
			if err != nil {
				return newResultScreen(s.deps, "Remove account", false, err.Error(), s), nil
			}
			return newResultScreen(s.deps, "Remove account", true, "The account was removed.", back), nil
		}, func() (screen, tea.Cmd) { return s, nil }), nil
	}
	return s, nil
}

func (s *webUserScreen) View(width, height int) string {
	body := headerStyle.Render("Web panel user: "+s.name) + "\n\n"
	tf := "off"
	if s.info.TwoFactor {
		tf = fmt.Sprintf("on (%d recovery codes left)", s.info.RecoveryCodesLeft)
	}
	body += fmt.Sprintf("Role: %s   Enabled: %v   Two-factor: %s\n\n", s.info.Role, s.info.Enabled, tf)
	body += s.menu.ViewFit(body, height)
	return renderFrame(width, height, "GONIX", body, [][2]string{{"↑↓", "Navigate"}, {"Enter", "Select"}, {"Esc", "Back"}})
}
