# Observability: logs, Nginx status, monitoring, config check, audit

Packages: `internal/logs` (parse/filter/summary), `internal/health` + `internal/lint` (config check), `internal/system` (nginx service), `internal/nginx`, `internal/exporter` + `internal/metrics` + `internal/dashboard` (Prometheus exporter, Grafana JSON), `internal/audit`.
Docs: `logs-and-monitoring.md`, `prometheus-grafana.md`, `troubleshooting.md`.

## TUI
`logs_screen.go`, `status_screen.go` (Nginx Status), `monitoring_screen.go`, `lint_screen.go` (Config Check), `live_run_screen.go`.

## CLI
`ops.go`: `logs <domain> [--filter --summary --error]`, `audit`, `nginx status|test|reload`, `check [--no-upstreams]`. `exporter.go`: `exporter enable|disable|start|stop|restart|set|metrics|dashboard|run|status`.

## Web
`LogsPage.vue` (+ host Logs tab; `/logs/stream`), `NginxPage.vue` (`/nginx`, `/nginx/start|stop|restart|reload|test`), `MonitoringPage.vue` (`/monitoring`, `/monitoring/{enable,disable,start,stop,restart,settings,metrics,dashboard}`), `ConfigCheckPage.vue` (`/check`). Server: `webpanel/nginx_service.go`, `monitoring.go`. Audit view in web: Not implemented yet.

MCP: `host_logs nginx_status nginx_test check_config audit_log`. No exporter tool over MCP.
