// The one place that talks to /api/v1. It adds the headers the server
// requires on every write, and turns 401 and 403 into events the UI reacts to.

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public retryAfter = 0,
    /** The server undid the change (nginx -t said no). */
    public rolledBack = false,
    /** Sign-in: the password was right, now a code from the authenticator app is needed. */
    public codeRequired = false,
  ) {
    super(message)
  }
}

type Listener = () => void
const listeners: Record<"unauthorized" | "closed", Set<Listener>> = { unauthorized: new Set(), closed: new Set() }

/** Run fn when the server says the session is over (401) or the panel closed (503). */
export function on(event: "unauthorized" | "closed", fn: Listener): () => void {
  listeners[event].add(fn)
  return () => listeners[event].delete(fn)
}

export interface Me {
  username: string
  role: "admin" | "viewer"
  expires_at: string
  server_time: string
  seconds_left: number
  must_change_password: boolean
  /** The account signs in with a code from an authenticator app. */
  two_factor: boolean
}

async function request<T>(method: string, path: string, body?: unknown, opts: { quiet401?: boolean; file?: Blob } = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" }
  if (method !== "GET") headers["X-GoNix-Request"] = "1"
  if (opts.file) headers["Content-Type"] = "application/gzip"
  else if (body !== undefined) headers["Content-Type"] = "application/json"
  let res: Response
  try {
    res = await fetch("/api/v1" + path, { method, headers, body: opts.file ?? (body === undefined ? undefined : JSON.stringify(body)), credentials: "same-origin", cache: "no-store" })
  } catch {
    throw new ApiError(0, "Cannot reach the panel.")
  }
  if (res.ok) return (res.status === 204 ? undefined : await res.json()) as T
  let message = res.statusText
  let rolledBack = false
  let codeRequired = false
  try {
    const data = await res.json()
    message = data.message || data.error || message
    rolledBack = data.rolled_back === true
    codeRequired = data.code_required === true
  } catch {
    /* not JSON */
  }
  if (res.status === 401 && !opts.quiet401) listeners.unauthorized.forEach((f) => f())
  if (res.status === 503) listeners.closed.forEach((f) => f())
  throw new ApiError(res.status, message, Number(res.headers.get("Retry-After") || 0), rolledBack, codeRequired)
}

import type * as T from "@/api/schema"

export type Method = "POST" | "PUT" | "PATCH" | "DELETE"

/**
 * Change something. With dryRun the server only says what it would do (the
 * answer has `changes`) and writes nothing; the same call without it applies.
 */
export function write(method: Method, path: string, body?: unknown, dryRun = false): Promise<T.WriteAnswer> {
  return request<T.WriteAnswer>(method, path + (dryRun ? "?dry_run=1" : ""), body === undefined ? undefined : body)
}

/** Upload an export file. Like write(), dryRun only reports what would be written. */
export function upload(path: string, file: Blob, o: { dryRun?: boolean; overwrite?: boolean } = {}): Promise<T.WriteAnswer> {
  const q = [o.dryRun ? "dry_run=1" : "", o.overwrite ? "overwrite=1" : ""].filter(Boolean).join("&")
  return request<T.WriteAnswer>("POST", path + (q ? "?" + q : ""), undefined, { file })
}

export const api = {
  hosts: () => request<T.Host[]>("GET", "/hosts"),
  host: (name: string) => request<T.Host>("GET", "/hosts/" + encodeURIComponent(name)),
  hostConfig: (name: string) => request<T.HostConfig>("GET", "/hosts/" + encodeURIComponent(name) + "/config"),
  hostLogs: (name: string, kind: "access" | "error", lines = 200) =>
    request<T.HostLogs>("GET", `/hosts/${encodeURIComponent(name)}/logs?kind=${kind}&lines=${lines}`),
  certificates: () => request<T.Certificate[]>("GET", "/certificates"),
  accessLists: () => request<T.AccessList[]>("GET", "/access-lists"),
  ipLists: () => request<T.IPList[]>("GET", "/ip-lists"),
  countryLists: () => request<T.Countries>("GET", "/country-lists"),
  realIp: () => request<T.RealIP>("GET", "/real-ip"),
  rateLimits: () => request<T.RateLimit[]>("GET", "/rate-limits"),
  upstreams: () => request<T.UpstreamGroup[]>("GET", "/upstreams"),
  streams: () => request<T.Streams>("GET", "/streams"),
  errorPages: () => request<T.ErrorPages[]>("GET", "/error-pages"),
  check: () => request<T.Check>("GET", "/check"),
  history: () => request<T.History>("GET", "/history"),
  commit: (hash: string) => request<T.CommitDiff>("GET", "/history/" + encodeURIComponent(hash)),
  monitoring: () => request<T.Monitoring>("GET", "/monitoring"),
  metricsPreview: () => request<{ text: string }>("GET", "/monitoring/metrics"),
  nginx: () => request<T.NginxStatus>("GET", "/nginx"),
  settings: () => request<T.Settings>("GET", "/settings"),
  updates: (refresh = false) => request<T.UpdateInfo>("GET", "/updates" + (refresh ? "?refresh=1" : "")),
  panel: () => request<T.PanelStatus>("GET", "/panel"),
  accounts: () => request<T.Account[]>("GET", "/accounts"),
  lab: () => request<T.Lab>("GET", "/lab"),

  me: () => request<Me>("GET", "/auth/me", undefined, { quiet401: true }),
  /** Without a code first; a 401 with codeRequired means ask for one and call again. */
  login: (username: string, password: string, code = "") =>
    request<Me>("POST", "/auth/login", code ? { username, password, code } : { username, password }, { quiet401: true }),
  logout: () => request<{ ok: true }>("POST", "/auth/logout"),
  /** code is needed only when the account has two-factor on. */
  changePassword: (current_password: string, code: string, new_password: string) =>
    request<{ ok: true }>("POST", "/auth/password", code ? { current_password, code, new_password } : { current_password, new_password }, { quiet401: true }),
}
