#!/usr/bin/env python3
"""Generate web/src/api/schema.d.ts from api/openapi.yaml.

Only the subset of OpenAPI that api/openapi.yaml uses is handled (objects,
arrays, strings, integers, booleans, enums, $ref). Anything else stops the
script, so the schema can not drift into something it silently mishandles.
Run it with: make api-types
"""
import sys
import yaml

SRC, DST = "api/openapi.yaml", "web/src/api/schema.d.ts"


def ref(r):
    prefix = "#/components/schemas/"
    if not r.startswith(prefix):
        sys.exit(f"unsupported $ref {r}")
    return r[len(prefix):]


def ts(s, indent=2):
    if "$ref" in s:
        return ref(s["$ref"])
    if "enum" in s:
        return " | ".join(f'"{v}"' for v in s["enum"])
    t = s.get("type")
    if t == "string":
        return "string"
    if t in ("integer", "number"):
        return "number"
    if t == "boolean":
        return "boolean"
    if t == "array":
        inner = ts(s["items"], indent)
        return f"({inner})[]" if " | " in inner else f"{inner}[]"
    if t == "object":
        props = s.get("properties")
        if not props:
            return "Record<string, unknown>"
        req = set(s.get("required", []))
        pad = " " * (indent + 2)
        lines = ["{"]
        for k, v in props.items():
            lines.append(f'{pad}{k}{"" if k in req else "?"}: {ts(v, indent + 2)}')
        lines.append(" " * indent + "}")
        return "\n".join(lines)
    sys.exit(f"unsupported schema: {s}")


def main():
    doc = yaml.safe_load(open(SRC))
    out = ["// Generated from api/openapi.yaml by scripts/gen-api-types.py. Do not edit.", ""]
    for name, s in doc["components"]["schemas"].items():
        out.append(f"export type {name} = {ts(s, 0)}")
        out.append("")
    out.append("/** Every GET route and the type of its answer. */")
    out.append("export interface Routes {")
    for path, ops in doc["paths"].items():
        get = ops.get("get")
        if not get:
            continue
        ok = get["responses"]["200"]["content"]
        body = next(iter(ok.values()))["schema"]
        out.append(f'  "{path}": {ts(body, 2)}')
    out.append("}")
    out.append("")
    open(DST, "w").write("\n".join(out))
    print("wrote", DST)


main()
