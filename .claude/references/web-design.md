# Web panel design system (Version 1)

Design file: `.claude/references/webpanel.figcraft`, page **`version 1 design`** (65 screens, 1440 px wide).
Chosen from three proposals on page `demo-design` (V1 hosts, V2 SSL cards, V3 dark logs). User asked for:
**simple, clean, English only, not complex.** Do not add decoration.

## Principles
1. One job per screen. List, then detail, then a small form. No dashboards inside dashboards.
2. Same shell everywhere: fixed sidebar, page title + one primary action top right.
3. Plain words, like the TUI review step ("Visitors are passed on to the app at 127.0.0.1:8080"). Never show raw Nginx config except in read-only "Config" views.
4. Say what is safe: every write screen can mention "tested with nginx -t and rolled back if it fails".
5. Destructive actions are red *outline* buttons, confirmed in a small modal.

## Layout
| Thing | Value |
|---|---|
| Frame | 1440 wide; height grows with content (700 to 1100) |
| Sidebar | 248 wide, white, 1 px right border; brand, 6 groups, instance switcher at bottom |
| Main | padding 36 / 40 / 40 / 40, vertical gap 24 (20 on tabbed pages) |
| Wizard card | 720 wide, centred, padding 32, under a 5-step stepper |
| Modal | 440 to 560 wide, radius 16, scrim `#0F172A` 60% |
| Radius | buttons/inputs 8, cards 12, modal and wizard 16, badges 999 |
| Row heights | table row 60 (52 to 64), header 40, input 40, button 40 (small 32), nav item 34 |
| Shadow | cards: 0 1 2 at 4%; modal: 0 8 24 at 8% |

### Sidebar groups (also the sitemap)
- **Overview**: Dashboard
- **Sites**: Hosts, Certificates (red count badge when something expires)
- **Access**: Access Lists, IP Lists, Country Blocking, Real Client IP
- **Traffic**: Rate Limits, Upstream Groups, Stream Proxies, Error Pages
- **Operations**: Logs, Config Check, History, Monitoring, Nginx Status
- **System**: Export & Import, Updates (dot when a release exists), Settings, Lab

### Page patterns
- **List**: header (title, subtitle, `+ Create` primary) / search + filters / table in a white card / optional callout above.
- **Detail**: back link, title, status badge + actions top right, **tabs** (Host: Overview, Proxy, Locations, SSL, Access & Security, Presets, Logs, Config).
- **Form**: cards with a 16/600 title; footer right-aligned: Cancel (secondary) + Save (primary with check icon).
- **Wizard**: stepper (Domain & type, Upstream, SSL, Options, Review), Back left, Next right, last step "Apply".
- **Callout**: icon + bold title + one line + optional small button. Kinds: ok, warn, bad, info.

## Colour system
Neutral grey + one accent (indigo). Status colours are used only for meaning.

| Token | Hex | Use |
|---|---|---|
| `accent` | `#4F46E5` | primary button, active toggle, selected radio/checkbox, links |
| `accent-dark` | `#4338CA` | active nav text and icon |
| `accent-soft` | `#EEF2FF` | active nav background, selected card, icon tiles |
| `text` | `#111827` | headings, values |
| `text-body` | `#374151` | body, secondary button text |
| `muted` | `#6B7280` | subtitles, labels, inactive nav, icons |
| `faint` | `#9CA3AF` | placeholders, chevrons, icons (not readable text) |
| `border` | `#E5E7EB` | card and sidebar borders |
| `border-input` | `#D1D5DB` | inputs, secondary buttons, toggle off |
| `divider` | `#F0F1F4` | row separators |
| `page` | `#F7F8FA` | page background |
| `surface` | `#FFFFFF` | cards, sidebar, inputs |
| `surface-alt` | `#FAFAFB` | table header, quiet blocks |
| `code-bg` | `#111827` | config and command blocks (text `#E5E7EB`) |

### Status pairs (background / text), used by badges and callouts
| Meaning | bg | text | callout border |
|---|---|---|---|
| ok (valid, running, enabled) | `#DCFCE7` | `#166534` | `#86EFAC` |
| warn (expiring, unmanaged) | `#FEF3C7` | `#92400E` | `#FCD34D` |
| bad (expired, down, error) | `#FEE2E2` | `#991B1B` | `#FCA5A5` |
| info (update, review) | `#DBEAFE` | `#1E40AF` | `#93C5FD` |
| neutral (no SSL, off) | `#F3F4F6` | `#4B5563` | - |
Danger button: fill `#DC2626` (outline variant: border `#FCA5A5`, text `#B91C1C`).
Certificate rule from the TUI: **14 days or less = bad (red)**; expired = bad; otherwise ok.
HTTP status in logs: 2xx `#16A34A`, 3xx `#2563EB`, 4xx `#D97706`, 5xx `#DC2626`.

