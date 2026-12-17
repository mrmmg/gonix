// Generated from api/openapi.yaml by scripts/gen-api-types.py. Do not edit.

export type ErrorBody = {
  error: string
  message?: string
}

export type Ok = {
  ok: boolean
}

export type Me = {
  username: string
  role: "admin" | "viewer"
  expires_at: string
  server_time: string
  seconds_left: number
  must_change_password: boolean
}

export type Redirect = {
  target: string
  code: number
  preserve_path: boolean
}

export type SSL = {
  certificate: string
  key: string
  http2: boolean
  http3: boolean
  force_https: boolean
}

export type Proxy = {
  upstream?: string
  group?: string
  websocket: boolean
  connect_timeout?: string
  read_timeout?: string
  send_timeout?: string
  max_body_size?: string
}

export type Location = {
  path: string
  custom?: string
  proxy?: Proxy
  access_list?: string
  ip_list?: string
  rate_limit?: string
}

export type Certbot = {
  name: string
  renewal_file: string
  authenticator?: string
  installer?: string
  notes?: string[]
}

export type Host = {
  name: string
  file: string
  aliases?: string[]
  managed: boolean
  enabled: boolean
  mode?: string
  root?: string
  redirect?: Redirect
  ssl?: SSL
  locations?: Location[]
  access_list?: string
  ip_list?: string
  satisfy_any?: boolean
  rate_limit?: string
  country_list?: string
  error_pages?: string
  presets?: string[]
  maintenance: boolean
  access_log: boolean
  error_log: boolean
  broken_symlink?: boolean
  adopted?: boolean
  adopt_error?: string
  certbot?: Certbot
}

export type HostConfig = {
  file: string
  content: string
}

export type Certificate = {
  name: string
  status: string
  not_after: string
  remaining: string
  names: string[]
  issuer: string
  key_type: string
  key_matches: boolean
  error?: string
  source: string
  path: string
}

export type AccessList = {
  name: string
  users: string[]
}

export type IPList = {
  name: string
  mode: string
  entries: string[]
  used_by: string[]
}

export type CountryList = {
  name: string
  mode: string
  countries: string[]
  used_by: string[]
}

export type Countries = {
  geoip_ready: boolean
  database?: string
  lists: CountryList[]
}

export type RateLimit = {
  Name: string
  Rate: number
  Per: string
  Burst: number
  NoDelay: boolean
  Conn: number
  description: string
  used_by: string[]
}

export type UpstreamGroup = {
  name: string
  method: string
  servers: string
  max_fails: number
  fail_timeout: string
  used_by: string[]
}

export type StreamProxy = {
  name: string
  protocol: string
  port: number
  backend: string
  ip_list?: string
  enabled: boolean
}

export type Streams = {
  ready: boolean
  setup?: string
  proxies: StreamProxy[]
}

export type ErrorPages = {
  name: string
  directory: string
  codes: number[]
  template?: string
}

export type RealIP = {
  enabled: boolean
  cloudflare: boolean
  header: string
  proxies: string[]
}

export type Finding = {
  severity: "error" | "warn" | "info"
  target: string
  message: string
}

export type Check = {
  findings: Finding[]
  nginx_ok: boolean
  nginx_test: string
}

export type Commit = {
  hash: string
  time: string
  message: string
}

export type History = {
  enabled: boolean
  commits: Commit[]
}

export type CommitDiff = {
  hash: string
  diff: string
}

export type Monitoring = {
  unit: string
  installed: boolean
  running: boolean
  state: string
  enabled_at_boot: boolean
  url: string
  settings: Record<string, unknown>
}

export type NginxStatus = {
  running: boolean
  enabled_at_boot: boolean
  version: string
  http3: boolean
}

export type Settings = {
  nginx: Record<string, unknown>
  certificates: Record<string, unknown>
  backup: Record<string, unknown>
  history: Record<string, unknown>
  update: Record<string, unknown>
}

export type HostLogs = {
  lines: string[]
}

export type WriteAnswer = {
  ok: boolean
  message?: string
  warnings?: string[]
  output?: string
  rolled_back?: boolean
  dry_run?: boolean
  changes?: PlannedChange[]
}

export type PlannedChange = {
  path?: string
  action: "create" | "modify" | "remove" | "note"
  note?: string
  diff?: string
  content?: string
}

export type WriteFailed = {
  error: string
  rolled_back?: boolean
}

/** Every GET route and the type of its answer. */
export interface Routes {
  "/auth/me": Me
  "/hosts": Host[]
  "/hosts/{name}": Host
  "/hosts/{name}/config": HostConfig
  "/hosts/{name}/logs": HostLogs
  "/certificates": Certificate[]
  "/access-lists": AccessList[]
  "/ip-lists": IPList[]
  "/country-lists": Countries
  "/rate-limits": RateLimit[]
  "/upstreams": UpstreamGroup[]
  "/streams": Streams
  "/error-pages": ErrorPages[]
  "/real-ip": RealIP
  "/check": Check
  "/history": History
  "/history/{hash}": CommitDiff
  "/monitoring": Monitoring
  "/nginx": NginxStatus
  "/settings": Settings
  "/logs/stream": string
}
