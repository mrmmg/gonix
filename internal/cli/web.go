package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/charmbracelet/x/term"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/webauth"
)

// webDir is where accounts live; tests point it at a temporary directory.
var webDir = webauth.DefaultDir

func init() {
	register(
		command{path: "web user add", write: true, args: "<name> --role admin|viewer [--2fa]   (password on stdin or prompt)", summary: "Create a web panel account; two-factor is off unless --2fa (then the QR and recovery codes are shown once)", run: webUserAdd},
		command{path: "web user list", summary: "List web panel accounts", run: webUserList},
		command{path: "web user show", args: "<name>", summary: "Show one account (never any secret)", run: webUserShow},
		command{path: "web user remove", write: true, args: "<name> --yes", summary: "Delete an account", run: webUserRemove},
		command{path: "web user enable", write: true, args: "<name>", summary: "Allow an account to log in", run: webUserEnable(true)},
		command{path: "web user disable", write: true, args: "<name>", summary: "Stop an account from logging in", run: webUserEnable(false)},
		command{path: "web user role", write: true, args: "<name> admin|viewer", summary: "Change an account's role", run: webUserRole},
		command{path: "web user reset-password", write: true, args: "<name>   (new password on stdin or prompt)", summary: "Set a new password; it must be changed at the next login", run: webUserResetPassword},
		command{path: "web user reset-2fa", write: true, args: "<name>", summary: "Turn two-factor on, or renew it: new authenticator secret and recovery codes, shown once", run: webUserReset2FA},
		command{path: "web user disable-2fa", write: true, args: "<name> --yes", summary: "Turn two-factor off: the password alone signs in", run: webUserDisable2FA},
		command{path: "web user recovery", write: true, args: "<name>", summary: "New recovery codes, shown once", run: webUserRecovery},
	)
}

// accountAudit records an account change in the audit log: who ran it as a
// Linux user, what changed, never a secret. Account commands do not build
// the Nginx services, so the log path comes straight from the configuration.
func (e *env) accountAudit(action, target string, err error) {
	cfg, cerr := config.Load(e.cfgPath)
	if cerr != nil {
		return
	}
	logUpdate(cfg, action, target, err)
}

func (e *env) store() *webauth.Store { return webauth.Open(webDir, false) }

// readNewPassword reads a password from the terminal (asked twice) or, when
// stdin is a pipe, from its first line. It is never an argument.
func readNewPassword(what string) (string, error) {
	if f, ok := stdin.(*os.File); ok && term.IsTerminal(f.Fd()) {
		fmt.Fprintf(os.Stderr, "%s: ", what)
		a, err := term.ReadPassword(f.Fd())
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(os.Stderr, "%s (again): ", what)
		b, err := term.ReadPassword(f.Fd())
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		if string(a) != string(b) {
			return "", fmt.Errorf("the two entries differ")
		}
		return string(a), nil
	}
	return readSecret(what)
}

func webUserAdd(e *env, args []string) error {
	fs := flag.NewFlagSet("web user add", flag.ContinueOnError)
	role := fs.String("role", "", "admin or viewer")
	twoFA := fs.Bool("2fa", false, "turn on two-factor login (authenticator app and recovery codes)")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 1); err != nil {
		return err
	}
	if *role == "" {
		return usageErr("--role admin|viewer is required")
	}
	if err := webauth.ValidateUsername(pos[0]); err != nil {
		return usageErr("%v", err)
	}
	if err := webauth.ValidateRole(*role); err != nil {
		return usageErr("%v", err)
	}
	pw, err := readNewPassword("Password")
	if err != nil {
		return err
	}
	enr, err := e.store().Add(pos[0], *role, pw, *twoFA)
	e.accountAudit("web_user_added", pos[0]+" ("+*role+")", err)
	if err != nil {
		return err
	}
	return e.showEnrollment(enr, "Account "+pos[0]+" created.")
}

// showEnrollment prints the one-time secrets. They are not stored anywhere
// readable afterwards.
func (e *env) showEnrollment(enr webauth.Enrollment, headline string) error {
	if e.JSON {
		return writeJSON(e.out, map[string]any{"ok": true, "message": headline, "enrollment": enr})
	}
	fmt.Fprintln(e.out, headline)
	if enr.OTPAuthURI != "" {
		fmt.Fprintln(e.out, "\nScan this with an authenticator app (shown once):")
		if q, err := qrcode.New(enr.OTPAuthURI, qrcode.Medium); err == nil {
			fmt.Fprintln(e.out, q.ToSmallString(false))
		}
		fmt.Fprintf(e.out, "Or enter the secret by hand: %s\n%s\n", enr.TOTPSecret, enr.OTPAuthURI)
	}
	if len(enr.RecoveryCodes) > 0 {
		fmt.Fprintln(e.out, "\nRecovery codes (each works once; they are not shown again):")
		for _, c := range enr.RecoveryCodes {
			fmt.Fprintln(e.out, "  "+c)
		}
	}
	return nil
}

