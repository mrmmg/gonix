import { flushPromises, mount } from "@vue/test-utils"
import { createPinia, setActivePinia } from "pinia"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import App from "@/App.vue"
import { router } from "@/router"
import { useSession } from "@/stores/session"

// Every screen is reached from the sidebar, so any page may follow any other.
// After each move the page on screen must be the one the URL names.
const TITLES: Record<string, string> = {
  "/": "Dashboard", "/hosts": "Hosts", "/certificates": "Certificates", "/access-lists": "Access Lists", "/ip-lists": "IP Lists",
  "/country-lists": "Country Blocking", "/real-ip": "Real Client IP", "/rate-limits": "Rate Limits", "/upstreams": "Upstream Groups",
  "/streams": "Stream Proxies", "/error-pages": "Error Pages", "/logs": "Logs", "/check": "Config Check", "/history": "History",
  "/monitoring": "Monitoring", "/nginx": "Nginx Status", "/export-import": "Export & Import", "/updates": "Updates",
  "/settings": "Settings", "/lab": "Lab",
}

// Any answer will do: a screen has to survive an empty or odd one too.
// Lists answer [], the rest answer the empty shape the server gives.
const LISTS = ["/hosts", "/certificates", "/access-lists", "/ip-lists", "/rate-limits", "/upstreams", "/error-pages", "/accounts"]
function answer(path: string): unknown {
  if (LISTS.includes(path)) return []
  if (path === "/country-lists") return { geoip_ready: true, lists: [] }
  if (path === "/streams") return { ready: true, proxies: [] }
  if (path === "/monitoring") return { unit: "gonix", installed: true, running: true, state: "active", enabled_at_boot: true, url: "http://127.0.0.1:9113/metrics", unit_stale: false, collectors: [], unit_file: "", settings: { listen: "", hosts: [], exclude_hosts: [], collectors: [], cache_ttl: "30s", stub_status: { enabled: false, listen: "" } } }
  if (path === "/nginx") return { running: true, enabled_at_boot: true, version: "1.27.1", http3: true, master_pid: 812, workers: 4, processes: 5, memory_bytes: 9437184, uptime_seconds: 93784, ports: [80, 443] }
  if (path === "/check") return { findings: [], nginx_ok: true, nginx_test: "" }
  if (path === "/settings") return { nginx: {}, certificates: {}, backup: {}, history: {}, update: { check: true, restart_exporter: true } }
  if (path === "/panel") return { state: "open", always_on: false, hostname: "h", listen: "", session_minutes: 30, sessions: [] }
  return {}
}
function fakeFetch() {
  return vi.fn(async (url: string) => new Response(JSON.stringify(answer(String(url).replace("/api/v1", "").split("?")[0])), { status: 200, headers: { "Content-Type": "application/json" } }))
}

async function settle() {
  for (let i = 0; i < 4; i++) { await flushPromises(); await new Promise((r) => setTimeout(r, 5)) }
}

describe("navigation", () => {
  const errors: unknown[] = []
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.stubGlobal("fetch", fakeFetch())
    errors.length = 0
    vi.spyOn(console, "error").mockImplementation((e: unknown) => { errors.push(e) })
  })
  afterEach(() => { vi.unstubAllGlobals(); vi.restoreAllMocks() })

  it("shows the page of the URL after every move between screens", async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const session = useSession()
    session.loaded = true
    session.me = { username: "a", role: "admin", expires_at: "", server_time: "", seconds_left: 3600, must_change_password: false, two_factor: false }
    const app = mount(App, {
      global: { plugins: [pinia, router], config: { errorHandler: (e: unknown) => { errors.push(e) } } },
      attachTo: document.body,
    })
    const paths = Object.keys(TITLES)
    const wrong: string[] = []
    let prev = "/"
    await router.push("/"); await settle()
    for (const from of paths) {
      for (const to of paths) {
        if (from === to) continue
        await router.push(from); await settle()
        await router.push(to); await settle()
        const h1 = document.querySelector("h1")?.textContent?.trim() ?? "(none)"
        if (h1 !== TITLES[to]) wrong.push(`${from} -> ${to}: shows "${h1}"`)
        prev = to
      }
    }
    void prev
    app.unmount()
    const bad = [...new Set(wrong.map((w) => w.split(" -> ")[1].split(":")[0]))]
    const msgs = [...new Set(errors.map((e) => (e instanceof Error ? e.message : String(e))))]
    expect({ bad, msgs }).toEqual({ bad: [], msgs: [] })
    expect(wrong).toEqual([])
  }, 120_000)
})
