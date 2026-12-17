# Prep work before the panel

Checklist so the panel can reuse, not rewrite.

- [ ] Every TUI action has a CLI command with `--json` (audit the gaps; the screens in
      `references/web-design.md` are the target list).
- [ ] Business logic lives in `internal/<feature>`, not inside `internal/tui/*_screen.go`. Move any
      validation or rendering found in screens down into the package.
- [ ] Review step text ("Visitors are passed on to ...") is produced by a function, not built in the TUI,
      so the panel's Review step can show the same words (`internal/tui/summary.go` is the place to look).
- [ ] Structured results and errors (a `Result` type with `ok`, `message`, `warnings`) instead of
      strings printed to a terminal.
- [ ] A way to run a write operation with a lock (one writer at a time).
- [ ] Dry-run returns a diff the panel can show before apply.
- [ ] Event or log stream for live logs.
- [x] Decide auth and where the panel's own settings live: `gonix.yaml` `web:` section; accounts in
      `/etc/gonix/web/` (see `users.md`, `access-flow.md`).

## Added by the access and security design

- [ ] `internal/webauth`: users file (atomic write, `0600`), argon2id, TOTP with replay guard, recovery codes,
      AES-GCM for TOTP secrets, last-admin protection. No HTTP in this package.
- [ ] `internal/webpanel`: server, sessions (memory, one per user, IP+UA binding, hard 60 min cap), CSRF and Origin checks,
      Host allowlist, rate limiting, embedded assets with stub fallback.
- [ ] Config validation in `gonix.yaml`: window/session over 60m fails; `0.0.0.0`, `::` and public listen addresses fail;
      `enabled` with no admin fails.
- [ ] `gonix web enable|disable|open|close|status|sessions|user ...` with `--json`; control socket `/run/gonix/web-ctl.sock`.
- [ ] Panel vhost generator (through the safety pipeline) and a "protected" flag so the web cannot delete it.
- [ ] Exclude `/etc/gonix/web/` from backups copied elsewhere, `history.git`, `gonix export` and support bundles.
- [ ] Audit log entries carry the panel username, role and client IP.
- [ ] TUI **Web panel** screen with a Users tab.
- [ ] `api/openapi.yaml`, type generation script, and the router-vs-spec test.
- [ ] `web/` Vite project, `make build-web`, `-tags web` embed and the stub.
- [ ] Docs in English and Persian (`docs/content/{en,fa}/docs/`) when the feature ships.
