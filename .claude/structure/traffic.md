# Traffic: rate limits, load balancing, streams, error pages, presets

Packages: `internal/ratelimit`, `internal/upstreams`, `internal/streams` (TCP/UDP), `internal/errorpages`, `internal/presets` (security-headers, hsts, gzip, caches, bad-bot blocks), `internal/snippet`.
Docs: `docs/content/en/docs/{traffic,load-balancing,error-pages}.md`.

## TUI
`ratelimits_screen.go`, `upstreams_screen.go`, `streams_screen.go`, `errorpages_screen.go`, `presets_screen.go`.

## CLI
`internal/cli/resources.go`: `ratelimit`, `upstream`, `stream`, `errorpages`, `preset list`. Hosts reference them via `--rate-limit`, `--group`, `--presets`.

## Web
Routes `/rate-limits /upstreams /streams /error-pages` all render `ListsPage.vue` (config in `web/src/lib/resources.ts`); API same paths (+`/streams/setup`, `/streams/{name}/enable|disable`). Presets: not a standalone page (only applied through host forms).
