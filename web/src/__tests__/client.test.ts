import { afterEach, describe, expect, it, vi } from "vitest"

import { api, ApiError, on } from "@/api/client"

function reply(status: number, body: unknown, headers: Record<string, string> = {}) {
  return vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json", ...headers } }))
}

afterEach(() => vi.unstubAllGlobals())

describe("api client", () => {
  it("adds the request header and JSON type to a write, not to a read", async () => {
    const f = reply(200, { ok: true })
    vi.stubGlobal("fetch", f)
    await api.logout()
    const post = f.mock.calls[0][1] as RequestInit
    expect((post.headers as Record<string, string>)["X-GoNix-Request"]).toBe("1")
    expect(post.credentials).toBe("same-origin")

    const g = reply(200, { username: "a" })
    vi.stubGlobal("fetch", g)
    await api.me()
    const get = g.mock.calls[0][1] as RequestInit
    expect((get.headers as Record<string, string>)["X-GoNix-Request"]).toBeUndefined()
  })

  it("sends the login body as JSON", async () => {
    const f = reply(200, {})
    vi.stubGlobal("fetch", f)
    await api.login("alice", "pw", "123456")
    const init = f.mock.calls[0][1] as RequestInit
    expect(JSON.parse(init.body as string)).toEqual({ username: "alice", password: "pw", code: "123456" })
    expect((init.headers as Record<string, string>)["Content-Type"]).toBe("application/json")
  })

  it("leaves the code out of a password-only login", async () => {
    const f = reply(200, {})
    vi.stubGlobal("fetch", f)
    await api.login("alice", "pw")
    expect(JSON.parse((f.mock.calls[0][1] as RequestInit).body as string)).toEqual({ username: "alice", password: "pw" })
  })

  it("marks a login that needs a code from the authenticator app", async () => {
    vi.stubGlobal("fetch", reply(401, { error: "Enter the code.", code_required: true }))
    await expect(api.login("alice", "pw")).rejects.toMatchObject({ status: 401, codeRequired: true })
    vi.stubGlobal("fetch", reply(401, { error: "Invalid username, password or code." }))
    await expect(api.login("alice", "pw")).rejects.toMatchObject({ status: 401, codeRequired: false })
  })

  it("sends a code with the password change only when there is one", async () => {
    const f = reply(200, { ok: true })
    vi.stubGlobal("fetch", f)
    await api.changePassword("old-password-1", "", "new-password-12")
    expect(JSON.parse((f.mock.calls[0][1] as RequestInit).body as string)).toEqual({ current_password: "old-password-1", new_password: "new-password-12" })
    const g = reply(200, { ok: true })
    vi.stubGlobal("fetch", g)
    await api.changePassword("old-password-1", "123456", "new-password-12")
    expect(JSON.parse((g.mock.calls[0][1] as RequestInit).body as string)).toEqual({ current_password: "old-password-1", code: "123456", new_password: "new-password-12" })
  })

  it("raises the unauthorized event on 401, but not for the login or me calls", async () => {
    const seen = vi.fn()
    const off = on("unauthorized", seen)
    vi.stubGlobal("fetch", reply(401, { error: "x" }))
    await expect(api.logout()).rejects.toBeInstanceOf(ApiError)
    expect(seen).toHaveBeenCalledTimes(1)
    await expect(api.login("a", "b", "c")).rejects.toBeInstanceOf(ApiError)
    await expect(api.me()).rejects.toBeInstanceOf(ApiError)
    expect(seen).toHaveBeenCalledTimes(1)
    off()
  })

  it("raises the closed event on 503 and keeps Retry-After on 429", async () => {
    const closed = vi.fn()
    const off = on("closed", closed)
    vi.stubGlobal("fetch", reply(503, { error: "closed" }))
    await expect(api.me()).rejects.toMatchObject({ status: 503 })
    expect(closed).toHaveBeenCalled()
    off()

    vi.stubGlobal("fetch", reply(429, { error: "Too many attempts." }, { "Retry-After": "120" }))
    await expect(api.login("a", "b", "c")).rejects.toMatchObject({ status: 429, retryAfter: 120, message: "Too many attempts." })
  })

  it("reports a network failure as status 0", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")))
    await expect(api.me()).rejects.toMatchObject({ status: 0 })
  })
})

describe("read endpoints", () => {
  it("send GET without the write header and encode the host name", async () => {
    const calls: { url: string; init: RequestInit }[] = []
    vi.stubGlobal("fetch", async (url: string, init: RequestInit) => {
      calls.push({ url, init })
      return new Response("[]", { status: 200, headers: { "Content-Type": "application/json" } })
    })
    await api.hosts()
    await api.hostConfig("a b/../c")
    expect(calls[0].url).toBe("/api/v1/hosts")
    expect((calls[0].init.headers as Record<string, string>)["X-GoNix-Request"]).toBeUndefined()
    expect(calls[1].url).toBe("/api/v1/hosts/a%20b%2F..%2Fc/config")
    vi.unstubAllGlobals()
  })
})
