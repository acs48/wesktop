# example_datetimepicker

Live test bench for the wesktop `DateTimePicker` and `MiniDateTimePicker`
(2026-12-27 revision: enforced bounds + USER-only callbacks).

Run with `go run .` (or `fyne serve` from inside this folder for WASM).

## What to check

| Area | Expectation |
|------|-------------|
| Bounds header | Both pickers are bounded to Jan 1 .. Dec 31 of this year (`SetMinTime`/`SetMaxTime`) |
| Calendar tap | Picking an in-range date fires the `onChanged` console line EXACTLY once per changed value |
| `SetValue(now)` button | Console prints only the "SetValue issued" line — the pickers update but NO `user-change` lines (programmatic mirror is silent) |
| `SetValue(out of range)` button | The out-of-range value IS applied (mirror) and both `validation:` labels show the range error — user edits stay inside the bounds |
| Out-of-range user attempt | A rejected user commit snaps the display back (reject-and-restore); the value never leaves the bounds |
| `required` checkboxes | With a picker emptied (zero), `Validate()` reports "empty required field" on the `validation:` label |
| MiniDateTimePicker | The compact row: HH:MM:SS commits on Enter (typing alone does not commit); empty text keeps the last value — no silent clamps to `00` |
