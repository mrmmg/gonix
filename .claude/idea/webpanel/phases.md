# Implementation phases

Status: **proposal**, not yet agreed. Nothing is built.

Order rule: **security before screens.** No feature screen exists before login and sessions are solid.
Each phase ends with something you can run and check. Finish a phase (with real command output as evidence)
before starting the next, and tick the boxes here as you go.

Related: `README.md` (decision log), `security.md`, `access-flow.md`, `users.md`, `frontend.md`, `design-system.md`, `prep-work.md`.

| # | Phase | Output |
|---|---|---|
| 0 | Service-layer prep | `Result`, write lock, dry-run diff, log stream, `--json` gaps closed |
| 1 | Auth core | `internal/webauth` and `gonix web user ...` |
| 2 | Server and security skeleton | `internal/webpanel`, sessions, `gonix web open/close/...`, login API only |
| 3 | Frontend scaffold | `web/` project, shell, login screens, embedded build |
| 4 | nginx vhost and TUI screen | Generated HTTPS vhost, TUI Web panel screen |
| 5 | Read-only features | OpenAPI, viewer screens, SSE logs |
| 6 | Write features | Wizards and forms with dry-run diff |
| 7 | Remaining screens | Export/import, updates, settings, lab, states |
| 8 | Hardening and release | Security review, docs en/fa, CI and packaging |

## Before phase 2: open decisions

These are still open in the README decision log. They change phase 2, so settle them first.

- [x] #23 Second login while a session is live: **reject** (decided: recommended option)
- [x] #24 Single-use "open link" factor on `gonix web open`: **off by default** (decided: recommended option)
- [x] #25 Absolute session lifetime (not idle timeout): **absolute** (decided: recommended option)

---

## Phase 0: Service-layer prep

**Status: done.**

**Why:** if logic stays inside TUI screens, the panel would copy it. The panel must reuse `internal/*`.

- [x] Audit: list every TUI action and whether it has a CLI command with `--json`; gaps are in the table below
- [x] Close the `--json` gaps (CLI first, rule 3)
- [x] Move validation and rendering found in `internal/tui/*_screen.go` down into `internal/<feature>`
- [x] Review-step text produced by a function, not built in the TUI: `internal/summary`
- [x] Structured `Result` type (`ok`, `message`, `warnings`): `internal/result` (see note 1)
- [x] One-writer lock inside the safety pipeline: `internal/lock`
- [x] Dry-run returns a diff the panel can show before apply: `snippet.Plan.Planned()`
- [x] Event or log stream function that can feed SSE later: `logs.Follow`
- [x] Audit log entries accept an actor name (panel username) as well as the Linux user

**Done when**
- [x] `make test` and `make lint` pass (also `go test -race ./...`)
- [x] TUI and CLI behave as before (TUI smoke tests pass; the TUI now calls the same services)
- [x] New tests cover `Result`, the lock (two writers, one waits or fails clearly) and the dry-run diff

### What changed

| Piece | Where |
|---|---|
| Write lock (`flock`, also between processes), `ErrBusy` | `internal/lock`, wired in `app.Build` to `hosts`, `snippet.Writer`, `errorpages`, `accesslist`, `certops` |
| Audit actor: `audit.WithWho(ctx, Who{Panel, Role, IP})`, `audit.NewEntry(ctx, ...)`; log line gets `panel=... \| role=... \| ip=...` | `internal/audit` |
| Access lists now audited and locked (they were neither) | `internal/accesslist/service.go` |
| Certificate renew and wildcard moved out of the TUI | `internal/certops` |
| Dry-run diff as data | `snippet.Plan.Planned()`; the CLI uses it too |
| Review text | `internal/summary`; `internal/tui/summary.go` is now a thin adapter |
| Live log follow with rotation handling | `logs.Follow` |

Notes
1. `Result` exists and is tested, but the services still return `error` plus their own result types
   (`ApplyResult`, ...). Rewriting every signature now would churn the TUI and CLI for no gain. The panel
   handler layer maps `(value, error)` to `Result` with `result.FromError`. Revisit only if a service
   needs to return warnings.
2. The audit actor travels in the `context`, so no service signature changed. Services that do not take
   a `context` (IP list, rate limit, ... use `snippet.Writer`, which does) are covered through the writer.
