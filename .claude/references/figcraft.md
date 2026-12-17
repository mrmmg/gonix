# Working with the design file

File: `.claude/references/webpanel.figcraft` (this folder). Tool: the **figcraft** MCP server (load tools with ToolSearch
`select:mcp__figcraft__...`).

## Pages
| Page | Content |
|---|---|
| `demo-design` | the 3 first proposals (V1 hosts, V2 SSL, V3 logs). **Keep.** V1 was chosen. |
| `icons (Tabler)` | 78 Tabler icons as components |
| `version 1 design` | 48 full screens, the design to follow |

## Lessons learned
- Building by hand through `create_node` is slow. **Generate a REST-API-style JSON and import it with
  `file.import`**: one call makes a whole page (auto layout, text, vectors).
  - `layoutMode`, `itemSpacing`, `padding*`, `layoutGrow`/`layoutAlign`, `individualStrokeWeights` work.
  - A vector needs `fillGeometry` with the SVG path data (stroke-only icons: draw the path as `fillGeometry`
    and set `strokes`; `strokeGeometry` alone renders nothing).
  - Convert `<circle>`, `<rect>`, `<line>`, `<polyline>` to path data first.
- Import adds a **new page**; select it with `page.select`, delete the old one with `page.delete`.
- `component.createMultiple` turns many frames into components in one call.
- Inter has no `Medium` weight (Regular, SemiBold, Bold only). Roboto Mono is not installed: use `DejaVu Sans Mono`.
- Screenshot several tall frames at once and they shrink to nothing: shoot one frame at a time.
- Save with `save_file` after every big change. Delete scratch pages.
- Generator scripts lived in `/tmp/gx-build` (`lib.py`, `ui.py`, `p1`-`p4.py`, `make.py`) and are **not
  kept**. If you need them again, rebuild from `references/web-design.md`.
