# example_platform — clipboard / file picker / image save frame

The dedicated demo and WASM verify harness for wesktop's platform frame: the
single entry points that work on **both** wasm and desktop, where raw Fyne
does not (fyne's wasm file dialogs are silent no-ops that never call their
callback, and fyne's wasm clipboard panics the module when the browser
Clipboard API is missing).

## Run

```bash
go run ./example_platform          # native (Windows/Linux/macOS)
cd example_platform && fyne serve  # WASM (http://localhost:8080) — drive with the MOUSE only
```

## What it shows

| Button | Behavior |
|--------|----------|
| Header line | `wesktop.IsClipboardAvailable()` — the insecure-context probe (HTTP on a non-localhost origin returns false; `localhost` is a secure context). |
| **Copy** | `wesktop.CopyText(entry.Text, cb)` — wasm: the browser `writeText` promise, result reported through `cb` (`ErrClipboardAccessDenied` without a gesture/focus, `ErrClipboardUnavailable` over plain HTTP). Desktop: synchronous, `cb(nil)` on the UI goroutine. |
| **Paste** | `wesktop.PasteText(cb)` — fills the entry; wasm reports `ErrClipboardEmpty` / `…Denied` / `…Unavailable` instead of silently returning `""`. |
| **Save sample PNG** | `wesktop.SaveImageToFileAsWithDone(..., "wesktop-sample.png", ...)` — desktop: native save dialog pre-filled with the name; wasm: blob download under that name (repeat saves overwrite instead of browser-suffixing). Capture failures go to `done` — the caller finally sees save problems. |
| **Open file** | `wesktop.ShowNativeFilePicker(cb, w)` — desktop: native dialog, `(nil, nil)` on cancel; wasm: hidden input, error reported through `cb` on a failed read (the old code hung the caller forever), browser cancel fires nothing. `cb` runs on the browser callback goroutine — the example marshals every Fyne access with `fyne.Do`. |

## WASM checklist (this arc's verify pass)

1. Console: zero `Error in Fyne call thread` on mouse-only use (D2 keyboard
   noise is pre-existing — do not type).
2. Copy → `copy ok (N bytes)`; Paste → `paste ok: …` round trip.
3. Open file → pick any file → `open ok: name (N bytes)`; cancel → **no**
   line (cancel is undetectable in browsers).
4. Save → the browser downloads `wesktop-sample.png` + `save ok` line (save
   twice — the second download must NOT be renamed with a browser suffix —
   and check console stays free of blob URL errors: the object-URL revoke is
   timer-deferred).
5. Console shows the `picker`/`save` logutil lines (the example wires stdout) —
   the frame no longer writes the console directly.
6. Serve over plain HTTP on a LAN IP (e.g. `fyne serve --http-port` from a
   non-localhost interface) → `clipboard available: false`, Copy/Paste log
   `…Unavailable` — **the module must stay alive** (raw fyne clipboard would
   kill it).
