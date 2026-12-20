# System: settings, updates, Lab, agents, panel admin

Packages: `internal/config` (`/etc/gonix/gonix.yaml`), `internal/update` (release check/self-update/rollback), `internal/lab` (throwaway Nginx with test hosts), `internal/maintenance`, `internal/cli/{mcp,skill}.go`, `skills/gonix/SKILL.md` (agent skill).
Docs: `configuration.md`, `lab.md`, `ai-agents.md`, `install.md`; install script `install.sh`.

## TUI
`settings_screen.go`, `update_screen.go`, `lab_screen.go`, `maintenance_screen.go`, `webpanel_screen.go` + `webpanel_setup.go` (window, sessions, users).

## CLI
`settings show|set` (`settings.go`), `update [--check|--rollback|--yes]` (`update.go`), `lab ...` (`lab.go`), `skill install`, `mcp` (stdio MCP server), `web ...` (`webctl.go`, `web.go`, `websetup.go`: open/close window, status, users).

## Web
`SettingsPage.vue` (`/settings`), `UpdatesPage.vue` (`/updates`), `LabPage.vue` (`/lab`, `/lab/start|stop|hosts`), `ChangePasswordPage.vue`; `/panel`, `/accounts` API. MCP/skill: n/a for web.
