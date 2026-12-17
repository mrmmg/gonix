import { describe, expect, it } from "vitest"

import { certKind, certLabel, when } from "@/lib/format"

describe("format", () => {
  it("maps a certificate status to a badge kind and a label", () => {
    expect(certKind("valid")).toBe("ok")
    expect(certKind("expiring_soon")).toBe("warn")
    expect(certKind("expired")).toBe("bad")
    expect(certKind("invalid")).toBe("bad")
    expect(certLabel("expiring_soon")).toBe("Expires soon")
    expect(certLabel("something-new")).toBe("something-new")
  })

  it("shows a date it can read and leaves one it cannot", () => {
    expect(when("not a date")).toBe("not a date")
    expect(when("2026-01-02T03:04:05Z")).not.toBe("2026-01-02T03:04:05Z")
  })
})