3. `hosts.Service` takes the lock per operation. Methods that call each other (none do today) must not
   take it twice: `flock` on a second file descriptor in the same process would deadlock until `ErrBusy`.

### TUI vs CLI audit

CLI = a `gonix ...` command; "json" = it supports `--json`.

| TUI screen | CLI | Gap |
|---|---|---|
| Add New Host, Manage Hosts (edit, enable, delete, locations, redirect, maintenance, adopt) | `host add/set/enable/disable/delete/path/fix-names`, `adopt` | none |
| Certificates: list | `cert list` | none |
| Certificates: renew (certbot) | `cert renew` | **closed** |
| Certificates: wildcard issue/renew | `cert wildcard` (token on stdin) | **closed** |
| Certificates: delete a certificate | none | open, see below |
| Nginx Status | `nginx status/test/reload` | none |
| Access Lists | `accesslist list` only | **closed**: `create`, `delete`, `user add/passwd/remove` (passwords on stdin) |
| IP Access Lists, Real Client IP, Country Blocking, Rate Limits, Upstream Groups, Stream Proxies | full set | none |
| Error Pages | `errorpages list` only | **closed**: `create`, `update`, `delete` |
| Config Check, History, Monitoring (exporter), Updates | `check`, `history`, `exporter`, `update` | none |
| Settings | none (reads `gonix.yaml`) | open, see below |
| Lab | none | open, see below |

Left open on purpose (decided not to add a CLI before the panel needs it):
- Certificate delete, Settings editing and Lab: the panel screens for these come in phase 6 and 7. Add the CLI
  command in the same commit as the endpoint, so the rule "CLI first" still holds.
- `mcp` tools map to CLI commands; the new commands are not in the MCP tool list yet.

---

## Phase 1: Auth core (`internal/webauth`)

**Status: done.**

No HTTP in this package.

- [x] Users file at `/etc/gonix/web/users.yaml`: `0600` root, directory `0700`, atomic write (temp, fsync, rename)
- [x] Path overridable for tests; refuse to read a file with loose permissions
- [x] Password hashing: argon2id with per-user salt, PHC string
- [x] TOTP: RFC 6238, 30 s, 6 digits, accepts a +/-1 step window, `totp_last_step` replay guard
- [x] Recovery codes: about 10, single use, stored hashed
- [x] `secret.key` creation (32 random bytes, `0600`) and AES-256-GCM for TOTP secrets (`enc:v1:...`)
- [x] Roles `admin` and `viewer`; `enabled` flag; `must_change_password`
- [x] Username validation (`[a-z0-9._-]`, 3 to 32)
- [x] Last-admin protection: cannot remove, disable or demote the last enabled admin
- [x] Exclude `/etc/gonix/web/` from backups copied elsewhere, `history.git`, `gonix export` and support bundles
- [x] CLI: `gonix web user add|list|show|remove|enable|disable|role|reset-password|reset-2fa|recovery` with `--json`
- [x] Passwords are read from a prompt or stdin, never from an argument
- [x] `add` prints the TOTP QR in the terminal, the otpauth URI and the recovery codes once
- [x] Each change is audited (Linux user, what changed, never secrets)

**Done when**
- [x] Unit tests pass, including failures: replayed TOTP code, wrong or missing key, tampered ciphertext, removing the last admin, bad username, loose file mode
- [x] A test proves a secret never appears in `list`, `show` or `--json` output
- [x] A test proves `users.yaml` and `secret.key` are absent from an export and from `history.git`
- [x] `make test`, `make lint` pass

### Notes

- Passwords: minimum 12 characters. A prompt (asked twice) on a terminal, one line on stdin otherwise.
- The panel opens the store `ReadOnly`. Only two self-service paths still write, both limited to one user's own
  login state and unable to change the name, role, enabled flag or TOTP secret: login (replay guard, recovery
  code use, last login) and own-password change. A test proves a read-only store cannot add users or change roles.
- `webauth.IsSecretPath` is checked by `transfer` (export), `history` (tracked paths) and `backup` (Save), each
  with a test. Support bundles do not exist yet; they must call it too when added.
- New dependency: `github.com/skip2/go-qrcode` (QR in the terminal). `charmbracelet/x/term` became a direct dependency (no-echo prompt).
- `gonix web user ...` runs without building the Nginx services; its audit entries go to the configured audit file
  with actor `cli` and never contain a secret.
