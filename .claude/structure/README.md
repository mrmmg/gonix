# GoNix structure map (start here)

GoNix = Go + Nginx. One Go binary: **TUI** (default), **CLI** (`gonix <cmd>`), **MCP server** (`gonix mcp`),
and an optional **web panel** (`gonix web`, Vue SPA embedded in the binary). No database: Nginx files are the truth.
Every write: backup -> write -> `nginx -t` -> reload or rollback (+ Git history, + audit log).

Layering: `TUI | CLI/MCP | webpanel (HTTP API)` -> feature packages in `internal/<feature>` -> nginx files.
UIs must not hold logic. Add logic to the feature package, then expose it in each surface.

## Index (one file per feature area; each has TUI / CLI / Web sections)

| File | Covers |
|---|---|
| `hosts.md` | add/edit/enable/delete hosts, locations, maintenance, adopt |
| `certificates.md` | TLS certs, Let's Encrypt (ACME), wildcard |
| `access-control.md` | Basic-auth lists, IP lists, country blocking, real client IP |
| `traffic.md` | rate limits, upstream groups, stream proxies, error pages, presets |
| `observability.md` | logs, Nginx status, monitoring/exporter, config check, audit |
| `history-transfer.md` | backups, Git history/restore, export/import, migration, instances |
| `system.md` | settings, updates, Lab, web panel admin (window, users), skill/MCP |
| `webpanel.md` | web panel internals: server, auth, API, frontend |

## Cross-cutting pointers

- Architecture: `.claude/references/architecture.md`; feature list: `.claude/references/features.md`
- Docs (bilingual): `docs/content/{en,fa}/docs/`; update both on behaviour change
- API contract: `api/openapi.yaml` (web); frontend types `web/src/api/schema.d.ts`
- Entry: `cmd/gonix`; TUI menu: `internal/tui/menu.go`; CLI dispatch: `internal/cli/cli.go`; MCP tools: `internal/cli/mcp.go`
- Shared plumbing: `internal/app` (wiring), `internal/nginx` (files/test/reload), `internal/config`, `internal/result`, `internal/view` (view models), `internal/lock`, `internal/audit`
- Future ideas: `.claude/idea/` (web panel plan: `idea/webpanel/`)
- Tests: `*_test.go` beside code; `internal/apptest`, `internal/nginxtest` are helpers; `tests/` is integration

## Conventions

Files named `*_screen.go` = one TUI menu entry. Web pages: `web/src/pages/*Page.vue`. Simple list resources
share `ListsPage.vue` driven by `web/src/lib/resources.ts`. Web write routes: `internal/webpanel/write_*.go`.

## MCP coverage (`gonix mcp`, tools in `internal/cli/mcp.go`, each wraps a CLI command)

list_hosts show_host show_host_config add_host fix_host_names update_host set_host_enabled delete_host add_path
list_ip_lists create_ip_list add_to_ip_list list_rate_limits list_upstream_groups adopt_host list_certificates
check_config host_logs nginx_status nginx_test audit_log history.
Not exposed over MCP: exporter, web panel, lab, update, export/import, cert issue/renew. Write tools take `dry_run`; destructive ones need `confirm`.
