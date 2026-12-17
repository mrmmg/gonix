export function when(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

export type Kind = "ok" | "warn" | "bad" | "info" | "neutral"

export function certKind(status: string): Kind {
  return status === "valid" ? "ok" : status === "expiring_soon" ? "warn" : "bad"
}

export function certLabel(status: string): string {
  return { valid: "Valid", expiring_soon: "Expires soon", expired: "Expired", invalid: "Invalid" }[status] ?? status
}
