#!/bin/sh
# Regenerate the web panel's API types from api/openapi.yaml.
set -eu
cd "$(dirname "$0")/.."
python3 -I scripts/gen-api-types.py
