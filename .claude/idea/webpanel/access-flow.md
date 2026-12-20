# Access flow: window, token, session

How an admin turns the panel on, gets in, works, and shuts it again.
Two separate timers exist and they must not be confused.

| Timer | Meaning | Default | Range |
|---|---|---|---|
| **Window** | How long the panel accepts logins at all | 15 min | 1 to 60 min |
| **Session** | How long one logged-in admin stays in | 15 min | 1 to 60 min, **hard cap 60** |

A session can never outlive its window. When the window closes, the server stops, and every session ends with it.
Both limits live in `gonix.yaml` under `web:`; values above 60 minutes fail validation.

## States of the panel

```
 disabled ──(gonix web enable)──> enabled/closed ──(gonix web open)──> open ──(timeout or `web close`)──> closed
    ▲                                  │                                   │
    └────────(gonix web disable)───────┴───────────────────────────────────┘
```

| State | Listening? | What it means |
|---|---|---|
| `disabled` | No | The default. Nothing is created, no vhost, no socket |
| `enabled` (closed) | No | Configured: vhost exists, accounts exist. The panel is off until opened |
| `open` | Yes | Accepts logins until the window ends |

An always-on mode is an explicit opt-in: `web.always_on: true` (systemd unit). Then the window does not apply,
but the session limits and everything in `security.md` still do.

## Step by step

### 1. Enable (once)

```bash
sudo gonix web enable                 # creates /etc/gonix/web/, the nginx vhost (through the safety pipeline), the socket path
sudo gonix web user add mehdi --role admin   # prints the TOTP QR and recovery codes once
```

`enable` asks for: panel hostname, listen address (default Unix socket), client CIDR allowlist, TLS source.
It refuses to continue if no admin exists, so the panel is never open with nobody able to log in.

### 2. Open a window

```bash
sudo gonix web open --for 15m
```

Output (example):

```
Panel is open until 14:45 (15 minutes).
URL:  https://gonix.example.lan/
Close early with: gonix web close
```

- `gonix web open` starts `gonix web serve` (or tells the running one to accept logins) and prints the URL and end time.
- The TUI has the same action on the **Web panel** screen: Open / Close / status / sessions / users.
- The window length defaults to `web.window` and can be changed per call with `--for`. Over 60 minutes is rejected.
- Extending: running `gonix web open --for 15m` again while open resets the end time from now, still capped at 60 minutes from now.

### 3. Optional: single-use open token (decision 24, open)

If `web.require_open_token: true`, `gonix web open` also prints a one-time link:

```
https://gonix.example.lan/?open=Xk3...      (valid once, for the first 5 minutes of the window)
```

The login form is only served to a browser that presents this token. The token is 256 bits, stored hashed in memory,
and burned on first use. It adds "must have a root shell" as a factor on top of password and TOTP.
Off by default because it makes every login need terminal access.

### 4. Log in

1. Browser opens the URL. If the window is closed, no server is running behind nginx, so the browser gets a gateway error and nothing else.
2. Admin enters username, password, then the TOTP code (or a recovery code).
3. If that user already has a live session: login is rejected with "Session already active" (decision 23).
4. On success the server sets the session cookie. The UI shows the remaining time in the top bar.

### 5. Work

- The top bar shows `session mm:ss` and a **Log out** button. At 60 s left a banner warns the admin.
- When the session ends, API calls return 401 and the UI goes to the login page. Unsaved forms are lost; there is no silent refresh.
- `viewer` accounts see the same screens without write buttons.
- Every write is audited with the panel username.

### 6. Close

| How | Effect |
|---|---|
| Admin clicks Log out | Only that session ends. The window stays open |
| Window timeout | Server stops accepting connections, all sessions end |
| `sudo gonix web close` | Same as timeout, immediately |
| `sudo gonix web disable` | Closes, removes the vhost (through the safety pipeline), keeps the accounts file |

## Management commands

```bash
gonix web status               # state, window end, listening address, live sessions (user, ip, expires)
gonix web sessions             # list live sessions
gonix web sessions kill <user> # end one session now
gonix web open --for 30m
gonix web close
gonix web enable | disable
gonix web user ...             # see users.md
```

All of them run as root and talk to the running panel over the root-only control socket `/run/gonix/web-ctl.sock`
(mode `0600`). They work even when nginx or the panel vhost is broken.

## Configuration (`gonix.yaml`)

```yaml
web:
  enabled: false            # default
  always_on: false          # opt-in: skip the window, run as a service
  window: 15m               # 1m..60m
  session: 15m              # 1m..60m, hard cap 60m
  listen: unix:/run/gonix/web.sock     # or 127.0.0.1:7777 / 192.168.1.5:7777
  hostname: gonix.example.lan
  allow: [192.168.0.0/16]   # client CIDRs
  require_open_token: false
```

Validation fails (the command exits, nothing is applied) when `window` or `session` is over 60m,
when `listen` is a public address, `0.0.0.0` or `::`, or when `enabled` is true with no admin account.
