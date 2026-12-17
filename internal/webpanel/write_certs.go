package webpanel

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/certificates"
)

func (s *Server) certRoutes() []writeRoute {
	return []writeRoute{
		{"POST " + api + "/certificates/{name}/renew", "", certRenew},
		{"POST " + api + "/certificates/wildcard", "", certWildcard},
		{"DELETE " + api + "/certificates/{name}", "", certDelete},
	}
}

// certTimeout bounds a certificate action: certbot and the DNS challenge can
// take minutes, but never unbounded.
const certTimeout = 10 * time.Minute

// progress collects the lines a certificate action prints. They are returned
// with the answer so the screen can show them; the token is never among them.
type progress struct{ lines []string }

func (p *progress) emit(l string) { p.lines = append(p.lines, l) }

func (p *progress) text(msg string) string {
	if len(p.lines) == 0 {
		return msg
	}
	return msg + "\n" + strings.Join(p.lines, "\n")
}

func certRenew(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		Force bool `json:"force"`
	}
	if len(body) > 0 {
		if err := decode(body, &in); err != nil {
			return "", err
		}
	}
	name := pv(ctx, "name")
	var found *certificates.Certificate
	for _, c := range certificates.ScanCertbot(s.Config.Certificates.LetsEncryptDir) {
		if c.Domain == name {
			c := c
			found = &c
		}
	}
	if found == nil {
		return "", bad(fmt.Sprintf("no certbot certificate named %q", name))
	}
	if !in.Force && !found.DueForRenewal() {
		return "", bad(fmt.Sprintf("%s has %s and is not due for renewal yet; Let's Encrypt limits reissuing", found.Domain, found.Short()))
	}
	if noteOnly(ctx, s, "renew certbot certificate "+found.Domain) {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(ctx, certTimeout)
	defer cancel()
	var p progress
	if err := s.CertOps.RenewCertbot(ctx, *found, in.Force, p.emit); err != nil {
		return "", err
	}
	return p.text("Certificate " + found.Domain + " renewed."), nil
}

func certWildcard(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		Domain string `json:"domain"`
		Token  string `json:"cloudflare_token"`
		Email  string `json:"email"`
		Renew  bool   `json:"renew"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	domain := strings.TrimPrefix(strings.TrimSpace(in.Domain), "*.")
	if domain == "" || !strings.Contains(domain, ".") || strings.ContainsAny(domain, " /\\;") {
		return "", bad("the domain must be a base domain such as example.com")
	}
	if noteOnly(ctx, s, "issue wildcard certificate for "+domain) {
		return "", nil
	}
	if strings.TrimSpace(in.Token) == "" {
		return "", bad("give the Cloudflare API token")
	}
	ctx, cancel := context.WithTimeout(ctx, certTimeout)
	defer cancel()
	var p progress
	if err := s.CertOps.Wildcard(ctx, domain, in.Token, in.Email, in.Renew, p.emit); err != nil {
		// The token must never come back in an error, even by accident.
		return "", scrub(err, in.Token)
	}
	return p.text("Wildcard certificate for " + domain + " is ready."), nil
}

type scrubbed struct{ msg string }

func (e scrubbed) Error() string { return e.msg }

// scrub removes secret from an error's text.
func scrub(err error, secret string) error {
	if secret == "" {
		return err
	}
	return scrubbed{strings.ReplaceAll(err.Error(), secret, "[hidden]")}
}

func certDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if noteOnly(ctx, s, "delete certificate folder "+name) {
		return "", nil
	}
	if err := s.CertOps.Delete(ctx, name, s.HostsUsingCertificate); err != nil {
		return "", asUser(err)
	}
	return "Certificate " + name + " deleted.", nil
}