func webUserList(e *env, args []string) error {
	if err := noFlags("web user list", args); err != nil {
		return err
	}
	list, err := e.store().List()
	if err != nil {
		return err
	}
	return e.show(list, func(w io.Writer) {
		var rows [][]string
		for _, u := range list {
			rows = append(rows, userRow(u))
		}
		table(w, "NAME\tROLE\tENABLED\t2FA\tRECOVERY\tLAST LOGIN", rows)
	})
}

func userRow(u webauth.Info) []string {
	last := "never"
	if !u.LastLoginAt.IsZero() {
		last = u.LastLoginAt.Local().Format("2006-01-02 15:04") + " from " + u.LastLoginIP
	}
	return []string{u.Username, u.Role, fmt.Sprint(u.Enabled), fmt.Sprint(u.TwoFactor), fmt.Sprint(u.RecoveryCodesLeft), last}
}

func webUserShow(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("web user show", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	u, err := e.store().Get(name)
	if err != nil {
		return err
	}
	return e.show(u, func(w io.Writer) {
		table(w, "NAME\tROLE\tENABLED\t2FA\tRECOVERY\tLAST LOGIN", [][]string{userRow(u)})
		if u.MustChangePassword {
			fmt.Fprintln(w, "\nMust change the password at the next login.")
		}
		fmt.Fprintf(w, "Created: %s\n", u.CreatedAt.Local().Format(time.RFC822))
	})
}

func webUserRemove(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("web user remove", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if err := e.confirm("removing the account " + name); err != nil {
		return err
	}
	err = e.store().Remove(name)
	e.accountAudit("web_user_removed", name, err)
	if err != nil {
		return err
	}
	return e.done("Account " + name + " removed.")
}

func webUserEnable(on bool) func(*env, []string) error {
	word, action := "enable", "web_user_enabled"
	if !on {
		word, action = "disable", "web_user_disabled"
	}
	return func(e *env, args []string) error {
		name, err := nameArg(flag.NewFlagSet("web user "+word, flag.ContinueOnError), args)
		if err != nil {
			return err
		}
		err = e.store().SetEnabled(name, on)
		e.accountAudit(action, name, err)
		if err != nil {
			return err
		}
		return e.done("Account " + name + " " + word + "d.")
	}
}

func webUserRole(e *env, args []string) error {
	pos, err := parseFlags(flag.NewFlagSet("web user role", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 2); err != nil {
		return err
	}
	err = e.store().SetRole(pos[0], pos[1])
	e.accountAudit("web_user_role_changed", pos[0]+" -> "+pos[1], err)
	if err != nil {
		return err
	}
	return e.done("Account " + pos[0] + " is now " + pos[1] + ".")
}

func webUserResetPassword(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("web user reset-password", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	pw, err := readNewPassword("New password")
	if err != nil {
		return err
	}
	err = e.store().ResetPassword(name, pw)
	e.accountAudit("web_user_password_reset", name, err)
	if err != nil {
		return err
	}
	return e.done("Password for " + name + " reset; it must be changed at the next login.")
}

func webUserReset2FA(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("web user reset-2fa", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	enr, err := e.store().ResetTwoFactor(name)
	e.accountAudit("web_user_2fa_reset", name, err)
	if err != nil {
		return err
	}
	return e.showEnrollment(enr, "Two-factor login for "+name+" is on with a new secret.")
}

func webUserDisable2FA(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("web user disable-2fa", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if err := e.confirm("turning off two-factor login for " + name); err != nil {
		return err
	}
	err = e.store().DisableTwoFactor(name)
	e.accountAudit("web_user_2fa_disabled", name, err)
	if err != nil {
		return err
	}
	return e.done("Two-factor login for " + name + " is off; the password alone signs in.")
}

func webUserRecovery(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("web user recovery", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	codes, err := e.store().NewRecovery(name)
	e.accountAudit("web_user_recovery_codes_renewed", name, err)
	if err != nil {
		return err
	}
	return e.showEnrollment(webauth.Enrollment{Username: name, RecoveryCodes: codes}, "New recovery codes for "+name+".")
}
