package cli

import (
	"flag"

	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/websetup"

	"github.com/mrmmg/gonix/internal/webauth"
)

// webSetup is the one-time path: it makes sure an admin exists, then runs
// 'web enable' with the same flags, then optionally opens the panel. It is
// safe to run again; an existing admin is kept and the settings are updated.
func webSetup(e *env, args []string) error {
	fs := flag.NewFlagSet("web setup", flag.ContinueOnError)
	user := fs.String("user", "admin", "name of the first admin account (used only when no enabled admin exists)")
	open := fs.Bool("open", false, "open the panel when setup is done")
	twoFA := fs.Bool("2fa", false, "turn on two-factor login for the new admin account")
	forFlag := fs.String("for", "", "window length for --open")
	for _, n := range []string{"hostname", "listen", "allow", "window", "session", "tls-cert", "tls-key"} {
		fs.String(n, "", "same as 'web enable'")
	}
	for _, n := range []string{"always-on", "require-open-token", "no-vhost"} {
		fs.Bool(n, false, "same as 'web enable'")
	}
	if _, err := parseFlags(fs, args); err != nil {
		return err
	}
	var fwd []string
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "user", "open", "for", "2fa":
		default:
			fwd = append(fwd, "--"+f.Name+"="+f.Value.String())
		}
	})
	cfg, err := e.webCfg()
	if err != nil {
		return err
	}
	// Fail before the account is created: otherwise the account (and its 2FA
	// secret, with --2fa) is made for a panel that is never enabled.
	if err := setupCertCheck(cfg, fs); err != nil {
		return err
	}
	store := webauth.Open(cfg.Web.Dir, false)
	hasAdmin, err := store.HasEnabledAdmin()
	if err != nil {
		return err
	}
	if !hasAdmin {
		if err := webauth.ValidateUsername(*user); err != nil {
			return usageErr("%v", err)
		}
		if e.DryRun {
			e.plan.RecordNote("create the admin account " + *user)
			fwd = append(fwd, "--no-vhost") // 'web enable' would stop at the missing admin
		} else {
			pw, err := readNewPassword("Password for " + *user)
			if err != nil {
				return err
			}
			enr, err := store.Add(*user, "admin", pw, *twoFA)
			e.accountAudit("web_user_added", *user+" (admin)", err)
			if err != nil {
				return err
			}
			if err := e.showEnrollment(enr, "Account "+*user+" created."); err != nil {
				return err
			}
		}
	}
	if err := webEnable(e, fwd); err != nil {
		return err
	}
	if *open && !e.DryRun {
		oa := []string{}
		if *forFlag != "" {
			oa = append(oa, "--for="+*forFlag)
		}
		return webOpen(e, oa)
	}
	return nil
}

// setupCertCheck refuses early when 'web enable' would stop at a missing
// certificate for the panel's nginx host.
func setupCertCheck(cfg *config.Config, fs *flag.FlagSet) error {
	get := func(n string) string { return fs.Lookup(n).Value.String() }
	if get("no-vhost") == "true" || get("tls-cert") != "" {
		return nil
	}
	host := get("hostname")
	if host == "" {
		host = cfg.Web.Hostname
	}
	if host == "" {
		return nil // 'web enable' reports the missing host name
	}
	if _, ok := websetup.CertificateFor(cfg, host); !ok {
		return usageErr("no stored certificate covers %s; pass --tls-cert and --tls-key, get one with 'gonix cert', or use --no-vhost", host)
	}
	return nil
}
