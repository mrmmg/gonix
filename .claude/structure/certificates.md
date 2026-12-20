# Certificates

Stored in `/etc/nginx/certs/<domain>/{fullchain,privkey}.pem`; Let's Encrypt read from `/etc/letsencrypt`.
Packages: `internal/certificates` (inspect, expiry), `internal/acme` (issue/renew), `internal/certops` (shared operations for UIs).
Docs: `docs/content/en/docs/ssl.md`.

## TUI
`certificates_screen.go`, `cert_action_screen.go`, `certchoice.go`, `wildcard_cert.go`; main menu shows expiry alert callout.

## CLI
`internal/cli/cert.go`: `cert list [--letsencrypt DIR|none]`, issue/renew/wildcard/delete (see `cli/reference.md`). `check` also reports expiring certs.

## Web
`CertificatesPage.vue`; API `/certificates`, `/certificates/{name}`, `/certificates/{name}/renew`, `/certificates/wildcard`; handlers `internal/webpanel/write_certs.go`. `ExpiryBanner.vue` component.

Renewal path: `acme/certbot.go` (Let's Encrypt via certbot), `acme/cloudflare.go` (DNS challenge for wildcards), `acme/hook.go` (renewal deploy hook that reloads nginx). Start there for failed renewals; also `troubleshooting.md`. MCP: `list_certificates` only.
