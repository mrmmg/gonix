// What each list screen can create, change and delete: one table, so the
// forms, the paths and the hints live in one place. Paths and fields match
// api/openapi.yaml.
import { api } from "@/api/client"

export interface FieldDef {
  key: string
  label: string
  kind?: "text" | "number" | "password" | "choice" | "bool" | "lines"
  options?: string[]
  /** A choice whose options are names read from the API when the form opens; the first option is "" (none). */
  optionsFrom?: () => Promise<string[]>
  /** Label of the "" option of an optionsFrom choice. */
  noneLabel?: string
  hint?: string
  required?: boolean
  /** Only when creating (a name cannot change). */
  createOnly?: boolean
  default?: string | number | boolean
}

export interface ResourceDef {
  /** API collection path, e.g. "/rate-limits". */
  path: string
  noun: string
  /** The field of a row that names it. */
  nameKey: string
  fields: FieldDef[]
  /** Build the request body from the form values. */
  body: (v: Record<string, string | number | boolean>) => Record<string, unknown>
  /** Fill the form from a row when editing. */
  fromRow?: (row: Record<string, unknown>) => Record<string, string | number | boolean>
}

const lines = (v: unknown) => String(v ?? "").split(/[\s,]+/).filter(Boolean)

export const resources: Record<string, ResourceDef> = {
  "access-lists": {
    path: "/access-lists", noun: "access list", nameKey: "name",
    fields: [{ key: "name", label: "Name", required: true, createOnly: true }],
    body: (v) => ({ name: v.name }),
  },
  "ip-lists": {
    path: "/ip-lists", noun: "IP list", nameKey: "name",
    fields: [
      { key: "name", label: "Name", required: true, createOnly: true },
      { key: "mode", label: "Mode", kind: "choice", options: ["allowlist", "blocklist"], default: "allowlist", hint: "An allowlist lets only these addresses in; a blocklist keeps them out." },
      { key: "entries", label: "Addresses", kind: "lines", required: true, hint: "One per line or separated by commas, e.g. 10.0.0.0/8" },
    ],
    body: (v) => ({ name: v.name, mode: v.mode, entries: lines(v.entries) }),
    fromRow: (r) => ({ name: String(r.name), mode: String(r.mode), entries: (r.entries as string[]).join("\n") }),
  },
  "country-lists": {
    path: "/country-lists", noun: "country list", nameKey: "name",
    fields: [
      { key: "name", label: "Name", required: true, createOnly: true },
      { key: "mode", label: "Mode", kind: "choice", options: ["allowlist", "blocklist"], default: "blocklist" },
      { key: "countries", label: "Countries", kind: "lines", required: true, hint: "Two-letter codes, e.g. DE US" },
    ],
    body: (v) => ({ name: v.name, mode: v.mode, countries: lines(v.countries).map((c) => c.toUpperCase()) }),
    fromRow: (r) => ({ name: String(r.name), mode: String(r.mode), countries: (r.countries as string[]).join(" ") }),
  },
  "rate-limits": {
    path: "/rate-limits", noun: "rate limit", nameKey: "Name",
    fields: [
      { key: "name", label: "Name", required: true, createOnly: true },
      { key: "rate", label: "Requests", kind: "number", default: 10, required: true },
      { key: "per", label: "Per", kind: "choice", options: ["s", "m"], default: "s", hint: "s is per second, m is per minute" },
      { key: "burst", label: "Burst", kind: "number", default: 0, hint: "Extra requests allowed in a spike" },
      { key: "no_delay", label: "Serve the burst at once", kind: "bool", default: false },
      { key: "conn", label: "Connections per client", kind: "number", default: 0, hint: "0 means no limit" },
    ],
    body: (v) => ({ name: v.name, rate: Number(v.rate), per: v.per, burst: Number(v.burst), no_delay: !!v.no_delay, conn: Number(v.conn) }),
    fromRow: (r) => ({ name: String(r.Name), rate: Number(r.Rate), per: String(r.Per), burst: Number(r.Burst), no_delay: !!r.NoDelay, conn: Number(r.Conn) }),
  },
  upstreams: {
    path: "/upstreams", noun: "upstream group", nameKey: "name",
    fields: [
      { key: "name", label: "Name", required: true, createOnly: true },
      { key: "method", label: "Method", kind: "choice", options: ["round_robin", "least_conn", "ip_hash"], default: "round_robin" },
      { key: "servers", label: "Servers", kind: "lines", required: true, hint: "host:port, with weight=2 or backup if needed. Separate with commas." },
      { key: "max_fails", label: "Failures before skipping", kind: "number", default: 3 },
      { key: "fail_timeout", label: "Skip for", default: "10s" },
    ],
    body: (v) => ({ name: v.name, method: v.method, servers: String(v.servers).split("\n").join(", "), max_fails: Number(v.max_fails), fail_timeout: v.fail_timeout }),
    fromRow: (r) => ({ name: String(r.name), method: String(r.method), servers: String(r.servers), max_fails: Number(r.max_fails), fail_timeout: String(r.fail_timeout) }),
  },
  streams: {
    path: "/streams", noun: "stream proxy", nameKey: "name",
    fields: [
      { key: "name", label: "Name", required: true, createOnly: true },
      { key: "port", label: "Listen port", kind: "number", required: true },
      { key: "protocol", label: "Protocol", kind: "choice", options: ["tcp", "udp"], default: "tcp" },
      { key: "backend", label: "Backend", required: true, hint: "host:port" },
      { key: "ip_list", label: "IP list", kind: "choice", optionsFrom: async () => (await api.ipLists()).map((l) => l.name), noneLabel: "None (anyone may connect)" },
    ],
    body: (v) => ({ name: v.name, port: Number(v.port), udp: v.protocol === "udp", backend: v.backend, ip_list: v.ip_list || "" }),
    fromRow: (r) => ({ name: String(r.name), port: Number(r.port), protocol: String(r.protocol), backend: String(r.backend), ip_list: String(r.ip_list ?? "") }),
  },
  "error-pages": {
    path: "/error-pages", noun: "error pages set", nameKey: "name",
    fields: [
      { key: "name", label: "Name", required: true, createOnly: true },
      { key: "directory", label: "Folder with the pages", required: true },
      { key: "codes", label: "Codes", required: true, hint: "e.g. 404 502 503" },
      { key: "template", label: "One template for every code", hint: "Optional file name inside the folder" },
    ],
    body: (v) => ({ name: v.name, directory: v.directory, codes: v.codes, template: v.template || "" }),
    fromRow: (r) => ({ name: String(r.name), directory: String(r.directory), codes: (r.codes as number[]).join(" "), template: String(r.template ?? "") }),
  },
}
