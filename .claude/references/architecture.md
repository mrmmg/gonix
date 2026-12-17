# Architecture in one page

**Idea 1: files are the source of truth.** A host is a normal file:

```text
/etc/nginx/sites-available/example.com   # always present
/etc/nginx/sites-enabled/example.com     # symlink, only while enabled
```

Disabling removes only the symlink. Files are named after the domain.

**Idea 2: managed vs. unmanaged.** Generated files start with `# Managed by GoNix.`; those are editable
and re-rendered from templates. Hand-written files are `[unmanaged]` and read-only. `gonix adopt` adds
`# Adopted by GoNix.` and then edits only the directives a change touches.

**Idea 3: safety pipeline.** backup, write, `nginx -t`, reload only if the test passes, otherwise restore
and log. Every successful change is also a Git commit kept outside `/etc/nginx` (History).

## Surfaces over one service layer

```text
TUI (internal/tui)  ─┐
CLI (internal/cli)  ─┼─> feature packages (internal/hosts, certificates, ...) ─> nginx files
MCP server          ─┘
```

Feature packages own the logic. UIs only collect input and render results. Keep it that way: it is what
makes a web panel cheap later.

## Other facts

- Certificates live in `/etc/nginx/certs/<domain>/{fullchain,privkey}.pem`; Let's Encrypt's are read from `/etc/letsencrypt`.
- Config: `/etc/gonix/gonix.yaml`. Audit log records time, Linux user, action, target, result.
- Several Nginx installs: `--instance`. A throwaway Nginx for testing: **Lab**.
- No daemon today, except the optional `gonix exporter` systemd service.
