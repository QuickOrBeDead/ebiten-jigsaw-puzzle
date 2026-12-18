#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-dist/wasm}"
BUILD_TAGS="${TAGS:-}"

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"

echo "Building WASM binary into $OUT_DIR..."
GOOS=js GOARCH=wasm go build \
	-trimpath \
	-ldflags="-s -w" \
	${BUILD_TAGS:+-tags "$BUILD_TAGS"} \
	-o "$OUT_DIR/game.wasm" .

GOROOT="$(go env GOROOT)"
if [[ -f "$GOROOT/lib/wasm/wasm_exec.js" ]]; then
	cp "$GOROOT/lib/wasm/wasm_exec.js" "$OUT_DIR/wasm_exec.js"
elif [[ -f "$GOROOT/misc/wasm/wasm_exec.js" ]]; then
	cp "$GOROOT/misc/wasm/wasm_exec.js" "$OUT_DIR/wasm_exec.js"
else
	echo "error: wasm_exec.js not found under $GOROOT" >&2
	exit 1
fi

cat > "$OUT_DIR/index.html" <<'EOF'
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Jigsaw Puzzle</title>
  <style>
    html, body {
      margin: 0;
      padding: 0;
      width: 100%;
      height: 100%;
      background: #2d211b;
      overflow: hidden;
    }
  </style>
</head>
<body>
  <script src="wasm_exec.js"></script>
  <script>
    (() => {
      const origRAF = window.requestAnimationFrame.bind(window);
      const origCancelRAF = window.cancelAnimationFrame.bind(window);
      let nextID = 1;
      const pending = new Map();
      window.__gameIdle = false;

      window.requestAnimationFrame = (cb) => {
        if (!window.__gameIdle) {
          return origRAF(cb);
        }
        const id = nextID++;
        const timer = setTimeout(() => {
          const entry = pending.get(id);
          if (!entry) return;
          entry.rafId = origRAF((ts) => {
            pending.delete(id);
            cb(ts);
          });
        }, 1000);
        pending.set(id, { timer, cb, rafId: 0 });
        return -id;
      };

      window.cancelAnimationFrame = (id) => {
        if (id >= 0) {
          origCancelRAF(id);
          return;
        }
        const entry = pending.get(-id);
        if (!entry) return;
        clearTimeout(entry.timer);
        if (entry.rafId) origCancelRAF(entry.rafId);
        pending.delete(-id);
      };

      const wake = () => {
        if (!window.__gameIdle) return;
        window.__gameIdle = false;
        if (window.__onGameWake) window.__onGameWake();
        const entries = Array.from(pending.entries());
        pending.clear();
        for (const [, entry] of entries) {
          clearTimeout(entry.timer);
          if (entry.rafId) {
            origCancelRAF(entry.rafId);
          }
          origRAF(entry.cb);
        }
      };

      for (const evt of ["mousemove", "pointerdown", "pointerup", "wheel", "keydown", "touchstart"]) {
        window.addEventListener(evt, wake, { passive: true });
      }
    })();

    const go = new Go();
    WebAssembly.instantiateStreaming(fetch("game.wasm"), go.importObject)
      .then((result) => go.run(result.instance))
      .catch((err) => console.error("Failed to start WASM app:", err));
  </script>
</body>
</html>
EOF

echo "Gzipping output files (level 9)..."
gzip -9 -k -f "$OUT_DIR/game.wasm" "$OUT_DIR/wasm_exec.js" "$OUT_DIR/index.html"

if command -v brotli >/dev/null 2>&1; then
	echo "Brotli-compressing output files (level 11)..."
	brotli -f -k -q 11 "$OUT_DIR/game.wasm" "$OUT_DIR/wasm_exec.js" "$OUT_DIR/index.html"
else
	echo "warning: brotli not found; skipping .br files (install with: sudo apt install brotli)" >&2
fi

echo ""
echo "Output summary:"
ls -lh "$OUT_DIR"