- Not done here, by design: the TUI Users tab (phase 4) and `gonix web enable` (creates `secret.key` in phase 2/4;
  `user add` creates it too if missing).

---

## Phase 2: Server and security skeleton (`internal/webpanel`)

**Status: done.**

Only login and logout endpoints. No feature endpoints yet.

**Config**
- [x] `web:` section in `gonix.yaml` (`enabled`, `always_on`, `window`, `session`, `listen`, `hostname`, `allow`, `require_open_token`)
- [x] Validation fails (nothing applied) when `window` or `session` is over 60m, when `listen` is `0.0.0.0`, `::` or a public address, or when `enabled` is true with no enabled admin

**Server**
- [x] Unix socket `/run/gonix/web.sock` (`0600`) as the default listener
- [x] Optional TCP only on loopback and private ranges, hard-checked at startup
- [x] Host header allowlist; client CIDR allowlist; `X-Forwarded-For` trusted only from the proxy peer
- [x] Request size limits and timeouts on every handler
- [x] Security headers (CSP, `nosniff`, `Referrer-Policy`, `Cache-Control: no-store` on API)

**Auth and sessions**
- [x] `POST /api/v1/auth/login` (username, password, TOTP or recovery code) with generic errors
- [x] `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`
- [x] Session token: 256 bits, `__Host-` cookie, `HttpOnly`, `Secure`, `SameSite=Strict`; only the hash is stored
- [x] Sessions in memory only; absolute lifetime, default 15 min, hard cap 60 min in code
- [x] One session per user (behaviour from decision #23)
- [x] Session bound to client IP and User-Agent hash
- [x] CSRF: Origin check plus a required custom header on non-GET requests
- [x] Rate limit and lockout per IP and per username (memory)
- [x] `must_change_password` flow and own-password change endpoint
- [x] Role check in one middleware; viewer gets 403 on any non-GET
- [x] Audit entries for login, failed login, logout, lockout, expiry (panel username, role, IP)

**Window and control**
- [x] States `disabled`, `enabled`, `open`; window timer closes the server and ends all sessions
- [x] Control socket `/run/gonix/web-ctl.sock` (`0600`)
- [x] `gonix web enable|disable|open [--for]|close|status|sessions [kill <user>]` with `--json`
- [x] `open` refuses over 60 minutes; re-running `open` resets the end time (still capped)
- [x] If decision #24 is yes: single-use open token, burned on first use
- [x] `gonix web serve --dev` refuses anything except loopback
- [x] Stub embed (`//go:build !web`) shows a "panel not built" page

**Done when** (scripted `curl` tests with real output)
- [x] Login with a correct TOTP works; wrong password, wrong code and unknown user give the same error
- [x] A replayed TOTP code is refused
- [x] A second login for the same user is handled as decided (#23)
- [x] A session ends at its limit; a request after that returns 401
- [x] A session from another IP or User-Agent is refused
- [x] A write-method request without the custom header or with a wrong Origin is refused
- [x] Starting with `0.0.0.0`, `::` or a public IP fails; `session: 61m` fails
- [x] With the window closed, only the closed page is served
- [x] `go test -race ./internal/webpanel/...` passes
- [x] A negative control: remove one protection in a test build and confirm the matching test fails

### Notes

- Code: `internal/config/web.go` (the `web:` section and the hard listen check), `internal/config/webpatch.go`
  (`SaveWeb` rewrites only `web:` and keeps comments), `internal/webpanel/{server,http,sessions,limiter,run,control}.go`,
  `internal/cli/webctl.go`.
- Decisions applied: #23 reject a second login (409, the first session is not touched), #24 open token is
  off by default (`require_open_token`), #25 absolute lifetime.
- A session also ends when the window ends (`capExpiry`), and `Open` again with a shorter window shortens live sessions.
- A request that arrives over a Unix socket is the proxy by definition; `X-Forwarded-For` is read from its
  **right-hand** end, where nginx appended the client, so a forged left entry changes nothing. Over TCP the peer must be in
  `web.trusted_proxies` (default loopback) or its header is ignored.
- Lockout: 5 free failures, then 30 s doubling up to 15 min, per IP and per username (memory). Own-password change has its own counter.
- The login API returns one message and 401 for every credential failure; a locked key returns 429 with `Retry-After`.
- `web serve` is started detached by `web open` when nothing answers on the control socket.
- New `write: true` flag on every `web` command that changes state, so `--dry-run` works for them.
- Audit: `web_login`, `web_login_failed`, `web_login_rejected`, `web_lockout`, `web_logout`, `web_session_expired`,
  `web_session_ended`, `web_panel_opened/closed/enabled/disabled`, `web_password_changed`. None holds a secret.
  `audit.Entry` fields are now cleaned of `|` and newlines, so a request can not forge a log field.
- **Negative controls (run by hand, then restored):** removing the custom-header check, the Origin check, the
  IP and User-Agent binding, the viewer write rule, the must-change gate, the one-session rule, the Host check,
  the closed-window gate or the expiry check each made the matching test fail.
- Not in this phase: the `nginx` vhost that fronts the socket (phase 4), the frontend (phase 3) and any feature
  endpoint (phase 5+). `webpanel.Server.authed(handler, selfService=false)` is the wrapper phase 5 and 6 use for
  their routes; `TestViewerCannotWrite` already proves it refuses a viewer on every non-GET method.

---

## Phase 3: Frontend scaffold

**Status: done.**

- [x] `web/` Vite project with Vue 3, TypeScript, Tailwind v4, Pinia, vue-router, PrimeVue
- [x] `src/styles/theme.css` tokens from `design-system.md`; Inter bundled locally
- [x] `src/lib/icons.ts` with `unplugin-icons` and `@iconify-json/tabler`; lint rule against importing `~icons/...` elsewhere
- [x] Generic slot-based components wrapping PrimeVue: Button, Field, Select, Modal, Table, Badge, Callout, Card, Tabs
- [x] `AppShell` (sidebar with the 6 groups, top bar) and `AuthLayout`
- [x] API client with 401 handling (to login) and 403 handling
- [x] Session store and `SessionTimer` with the 60 s expiry banner
- [x] Screens: Login (two steps), Session active, Panel closed, Change password, Session expired
- [x] `//go:build web` embed of `dist`, SPA fallback, hashed assets cached, `index.html` and `/api` `no-store`
- [x] Pre-compressed assets served with `Content-Encoding`
- [x] `make build-web` (npm ci, build, copy `dist`, `go build -tags web`); `make build` and `make test` still need no Node
- [x] `web/dist` and the copied `internal/webpanel/dist` are git-ignored

**Done when**
- [x] `vue-tsc` and the frontend lint pass
- [x] Logging in from a browser through the embedded binary works, with the timer and the expiry page
- [x] Gzipped bundle size is recorded here (target: well under 1 MB for the shell)
- [x] CSP is strict and the browser console shows no violation

### Results

- **Bundle (gzip):** JS + CSS + HTML 102 KB (JS 98 KB), plus 71 KB of Inter woff2. Target was well under 1 MB.
- **Checks:** `vue-tsc` clean, `eslint` clean (with the icon and PrimeVue import rules), `vitest` 12 tests, `make lint`, `go test` with and without `-tags web`.
- **Real browser run** (agent-browser against `127.0.0.1`, scratch accounts, then removed): two-step login, a wrong
  code gives only "Sign-in failed.", a good TOTP code opens the shell, the countdown ticks, the warning banner appears
  at 60 s, the session ends at its limit and the browser lands on "Your session ended", a closed window shows the
  closed page. The console had **no** CSP violation and no error in any of these.
- Pre-compressed `.br` and `.gz` files are served with `Content-Encoding` and `Vary` (`spa_test.go`). A missing file
  is a 404; an unknown path with no file extension falls back to `index.html`, so `/hosts/example.com` works.

### Decisions and surprises

- **PrimeVue was pinned to 4.5.5 (MIT), not 5.x, and later removed entirely (own components).** PrimeVue 5 is under the commercial PrimeUI licence (free for small
  organisations after confirming eligibility, and it draws an "Invalid PrimeUI License" watermark without a key). Decision #6
  says "use PrimeVue"; v4 keeps that and keeps the project free of a licence key. Moving to 5 later is a licensing
  choice for the owner, not a code change. `@primeuix/themes` is pinned to 1.2.5 for the same reason.
- The panel now sends `Cache-Control: no-store` for `index.html` and long-lived caching only for `assets/`.
- Screens other than the sign-in set (Login, Panel closed, Session expired, Change password) and the shell are
  placeholders. The shell's sidebar shows all 6 groups; entries without a screen are disabled with a tooltip.
- The 409 "Session already active" case is a callout on the login card, as designed.
- Not done on purpose: dark mode, mobile layout (still in the "Not designed yet" list).
- `make build-web` is the only target that needs Node. `make build` and `make test` still do not.

---

## Phase 4: nginx vhost and TUI screen

- [x] Panel vhost generator (TLS, HSTS, allow/deny from `web.allow`, `proxy_pass http://unix:/run/gonix/web.sock`, SSE-safe settings) through the safety pipeline
- [x] "Protected" flag: the web panel cannot delete or disable this vhost; only the CLI can
- [x] `enable` creates the vhost and asks for hostname, listen address, allowlist and TLS source; `disable` removes it
- [x] TUI **Web panel** screen: status, open or close, sessions, and a Users tab (add wizard with QR, role, disable, reset password, reset 2FA, remove)
- [x] TUI calls the same `internal/webauth` functions as the CLI

**Done when**
- [x] `enable`, `user add`, `open` work end to end (tests over real sockets); a real-browser check against a lab server is left to phase 8
- [x] A deliberately broken panel vhost change rolls back and the panel stays reachable
- [x] Access from a client outside `web.allow` is refused by nginx
- [x] `nginx -t` and rollback tests pass (internal/webvhost, real nginx)

**Notes (done)**
- `internal/webvhost` writes `gonix-web-panel`; the hosts service refuses it (`ErrProtected`).
- `web enable` picks the TLS source from `--tls-cert/--tls-key` or a stored certificate covering the name; it does not ask questions (scriptable), the TUI screen shows status and users.

---

## Phase 5: Read-only features

- [x] `api/openapi.yaml` and `scripts/gen-api-types.sh` (a small Python script, no new npm dependency: openapi-typescript needs TypeScript 5) producing `web/src/api/schema.d.ts`
- [x] Go test: router and spec list the same paths
- [x] Contract test: responses match their schema
- [x] Read endpoints for hosts, certificates, access lists, IP lists, rate limits, upstreams, streams, error pages, config check, history, monitoring, nginx status, settings
- [x] SSE `/api/v1/logs/stream` (works with `proxy_buffering off`; origin and session checked)
- [x] Screens: Dashboard, Hosts list and detail (read-only tabs, Config view), Certificates, Logs (live), Config Check, History and diff, Monitoring, Nginx Status
- [x] Viewer mode: write controls hidden or disabled with the tooltip "Viewers cannot change settings"

**Done when**
- [x] A `viewer` account browses every read screen
- [x] A test proves no write endpoint is reachable for a viewer (every non-GET route returns 403)
- [x] Contract and path tests pass

**Notes (done)**
- Routes live in `internal/webpanel/api.go` (`apiRoutes()`), all behind `authed`. JSON shapes are in `internal/view`, shared with the CLI's `--json`, so one thing never has two shapes.
- `internal/apptest` is the shared fixture (real services on temp dirs, fake `nginx -t`).
- Contract test validates every GET answer against the spec and rejects fields the spec does not list (negative control run: an extra field fails it).
- `getSettings` leaves the `web:` section out on purpose; a test checks no secret word appears in any answer.
- Logs: SSE ends with the session (checked every 15 s), after 15 min, and drops lines for a slow reader instead of growing memory.
- Checked in a real browser (agent-browser) as admin and viewer: all screens render, live log lines arrive, console clean.
- Viewer write controls: `ViewerHint.vue` and `session.canWrite` exist for phase 6; phase 5 has no write route (POST on a data route answers 404).

---

## Phase 6: Write features

Rule: every write endpoint uses the safety pipeline, supports dry-run with a diff, is audited with the panel username, and is refused for a viewer. Do one group at a time, each with its own review.

- [x] 6a Hosts: add-host wizard (5 steps with Review diff), edit tabs (Proxy, Locations, SSL, Access, Presets), enable/disable, redirect, domain names, maintenance, delete
- [x] 6b Certificates: issue, renew, wildcard (DNS), delete
- [x] 6c Access Lists and IP Lists
- [x] 6d Country Blocking and Real Client IP
- [x] 6e Rate Limits and Upstream Groups
- [x] 6f Stream Proxies and Error Pages
- [x] Concurrency: a second writer gets a clear "busy" error (from the Phase 0 lock)
- [x] Destructive actions use a confirm modal and the red outline button

**Done when (per group)**
- [x] Dry-run diff matches what apply writes
- [x] A failing `nginx -t` rolls back and the screen shows the error
- [x] The audit log shows the panel username, role and IP
- [x] A viewer gets 403

**Notes (done)**
- One write path: `writeHandler` in `internal/webpanel/write.go`. A request with `?dry_run=1` runs the same function on `app.Services.WithPlan(plan)` (a copy that records instead of writing), so the dry run and the real run share code and the diff is what apply writes (a test compares them).
- Status codes: 400 your mistake (message says what to fix), 403 viewer / missing header / the panel's own host, 409 another change in progress (`lock.ErrBusy`), 422 nginx refused and it was rolled back (the answer carries nginx's output).
- Host forms use `internal/hostedit`, which holds the checks the CLI's `host add/set` make; certificate delete got its CLI command (`cert delete`) in the same change.
- Secrets: access-list passwords and the Cloudflare token exist only in the request body; tests prove neither reaches an answer, the audit log or an error. The token is scrubbed from errors.
- Negative controls run: viewer rule removed, dry-run ignored, protected host check removed, rollback status changed, token scrub removed: each fails its test.
- Checked in a real browser: Review shows the files and diff, Apply writes them, a failing `nginx -t` shows nginx's words and leaves no file, a viewer sees disabled buttons with the hint and gets 403 even for a dry run.
- Not in the panel by design: `adopt/release`, `host fix-names`, per-location edits beyond add/remove, certbot certificate attach. They stay in the terminal.

---

## Phase 7: Remaining screens

**Status: done.**

- [x] Export and Import (secrets from `/etc/gonix/web/` still excluded). `GET /export` is admin-only and audited; `POST /import` takes the file itself (32 MB cap, only on this route), supports `dry_run` and `overwrite`, and goes through the normal pipeline. The panel's own host never travels (not exported, not imported, not replaced), and an archive that unpacks to more than 64 MB is refused.
- [x] Updates. Read-only by design: the page reports the version and `Check now` (throttled to once per 30 s). Replacing the program stays `sudo gonix update`, never a page served by the process being replaced.
- [x] Settings: panel status, read-only accounts list (admin only), own password change, "Accounts are managed from the terminal" note, and the two update switches. CLI first: `gonix settings show|set` came in the same change.
- [x] Lab. CLI first: `gonix lab status|setup|start|stop|add-host|remove`. Off unless `GONIX_LAB=1`.
- [x] Empty, loading and error states: `PageState` already covered every list; the designs are in the file.
- [x] The new screens are drawn in `webpanel.figcraft` (65 screens) and `web-design.md` is updated.

**Done when**
- [x] Every screen in the screen list plus the new auth screens exists
- [x] No screen offers account creation or role change from the web (a test proves `/accounts` has no write method)

Decisions: the lab's failures answer 500 with `rolled_back:false` (it is not a configuration change, so nothing was rolled back); `getAccounts`, `export` and the sessions list are admin-only reads; the real-browser check against a lab server stays in phase 8.

---

## Phase 8: Hardening and release

- [ ] Review every endpoint: auth required, role checked, input validated, size limited
- [ ] `/security-review` run on the branch; findings fixed or recorded
- [ ] Header and CSP check against the real nginx vhost
- [ ] Confirm secrets never appear in responses, logs, audit entries, exports or backups
- [ ] Load and abuse tests: login brute force, huge bodies, slow clients
- [ ] Docs in English and Persian under `docs/content/{en,fa}/docs/` (enable, open, users, security model)
- [ ] CI builds the frontend and releases with `-tags web`
- [ ] Install script and packages updated (no extra files needed, since the panel is embedded)
- [ ] `CHANGELOG.md` left to git-cliff (do not edit by hand)

**Done when**
- [ ] Review has no open high or medium findings
- [ ] A release binary on a clean server goes from `enable` to a working panel using only the docs
