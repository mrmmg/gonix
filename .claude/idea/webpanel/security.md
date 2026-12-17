# Web panel security

The panel can change the Nginx config of a root-run tool, so it is treated as a high-risk surface.
Rule of thumb: **closed by default, reachable only from where you allow, short sessions, strong login.**

## 1. Process and privilege

- The panel runs **inside the root `gonix` process** (`gonix web serve`). Handlers call the Go service layer
  directly. There is no second process and no IPC for v1.
- Why not a Docker-style socket between a CLI and a daemon: Docker needs it because its CLI and daemon are
  separate programs. Ours are the same program. Docker's socket is also root-equivalent for its group; we do not copy that.
- Handlers expose **typed operations only**. Never a raw shell command, never an arbitrary file path,
  never a raw Nginx snippet outside the existing validated features.
- Later option: split into an unprivileged web process and a root service over a Unix socket with `SO_PEERCRED`.
  Keep the service-layer boundaries clean so this stays possible. Not needed in v1.

## 2. Network exposure

| Rule | Detail |
|---|---|
| Disabled by default | `web.enabled: false`. Nothing listens until an admin enables it |
| Default transport | Unix socket `/run/gonix/web.sock` (mode `0600`, root). Nginx uses `proxy_pass http://unix:/run/gonix/web.sock` |
| Optional TCP | Only `127.0.0.0/8`, `::1`, `10/8`, `172.16/12`, `192.168/16`, `fc00::/7` |
| Forbidden | `0.0.0.0`, `::`, and any public address. **Startup fails**; this is a hard check, not a warning |
| TLS | Always HTTPS at nginx. HSTS on. The panel also refuses requests that did not come through its proxy |
| Client allowlist | A configurable CIDR list checked after nginx. `X-Forwarded-For` is trusted only from the proxy peer |
| Host header | Requests whose `Host` is not the configured panel name are rejected (stops DNS rebinding) |
| Panel vhost | GoNix generates it (TLS, allow/deny). It is marked protected: the web panel cannot delete or disable it, only the CLI can |
| Lockout fallback | The panel is served by the nginx it manages. The rollback pipeline prevents most self-lockouts. The root socket and `gonix web open` from SSH are the fallback |

## 3. Authentication

Login = **username + password + TOTP code**. Accounts and the data model are in `users.md`.

- Passwords: argon2id, per-user salt. Plaintext is never stored or logged.
- TOTP: RFC 6238, 30 s step, 6 digits. The server remembers the last accepted step per user, so a code cannot be replayed.
- Recovery codes: about 10 per admin, single use, stored hashed.
- Rate limiting per IP **and** per username; lockout with growing delay after repeated failures. Counters are in memory.
- Errors never say whether the username, password or code was wrong.
- No sign-up and no first-run web form. The first admin is made from the root CLI (`gonix web user add`).
- `must_change_password` forces a new password at the next login after a reset.

## 4. Sessions

| Property | Value |
|---|---|
| Token | 256 bits from `crypto/rand`, sent in a cookie. The server stores only a hash |
| Cookie | `__Host-gonix_session`; `HttpOnly`, `Secure`, `SameSite=Strict`, `Path=/` |
| Lifetime | Default **15 min**, configurable. **Hard maximum 60 min enforced in code**: a larger value fails config validation, it is not silently clamped |
| One session per user | If a session is live for that user, a new login is **rejected** (decision 23, still open). A second browser has no cookie, so this also covers two browsers on one device |
| Binding | Tied to the client IP and a hash of the User-Agent. A change kills the session |
| Storage | Memory only. Restart or window close ends all sessions |
| End of session | Logout button, expiry, window close, `gonix web sessions kill <user>`, user disabled or removed |
| Warning | The UI shows a countdown and warns 60 s before expiry. There is no silent refresh, so the admin logs in again |

Why reject and not kick: with kick, an attacker holding a stolen password and TOTP code could evict the real
admin and take over. With reject, the cost is that a closed tab keeps the account busy until expiry.
That is limited by the explicit logout and the CLI `sessions kill`.

## 5. Request hardening

- **CSRF:** `SameSite=Strict` plus an `Origin` check plus a required custom header on every non-GET request.
- **WebSocket/SSE:** the `Origin` is checked; the stream needs the session cookie.
- **CSP:** `default-src 'self'`, no inline scripts, no remote origins, `frame-ancestors 'none'`.
- Other headers: `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store` on API responses.
- Request size limits and timeouts on every handler.
- Responses never contain password hashes, TOTP secrets, recovery codes or the encryption key.
- Static files come from the embedded filesystem only; there is no path that reads from disk by user input.

## 6. Roles

| Role | Can |
|---|---|
| `admin` | Everything the panel offers, including writes |
| `viewer` | Read-only: lists, details, logs, config views, history. No write endpoint |

The role is checked **on the server** for every endpoint. The UI hides write buttons for viewers, but that is only cosmetic.

## 7. Audit

Every login, failed login, logout, lockout, expiry and write action goes to the audit log
(`/var/log/gonix/audit.log`) with the **panel username**, role, client IP and the operation.
This is on top of the existing Linux-user field. Failed logins never log the password or code.

## 8. Threats and answers

| Threat | Answer |
|---|---|
| Internet scanning finds the panel | Disabled by default; no TCP by default; private-only addresses; nginx allow/deny |
| Password stolen or guessed | TOTP as a second factor; rate limit and lockout |
| Password and TOTP stolen | Reject-second-login stops takeover while the admin is in; short session; IP+UA binding; audit trail |
| Stolen session cookie | Short life, IP+UA binding, `HttpOnly`, `Secure`, one session per user |
| CSRF / cross-site calls | `SameSite=Strict`, Origin check, custom header |
| XSS | Strict CSP, no inline scripts, Vue escaping |
| DNS rebinding | Host header allowlist |
| Compromised web session creates a backdoor admin | Account changes exist only in the root CLI/TUI |
| Backup or support bundle leaks secrets | `users.yaml` and `secret.key` are excluded from backups, `history.git` and `gonix export`; TOTP secrets are also encrypted |
| Panel change locks out the admin | Safety pipeline rolls back; protected panel vhost; CLI fallback |
