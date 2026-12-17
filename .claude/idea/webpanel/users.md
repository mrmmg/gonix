# User manager

Admin accounts for the web panel. Files are the source of truth, as everywhere in GoNix: no database.

## Storage

| File | Purpose | Mode |
|---|---|---|
| `/etc/gonix/web/users.yaml` | Accounts | `0600`, `root:root` |
| `/etc/gonix/web/secret.key` | Key that encrypts TOTP secrets | `0600`, `root:root` |
| `/etc/gonix/web/` | Directory | `0700` |

- Human-readable YAML, like the rest of GoNix.
- Written **atomically**: temp file, `fsync`, rename. A crash cannot leave a half-written file.
- A backup is taken before every change (the usual pipeline), but the backup copy is stored under the same `0700` directory.
- **Excluded** from `history.git`, from `gonix export`, and from support bundles. Otherwise hashes and secrets would
  land in git history and in archives that people send around.
- The running panel opens `users.yaml` **read-only**. Only the root CLI/TUI writes it, so a compromised web session
  cannot create or promote an admin.

## Roles

Two roles, nothing else.

| Role | Can |
|---|---|
| `admin` | Read and write everything the panel offers |
| `viewer` | Read only. No write endpoint is reachable |

No groups, no per-feature permissions. Roles are enforced by the server on every endpoint.

## Data model

| Field | Type | Purpose |
|---|---|---|
| `username` | string | Unique, lowercase, `[a-z0-9._-]`, 3 to 32 chars. Login name and audit name |
| `role` | `admin` \| `viewer` | See above |
| `enabled` | bool | Disable without deleting. A disabled user cannot log in and loses the live session |
| `password_hash` | string | argon2id PHC string (salt and parameters included). Never plaintext |
| `totp_secret` | string | Per-admin secret, stored encrypted: `enc:v1:<nonce+ciphertext>` |
| `totp_last_step` | int | Last accepted 30 s step; blocks code replay |
| `recovery_codes` | list of hashes | About 10 single-use codes. A used code is removed |
| `must_change_password` | bool | Set after a reset by the CLI |
| `password_changed_at` | time | Audit and optional expiry |
| `created_at` | time | |
| `last_login_at`, `last_login_ip` | time, string | Shown in the CLI and audit log |

Not stored in the file: failed-attempt counters, lockout timers, sessions. These are memory only.

### Encryption of the TOTP secret

TOTP needs the server to know the secret, so it cannot be hashed. It is encrypted with **AES-256-GCM** using the key in
`secret.key` (32 random bytes, created by `gonix web enable`). This protects against a partial leak, for example
a backup that copies `users.yaml` but not the key. It does not protect against root, which already owns the panel.
If `secret.key` is lost, TOTP secrets are unreadable and each admin needs `reset-2fa` from the CLI.

### Example

```yaml
users:
  - username: mehdi
    role: admin
    enabled: true
    password_hash: "$argon2id$v=19$m=65536,t=3,p=2$..."
    totp_secret: "enc:v1:..."
    totp_last_step: 59384712
    recovery_codes: ["$argon2id$...", "$argon2id$..."]
    must_change_password: false
    password_changed_at: 2026-12-17T10:00:00Z
    created_at: 2026-12-17T10:00:00Z
    last_login_at: 2026-12-17T12:30:00Z
    last_login_ip: 192.168.1.20
```

## Commands (CLI, run as root)

All support `--json`. Passwords are read from a prompt or stdin, never from an argument (they would leak into the shell history).

| Command | What it does |
|---|---|
| `gonix web user add <name> --role admin\|viewer` | Creates the user, asks for a password, prints the TOTP QR in the terminal, the otpauth URI and the recovery codes **once** |
| `gonix web user list` | Name, role, enabled, last login, 2FA state |
| `gonix web user show <name>` | Same fields without any secret |
| `gonix web user remove <name>` | Deletes the user and ends their session. Refuses to remove the last enabled admin |
| `gonix web user disable <name>` / `enable <name>` | Toggle `enabled` |
| `gonix web user role <name> admin\|viewer` | Change role. Refuses to demote the last enabled admin |
| `gonix web user reset-password <name>` | New password prompt, sets `must_change_password`, ends their session |
| `gonix web user reset-2fa <name>` | New TOTP secret and new recovery codes, shown once, ends their session |
| `gonix web user recovery <name>` | Regenerates recovery codes, shown once |

Rules:
- At least **one enabled admin** must always exist while the panel is enabled.
- Each change is written through backup, atomic write, and an audit entry (who ran it as a Linux user, what changed, never the secrets).
- Changing a user takes effect immediately for live sessions (disabled, removed or demoted users are cut off).

## TUI

A **Web panel** screen with a **Users** tab: list, add (wizard with the QR screen), role, disable, reset password, reset 2FA, remove.
It calls the same `internal/webauth` functions as the CLI.

## Self-service in the panel

The only account actions an admin or viewer can do from the web are for **their own account**:
change their password (needs the current password and a TOTP code) and log out.
Nothing else about accounts is reachable from the web.

## Package layout (planned)

- `internal/webauth` : users file, password hashing, TOTP, recovery codes, key handling, validation. No HTTP in here.
- `internal/webpanel` : HTTP server, sessions, middleware, handlers, embedded assets.
- `internal/cli/web.go` : the `gonix web ...` commands.
- `internal/tui/web_screen.go` : the Web panel screen.
