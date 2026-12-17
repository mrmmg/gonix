package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mrmmg/gonix/internal/certificates"
)

func init() {
	register(
		command{path: "cert delete", args: "<name> --yes", summary: "Delete a certificate folder of GoNix (refused while a host uses it)", write: true, run: certDelete},
		command{path: "cert renew", args: "<name> [--force]", summary: "Renew a certbot (Let's Encrypt) certificate", write: true, run: certRenew},
		command{path: "cert wildcard", args: "<domain> [--email ADDR] [--renew]   (Cloudflare API token on stdin)",
			summary: "Issue or renew a wildcard certificate with the Cloudflare DNS challenge", write: true, run: certWildcard},
	)
}

func certRenew(e *env, args []string) error {
	fs := flag.NewFlagSet("cert renew", flag.ContinueOnError)
	force := fs.Bool("force", false, "renew even when the certificate is not due")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 1); err != nil {
		return err
	}
	var found *certificates.Certificate
	for _, c := range certificates.ScanCertbot(e.svc.Config.Certificates.LetsEncryptDir) {
		if c.Domain == pos[0] {
			c := c
			found = &c
		}
	}
	if found == nil {
		return fmt.Errorf("no certbot certificate named %q (see gonix cert list)", pos[0])
	}
	if !*force && !found.DueForRenewal() {
		return fmt.Errorf("%s has %s and is not due for renewal yet; add --force to renew it anyway (Let's Encrypt limits reissuing)", found.Domain, found.Short())
	}
	if e.DryRun {
		e.plan.RecordNote("renew certbot certificate " + found.Domain)
		return e.done("")
	}
	progress := func(line string) {
		if !e.JSON {
			fmt.Fprintln(os.Stderr, line)
		}
	}
	if err := e.svc.CertOps.RenewCertbot(context.Background(), *found, *force, progress); err != nil {
		return err
	}
	return e.done("Certificate " + found.Domain + " renewed.")
}

func certWildcard(e *env, args []string) error {
	fs := flag.NewFlagSet("cert wildcard", flag.ContinueOnError)
	email := fs.String("email", "", "contact email for Let's Encrypt")
	renew := fs.Bool("renew", false, "force-renew an existing certificate")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 1); err != nil {
		return err
	}
	domain := strings.TrimPrefix(strings.TrimSpace(pos[0]), "*.")
	if domain == "" || !strings.Contains(domain, ".") {
		return usageErr("the domain must be a base domain such as example.com")
	}
	if e.DryRun {
		e.plan.RecordNote("issue wildcard certificate for " + domain)
		return e.done("")
	}
	token, err := readSecret("the Cloudflare API token")
	if err != nil {
		return err
	}
	progress := func(line string) {
		if !e.JSON {
			fmt.Fprintln(os.Stderr, line)
		}
	}
	if err := e.svc.CertOps.Wildcard(context.Background(), domain, token, *email, *renew, progress); err != nil {
		return err
	}
	return e.done("Wildcard certificate for " + domain + " is ready.")
}

func certDelete(e *env, args []string) error {
	pos, err := parseFlags(flag.NewFlagSet("cert delete", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 1); err != nil {
		return err
	}
	if err := e.confirm("deleting certificate " + pos[0]); err != nil {
		return err
	}
	if e.DryRun {
		e.plan.RecordNote("delete certificate folder " + pos[0])
		return e.done("")
	}
	if err := e.svc.CertOps.Delete(context.Background(), pos[0], e.svc.HostsUsingCertificate); err != nil {
		return err
	}
	return e.done("Certificate " + pos[0] + " deleted.")
}
