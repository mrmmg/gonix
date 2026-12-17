# Frontend: stack, embedding, workflow

## Stack (decided)

| Part | Choice |
|---|---|
| Build | Vite |
| Framework | Vue 3, `<script setup lang="ts">` |
| Styling | Tailwind CSS v4 (`@tailwindcss/vite`, tokens in CSS `@theme`, no JS config file) |
| Components | PrimeVue (unstyled or themed to our tokens, import components one by one, no global registration) |
| State | Pinia |
| Routing | vue-router |
| Icons | `unplugin-icons` + `@iconify-json/tabler`, one shared file (below) |
| Types | TypeScript; API types generated from `api/openapi.yaml` |

Reference projects for conventions: `hr-new/hr-front` (package set) and `ticketing` (shared icons file).

## Icons: one shared file

Same method as `ticketing/resources/js/lib/icons.ts`, with Tabler instead of Hugeicons.

`vite.config.ts` has only:

```ts
import Icons from "unplugin-icons/vite"
// plugins: [vue(), tailwindcss(), Icons({ compiler: "vue3" })]
```

No `IconsResolver`, no `unplugin-vue-components`: there is one source of truth for icons, and nothing is auto-imported.

`web/src/lib/icons.ts`:

```ts
// Single place for icons. Only the Tabler set is installed.
// Add an icon: export it here, then import it from "@/lib/icons".
export { default as IconDashboard } from "~icons/tabler/layout-dashboard"
export { default as IconHosts } from "~icons/tabler/world"
export { default as IconCertificate } from "~icons/tabler/certificate"
export { default as IconLock } from "~icons/tabler/lock"
```

Rules:
- Name = `Icon` + PascalCase meaning (`IconHosts`), not the Tabler name, so a swap later touches one line.
- Use the icon names from `references/web-design.md` (the 78-icon table).
- No icon is imported straight from `~icons/...` outside this file (add a lint rule).
- Only `@iconify-json/tabler` is installed. Do not install the whole `@iconify/json`.

## Embedding in the binary (decided)

The built frontend is embedded with `go:embed`. No directory is read at runtime. One file to install.

```
web/                       Vite project (own package.json)
  dist/                    build output, NOT committed
internal/webpanel/
  assets_web.go            //go:build web      -> //go:embed all:dist   (the real panel)
  assets_stub.go           //go:build !web     -> small "panel not built" page
```

- `make build` and `make test` need **no Node**: they use the stub, so Go contributors are not blocked.
- `make build-web` runs `npm ci && npm run build` in `web/`, copies `dist` into `internal/webpanel/dist`, then `go build -tags web`.
- Release builds in CI always use `-tags web`.
- `dist/` is never committed (huge diffs). CI builds it.
- The embedded `fs.FS` is the only source of static files. No path from the request reaches the disk.

### Size

Not a concern. A Vue 3 + router + Pinia + Tailwind build is roughly 150 to 400 KB gzipped; PrimeVue adds only what is imported.
Icons are inline SVG. `go:embed` data is read-only and is not loaded into memory until served. The binary is already ~10 to 20 MB.
Keep it lean anyway:
- Lazy-load routes.
- Import PrimeVue components individually.
- No chart or code-editor library unless a screen truly needs it.
- Pre-compress at build time (`.br` or `.gz` next to each file); Go serves the compressed file with `Content-Encoding` and the right `Vary`.

## Serving

- `GET /` and any non-API path that does not match a file: `index.html` (SPA fallback).
- Hashed asset names (`/assets/index-3f9a.js`): `Cache-Control: public, max-age=31536000, immutable`.
- `index.html` and `/api/*`: `no-store`.
- No source maps in the release build.

## API

- `/api/v1/*`, JSON. Spec in `api/openapi.yaml` is the single source of truth.
- `scripts/gen-api-types.sh` generates `web/src/api/schema.d.ts` from the spec.
- A Go test fails if the router and the spec list different paths (the same trick Gozargah uses).
- Handlers call `internal/*` and return the structured `Result` type (`ok`, `message`, `warnings`); see `prep-work.md`.
- Live logs: **SSE** at `/api/v1/logs/stream` (one-way is enough, simpler than WebSocket, works through nginx with `proxy_buffering off`).
- Dry-run endpoints return the diff for the Review step.
- Errors are `{ "error": { "code": "...", "message": "..." } }`; 401 means "log in again", 403 means "viewer cannot do this".

## Suggested layout

```
web/
  package.json  vite.config.ts  tsconfig.json  index.html
  src/
    main.ts
    App.vue
    lib/icons.ts            the shared icon file
    api/                    client.ts, schema.d.ts (generated)
    stores/                 session.ts, hosts.ts, ...  (Pinia)
    router/index.ts
    layouts/                AppShell.vue (sidebar + top bar), AuthLayout.vue
    pages/                  one folder per sidebar entry
    components/             Button, Field, Badge, Callout, StatTile, ... (generic, slot-based)
    styles/                 theme.css (@theme tokens), primevue.ts (preset)
```

Conventions (match the owner's other projects): `<script setup lang="ts">`, sorted imports, generic components with slots rather than baked-in props.

## Dev workflow

- `npm run dev` in `web/` (Vite on `127.0.0.1:5173`) with a proxy for `/api` to a dev instance of `gonix web serve --dev`.
- Dev mode skips the 60-minute cap only for the **window** warning text, never for auth. Auth works the same as production, using a test account made with `gonix web user add`.
- `gonix web serve --dev` must refuse to run on anything except loopback.
- Tests: Go tests for handlers and auth (`go test ./...`); `vue-tsc` and `vitest` for the frontend; one end-to-end check that logs in with TOTP and does a dry-run host edit.
