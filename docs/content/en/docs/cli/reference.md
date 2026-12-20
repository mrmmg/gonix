---
title: Command reference
weight: 1
---

`gonix help` is always the authoritative, current list. This page groups the same commands by task.
Commands marked **✎** change the configuration and accept `--dry-run`.

## Hosts

| Command | Description |
|---|---|
| `host list` | List hosts |
| `host show <domain> [--raw]` | Show settings, or the raw configuration |
| ✎ `host add <domain> (--upstream URL \| --group NAME \| --root DIR \| --redirect URL) [flags]` | Create and enable a host |
| ✎ `host fix-names [--include-unmanaged]` | Rename host files whose extension nginx does not load (see [Hosts]({{< relref "../hosts#file-names-and-extensions" >}})) |
| ✎ `host set <domain> [flags]` | Change a host's settings |
| ✎ `host enable <domain>` / `host disable <domain>` | Enable, or disable while keeping the file |
| ✎ `host delete <domain> --yes` | Delete a host (a backup is kept) |
| ✎ `host path add <domain> <path> (--upstream URL \| --group NAME) [--websocket]` | Add a reverse-proxy location |
| ✎ `host path remove <domain> <path>` | Remove a location |

Common `host add` / `host set` flags:

| Flag | Meaning |
|---|---|
| `--ssl NAME` | Certificate directory name (`none` to detach) |
| `--http2`, `--http3`, `--force-https` | HTTP versions and the HTTP-to-HTTPS redirect |
| `--presets a,b` | [Presets]({{< relref "../traffic" >}}) |
| `--ip-list`, `--country-list`, `--access-list`, `--rate-limit`, `--error-pages` | Attach a named policy (`none` to detach) |
| `--satisfy any\|all` | IP list *or* / *and* Basic Auth |
| `--alias NAME` (add) / `--aliases "a b"` (set) | Additional domain names |
| `--websocket on\|off` | WebSocket support |
| `--maintenance on\|off`, `--bypass "IP ..."` | Maintenance mode |
| `--access-log`, `--error-log` | `on` or `off` |
| `--connect-timeout`, `--read-timeout`, `--send-timeout`, `--max-body` | Proxy tuning |
| `--code`, `--no-preserve-path` | Redirect status and path handling |
| `--no-forward-headers` | Do not send `Host`/`X-Forwarded-*` |
| `--ext .conf` (add) | File extension of the new host; only needed when `nginx.conf` loads several kinds |
| `--disabled` | Create the host without enabling it |

## Access control

| Command | Description |
|---|---|
| `accesslist list` | List Basic Auth access lists |
| ✎ `accesslist create <name>` / `accesslist delete <name> --yes` | Create or delete a list |
| ✎ `accesslist user add\|passwd <list> <user>` | Add a user or change a password; the password is read from standard input, never from an argument |
| ✎ `accesslist user remove <list> <user>` | Remove a user |
| ✎ `iplist create <name> --mode allow\|block --entries "IP/CIDR ..."` | Create an IP list |
| ✎ `iplist add <name> <ip/cidr>` / `iplist remove <name> <ip/cidr>` | Edit a list |
| ✎ `iplist delete <name> --yes` | Delete an unused list |
| `iplist list` | List IP lists |
| ✎ `country setup` | Load the GeoIP database |
| ✎ `country create <name> --mode allow\|block --countries "DE FR ..."` | Create a country list |
| ✎ `country delete <name> --yes` | Delete an unused list |
| `country list` | List country lists |
| `realip show` | Show real client IP settings |
| ✎ `realip cloudflare [--refresh]` | Trust Cloudflare |
| ✎ `realip custom --proxies "IP/CIDR ..." --header X-Forwarded-For\|X-Real-IP` | Trust your own proxies |
| ✎ `realip disable` | Stop trusting proxy headers |

## Traffic, balancing and streams

| Command | Description |
|---|---|
| `preset list` | List host presets |
| ✎ `ratelimit create <name> [--preset general\|api\|login] [--rate N --per s\|m --burst N --nodelay --conn N]` | Create a rate limit |
| ✎ `ratelimit delete <name> --yes` / `ratelimit list` | Delete / list |
| ✎ `upstream create <name> --servers "host:port[ weight=N][ backup], ..." [--method round_robin\|least_conn\|ip_hash]` | Create an upstream group |
| ✎ `upstream delete <name> --yes` / `upstream list` | Delete / list |
| ✎ `stream setup` | Create the `stream { }` block |
| ✎ `stream create <name> --port N --backend host:port [--udp] [--ip-list NAME]` | Create a stream proxy |
| ✎ `stream enable\|disable\|delete <name>` / `stream list` | Manage / list |
| `errorpages list` | List error pages snippets |
| ✎ `errorpages create\|update <name> --dir DIR --codes "404 502" [--template FILE --placeholder TEXT]` | Create or change a snippet |
| ✎ `errorpages delete <name> --yes` | Delete an unused snippet |

## Observe

