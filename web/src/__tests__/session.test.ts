import { createPinia, setActivePinia } from "pinia"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import * as client from "@/api/client"
import { formatLeft, useSession } from "@/stores/session"

const me = (seconds_left: number, role: "admin" | "viewer" = "admin"): client.Me => ({
  username: "alice", role, expires_at: "", server_time: "", seconds_left, must_change_password: false, two_factor: false,
})

describe("formatLeft", () => {
  it("shows minutes and zero padded seconds", () => {
    expect(formatLeft(900)).toBe("15:00")
    expect(formatLeft(59)).toBe("0:59")
    expect(formatLeft(61)).toBe("1:01")
    expect(formatLeft(0)).toBe("0:00")
  })
})

describe("session store", () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it("counts down from what the server said and warns at 60 seconds", async () => {
    vi.spyOn(client.api, "me").mockResolvedValue(me(62))
    const s = useSession()
    await s.load()
    expect(s.secondsLeft).toBe(62)
    expect(s.expiring).toBe(false)
    vi.advanceTimersByTime(2000)
    expect(s.secondsLeft).toBe(60)
    expect(s.expiring).toBe(true)
  })

  it("forgets the user and marks the session expired at zero", async () => {
    vi.spyOn(client.api, "me").mockResolvedValue(me(2))
    const s = useSession()
    await s.load()
    vi.advanceTimersByTime(2500)
    expect(s.me).toBeNull()
    expect(s.expired).toBe(true)
    expect(s.expiring).toBe(false)
  })

  it("a 401 on load leaves no user and is not an expiry", async () => {
    vi.spyOn(client.api, "me").mockRejectedValue(new client.ApiError(401, "not logged in"))
    const s = useSession()
    await s.load()
    expect(s.me).toBeNull()
    expect(s.expired).toBe(false)
    expect(s.closed).toBe(false)
    expect(s.loaded).toBe(true)
  })

  it("a 503 on load means the panel is closed", async () => {
    vi.spyOn(client.api, "me").mockRejectedValue(new client.ApiError(503, "closed"))
    const s = useSession()
    await s.load()
    expect(s.closed).toBe(true)
  })

  it("knows the role", async () => {
    vi.spyOn(client.api, "me").mockResolvedValue(me(100, "viewer"))
    const s = useSession()
    await s.load()
    expect(s.isAdmin).toBe(false)
  })

  it("logout clears the user even when the request fails", async () => {
    vi.spyOn(client.api, "me").mockResolvedValue(me(100))
    vi.spyOn(client.api, "logout").mockRejectedValue(new client.ApiError(0, "offline"))
    const s = useSession()
    await s.load()
    await expect(s.logout()).rejects.toBeInstanceOf(client.ApiError)
    expect(s.me).toBeNull()
  })
})