## Typography
Inter (Regular 400, SemiBold 600, Bold 700; there is no Medium). Monospace (domains' targets, IPs, paths,
logs, config): `DejaVu Sans Mono` in the file; use any system mono in code.

| Role | Size / weight |
|---|---|
| Page title | 26 / 700 |
| Wizard title | 20 / 700 |
| Card title, modal title | 16 to 18 / 600 to 700 |
| Body, table cell, input | 14 / 400 |
| Label | 13 / 600 |
| Hint, subtitle, small | 12 to 13 / 400, `muted` |
| Table header | 11 / 600, uppercase, `muted` |
| Stat number | 26 / 700 |

## Components (as built)
Button (primary, secondary, danger, dangerL outline, ghost; 40 or 32 high; optional leading icon) ·
IconButton 32 · Badge (optional dot) · Toggle 36x20 · Checkbox 18 · Radio 18 · Field (label, input, hint
or error) · Select · Search · Segmented control · Tabs (underline) · Card · Callout · Stat tile ·
Table (header + rows) · Stepper · Modal · Key/value row · Setting row (title, description, control).

### In code (`web/src/components/`)
No UI library: PrimeVue 5 needs a licence key and 4.x is frozen, so it was removed. Every component is ours,
built on native elements and the tokens in `styles/theme.css`. **Use these; never hand-write a label, a checkbox
or a stepper in a page.**

| Need | Component |
|---|---|
| Action | `Button` (`variant`, `size`, `loading`), `WriteButton` (disabled for viewers) |
| Text, password | `Field` (password has show/hide) |
| Many lines | `Textarea` |
| Choose one from a list | `Select` (native `<select>`; pass `label` and it frames itself) |
| Choose one, all visible | `Radio` (group, with hints) |
| Either/or, short | `SegmentedControl` (http/https, 1.0/1.1) |
| Yes/no in a form | `Checkbox` (label + hint) |
| On/off that acts now | `Toggle` (36x20, `role=switch`), `SettingRow` (title, text, control) |
| Search | `SearchInput` |
| Authenticator code | `OtpInput` (6 boxes, paste, auto-submit); `CodeInput` picks OTP or a recovery-code field |
| Label + error/hint frame | `FormField` (used by all the above) |
| Overlay | `Modal` (`<dialog>`), `ActionDialog` (review, then apply) |
| Navigation | `Tabs` (arrow keys), `Stepper` (wizard) |
| Data | `Table` (no sorting or paging: the design has none), `StatTile`, `Badge`, `Chips`, `Card`, `Callout` |

Form controls share `.control` (input, select, textarea, number) and `.check` (checkbox, radio) in `theme.css`.
Change the look there, not per page.
Toasts use `vue-sonner` (MIT), mounted once in `App.vue` (`Toasts.vue`, tokens in `theme.css`). Pages call
`notify.ok / notify.bad` from `lib/notify.ts` and never import vue-sonner. A success is a toast (4 s); a failure keeps
nginx's words and stays 10 s. The Hosts table uses `Toggle` to enable or disable a host (locked while it runs, flips back on refusal).

## Icons: Tabler Icons
Chosen over Phosphor and Bootstrap: 24 px grid, **2 px round stroke**, matches the thin-border look and is
free (MIT). Source: `https://api.iconify.design/tabler.json` (browse `https://icon-sets.iconify.design/tabler/`).
Use 18 px in nav and buttons (16 px in small buttons), 20 to 22 px in tiles, colour `muted`, active = `accent-dark`.
In code use `@tabler/icons` (or `tabler-icons-react`/`@iconify/*`), not the figma vectors.

| Place | Icon (Tabler name) |
|---|---|
| Dashboard | `layout-dashboard` |
| Hosts | `world` |
| Certificates | `certificate` |
| Access Lists | `key` |
| IP Lists | `shield-lock` |
| Country Blocking | `flag` |
| Real Client IP | `map-pin` |
| Rate Limits | `gauge` |
| Upstream Groups | `topology-star-3` |
| Stream Proxies | `plug-connected` |
| Error Pages | `file-alert` |
| Logs | `file-text` |
| Config Check | `checklist` |
| History | `history` |
| Monitoring | `heart-rate-monitor` |
| Nginx Status | `server` |
| Export & Import | `transfer` |
| Updates | `cloud-download` |
| Settings | `settings` |
| Lab | `flask` |

