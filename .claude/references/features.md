# Feature inventory (what a UI must cover)

Source of truth for the TUI menu: `internal/tui/menu.go`. Full prose: `docs/content/en/docs/features.md`.

## Main menu (TUI order)
Add New Host · Manage Hosts · Certificates · Nginx Status · Access Lists · IP Access Lists · Real Client IP ·
Country Blocking · Rate Limits · Upstream Groups · Stream Proxies · Error Pages · Config Check ·
Configuration History · Monitoring · Updates · Settings · Lab · Exit

## Per-host menu (`internal/tui/host_detail.go`)
Enable/Disable · Maintenance Mode · Redirect · Domain Names (aliases) · Add Path · Add Custom Path ·
SSL · Presets · WebSocket · Proxy · Access List · IP Rules · Country Access · Rate Limit · Error Pages ·
Access/Error Logs · Live Logs & Traffic · View Configuration · Backup/Restore · Adopt · Delete

## Add-host wizard questions
domain, aliases, mode (proxy/static/redirect), upstream host/port/protocol/HTTP version, WebSocket,
forwarded headers, connect/read/send timeouts, root dir (static), SSL on/off, certificate, HTTP/2, HTTP/3,
force HTTPS, error-pages snippet, file extension, redirect target/code/keep path. Ends with a plain-language
**review**, never raw Nginx config.

## Presets
security headers, HSTS, gzip, static caching, proxy caching, sensitive-file blocking, bad-bot blocking.

## Notable behaviours
- Cert with 14 days or less left is red everywhere. Certs are tagged `[GoNix]`, `[Let's Encrypt]`, `[Custom]`.
- Wildcard certs: certbot + Cloudflare DNS-01.
- Log filters: `status:5xx`, `ip:`, `path:`; can block an IP from the log view.
- Config Check finds: duplicate server_name, missing files, expiring/mismatched certs, dead upstreams,
  unused snippets, hosts nginx does not load (and why).
- Export/import archive, NPM import, `gonix update` (SHA-256 verified, rollback).

## CLI
Every action is a command with `--json` and `--dry-run`. Reference: `docs/content/en/docs/cli/reference.md`.
