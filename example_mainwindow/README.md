# example_mainwindow — the MainWindow shell miniapp

The dedicated interactive test bench for `wesktop.MainWindow`: the
ready-made application shell (ribbon tabs on top, a `SideBar` mini-widget
rail + content per left tab, status/message/progress bar at the bottom).
Interactive twin of `mainwindow_app_test.go` — every button exercises one
of the shell's documented contracts.

## Run

```
go run ./example_mainwindow
```

WASM: from **inside this folder** run `fyne serve` and open the served
URL (use mouse input only under WASM — see the repo's D2 driver note).

## What to try

- **Hover the ribbon buttons** — their descriptions appear in the bottom
  status bar: that is the `toolTipper` wiring (the ribbon got
  `mw.StatusString` at construction).
- **Ops tab — Add panel / Remove last**: panels go on and off the rail
  through the `LeftTab` handle. Removing the **last** panel hides the rail
  entirely and the content takes the full width; adding one brings it (and
  the divider) back. Remove detaches (`RemoveWidget`) BEFORE `Dispose` —
  MiniWidgets are caller-owned.
- **Rail tab** — starts with **no panels**, so its rail starts hidden.
  "Add first panel" makes the rail appear mid-session; this is the edge
  the 2026-12-28 post-review fixed (panels used to attach to a rail that
  stayed invisible).
- **Rail 25% / Rail 50%** — `Split.SetOffset` (a raw `Offset` field write
  would only take effect at the next relayout).
- **Run worker** — `SetStatus`/`SetProgress` driven from a plain goroutine.
  The file contains zero `fyne.Do`: the binding marshals the widget refresh,
  so the status bar is the shell's any-goroutine-safe surface.
- **Add Help ribbon tab / Replace Help→Temp / Remove Temp** — the ribbon
  tab trio. Replacement keeps the tab position; the shell never disposes
  anything you hand it.
- **Try AddRibbonTab(nil) / Try replace with a tab already present** — the
  guard panics, recovered and logged: nil inputs and duplicate tab pointers
  fail fast at the call site instead of crashing inside Fyne at paint time.