| Command | Description |
|---|---|
| `logs <domain> [--lines N] [--filter "status:5xx ip:... path:..."] [--summary] [--error]` | Recent requests or errors |
| `audit [--lines N]` | Latest audited changes |
| ✎ `web setup --hostname NAME [--user NAME] [--2fa] [--open [--for 15m]] [web enable flags]` | One-time setup in one step: creates the first admin if none exists (password from a prompt or stdin; two-factor login only with `--2fa`), then does `web enable`, then optionally opens the panel. Safe to run again. The TUI has the same wizard: Web panel → Set up the web panel |
| ✎ `web enable --hostname NAME [--listen ADDR] [--allow CIDR,...] [--window 15m] [--session 15m] [--tls-cert F --tls-key F] [--no-vhost]` | Turn the web panel on and write its protected nginx host (tested with `nginx -t`, rolled back on failure); it stays closed until opened; needs an enabled admin. With `--no-vhost` and a loopback `--listen 127.0.0.1:PORT` the panel is reached directly at `http://127.0.0.1:PORT/` (no TLS, `web.direct: true`); with a Unix socket, `--hostname` is still the name your own proxy serves |
| ✎ `web open [--for 15m]` / `web close` / `web disable` | Open a login window (max 60 minutes; starts the panel server if needed), close it (ends every session and stops the server; it also stops by itself when the window ends), turn the panel off and remove its nginx host |
| ✎ `web service install\|restart\|uninstall\|status` | Run the panel server as the systemd unit `gonix-web`: it starts at boot and `gonix update` restarts it onto the new version. `web disable` removes the unit. Without it, start the server by hand with `gonix web serve` and restart it yourself after an update |
| `web status` / `web sessions [kill <user>]` | State, window end and live sessions |
| ✎ `web user add\|list\|show\|remove\|enable\|disable\|role\|reset-password\|reset-2fa\|disable-2fa\|recovery` | Panel accounts; passwords come from a prompt or stdin, never an argument. Two-factor login (authenticator app and recovery codes) is optional and off by default: turn it on with `web user add --2fa` or later with `reset-2fa`, and off with `disable-2fa` |
| `check [--no-upstreams]` | Config Check |
| `cert list [--letsencrypt DIR\|none]` | Certificates and their expiry, certbot's included |
| ✎ `cert renew <name> [--force]` | Renew a certbot certificate (skipped unless due, or `--force`) |
| ✎ `cert wildcard <domain> [--email ADDR] [--renew]` | Issue or renew a wildcard certificate (Cloudflare DNS); the API token is read from standard input |
| ✎ `cert delete <name> --yes` | Delete one of GoNix's certificate folders (refused while a host uses it; certbot's own certificates are never touched) |
| `nginx status\|test\|reload` | Service control |
| `exporter enable\|disable\|start\|stop\|restart\|uninstall` | Run the Prometheus exporter as a systemd service |
| `exporter status` | Service state and settings |
| `exporter set [--listen ADDR] [--hosts P,..\|none] [--exclude-hosts P,..\|none] [--collectors C,..\|all] [--cache-ttl 30s] [--stub-status on\|off]` | Change its settings; see [Prometheus and Grafana]({{< relref "prometheus-grafana" >}}) |
| `exporter metrics [--host P]... [--exclude-host P]... [--collect NAME]...` | Print one scrape |
| `exporter dashboard [--out FILE\|DIR]` | Write the Grafana dashboard for these metrics (stdout if no `--out`; needs no root) |
| `exporter run` | Serve `/metrics` in the foreground (what the unit runs) |

## History and moving

| Command | Description |
|---|---|
| `history list [--lines N]` / `history show <commit>` | Browse history |
| `history restore <commit> --yes` | Restore a commit |
| `export <file.tar.gz \| ->` | Export everything GoNix manages |
| ✎ `import <file.tar.gz> [--overwrite --yes]` | Import an export |
| ✎ `npm-import --data DIR [--letsencrypt DIR] [--disabled]` | Import from Nginx Proxy Manager |
| ✎ `adopt (<domain\|file>... \| --all) [--verify-renewal]` | Manage hand-written host files (only a marker comment is added) |
| ✎ `adopt release <domain>` | Stop managing an adopted host file (its content is kept) |

## Tooling

| Command | Description |
|---|---|
| `update [--check] [--rollback] [--yes]` | Update GoNix from its latest GitHub release: checksum verified, the previous version kept as `gonix.old`, the monitoring exporter and the `gonix-web` panel service restarted (see `update` in the [configuration]({{< relref "../configuration" >}})) |
| `settings show` | Show the update options and the configuration file in use |
| ✎ `settings set [--update-check=BOOL] [--restart-exporter=BOOL]` | Change the update options (saved to the configuration file; the rest of the file is kept as it was) |
| `lab status` | Show the lab (a second throw-away Nginx) and the kinds of test host; needs `GONIX_LAB=1` |
| ✎ `lab setup [--dir D] [--http-port N] [--https-port N] [--include all\|conf\|multi] [--no-samples] [--yes]` | Create or reset the lab and start its Nginx (`--yes` to reset an existing one) |
| ✎ `lab start` / `lab stop` | Start or stop the lab's Nginx |
| ✎ `lab add-host <scenario> [domain]` | Add a hand-written test host |
| ✎ `lab remove --yes` | Stop the lab and delete everything it created |
| `instances` | List the configured Nginx instances |
| `skill install [--project \| --dir DIR]` / `skill print` | [AI agent skill]({{< relref "../ai-agents" >}}) |
| `mcp` | MCP server on stdio |
| `--version`, `-v` | Print the version |
