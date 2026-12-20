# Access control

Packages: `internal/accesslist` (Basic Auth, htpasswd), `internal/iplist` (allow/block IPs), `internal/geoblock` (country, GeoIP), `internal/realip` (Cloudflare/LB client IP).
Lists are attached to hosts/paths by name. Docs: `docs/content/en/docs/access-control.md`.

## TUI
`accesslists_screen.go`, `iplists_screen.go`, `geoblock_screen.go`, `realip_screen.go`; per-host attach: `host_accesslist.go`.

## CLI
`internal/cli/accesslist.go` (`accesslist list|create|user add...`), `resources.go` (`iplist`, `country`), `realip show/...`. MCP: `list_ip_lists create_ip_list add_to_ip_list`.

## Web
`AccessListsPage.vue` (users sub-resource), `ListsPage.vue` for IP lists (`/ip-lists`), country lists (`/country-lists`, `/country-lists/setup`), `StatusPage.vue` for Real IP (`/real-ip`, read-only status). Form schema: `web/src/lib/resources.ts`. Writes: `write_resources.go`.
