# Frontend design system

The visual system (colours, type, layout, 48 screens, icon table) is already defined in
`../../references/web-design.md` (Version 1: light sidebar, indigo, tables). This file does not repeat it.
It covers how that system is **implemented** in Vue/Tailwind/PrimeVue, and the **new screens** the security design adds.

## Tokens in code

Tokens from `web-design.md` become CSS variables in Tailwind v4 `@theme` (`web/src/styles/theme.css`), so the same names work
in utility classes (`bg-accent`, `text-muted`, `border-border`).

```css
@theme {
  --color-accent: #4F46E5;
  --color-accent-dark: #4338CA;
  --color-accent-soft: #EEF2FF;
  --color-text: #111827;
  --color-text-body: #374151;
  --color-muted: #6B7280;
  --color-faint: #9CA3AF;
  --color-border: #E5E7EB;
  --color-border-input: #D1D5DB;
  --color-divider: #F0F1F4;
  --color-page: #F7F8FA;
  --color-surface: #FFFFFF;
  --color-surface-alt: #FAFAFB;
  --color-code-bg: #111827;
  --color-ok-bg: #DCFCE7;   --color-ok: #166534;   --color-ok-border: #86EFAC;
  --color-warn-bg: #FEF3C7; --color-warn: #92400E; --color-warn-border: #FCD34D;
  --color-bad-bg: #FEE2E2;  --color-bad: #991B1B;  --color-bad-border: #FCA5A5;
  --color-info-bg: #DBEAFE; --color-info: #1E40AF; --color-info-border: #93C5FD;
  --color-danger: #DC2626;
  --radius-input: 8px; --radius-card: 12px; --radius-modal: 16px;
  --font-sans: "Inter", system-ui, sans-serif;
  --font-mono: ui-monospace, "DejaVu Sans Mono", monospace;
}
```

Rules:
- Status colours are used for meaning only (ok / warn / bad / info), never as decoration.
- Dark mode, mobile layout and the other states in the "Not designed yet" list stay out of scope for v1.
  Build with tokens only (no hard-coded hex in components), so dark mode can be added later by redefining the variables.
- Font: Inter bundled locally (no Google Fonts request; the panel's CSP allows only `'self'`).

## PrimeVue

- Use PrimeVue in **unstyled/pass-through mode or a custom preset** so it takes our tokens, not a stock theme.
  Final choice is made when the first components are built; the requirement is that no PrimeVue default colour is visible.
- Import each component where it is used. No global registration, no auto-import plugin.
- Wrap PrimeVue pieces in our own generic components (`Button`, `Field`, `Select`, `Modal`, `Table`) so the rest of the app
  never imports PrimeVue directly. Replacing a component later is then a one-file change.
- Components are **generic with slots** (title, actions, footer), not components with baked-in buttons.

## Components

The set in `web-design.md` ("Components (as built)") is the target list: Button (primary, secondary, danger, danger-outline, ghost),
IconButton, Badge, Toggle, Checkbox, Radio, Field, Select, Search, Segmented control, Tabs, Card, Callout, Stat tile,
Table, Stepper, Modal, Key/value row, Setting row.

New ones needed by the access design:

| Component | Use |
|---|---|
| `CodeInput` | 6-digit TOTP input (one field, paste friendly, auto-submit) |
| `SessionTimer` | `mm:ss` countdown in the top bar; turns warn-coloured at 60 s |
| `QrBlock` | Shows the otpauth QR (used only in the CLI/TUI, not the web, but the TUI uses the same text layout) |

## New screens (not in the 48)

All use the existing layout patterns. Auth screens use `AuthLayout`: no sidebar, one centred card, 400 wide, radius 16.

| Screen | Content |
|---|---|
| **Login** | Card with brand, username, password, "Continue". Second step on the same card: TOTP code, link "Use a recovery code". Generic error text: "Sign-in failed" |
| **Session active** | Shown when the user already has a live session: callout `warn` "This account is signed in somewhere else. Ask a root user to run `gonix web sessions kill <user>`, or wait until it expires." |
| **Panel closed** | Plain page: "The panel is closed." No form, no hints about accounts |
| **Change password** | Forced after a reset (`must_change_password`): current, new, confirm, TOTP code |
| **Session expired** | Callout `info` "Your session ended" and a sign-in button. Same page for the 401 redirect |
| **Top bar additions** | `SessionTimer`, username + role badge, **Log out**. Viewers see a `neutral` "Viewer" badge |
| **Expiry banner** | At 60 s left: `warn` callout under the top bar "Your session ends in 0:59" |
| **Viewer mode** | Same screens, every create/edit/delete/apply control hidden or disabled with the tooltip "Viewers cannot change settings" |

### Settings > Web panel (admin only)

Not for managing accounts (that is CLI/TUI only), but a read-only status card plus one editable setting group:

- Status card: state (open / closed), window end time, listening address, live sessions count.
- Read-only list of accounts: username, role, enabled, last login. No create, edit or delete controls.
- A note: "Accounts are managed from the terminal: `gonix web user ...`".
- My account: change own password.

## Icons for the new screens

Add to `lib/icons.ts` (Tabler names): `lock` login, `shield-lock` 2FA, `device-mobile` authenticator, `key` recovery code,
`logout` log out, `user` account, `users` accounts list, `clock` session timer, `clock-pause` panel closed,
`eye` viewer, `shield-check` admin.

## Figma/FigCraft

The new screens are not in `webpanel.figcraft` yet. When they are drawn, add them as a new page after `version 1 design`
with `tools/figcraft-generator/` and update the screen count in `web-design.md`.
