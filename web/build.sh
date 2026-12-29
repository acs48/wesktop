#!/usr/bin/env bash
# Build the GitHub Pages demo site into web/dist (gitignored — never commit
# the .wasm files into the module repo; CI renders and uploads this output).
#
# Usage (from the repo root):  bash web/build.sh
# Env overrides:               SITE_SHA / SITE_VERSION (used by CI)
set -euo pipefail
cd "$(dirname "$0")/.."

OUT="web/dist"
SHA="${SITE_SHA:-$(git rev-parse --short HEAD 2>/dev/null || echo dev)}"
VERSION="${SITE_VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"

# Owner-selected marquee set (full list lives in the README examples table).
EXAMPLES="widgets layouts listablesearchable mainwindow formgen worker platform"

rm -rf "$OUT"
mkdir -p "$OUT/examples"

# Shared assets at the site root.
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$OUT/wasm_exec.js"
cp "example_widgets/Icon.png" "$OUT/icon.png"

# Launcher.
sed -e "s|{{VERSION}}|$VERSION|g" -e "s|{{SHA}}|$SHA|g" \
    web/index.template.html > "$OUT/index.html"

for ex in $EXAMPLES; do
  dir="example_$ex"
  out="$OUT/examples/$ex"
  mkdir -p "$out"
  echo "building $ex..."
  GOOS=js GOARCH=wasm go build -trimpath -o "$out/$ex.wasm" "./$dir"
  cp "$dir/Icon.png" "$out/icon.png"
  sed -e "s|{{TITLE}}|$ex|g" \
      -e "s|{{VERSION}}|$VERSION|g" \
      -e "s|{{SHA}}|$SHA|g" \
      -e "s|{{WASM}}|$ex.wasm?v=$SHA|g" \
      web/example.template.html > "$out/index.html"
done

echo "site built: $OUT"
du -sh "$OUT"
