# Web panel internals

Calls the same service layer; never shells to the TUI. Plan/decisions: `.claude/idea/webpanel/` (security.md, access-flow.md, users.md). Design: `.claude/references/web-design.md`.

## Backend (Go)
- `internal/webpanel`: `server.go` (open window, sessions, kill), `http.go` (routes/middleware), `api.go` (reads), `write*.go` (writes via safety pipeline), `sessions.go`, `limiter.go`, `spa.go` + `assets_web.go` (embed `dist/`), `run.go`.
- `internal/webauth`: users store, password crypto, TOTP, recovery, login. 2FA is optional per account and off by default (`Add(..., twoFactor)`, `ResetTwoFactor` turns it on, `DisableTwoFactor`); login with the right password and no code answers 401 `code_required` and the LoginPage then asks for the code. `internal/webservice`: systemd service. `internal/webvhost`: nginx vhost fronting the panel. `internal/websetup`: setup helpers.
- Access model: panel is closed by default; admin opens a time window (`gonix web open` / TUI "Web panel"), optional open token; roles viewer/admin (`ViewerHint.vue`).
- Contract: `api/openapi.yaml`, enforced by `webpanel/contract_test.go`.

## Frontend (`web/`)
Vue 3 + Vite + TS. `src/router/index.ts` (routes), `src/pages`, `src/components` (design system), `src/layouts` (AppShell, AuthLayout), `src/stores/session.ts`, `src/api/client.ts`, `src/lib/resources.ts`. Build output to `internal/webpanel/dist` (embedded). Dev: `cd web && npm run dev`.

## More pointers
- `webpanel/control.go`: control channel the CLI/TUI use to talk to the running server (open/close window, kill session). Server logic: `server.go`.
- `webpanel/write.go`: shared write plumbing. Services own lock + safety pipeline + audit. Every write route accepts `?dry_run=1` (same code run against a plan, returns the diff). Invalid input is a 4xx error; do not re-implement logic in handlers.
- `webpanel/system.go`: settings, updates, lab, panel/accounts endpoints.
- Adding a write endpoint: handler in `write_*.go` (route table at top of file) + `api/openapi.yaml` + `web/src/api/schema.d.ts` + `web/src/lib/resources.ts` (list resources). `contract_test.go` fails if the spec and routes disagree. Many resources (e.g. `POST /rate-limits`) already exist: check first.
- Public pages: `LoginPage`, `ClosedPage` (panel window closed), `ExpiredPage` (session ended); `HomePage` = dashboard; `ChangePasswordPage` forced on first login.
- Web-only: users/accounts (`/accounts`), Real IP is read-only. No web page for: adopt, audit log, presets, NPM migration, instances.
- Design file: `.claude/references/webpanel.figcraft` (see `references/figcraft.md`).
