#!/usr/bin/env bash
# Build the GitHub Pages demo site into web/dist (gitignored — never commit
# the .wasm files into the module repo; CI renders and uploads this output).
#
# The site is ONE app: example_app, a MainWindow shell whose left tabs host
# all seven published demos — a single ~37 MB download instead of one per
# example. It is served directly at the site root (no launcher).
#
# Usage (from the repo root):  bash web/build.sh
# Env overrides:               SITE_SHA / SITE_VERSION (used by CI)
set -euo pipefail
cd "$(dirname "$0")/.."

OUT="web/dist"
SHA="${SITE_SHA:-$(git rev-parse --short HEAD 2>/dev/null || echo dev)}"
VERSION="${SITE_VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"

rm -rf "$OUT"
mkdir -p "$OUT"

cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$OUT/wasm_exec.js"
cp "example_app/Icon.png" "$OUT/icon.png"

echo "building app..."
GOOS=js GOARCH=wasm go build -trimpath -o "$OUT/app.wasm" ./example_app

sed -e "s|{{TITLE}}|wesktop — live examples|g" \
    -e "s|{{VERSION}}|$VERSION|g" \
    -e "s|{{SHA}}|$SHA|g" \
    -e "s|{{WASM}}|app.wasm?v=$SHA|g" \
    -e "s|{{WASMEXEC}}|wasm_exec.js?v=$SHA|g" \
    -e "s|{{HOME}}|<a class=\"home\" href=\"https://github.com/acs48/wesktop\">wesktop on GitHub</a>|g" \
    web/example.template.html > "$OUT/index.html"

# Root-relative trap (v0.0.22 Pages deploy): the page lives at the site root,
# so a ../.. asset path escapes the project path and 404s on GitHub Pages
# project sites — guard the render.
if grep -q '\.\./\.\./' "$OUT/index.html"; then
  echo "ERROR: rendered index.html contains ../.. asset paths (must be same-dir for root deploy)" >&2
  exit 1
fi

echo "site built: $OUT (single app: example_app)"
du -sh "$OUT"
