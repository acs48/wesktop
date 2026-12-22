# example_listablesearchable — the model-driven search list

One **`wesktop.ListableSearchableWidget`** rendering a self-contained
in-memory `demoModel` that implements `wesktop.ListableSearchable`: the
model owns the data, the search filtering and the selection, and the
widget is a pure view driven end-to-end by **publishes**
(`NewDataAvaliable()` — the interface's required protocol).

Run natively:

```
go run ./example_listablesearchable
```

WASM (run from within this folder, requires the fyne CLI):

```
fyne serve
```

## What to try

1. **Search / Clear** — type a fragment (e.g. `o`) and press the Search
   button; the model filters and publishes, the widget re-reads it. Clear
   (✕) restores the full list. The widget never mutates the model's list —
   it only calls `StartSearch`/`ClearSearch`.
2. **Selection survival** — select a row, then press *Replace set* (the
   old id may fall out of range → reads as unselected) or run a search that
   filters it out; press Clear and the selection is **restored** when the
   id is back in range — and no `user selected` log line appears on any of
   those publishes: the widget never echoes `OnSelectedItem` to sync a
   model-side selection (arc finding LS2).
3. **Model-side selection** — *Select row 0/4* / *Clear selection* change
   `GetSelected()` and publish; watch the highlight move with no handler
   echo.
4. **Background worker** — publishes an added item every 1.5 s **from its
   own goroutine**. That is safe because the widget marshals its apply
   through `fyne.Do` with burst coalescing (arc finding LS1, the P0-6
   pattern) — the browser console stays silent (no "Error in Fyne call
   thread"). Stop it any time.
5. **⋮ moreButton menu** — an `ActionItem` tree: two leaves + an
   `isContainer` **Extras** submenu. Press *Add action* (`AppendActions`
   on the ROOT — the widget tracks the root's structural revision and
   rebuilds the menu generation, arc finding LS5) and **reopen** the
   popup: membership/structure shows on the next open (fyne v2.7.4 popups
   snapshot items at open — that is Fyne's documented model, see
   `example_menu`). *Rename first* / *Toggle first disabled* are property
   publishes.
6. **Two views, one model** — *Switch view* swaps in a second widget
   bound to the same model (visibility toggle + show-edge refresh, the
   D1-safe pattern). Both views receive every publish; each syncs its own
   selection display.
7. **Dispose** — open the ⋮ popup and press *Dispose first widget* with
   the popup still open: the tracked popup is hidden (the logged overlay
   count proves it), listeners on the model **and** on the actions tree
   stop, and the `ActionableMenu` behind the menu is released — the L1
   leak this arc closed. A disposed widget never applies again even while
   the worker keeps publishing.

## Layout note

- The second view lives in a `container.NewStack` from startup and the
  swap uses `Hide`/`Show` + a `canvas.Refresh` on the show edge — never a
  runtime `RemoveAll`+`Add` (backlog D1: newly-shown widgets lose mouse
  input under the WASM/GL driver until a later reflow).
- The list items are plain `*widget.Label`s built by `CreateListItem` —
  templates the model owns; the widget disposes none of them.

## Status

Arc 2026-12-22 (backlog LS1..LS9): `fyne.Do` + coalescing publishes, gated
selection sync without `OnSelectedItem` echoes, additive idempotent
`Dispose`, single tracked live popup + nil-canvas guard, structural
actions-root tracking, publish-on-change protocol documented on the
interface.
