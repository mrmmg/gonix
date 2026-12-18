# Web panel (idea, future)

**Goal:** a simple, clean admin UI so end users can manage GoNix without the terminal.
Decided now because the TUI and CLI are mature. Nothing here is built yet.

## Documents

| File | What it covers |
|---|---|
| `README.md` (this file) | Goal, architecture, the full decision log |
| `security.md` | Network exposure, authentication, sessions, request hardening, threat model |
| `access-flow.md` | How an admin enables, opens, uses and closes the panel: window, token, session |
| `users.md` | Admin accounts: storage, data model, roles, the user manager (CLI and TUI) |
| `frontend.md` | Stack, embedding in the binary, repo layout, dev workflow, icons, API contract |
| `design-system.md` | Frontend design system: tokens, components, new screens |
| `prep-work.md` | Checklist of TUI/CLI work to finish before building |
| `phases.md` | Implementation phases 0 to 8, each with a checklist and exit criteria |

The visual design of the 48 screens lives in `../../references/web-design.md` and is not repeated here.

## What the panel is

A front end over the **same Go service layer** the TUI and CLI call (`internal/hosts`, `certificates`, ...).
It adds no Nginx logic and no new source of truth. If a feature is missing in the CLI, add it to the CLI first.
English only, no translation layer for the UI.

## Architecture in one picture

```
 browser ──HTTPS──> nginx (vhost made by GoNix, TLS, allow/deny)
                      │  proxy_pass http://unix:/run/gonix/web.sock
                      ▼
              gonix process (root)  ── `gonix web serve`
               ├─ embedded Vue SPA (go:embed, build tag `web`)
               ├─ /api/v1  JSON + SSE   (auth, sessions, CSRF)
               └─ calls internal/* service layer  ──> backup → write → nginx -t → reload/rollback
```

- The panel is **part of the `gonix` binary**. No separate daemon, no IPC to the core, no shelling out to the CLI.
- Every write goes through the existing safety pipeline. A new write path must use it (project rule 2).
- Local control (`gonix web status|close|sessions`) talks to the running panel over a root-only Unix socket.

## Decision log

Status: **Decided** = the owner said so. **Agreed** = proposed in discussion, the owner did not object.
**Open** = still needs an answer.

| # | Decision | Status |
|---|---|---|
| 1 | Update TUI and CLI first; the panel reuses their logic, never duplicates it | Decided |
| 2 | UI is English only | Decided |
| 3 | Visual design is Version 1 (light sidebar, indigo, tables) | Decided |
| 4 | Frontend: Vite, Vue 3, Tailwind v4, TypeScript | Decided |
| 5 | Icons: `unplugin-icons` + `@iconify-json/tabler`, one shared `src/lib/icons.ts` (same method as `ticketing`), no auto-import resolver | Decided |
| 6 | Pinia and vue-router, **own components, no UI library** (PrimeVue 5 needs a licence key, 4.x is frozen; removed) | Decided |
| 7 | **Embed the built frontend in the binary** (`go:embed`), not served from a directory | Decided |
| 8 | The panel is **disabled by default**; an admin must enable it explicitly | Decided |
| 9 | Served behind nginx with HTTPS; never on `0.0.0.0`; only localhost or private ranges | Decided |
| 10 | Strong access token, like Gozargah, plus two-factor auth | Decided |
| 11 | Multi-admin with **per-admin** 2FA | Decided |
| 12 | Access token is short-lived: default 15 min, configurable, **hard max 60 min** | Decided |
| 13 | One session per user: no second device, no second browser on the same device | Decided |
| 14 | The panel is open only for a short time (a window), not permanently | Decided |
| 15 | Two roles only: `admin` and `viewer`. No finer permissions | Decided |
| 16 | Accounts in `/etc/gonix/web/users.yaml`, root-only, file-based (no database) | Decided |
| 17 | TOTP secrets encrypted with a key in a separate root-only file | Decided |
| 18 | Panel runs inside the root `gonix` process, calling the service layer directly | Agreed |
| 19 | Default transport is a Unix socket; TCP only on loopback/private addresses, hard-checked at startup | Agreed |
| 20 | Accounts are created only from the root CLI/TUI, never from the web | Agreed |
| 21 | Sessions are memory-only; a restart logs everyone out | Agreed |
| 22 | Embed behind a `web` build tag with a stub fallback, so Go-only builds need no Node | Agreed |
| 23 | Second login while a session is live: **reject** (do not kick the old session) | Open (recommended: reject) |
| 24 | Extra single-use "open link" factor on `gonix web open` | Open (recommended: off by default) |
| 25 | Absolute session lifetime vs idle/sliding timeout | Open (recommended: absolute) |

## Answers to the old open questions

| Old question | Answer |
|---|---|
| How does it run? | `gonix web serve`, started on demand by `gonix web open`; a permanent systemd unit is an opt-in mode. See `access-flow.md` |
| Auth | Per-admin password + TOTP, short single session. See `security.md` |
| API shape | JSON + SSE over the service layer, spec in `api/openapi.yaml`. See `frontend.md` |
| Frontend stack | Decided, see `frontend.md` |
| Concurrency | One writer at a time: a lock inside the safety pipeline. See `prep-work.md` |
| Live logs | SSE (simpler than WebSocket, one-way is enough) |
| Audit | Every panel action is logged with the panel username. See `security.md` |

## Still to design

Login screen, session-expiry warning, user manager screens, "panel closed" page. These are in `design-system.md`.
Empty/loading/error states, dark mode and mobile layout stay in the "Not designed yet" list of `web-design.md`.
