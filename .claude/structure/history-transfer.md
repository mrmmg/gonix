# History, backups, transfer, instances

Packages: `internal/backup` (per-change backups), `internal/history` (Git repo outside /etc/nginx; diff/restore), `internal/transfer` + `internal/app/transfer.go` (export/import tar.gz), `internal/npm` (Nginx Proxy Manager migration), `internal/diff`.
Several Nginx installs: `--instance <name>` (`gonix instances`). Docs: `backups-history.md`, `migration.md`, `instances.md`.

## TUI
`history_screen.go`, `backup_screen.go`. NPM import / export-import screens: Not implemented yet in TUI (CLI only).

## CLI
`history list|restore <commit> --yes`, `export <file|->`, `import`, `npm` (`internal/cli/npm.go`), `instances` (`cli.go`).

## Web
`HistoryPage.vue` (`/history`, `/history/{hash}`), `ExportImportPage.vue` (`/export`, `/import`). NPM migration and instances: Not implemented yet.
