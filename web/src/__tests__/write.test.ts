import { afterEach, describe, expect, it, vi } from "vitest"

import { ApiError, upload, write } from "@/api/client"
import { resources } from "@/lib/resources"

afterEach(() => vi.unstubAllGlobals())

function reply(status: number, body: unknown) {
  return vi.fn().mockImplementation(async () => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }))
}

describe("write", () => {
  it("sends the write header and JSON, and asks for a dry run only when told to", async () => {
    const f = reply(200, { ok: true })
    vi.stubGlobal("fetch", f)
    await write("POST", "/rate-limits", { name: "a" }, true)
    await write("POST", "/rate-limits", { name: "a" })
    const [dry, real] = f.mock.calls
    expect(dry[0]).toBe("/api/v1/rate-limits?dry_run=1")
    expect(real[0]).toBe("/api/v1/rate-limits")
    for (const [, init] of f.mock.calls) {
      expect((init as RequestInit).headers).toMatchObject({ "X-GoNix-Request": "1", "Content-Type": "application/json" })
    }
  })

  it("keeps the server's words and says when the change was undone", async () => {
    vi.stubGlobal("fetch", reply(422, { error: "nginx: [emerg] bad", rolled_back: true }))
    const e = await write("PUT", "/hosts/a.example.com", {}).catch((x) => x)
    expect(e).toBeInstanceOf(ApiError)
    expect(e.status).toBe(422)
    expect(e.message).toContain("[emerg]")
    expect(e.rolledBack).toBe(true)
  })

  it("does not call a plain 400 a rollback", async () => {
    vi.stubGlobal("fetch", reply(400, { error: "give the list a name" }))
    const e = await write("POST", "/access-lists", {}).catch((x) => x)
    expect(e.rolledBack).toBe(false)
  })
})

describe("resource forms", () => {
  it("build the bodies the API documents", () => {
    expect(resources["ip-lists"].body({ name: "o", mode: "allowlist", entries: "10.0.0.0/8, 1.2.3.4\n5.6.7.8" })).toEqual({ name: "o", mode: "allowlist", entries: ["10.0.0.0/8", "1.2.3.4", "5.6.7.8"] })
    expect(resources["country-lists"].body({ name: "c", mode: "blocklist", countries: "de us" }).countries).toEqual(["DE", "US"])
    expect(resources["rate-limits"].body({ name: "a", rate: "10", per: "s", burst: "20", no_delay: true, conn: "0" })).toEqual({ name: "a", rate: 10, per: "s", burst: 20, no_delay: true, conn: 0 })
    expect(resources.streams.body({ name: "db", port: "5432", protocol: "udp", backend: "10.0.0.2:5432", ip_list: "" }).udp).toBe(true)
  })

  it("put a secret in no resource but the access-list user routes", () => {
    for (const r of Object.values(resources)) expect(r.fields.some((f) => f.kind === "password")).toBe(false)
  })

  it("round-trip a row through the edit form", () => {
    const r = resources["rate-limits"]
    const row = { Name: "api", Rate: 10, Per: "s", Burst: 20, NoDelay: true, Conn: 0 }
    expect(r.body(r.fromRow!(row))).toEqual({ name: "api", rate: 10, per: "s", burst: 20, no_delay: true, conn: 0 })
  })
})

describe("ActionDialog", () => {
  it("offers Review by default, and skips it only for a secret or a confirmation", async () => {
    const { mount } = await import("@vue/test-utils")
    const { default: Dialog } = await import("@/components/ActionDialog.vue")
    const { createPinia } = await import("pinia")
    // The dialog is a native <dialog>; jsdom has no showModal, so stub it.
    HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) { this.setAttribute("open", "") }
    HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) { this.removeAttribute("open") }
    const labels = async (props: Record<string, unknown>) => {
      document.body.innerHTML = ""
      const w = mount(Dialog, { props: { open: true, title: "t", method: "POST", path: "/x", ...props }, global: { plugins: [createPinia()] }, attachTo: document.body })
      await new Promise((r) => setTimeout(r, 50))
      const out = [...document.body.querySelectorAll("button")].map((b) => b.textContent?.trim() ?? "")
      w.unmount()
      return out
    }
    expect(await labels({})).toContain("Review")
    expect(await labels({})).not.toContain("Apply")
    expect(await labels({ preview: false })).not.toContain("Review")
    expect(await labels({ preview: false })).toContain("Apply")
    expect(await labels({ confirm: "sure?", destructive: true })).not.toContain("Review")
    expect(await labels({ confirm: "sure?", destructive: true })).toContain("Delete")
  })
})

describe("upload", () => {
  it("sends the file itself as gzip, with the write header and the right switches", async () => {
    const f = reply(200, { ok: true })
    vi.stubGlobal("fetch", f)
    const file = new Blob(["abc"])
    await upload("/import", file, { dryRun: true, overwrite: true })
    await upload("/import", file)
    const [first, second] = f.mock.calls
    expect(first[0]).toBe("/api/v1/import?dry_run=1&overwrite=1")
    expect(second[0]).toBe("/api/v1/import")
    expect((first[1] as RequestInit).body).toBe(file)
    expect((first[1] as RequestInit).headers).toMatchObject({ "X-GoNix-Request": "1", "Content-Type": "application/gzip" })
  })
})
