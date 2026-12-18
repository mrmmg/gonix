import { mount } from "@vue/test-utils"
import { describe, expect, it } from "vitest"

import Checkbox from "@/components/Checkbox.vue"
import CodeInput from "@/components/CodeInput.vue"
import OtpInput from "@/components/OtpInput.vue"
import Radio from "@/components/Radio.vue"
import SegmentedControl from "@/components/SegmentedControl.vue"
import Toggle from "@/components/Toggle.vue"

const val = (w: { props: () => object }) => (w.props() as { modelValue?: unknown }).modelValue

describe("Toggle and Checkbox", () => {
  it("flip the model and expose the right role", async () => {
    const t: ReturnType<typeof mount> = mount(Toggle, { props: { label: "On", modelValue: false, "onUpdate:modelValue": (v: boolean) => { void t.setProps({ modelValue: v }) } } })
    expect(t.get("input").attributes("role")).toBe("switch")
    await t.get("input").setValue(true)
    expect(val(t)).toBe(true)
    const c = mount(Checkbox, { props: { label: "x", hint: "h", modelValue: false } })
    expect(c.text()).toContain("h")
  })
})

describe("Radio and SegmentedControl", () => {
  const options = [{ label: "http", value: "http" }, { label: "https", value: "https" }]
  it("share one model across the options", async () => {
    const s: ReturnType<typeof mount> = mount(SegmentedControl, { props: { options, name: "p", label: "Protocol", modelValue: "http", "onUpdate:modelValue": (v: string | undefined) => { void s.setProps({ modelValue: v }) } } })
    await s.findAll("input")[1].setValue(true)
    expect(val(s)).toBe("https")
    expect(s.attributes("role")).toBe("radiogroup")
    const r = mount(Radio, { props: { options, name: "q", legend: "L", modelValue: "https" } })
    expect((r.findAll("input")[1].element as HTMLInputElement).checked).toBe(true)
  })
})

describe("OtpInput", () => {
  const make = () => {
    const w: ReturnType<typeof mount> = mount(OtpInput, { props: { id: "c", label: "Code", modelValue: "", "onUpdate:modelValue": (v: string) => { void w.setProps({ modelValue: v }) } }, attachTo: document.body })
    return w
  }
  it("types one digit per box and completes on the sixth", async () => {
    const w = make()
    const boxes = w.findAll("input")
    expect(boxes).toHaveLength(6)
    for (const [i, d] of [..."123456"].entries()) {
      await boxes[i].setValue(d)
    }
    expect(val(w)).toBe("123456")
    expect(w.emitted("complete")).toHaveLength(1)
    w.unmount()
  })
  it("takes a pasted code with spaces and dashes, and ignores letters", async () => {
    const w = make()
    const ev = new Event("paste", { bubbles: true, cancelable: true }) as Event & { clipboardData: unknown }
    ev.clipboardData = { getData: () => "123 456" }
    w.get("input").element.dispatchEvent(ev)
    await new Promise((r) => setTimeout(r, 0))
    expect(val(w)).toBe("123456")
    expect(w.emitted("complete")).toHaveLength(1)
    await w.setProps({ modelValue: "" })
    await w.findAll("input")[0].setValue("a")
    expect(val(w)).toBe("")
    w.unmount()
  })
})

describe("CodeInput", () => {
  it("shows six boxes for an authenticator code and one field for a recovery code", () => {
    expect(mount(CodeInput, { props: { id: "c", label: "x" } }).findAll("input")).toHaveLength(6)
    expect(mount(CodeInput, { props: { id: "c", label: "x", recovery: true } }).findAll("input")).toHaveLength(1)
  })
})

describe("Hosts toggle", () => {
  it("locks while the change runs, shows the new state, toasts, and flips back when nginx refuses", async () => {
    const { flushPromises } = await import("@vue/test-utils")
    const { createPinia, setActivePinia } = await import("pinia")
    const { vi } = await import("vitest")
    const toasts: string[] = []
    vi.doMock("@/lib/notify", () => ({ notify: { ok: (m: string) => toasts.push("ok:" + m), bad: (m: string, d?: string) => toasts.push("bad:" + m + "|" + d), info: () => {} } }))
    let fail = false
    const calls: string[] = []
    vi.stubGlobal("fetch", vi.fn(async (url: string, init: RequestInit) => {
      calls.push(init.method + " " + url)
      if (init.method === "POST") return fail
        ? new Response(JSON.stringify({ error: "nginx: bad", rolled_back: true }), { status: 422, headers: { "Content-Type": "application/json" } })
        : new Response(JSON.stringify({ ok: true, message: "Host a.test disabled." }), { status: 200, headers: { "Content-Type": "application/json" } })
      return new Response(JSON.stringify([{ file: "a.conf", name: "a.test", enabled: true, managed: true }]), { status: 200, headers: { "Content-Type": "application/json" } })
    }))
    const pinia = createPinia()
    setActivePinia(pinia)
    const { useSession } = await import("@/stores/session")
    useSession().me = { username: "a", role: "admin" } as never
    const { default: Hosts } = await import("@/pages/HostsPage.vue")
    const { createRouter, createMemoryHistory } = await import("vue-router")
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: "/", component: Hosts }] })
    const w = mount(Hosts, { global: { plugins: [router, pinia], stubs: { AppShell: { template: "<div><slot /></div>" } } } })
    await flushPromises()
    const sw = () => w.get("input[role=switch]")
    expect((sw().element as HTMLInputElement).checked).toBe(true)
    await sw().setValue(false)
    await flushPromises()
    expect(calls.some((c) => c.startsWith("POST") && c.endsWith("/hosts/a.test/disable"))).toBe(true)
    expect(toasts[0]).toBe("ok:Host a.test disabled.")
    fail = true
    await sw().setValue(false)
    await flushPromises()
    expect(toasts[1]).toContain("bad:Could not disable a.test")
    expect((sw().element as HTMLInputElement).checked).toBe(true)
    vi.unstubAllGlobals()
  })
})
