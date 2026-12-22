# example_menu — native menus from one ActionItem tree

Every application-menu entry comes from **one shared `ActionItem`
hierarchy**: each top-level group is wrapped by a `wesktop.ActionableMenu2`
and its plain `*fyne.Menu` goes into `fyne.NewMainMenu` +
`window.SetMainMenu` — the standard Fyne menu-rendering path.

Run natively:

```
go run ./example_menu
```

(No WASM target: browsers/mobile have no application menu bar.)

## The design split

- **`ActionableMenu2` → `fyne.NewMainMenu` + `SetMainMenu`** — the app menu
  bar. macOS gets the OS-native menu bar; Windows/Linux get Fyne's bar drawn
  at the top of the window. Same `*fyne.Menu` currency either way.
- **`ActionableMenu2` → `widget.NewPopUpMenu`** — the in-canvas popup menus
  the Ribbon and FlexButton submenus use. See `example_ribbon` for that side;
  the menu-vs-ribbon choice is a build-time decision, not a runtime switch.

## What to try

1. Open **File / Edit / View / Help** in the menu bar — every item is an
   `ActionItem`; clicking fires its `triggered` with the live state (the
   event log echoes it). Help → About/Quit are real dialogs.
2. **Properties controls** mutate the same items the menu is built from:
   Disable/Hide/Show items, then reopen the menu — the changes are there
   (property updates propagate live; `Hide(true)` removes an item,
   `Hide(false)` restores it).
3. **Cycle Mute state** — the Mute item's icon follows `ActionItem.state`.
4. **Titles stick**: press *Rename Open* (or any control) and reopen the
   bar — the File/Edit/View/Help titles survive every publish (the old
   M12 title-wipe was fixed 2026-12-21).
5. **Structure is live**: press *Add 'Late' to File* — the File menu grows to
   include it. Press *Replace File children* — the menu rebuilds to just
   New/Open and the Export group drops out. A structural write
   (`AppendActions`/`SetActions`) rebuilds the menu's item tree in place. The
   bar is torn down and rebuilt only when the set of items changes (structural
   edits, plus Hide/Show) — a rename/disable/state press updates the item live
   without touching the bar (the old M12a churn).

## Known current gaps (audit 2026-12-21, backlog)

Arc 1 (structural-revision change detection) landed: menu structure now
propagates (the old M13 freeze is fixed) and a property-only publish no longer
rebuilds the bar (M12a fixed). Still open for Arc 2:

- **M1** — `isContainer` items render an **empty** submenu (native submenus
  on macOS included). This tree uses non-container groups, whose children
  flatten inline in menus — separators included.
- **M4** — publishes on menu-bound items must run on the UI thread until the
  menu listeners get the `fyne.Do` marshalling the widgets already use.
