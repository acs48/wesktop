# example_formgen — FormGenUtility test bench

FormGenUtility is wesktop's **zero-wrapper typed setter** over plain
data-holder structs: tag the exported fields and the entries, defaults,
validators, radio/check groups, `onchange` callbacks and four form
presentations are generated — the value is the UI get/set code you do NOT
write. This bench runs one `ServerConfig` + `UIConfig` pair through every
presentation and through the fixed 2026-12-27 revision behaviors (FG1..FG10
in the repo backlog; the intro card lists the full checklist).

**Threading contract:** UI-goroutine-only, nothing synchronized internally —
the bound struct is UI-owned. `OnSubmit`/`onchange` fire on the UI goroutine
(`OnSubmit` runs after the submit wrote the fields): that is the supported
hand-off point — copy what your worker needs and pass the COPY out. A
worker holding the live struct races the next submit; share it only under
your own lock (full contract: the `FormGenUtility` godoc
§Threading and ownership). The optional **DataConnector mode** (card 6) is
the supported alternative: `EnableDataConnector()` turns every confirmed
submit into a publish + internally synchronized snapshot, and a worker
goroutine pulls tagged-field copies with `GetData` — no user-side locking,
but the copy carries ONLY the tagged fields (everything else arrives zero).

## Run

```bash
go run ./example_formgen          # native
cd example_formgen && fyne serve  # WASM (http://localhost:8080) — drive with the MOUSE only (backlog D2: the glfw-js keyboard flood is pre-existing Fyne)
```

Console (stdout) carries the logutil pipeline: `main` startup INFO, `formgen`
construction DEBUG summaries, and the WARN skip/disable lines that the
"Bad inputs" card provokes.

## What the bench demonstrates

| Card | Behavior |
|------|----------|
| 1. Presentations | flat / scrollable / tabbed / embedded — built over ONE shared field-widget set; only one visible at a time. Tab order = first-seen (`General`, `Timing`, `Net`), deterministic for multi-struct forms (FG1); `minSize` acts as a minimum on both axes (FG2) |
| 2. Programmatic sync | `OverrideEntry`/`ResetStruct` push struct values into the entries WITHOUT firing any `onchange` (FG6, `applying` guard); a nil `*bool` syncs to the visible `default` option; reset clears dropdowns (FG4); the `Start time` MiniDateTimePicker row syncs silently too (SetValue is never a user change) |
| 3. User interaction | `onchange` fires only from real edits — dropdowns get the **named int type** (not the option string), radio/check groups fan out to **every** member's callback with its own bool (FG5) |
| 4. OnSubmit swap | all submit paths read the CURRENT `fgu.OnSubmit` (FG8) — confirm from any presentation |
| 5. Bad inputs | nil / int / nil-pointer / by-value struct entries are skipped with WARN lines (FG9 — by-value would panic on submit); a wrong-`onchange`-argument callback is disabled at construction with a WARN; unexported embedded fields never render (FG3 note) |
| 6. DataConnector mode | `EnableDataConnector()`: a CONFIRMED submit publishes + snapshots the tagged fields; the signal-only listener wakes a WORKER goroutine that pulls with `fgu.GetData(0)` (never touches Fyne); un-typed edits stay invisible until confirmed, and the user `OnSubmit` keeps running alongside the publish (FG8 trap pinned) |
| 7. FormGenWorker | The whole round trip wrapped in one generic object: `NewFormGenWorker[ServerConfig, fwReport](fgu, job, onResult)` + `Start()/Stop()` — confirm → typed pull → job on a worker goroutine (preemptive: a new confirm cancels the running job and restarts with the newest data) → latest result painted on the UI thread through an internal UIReceiverBase. Shares the form with card 6; see the dedicated `example_worker` for the minimalist version |

## Shadowing check (FG3)

`ServerConfig` embeds `BasePrefs`, which has a `Name` field that
`ServerConfig.Name` shadows. The embedded `SHADOWED base Name` entry must not
appear in any presentation — the shallowest definition wins, exactly like the
Go selector.
