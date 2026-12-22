# example_menu — native menus from one ActionItem tree

Every application-menu entry comes from **one shared `ActionItem`
hierarchy**: each top-level group is wrapped by a `wesktop.ActionableMenu`
and its plain `*fyne.Menu` goes into `fyne.NewMainMenu` +
`window.SetMainMenu` — the standard Fyne menu-rendering path.

Run natively:

```
go run ./example_menu
```

(WASM also renders Fyne's in-window bar; mobile has none - run natively for the OS-native macOS path.)

## The design split

- **`ActionableMenu` → `fyne.NewMainMenu` + `SetMainMenu`** — the app menu
  bar. macOS gets the OS-native menu bar; Windows/Linux get Fyne's bar drawn
  at the top of the window. Same `*fyne.Menu` currency either way.
- **`ActionableMenu` → `widget.NewPopUpMenu`** — the in-canvas popup menus
  the Ribbon and FlexButton submenus use. See `example_ribbon` for that side;
  the menu-vs-ribbon choice is a build-time decision, not a runtime switch.

## What to try

1. Open **File / Edit / View / Help** in the menu bar — every item is an
   `ActionItem`; clicking fires its `triggered` with the live state (the
   event log echoes it). Help → About/Quit are real dialogs.
2. **View → Tools** is an `isContainer` item: a **populated submenu** (a
   flyout on Fyne's bar, a real native submenu on macOS). Property changes
   on its children (e.g. rename/disable from the shared tree) show on the
   next open; structural edits to it propagate too.
3. **Properties controls** mutate the same items the menu is built from:
   Disable/Hide/Show items, then reopen the menu — the changes are there
   (property updates propagate live; `Hide(true)` removes an item,
   `Hide(false)` restores it).
4. **Cycle Mute state** — the View menu's Mute icon follows `ActionItem.state` (up — mute). Clicking the Mute *item* cycles it too; the bar repaints on the spot (visible-field changes rebuild the bar — the old stale-icon bug, fixed 2026-12-22).
5. **Titles stick**: press *Rename Open* (or any control) and reopen the
   bar — the File/Edit/View/Help titles survive every publish (the old
   M12 title-wipe was fixed 2026-12-21).
6. **Structure is live**: press *Add 'Late' to File* — the File menu grows to
   include it. Press *Replace File children* — the menu rebuilds to just
   New/Open and the Export group drops out. A structural write
   (`AppendActions`/`SetActions`) rebuilds the menu's item tree in place. The
   bar is rebuilt only when something VISIBLE changes (structural
   edits, Hide/Show, rename/disable/state icon) 
   — a re-publish that changes nothing is skipped (the real M12a win).
7. **Async rename (worker)** publishes from a *background goroutine* — safe
   since the menu listeners got the `fyne.Do` + pending-coalescing marshalling
   (M4, 2026-12-22). Watch the log line land ~250 ms later.

## Layout model (by design, not a bug)

- **`isContainer` items** render as ONE entry with a populated `ChildMenu`
  submenu (M1 fixed 2026-12-22 — the old `len<cap` fill guard left every
  submenu permanently empty, macOS native submenus included).
- **Non-container groups** FLATTEN inline (separator + hoisted children) in
  menus, while the Ribbon nests the same tree as submenu buttons — two
  layouts from one tree; the asymmetry is the documented model.
- An item that is both `isContainer` and has a `triggered` callback opens its
  submenu instead of firing the callback (Fyne's own desktop menu-item tap;
  it matches the Ribbon — submenu-open replaces activation everywhere).

## Status

Arc 1 + Arc 2 landed (2026-12-21/22): structural propagation (M13), sticky
titles (M12), minimal bar churn (M12a/M12b), populated submenus (M1),
state-domain safety (M6), single listener registration (M2), publishes that
never touch Fyne off-UI (M4). WASM shows Fyne's in-window bar too (v2.7.4 verified); mobile has none — that is a
Fyne platform fact, not a wesktop gap; the in-canvas popup role of the same
`*fyne.Menu` works everywhere (see `example_ribbon`).
