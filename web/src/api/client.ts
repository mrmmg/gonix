// The one place that talks to /api/v1. It adds the headers the server
// requires on every write, and turns 401 and 403 into events the UI reacts to.

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public retryAfter = 0,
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
}

async function request<T>(method: string, path: string, body?: unknown, opts: { quiet401?: boolean } = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" }
  if (method !== "GET") headers["X-GoNix-Request"] = "1"
  if (body !== undefined) headers["Content-Type"] = "application/json"
  let res: Response
  try {
    res = await fetch("/api/v1" + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body), credentials: "same-origin", cache: "no-store" })
  } catch {
    throw new ApiError(0, "Cannot reach the panel.")
  }
  if (res.ok) return (res.status === 204 ? undefined : await res.json()) as T
  let message = res.statusText
  try {
    const data = await res.json()
    message = data.message || data.error || message
  } catch {
    /* not JSON */
  }
  if (res.status === 401 && !opts.quiet401) listeners.unauthorized.forEach((f) => f())
  if (res.status === 503) listeners.closed.forEach((f) => f())
  throw new ApiError(res.status, message, Number(res.headers.get("Retry-After") || 0))
}

export const api = {
  me: () => request<Me>("GET", "/auth/me", undefined, { quiet401: true }),
  login: (username: string, password: string, code: string) => request<Me>("POST", "/auth/login", { username, password, code }, { quiet401: true }),
  logout: () => request<{ ok: true }>("POST", "/auth/logout"),
  changePassword: (current_password: string, code: string, new_password: string) =>
    request<{ ok: true }>("POST", "/auth/password", { current_password, code, new_password }, { quiet401: true }),
}
