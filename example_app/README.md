# example_app — all wesktop demos in one application

The unified public demo: a **wesktop MainWindow shell** whose left tabs host
the seven published examples — **one binary, one ~37 MB download** (this is
what the GitHub Pages site serves). The individual `example_*` folders stay
in the repo as the focused per-feature benches; their tab builders were
ported here, identifier-namespaced, one source file per demo in this same
`main` package.

## Run

```bash
go run ./example_app          # native
cd example_app && fyne serve  # WASM (http://localhost:8080) — drive with the MOUSE only
```

## What each tab holds

| Tab | Content (source ported from) |
|-----|------------------------------|
| **Widgets** | SizableLabel, FlexButton, DateTimePicker, ShadowedWidget, MiniWidget (standalone + ActionItem-bound), SideBar bench, Ribbon, live/capture Theming (`example_widgets`) |
| **Layouts** | the full layout family incl. the give-up sliders (`example_layouts`) |
| **Searchable** | model-driven ListableSearchableWidget: filtering, selection no-echo, growing ⋮ menu, background worker publishes (`example_listablesearchable`) |
| **FormGen** | the FG1..FG9 + DP + DC + FW test bench with event log (`example_formgen`) |
| **Worker** | the minimalist FormGen ⇄ worker ⇄ UI round trip (`example_worker`) |
| **Platform** | CopyText/PasteText, file picker, named PNG save — the frame that makes these work on wasm; clipboard needs HTTPS or localhost (`example_platform`) |
| **Shell** | **the shell demo runs on the window you are in**: add/replace/remove ribbon tabs, recovered guard panics, this tab's own rail lifecycle (empty→hidden, panel→shown, offset retune), and a worker goroutine driving SetStatus/SetProgress (`example_mainwindow`, adapted to the host shell) |

Hover the ribbon buttons anywhere: their ActionItem descriptions land in the
bottom status bar (the toolTipper wiring). The Home ribbon is host chrome;
the Shell tab adds/manages the rest.

## Conventions honored

- Self-contained: everything lives in this one folder (no shared example
  packages) — multi-file within one `main` package only to keep one file
  per ported demo.
- Logging: `main` is the only place that configures `logutil` (stdout).
- The WASM verify checklist from `example_platform/README.md` applies to the
  Platform tab on any browser build.