Actions: `plus` create · `pencil` edit · `trash` delete · `check` apply · `x` close · `search` · `filter` ·
`refresh` / `rotate-clockwise` restart / reload · `player-play` / `player-stop` · `power` ·
`arrow-left` back · `arrow-right` next · `chevron-down` select · `chevron-right` row link · `dots-vertical` row menu ·
`copy` · `download` · `upload` · `external-link` · `eye` view config · `device-floppy` save · `link` adopt ·
`arrow-back-up` restore · `ban` block IP · `lock` password · `mail` · `database` · `terminal-2` ·
`file-export` / `file-import` · `wand` presets · `bolt` setup · `brand-cloudflare` · `git-commit` ·
`list-details` summary.
Status: `circle-check` ok · `circle-x` error · `alert-triangle` warn · `info-circle` info.
All 78 are on the `icons (Tabler)` page of the design file as components.

## Screen list (65)
01 Dashboard · 02 Hosts · 03 Add host (5 steps) · 04 Host: Overview, Proxy, Locations, SSL, Access & Security,
Presets, Logs, Config + modals Redirect, Domain names, Maintenance, Delete · 05 Certificates, detail, wildcard
modal · 06 Access Lists, edit, add user · 07 IP Lists, edit · 08 Real Client IP · 09 Country Blocking, GeoIP setup ·
10 Rate Limits, create · 11 Upstream Groups, edit · 12 Stream Proxies, create · 13 Error Pages, create ·
14 Logs · 15 Config Check · 16 History, diff · 17 Monitoring · 18 Nginx Status · 19 Export & Import ·
20 Updates · 21 Settings · 22 Lab.
Added in phase 7 (as built): 23 Login, Login error, Panel closed, Session ended, Choose a new password ·
21 Settings with the web panel status, the read-only accounts list and Settings for a viewer ·
19 Export & Import as built, Import review · 20 Updates as built (the page only reports; updating is `sudo gonix update`) ·
22 Lab off, no lab yet, running · 24 States: empty, loading, error, viewer (buttons that change something are disabled).
The original 19, 20, 21 and 22 frames are kept as the first proposal.

## Dark mode (as built, not in the design file)
A sun/moon button in the header (and on the sign-in card) switches light and dark. The choice is saved in
`localStorage` (`gonix-theme`); with nothing saved the system setting is followed live. `public/theme.js` sets
`<html data-theme>` before the first paint (a file, not inline, because the CSP allows only 'self'); `lib/theme.ts`
does the same at runtime. Dark only redefines the tokens in `theme.css` under `:root[data-theme="dark"]`, so
components never know which theme is on. Rules that keep both readable:
- `accent-dark` means "accent used as text" (nav, tabs, links): `#4338CA` light, `#A5B4FC` dark. Use it, not `accent`, for text.
- `on-accent` is the text and knob colour on an accent or danger fill; `accent-hover` is the primary button hover; `scrim` is the modal backdrop.
- `faint` is for placeholders, icons and disabled items only. Readable text (even a "-" placeholder) uses `muted`.
- Never write a hex value or `text-white`/`bg-white` in a component.
Dark palette: page `#0F1218`, surface `#171B23`, surface-alt `#1D222B`, border `#2A2F3A`, text `#F3F4F6`, body `#D1D5DB`,
muted `#9CA3AF`; status pairs are dark backgrounds with light text (ok `#0F2E1D`/`#86EFAC`, warn `#33240A`/`#FCD34D`,
bad `#3A1515`/`#FCA5A5`, info `#142449`/`#93C5FD`). Every text was checked at WCAG AA (4.5:1) on all pages, dialogs
and toasts in both themes.

## Not designed yet
Mobile/tablet layout, toasts, the
"Set up stream support" and "Real IP custom proxy" sub-forms, Settings > instances, a live-logs streaming state.

## Regenerating the screens
`tools/figcraft-generator/` builds all 65 screens as REST-style JSON: `python3 -I make.py` writes
`/tmp/v1.json`, then `file.import` it with the figcraft MCP. Tokens are at the top of `ui.py`; page
functions are in `p1.py` to `p5.py` (`p5.py` is phase 7). See `references/figcraft.md`.
