# Hosts

A host = `/etc/nginx/sites-available/<domain>` + symlink in `sites-enabled`. Managed files (`# Managed by GoNix.`)
are re-rendered from `templates/`; unmanaged are read-only until `gonix adopt`.
Core: `internal/hosts/service.go` (+`validate.go`), `internal/hostedit` (directive-level edits), `internal/view/host.go`, `internal/summary`.
Docs: `docs/content/en/docs/hosts.md`, `cli/reference.md` (Hosts section).

## TUI
Menu "Add New Host" -> `internal/tui/add_host.go` + `wizard.go`; "Manage Hosts" -> `hosts_list.go`, `host_detail.go`,
`host_accesslist.go`. Adopt: `adopt_test.go` shows flow.

## CLI
`internal/cli/hosts.go`: `host list|show [--raw]|add|set|enable|disable|delete|path add`, `adopt` (`adopt.go`),
`host fix-names`. Flags: `--dry-run --json --yes`. Add flags: `--upstream/--group/--root/--redirect/--ssl/--presets/--ip-list/--rate-limit/--country-list/--access-list/--alias/--websocket`.
MCP tools: `list_hosts show_host add_host update_host set_host_enabled delete_host add_path` (`internal/cli/mcp.go`).

## Web
Pages `HostsPage.vue`, `AddHostPage.vue`, `HostDetailPage.vue` (tabs incl. logs). API: `/hosts`, `/hosts/{name}`,
`/hosts/{name}/{config,logs,enable,disable,locations,maintenance}`. Server: `internal/webpanel/write_hosts.go`, `api.go`; vhost for panel itself: `internal/webvhost`.
