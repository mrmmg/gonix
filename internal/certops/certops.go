// Package certops runs the certificate actions that need an audit entry and
// an Nginx reload afterwards: renewing a certbot certificate and issuing or
// renewing a wildcard one. The TUI, the CLI and the web panel all call it.
package certops

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrmmg/gonix/internal/acme"
	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/certificates"
	"github.com/mrmmg/gonix/internal/lock"
	"github.com/mrmmg/gonix/internal/nginx"
)

// ConfigTester is satisfied by *nginx.Validator.
type ConfigTester interface {
	Test(ctx context.Context) (nginx.Result, error)
}

// Reloader is satisfied by *system.Service.
type Reloader interface {
	Reload(ctx context.Context) error
}

// Service performs certificate actions.
type Service struct {
	CertDir        string // GoNix's certificate directory
	LetsEncryptDir string
	Tester         ConfigTester
	Reloader       Reloader
	Audit          *audit.Logger
	Lock           *lock.Lock
}

// RenewCertbot renews the certbot certificate called name. cert is only used
// to find its lineage name; progress lines go to emit.
func (s *Service) RenewCertbot(ctx context.Context, cert certificates.Certificate, force bool, emit func(string)) error {
	certbot, ok := certificates.CertbotPath()
	if !ok {
		return fmt.Errorf("certbot was not found on this system, so GoNix cannot renew %s; install certbot, or renew it with whatever issued it", cert.Domain)
	}
	release, err := s.Lock.Acquire(ctx)
	if err != nil {
		return err
	}
	defer release()

	name := cert.Domain
	if l, ok := certificates.CertbotLineage(cert.CertPath); ok && l.Name != "" {
		name = l.Name
	}
	err = certificates.RenewCertbot(ctx, certbot, s.LetsEncryptDir, name, force, emit)
	if err == nil {
		s.reload(ctx, emit)
	}
	s.audit(ctx, "certbot_certificate_renewed", name, err)
	return err
}

// Wildcard issues (or, with force, renews) a wildcard certificate with the
// Cloudflare DNS challenge. The token is used for this run only.
func (s *Service) Wildcard(ctx context.Context, domain, token, email string, force bool, emit func(string)) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolving gonix binary path: %w", err)
	}
	release, err := s.Lock.Acquire(ctx)
	if err != nil {
		return err
	}
	defer release()

	action := "wildcard_certificate_issued"
	if force {
		action = "wildcard_certificate_renewed"
	}
	cfg := acme.RunConfig{Domain: domain, CloudflareToken: token, Email: email, SelfPath: self, ForceRenewal: force}
	err = acme.Wildcard(ctx, cfg, s.CertDir, emit)
	if err == nil && force {
		s.reload(ctx, emit)
	}
	s.audit(ctx, action, domain, err)
	return err
}

// reload re-tests and reloads Nginx so renewed files take effect. Problems
// are reported as progress lines: the certificate itself is already renewed.
func (s *Service) reload(ctx context.Context, emit func(string)) {
	if emit == nil {
		emit = func(string) {}
	}
	if s.Tester == nil {
		return
	}
	res, err := s.Tester.Test(ctx)
	if err != nil {
		emit("Warning: could not test Nginx configuration after renewal: " + err.Error())
		return
	}
	if !res.OK {
		emit("Warning: Nginx configuration test failed after renewal; reload skipped:\n" + res.Output)
		return
	}
	emit("Nginx configuration test passed.")
	if s.Reloader == nil {
		return
	}
	if err := s.Reloader.Reload(ctx); err != nil {
		emit("Warning: reloading Nginx failed: " + err.Error())
		return
	}
	emit("Nginx reloaded.")
}

func (s *Service) audit(ctx context.Context, action, target string, err error) {
	if s.Audit == nil {
		return
	}
	res := audit.ResultSuccess
	if err != nil {
		res = audit.ResultFailure
	}
	_ = s.Audit.Log(audit.NewEntry(ctx, action, target, res, err))
}

// Delete removes GoNix's own certificate folder name (a directory in CertDir
// holding fullchain.pem and privkey.pem). It refuses while a host uses it and
// never touches certbot's live directory, which certbot owns. The delete is
// audited; nothing about the key's content is read or logged.
func (s *Service) Delete(ctx context.Context, name string, usedBy func(certPath string) []string) error {
	if name == "" || strings.ContainsAny(name, "/\\ ") || name == "." || name == ".." {
		return fmt.Errorf("%q is not a certificate folder name", name)
	}
	dir := filepath.Join(s.CertDir, name)
	if filepath.Dir(dir) != filepath.Clean(s.CertDir) {
		return fmt.Errorf("%q is not a certificate folder name", name)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("no certificate folder named %q", name)
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a certificate folder", name)
	}
	if usedBy != nil {
		if hs := usedBy(filepath.Join(dir, "fullchain.pem")); len(hs) > 0 {
			return fmt.Errorf("certificate %q is still used by: %s", name, strings.Join(hs, ", "))
		}
	}
	release, err := s.Lock.Acquire(ctx)
	if err != nil {
		return err
	}
	defer release()
	err = os.RemoveAll(dir)
	s.audit(ctx, "certificate_deleted", name, err)
	return err
}
