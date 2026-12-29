<p align="center">
  <img src="logo.png" alt="wesktop logo" width="160"/>
</p>

# wesktop

A collection of layouts, widgets, and utilities for building desktop
user interfaces — natively or as a browser (WASM/JS) app, from the same code.
[Built on Fyne](#built-on-fyne), not sponsored/endorsed by Fyne.

The name is a blend of **web** + **desktop**: write your UI once and target both
a native executable and the browser with almost no code changes. It started as
a personal project — used on few personal projects so far — and is published
here for anyone to use.

[![CI](https://github.com/acs48/wesktop/actions/workflows/ci.yml/badge.svg)](https://github.com/acs48/wesktop/actions/workflows/ci.yml)
[![Live demo](https://img.shields.io/badge/Live%20demo%20(WASM)-%E2%96%B6%20GitHub%20Pages-4c1?style=flat)](https://acs48.github.io/wesktop/)
[![Go Reference](https://pkg.go.dev/badge/github.com/acs48/wesktop.svg)](https://pkg.go.dev/github.com/acs48/wesktop)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

<p align="center">
  <img src="wesktop-art-1k.png" alt="wesktop artwork — web and desktop, one toolkit" width="440"/>
</p>

## Table of Contents

- [Why wesktop?](#why-wesktop)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Components](#components)
  - [Layouts](#layouts)
  - [Widgets](#widgets)
  - [Utilities](#utilities)
  - [Data Connector](#data-connector)
  - [Dashboards](#dashboards)
  - [Markdown Renderer](#markdown-renderer)
- [Building for the Web (WASM)](#building-for-the-web-wasm)
- [Android (Experimental)](#android-experimental)
- [Usage Examples](#usage-examples)
- [API Reference](#api-reference)
- [Built on Fyne](#built-on-fyne)
- [A personal project, as-is](#a-personal-project-as-is)
- [License](#license)

---


## Why wesktop?

There is no shortage of cross-platform UI engines, so here is the honest
answer: wesktop exists for one author's pipeline, and it is deliberately
narrow.

- **100% Go**, end to end — application logic, UI and tooling stay in one
  language.
- **A small, usable subset of components** — ribbons, panels, data-driven
  widgets, dashboards — instead of a component universe.
- **Ease of use** — widgets that behave the way the applications built on
  top of them need them to behave.

[Fyne](https://fyne.io/) provided the freedom and the simplicity to build
exactly what was needed, quickly; wesktop is the layer that grew on top
of it. It is not an attempt at the next UI framework — if it fits your
work, use it; if it does not, forget it without regrets.

---

## Installation

```bash
go get github.com/acs48/wesktop
```

Then import it in your Go code:

```go
import "github.com/acs48/wesktop"
```

### Requirements

- Go 1.25 or later
- [Fyne v2](https://fyne.io/)

### Building & Testing

Everything runs from a plain Go install — the test suite uses the Fyne test
driver and needs no display:

```bash
go build ./...
go test -race -cover ./...
```

The examples are self-contained: `go run ./example_widgets` (or `fyne serve`
from inside an example folder for WASM). CI runs the same commands plus
`GOOS=js GOARCH=wasm go build ./...`, `go vet` and `golangci-lint` on Linux
and Windows (macOS joins the matrix once it becomes a target — the code
already builds there).

---

## Quick Start

The fastest way to create a full application shell (ribbon toolbar, sidebar,
status bar) is with `MainWindow`:

```go
package main

import (
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/theme"

    "github.com/acs48/wesktop"
)

func main() {
    a := app.New()
    a.Settings().SetTheme(theme.DefaultTheme())

    // Create a main window with ribbon, sidebar, and status bar
    mw := wesktop.NewMainWindow(a, "My App")

    // Create a ribbon tab with actions
    actions := wesktop.NewActionItem("Home", "Home ribbon", false, false,
        []fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil,
        []*wesktop.ActionItem{
            wesktop.NewActionItem("New", "Create new", true, false,
                []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0,
                func(i int) { /* handle tap */ }, nil),
            wesktop.NewActionItem("Open", "Open file", true, false,
                []fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0,
                func(i int) { /* handle tap */ }, nil),
        },
    )

    ribbon := wesktop.NewRibbonFromActionItem(actions, 60, 20, 2, 2,
        mw.StatusString, mw.Window)
    mw.AddRibbonTab(ribbon.GetTabItem())

    mw.Window.Resize(fyne.NewSize(800, 600))
    mw.ShowAndRun()
}
```

---

## Components

### Layouts

Custom Fyne-compatible layouts for use with `container.New(layout, objects...)`.

| Layout | Description |
|--------|-------------|
| `PaddedBox` | Two objects: background fills container, foreground centered with padding |
| `MaxMinBox` | Two objects: first fills container, second sized to MinSize and centered |
| `MaxMaxBox` | Two objects: both fill the entire container |
| `ShadowedLayout` | Two objects: content with an offset shadow rectangle behind it |
| `EquallySpacedUnpaddedHBox/VBox` | All objects get equal space on the expanding axis, no padding |
| `EquallySpacedPaddedHBox/VBox` | All objects get equal space with Fyne padding between them |
| `ExpandingFirstUnpaddedHBox/VBox` | First object expands to fill remaining space |
| `ExpandingLastUnpaddedHBox/VBox` | Last object expands to fill remaining space |
| `ExpandingFirstPaddedHBox/VBox` | First object expands with padding |
| `ExpandingLastPaddedVBox` | Last object expands with padding |
| `ExpandingAllProportionallyPaddedHBox` | All objects expand proportionally to their MinSize, with padding |
| `GiveUpLastExpandingUnpaddedHBox/VBox` | Last object is sacrificed (hidden, shown back when space returns) when space is insufficient |
| `StackFixedRatioUnpadded/Padded` | Stacked layout: each object keeps the aspect ratio of its own MinSize, centered |
| `StackPadded` | Stacked layout with padding |
| `GridWithSizedColumns` | Single-row grid with a configurable column count and relative column widths |

`ShadowedWidget` wraps any content with a shadow rectangle (`ShadowedLayout`),
and `NewExpandingFirstVBox`/`NewExpandingLastVBox` build ready-made containers
for the expanding layouts. Each type's doc comment specifies its exact
`MinSize`/`Layout` contract, including visibility and undersized-container
handling.

**Example: Using PaddedBox**

```go
bg := canvas.NewRectangle(theme.Color(theme.ColorNameButton))
label := widget.NewLabel("Centered")
c := container.New(&wesktop.PaddedBox{}, bg, label)
```

### Widgets

#### SizableLabel

A label whose font size is derived from the **widget height** instead of
being set directly: pass a target vertical size and the widget iteratively
finds the font size whose rendered text fits it — labels and UI blocks that
share a height value then align without font-size trial and error.
Readability at small heights is at your risk; that is the trade. Multi-line
text (`\n`) splits the configured height across its lines; there is no
automatic word wrapping.

```go
label := wesktop.NewSizableLabel(
    "Hello World",                          // text
    24.0,                                   // widget height (px) — the font auto-fits it
    false,                                  // padded: reserve padding inside the widget
    true,                                   // align center
    theme.Color(theme.ColorNameForeground), // text color
    color.Transparent,                      // background (pass this exact value for none)
    true,                                   // canCompress: truncate "..." to the widget width
    fyne.TextStyle{Bold: true},             // text style
    myWindow.Canvas(),                      // canvas for the hover popup (nil = no popup)
)
label.SetText("New text") // re-fits the font and re-truncates
_ = label.GetFontSize()   // the derived font size
```

`MinSize` height is always the configured size; width is the measured text
plus theme padding, or a 100 px floor when compressible. With
`canCompress`, text that no longer fits truncates with `"..."`, and hovering
the truncated label arms the standard wesktop tooltip dwell — when it
expires, the full text pops up in the label's current style above the
pointer. `Dispose()` (idempotent, safe from any goroutine) cancels an armed
countdown and hides the popup; Ribbon and MiniWidget dispose the label trees
they build, application code should call it for manually detached ones.

By default the label keeps the colors passed to the constructor (its
`theme.Color(...)` arguments are captured, like a detached `canvas.Text`), so
it does **not** recolor on a Fyne theme switch. Call
`label.SetThemeOriented(true)` to opt into regular themed-widget behavior: it
then re-reads the theme foreground (and, unless the background is
`color.Transparent`, the theme background) and re-fits its font on every theme
change. Toggling back off freezes whatever colors are current.

#### FlexButton

The toolkit's workhorse button — the widget every ribbon and menu is built
from. It shows one text and **one icon per state**: each resource passed in
stands for one integer state, and the icon matching the current state is
the visible one (a state beyond the icon count shows no icon). Layout,
tooltips and a tap animation are configurable, and an optional `ActionItem`
binding (any `FlexButtonRefresher`) drives text, description, state, disabled
and hidden live.

```go
btn := wesktop.NewFlexButton(
    "Save",                                    // text
    []fyne.Resource{theme.DocumentSaveIcon()}, // icons
    false,   // text/icon horizontal
    false,   // hide text when space is tight (arms the hover popup)
    false,   // image padded
    false,   // has more icon
    false,   // more icon below
    60.0,    // full height
    20.0,    // text height
    canvas,  // canvas (nil = no tooltip popup)
    func(state int) { /* on tap */ },          // callback
    nil,     // refresher (optional)
    nil,     // tooltip binding (optional)
)
```

**Data-driven (ActionItem binding)** — the button follows the item; taps
report the current state back so the application decides what it means:

```go
mute := wesktop.NewActionItem("Mute", "Toggle audio", false, false,
    []fyne.Resource{theme.VolumeUpIcon(), theme.VolumeMuteIcon()}, // icon per state
    false, false, false, 0, nil, nil)
mute.SetTriggered(func(state int) { mute.SetState((state + 1) % 2) })

btn := wesktop.NewFlexButtonFromActionItem(mute, false, false, false, false, 60, 20, canvas, nil)
mute.SetState(1) // anywhere in the app — even another goroutine: the icon swaps safely
```

**Tooltips** — with no `toolTipper` binding, hovering a button whose label
is hidden pops up its text/description after a 2 s dwell (kept inside the
window's top edge); passing a `binding.String` as `toolTipper` instead
writes hover descriptions into it (status-bar style) and turns the popup
off.

**Ownership** — call `btn.Dispose()` when a button is detached for good:
it stops refresher listeners and cancels pending tooltip countdowns; it is
idempotent and safe from any goroutine. Buttons built by a `Ribbon`, menu or
`MiniWidget` are owned by that parent — don't dispose those yourself. See
[`example_flexbutton`](example_flexbutton/) for a gallery of all variants.

#### MiniWidget

A compact container with an optional header bar containing minimize, close, move,
and more buttons.

```go
mw := wesktop.NewMiniWidget(
    "Panel Title",    // header
    true,             // header on top
    30.0,             // header height
    myContent,        // content
    true,             // shadowed
    true, func(minimized bool) { /* on minimize */ },
    true, func() { /* on close */ },
    false, nil, nil,  // move up/down
    false, nil,       // more button
    nil,              // refresher
    canvas,
)
```

Bound to an `ActionItem` (the `refresher` parameter — what `Ribbon` uses),
the block updates in place: renames retitle the header, `Disable` dims the
whole block behind a translucent veil that also swallows pointer input,
`Hide` collapses the widget, `Minimize` hides the content area and flips the
restore icon (the minimize button writes state back to the item, so every
listener stays in sync). Item setters are safe from any goroutine. Unbound
(`nil` refresher) the widget is purely what you construct.

`Dispose()` releases the header buttons and the content currently
installed (constructor content or the latest `SetContent` one); content
*replaced* by a later `SetContent` stays the caller's property.

#### Ribbon

A ribbon-style toolbar generated from an `ActionItem` hierarchy.

```go
ribbon := wesktop.NewRibbonFromActionItem(
    rootAction,      // *ActionItem hierarchy
    60.0,            // full ribbon height
    20.0,            // text/button size
    2,               // number of lines
    2,               // columns per line
    statusBinding,   // binding.String (optional)
    window,          // fyne.Window
)
```

How the model maps to the UI:

- each **root child** becomes a `MiniWidget` group on the bar;
- **leaf actions** render as `FlexButton`s inside their group;
- a child that is a **container** (`isContainer`) or that has more
  sub-actions than the `lines` threshold renders as a button opening a
  **popup submenu** — submenus nest arbitrarily deep;
- the ribbon listens to the **root** item, and the rebuild is **structural-
  revision-gated**: only a root publish that carries a structural change
  (`SetActions`/`AppendActions` somewhere in the tree) rebuilds the whole bar
  and disposes the outgoing subtree (MiniWidgets, FlexButtons, submenu menus),
  so nothing accumulates across rebuilds; a property-only root publish is a
  no-op for the bar (the bound widgets already updated in place);
- **root publishes are safe from any goroutine**: the rebuild (construction
  + teardown) is marshalled through `fyne.Do` onto the UI goroutine and
  coalesced, so a burst of publishes collapses into one rebuild (same
  contract as `FlexButton`/`MiniWidget`);
- a submenu popup is a single tracked overlay: showing a new submenu, a
  rebuild, or `Dispose` hides the current one, so a stale popup never
  outlives the menu tree it was built from;
- **property setters** (`SetName`, `SetDescription`, `SetState`,
  `Disable`, `Hide`) update bound widgets in place; **structural**
  changes (`SetActions`, `AppendActions`) additionally need a root
  publish — `rootItem.NewDataAvaliable()` — to rebuild the bar;
- the tab title (`GetTabItem().Text`) tracks the root name, but the parent
  Tabs header repaints only on its own next refresh — the ribbon holds no
  Tabs reference to force it;
- call `ribbon.Dispose()` when the ribbon is detached for good. It
  releases the subtree and stops listening; a disposed ribbon never
  rebuilds again, even if the shared item publishes.

[`example_ribbon`](example_ribbon/) is a runnable walkthrough of exactly
this model: tabs, nested submenus, a stateful toggle, live structural and
property updates, both tooltip paths and the dispose/rebuild lifecycle.

#### SideBar

A vertical sidebar that stacks `MiniWidget` panels with draggable splits.
Consecutive minimized panels collapse into one shared header strip, so the
user resizes the region above them; tapping a panel's minimize button rebuilds
the tree, and its move-up/down buttons reorder it.

```go
sideBar := wesktop.NewSideBar(mw1, mw2, mw3)
sideBar.EnableMoveWidget(true)
```

Key behaviors:

- **caller-owned widgets**: the sidebar never disposes a `MiniWidget` or its
  content. `AddWidget` wraps each panel's `OnMinimize`/`OnMoveUp`/`OnMoveDown`
  so the caller's callback fires first, then the sidebar acts; re-adding a
  panel is inert (no duplicate, no double chain), and `RemoveWidget` unwires
  the callbacks back to the caller's originals — dispose the panel yourself
  after detaching it;
- **divider positions persist**: user-dragged split offsets survive a rebuild
  (keyed by the expanded panel closing each region), so minimizing an
  unrelated panel no longer snaps a divider you just positioned;
- **model-driven changes need a nudge**: a bound `ActionItem` minimizing or
  hiding a panel via publish does not reach the sidebar (only the button
  callback does) — call `sideBar.Rebuild()` to resync the grouping;
- `EnableMoveWidget` is the sidebar-wide authority for the move buttons while
  attached and repaints them live;
- **UI goroutine only**: the sidebar is a pure UI container (it registers no
  data-connector listener); drive every method from the UI goroutine.

[`example_widgets`](example_widgets/) SideBar tab demonstrates the full
contract: minimizable/movable panels, the move toggle, add/remove, and the
drag-then-minimize offset check.

#### ListableSearchableWidget

A search bar — plus an optional `moreButton` menu built from an ActionItem
tree — above a selectable list, driven by any model implementing
`ListableSearchable`.

```go
listWidget := wesktop.NewListableSearchableWidget(myDataSource)
```

- the model owns the data, the search filtering and the selection, and
  MUST publish (`NewDataAvaliable()`) on every change it wants displayed;
  publishing is safe from ANY goroutine — the widget marshals through
  `fyne.Do` and coalesces bursts;
- `GetSelected()` returns `-1` for no selection; a stale id past a narrowed
  search result renders as unselected and is restored when back in range;
  `OnSelectedItem` fires for USER selections only — a model-side selection
  change is displayed, never echoed back into the handler;
- returning an actions root from `GetListableSearchableActions()` adds the
  `moreButton` menu; top-level `AppendActions`/`SetActions` on it rebuild
  the menu live, and the popup opens on the canvas from `GetCanvas()`
  (queried at tap time); keep that root stable for the widget's lifetime;
- call `listWidget.Dispose()` when the widget is detached for good: it
  stops listening (model and actions tree) and releases the ActionableMenu
  that listens on your shared items.

[`example_listablesearchable`](example_listablesearchable/) drives a
self-contained in-memory model: live search round-trips, selection
survival across publishes, a background worker publishing from its own
goroutine, and live menu growth.

#### DateTimePicker

Date + time selection composites: `DateTimePicker` (calendar popup over
hour/minute/second entries + status label) and the compact
`MiniDateTimePicker` (calendar popup + one `HH:MM:SS` entry that commits on
Enter — the right choice for `widget.Form` rows, as used by FormGen).

The `onChanged` callback fires on USER changes only — `SetValue` is a silent
programmatic mirror. Edits commit only when the display yields a complete,
valid datetime (empty fields keep the last value, never clamp to `00`);
`SetMinTime`/`SetMaxTime` are enforced on every user commit (out-of-range
attempts are rejected and the display snaps back). Both implement
`fyne.Validatable`: with `SetRequired(true)` an empty picker, partial input
or an out-of-range mirrored value disables the submit button of a hosting
form/dialog.

```go
picker := wesktop.NewMiniDateTimePicker(func(t time.Time) {
    fmt.Printf("Selected: %v\n", t) // user changes only
})
picker.SetMinTime(minT)
picker.SetMaxTime(maxT)
picker.SetRequired(true)
```

#### ShadowedWidget

Wraps any Fyne canvas object with a shadow effect.

```go
shadowed := wesktop.NewShadowedWidget(myWidget)
```

### Utilities

#### ActionItem

The central data model for menus and ribbons. Represents a hierarchical
action with a name, description, one icon per state, disabled/hidden
flags, a trigger callback and optional sub-actions. It is a plain
`DataPublisher` (see [Data Connector](#data-connector)): every wesktop
widget bound to it — `FlexButton`, `MiniWidget`, `ActionableMenu`,
`Ribbon` — updates itself automatically on any change.

```go
action := wesktop.NewActionItem(
    "Save",              // name
    "Save current file", // description
    true,                // show name on the button
    false,               // is container (renders as popup submenu)
    []fyne.Resource{theme.DocumentSaveIcon()}, // icons, one per state
    false,               // disabled
    false,               // hidden
    false,               // minimized
    0,                   // state (visible icon index)
    func(state int) { /* triggered: receives the current state */ },
    []*ActionItem{...},  // sub-actions (nil for leaves)
)
```

Property changes apply to bound widgets immediately:

```go
action.SetName("Save all")        // bound buttons/menus rename themselves
action.SetDescription("...")      // hover tooltip text
action.SetState(1)                // swap the visible icon
action.Disable(true)              // grey out
action.Hide(true)                 // remove from view
```

Structural changes notify that item's own listeners; a rebuilt **Ribbon**
additionally wants a root publish (it renders from the root; menus listen
across their subtree and update from the item's own publish). The rebuild is
gated on a structural-revision counter that only `SetActions`/`AppendActions`
bump, so a property-only root publish costs nothing:

```go
group.AppendActions(leaf1, leaf2) // append sub-actions
group.SetActions(leaf3)           // replace the whole child list
rootItem.NewDataAvaliable()       // Ribbon full rebuild (structural changes only)
```

Threading contract: publishes never touch Fyne objects off the UI goroutine
(wesktop listeners marshal their Fyne work through `fyne.Do`); the item FIELDS
are not synchronized — mutate the tree from one thread (or under your own
lock). A single worker publish at a quiet moment is the simple supported
shape; a continuous worker stream that needs strict finality should wrap its
mutate+publish in one `fyne.Do` (coalescing means only the publish that
enqueued an apply carries the happens-before edge to it — see the
ActionableMenu `#Threading` contract).
The tree must stay acyclic (`SetActions`/`AppendActions` with a self/ancestor
overflow the walkers); `state` is the icon index and must satisfy
`0 <= state < len(resources)` — consumers guard and degrade, they do not
panic. On a tree ROOT the `hidden`/`disabled`/`minimized` flags do not act on
the ribbon tab or the menu-bar slot (only the name is read there; bound child
widgets still honor their own items' flags) — root flags are app state, not
rendered state.

#### ActionableMenu

Turns an `ActionItem` hierarchy into a plain `*fyne.Menu` that stays bound to
the items. Two roles by design (app menu bar / in-canvas popups). Updates are
live and the expensive menu-bar rebuild only fires when something **visible**
changes: a **field** change (rename, disabled, state icon), a **membership**
change (hidden — add/remove an entry) or a **structural** change
(`SetActions`/`AppendActions`, which rebuilds the menu's item tree so added
children appear and removed ones disappear) each refresh the bar; a re-publish
that changes nothing visible does not. (The bar caches each submenu widget for
its lifetime, so even a field change needs the repaint — skipping it left a
state-icon stale until hover; corrected 2026-12-22.)

```go
// app menu bar (native path: OS bar on macOS, Fyne bar on Windows/Linux)
fileMenu := wesktop.NewActionableMenu2(fileGroup) // non-container groups flatten inline
fileMenu.Menu.Label = "File"
window.SetMainMenu(fyne.NewMainMenu(fileMenu.Menu))

// in-canvas popup (the pattern the Ribbon's submenu buttons use)
widget.NewPopUpMenu(fileMenu.Menu, canvas).ShowAtPosition(pos)
```

Behavior notes (post-arc truth, audit closed 2026-12-22; see the runnable
`example_menu`): `isContainer` items render one entry with a **populated**
`ChildMenu` that tracks grow/shrink/hide (macOS maps it to a real native
submenu), non-container groups **flatten inline** (the documented two-layout
model). Menu-bound publishes **never touch Fyne off the UI goroutine**
(`fyne.Do` + coalescing, and an out-of-range `state` keeps the previous icon
instead of crashing). An open `PopUpMenu` snapshots the menu at open —
property updates reach it live through the shared items, structure/membership
changes show when it is reopened; `Menu.Refresh()` rebuilds only window menu
bars, never your popups (the Ribbon dismisses the popups it owns). An item
that is both `isContainer` and `triggered` opens its submenu instead of firing
the callback (submenu-open replaces activation, matching the Ribbon).

#### MainWindow

A ready-made application shell: top ribbon tab bar, a content area whose tabs
each pair a mini-widget `SideBar` rail with your content, and a bottom
status/message/progress bar. You add the content; the frame layout is fixed.

```go
mw := wesktop.NewMainWindow(a, "My App")

// Ribbon tab: a Ribbon's TabItem. Passing mw.StatusString as the ribbon's
// toolTipper shows hovered action descriptions in the bottom bar.
mw.AddRibbonTab(wesktop.NewRibbonFromActionItem(actions, 60, 20, 2, 2,
    mw.StatusString, mw.Window).GetTabItem())

// Content tab: the returned handle is the ONLY way to reach the rail, the
// divider and the tab afterwards.
tab := mw.AddLeftTab("Panel", theme.HomeIcon(), []*MiniWidget{mw1, mw2}, content)
tab.Sidebar.AddWidget(mw3)   // manage panels any time (RemoveWidget/Rebuild/…)
tab.Split.SetOffset(0.25)    // rail/content ratio, default 0.5 — use SetOffset,
                             // not the raw Offset field, from a live handler
mw.SelectLeftTab(tab.TabItem) // tab selection/removal go through the TabItem

mw.SetStatus("Ready") // SetMessage/SetProgress likewise safe from ANY goroutine
mw.ShowAndRun()
```

Contracts: **threading** — `SetStatus`/`SetMessage`/`SetProgress` are safe from
any goroutine (the binding marshals the refresh through `fyne.Do`); everything
structural (tab add/replace, `Sidebar`/`Split` management) is UI-goroutine
only. **Ownership** — the shell never disposes anything you put in it;
MiniWidgets must be detached from the rail (`tab.Sidebar.RemoveWidget`)
BEFORE the caller disposes them. **Shape** — `AddLeftTab` with no panels
starts the rail hidden; icon tabs show icon AND text; a nil tab/content fails
fast with a guard panic; `ProgressFrac` clamps visually to 0..1; the
`MainWindowConfig` family is reserved for the planned `NewMainWindowFromConfig`
(P2-2) and currently unused. Dedicated runnable bench: `example_mainwindow`.

#### FormGenUtility

The zero-wrapper typed setter: tag the exported fields of plain
data-holder structs and the whole form UI is generated — entries, defaults,
validators, radio/check groups, `onchange` callbacks. The value is the code
you do NOT write: the UI get/set layer. Out of the box: `string`(+password)
/`*string`, all signed int and float widths (+pointers), `bool` (checkbox or
radio/check group member), `*bool` tri-state, `time.Time` (a
`MiniDateTimePicker` row), `time.Duration`, `[]string`, and named int types
as dropdowns (`options=[A|||B|||C]`). Untagged/unsupported fields are
skipped.

```go
type LogLevel int

type Config struct {
    BaseURL   string    `formgen:"desc=[Base URL];default=[http://localhost:8080];isrequired"`
    Port      int       `formgen:"desc=[Port];default=[8080];min=[1];max=[65535]"`
    Level     LogLevel  `formgen:"desc=[Log level];options=[Debug|||Info|||Error];onchange=[OnLevel]"`
    StartTime time.Time `formgen:"desc=[Start time];default=[now];tab=[Timing]"`
}

func (c *Config) OnLevel(v LogLevel, err error) { /* USER edits only — named-int arg */ }

var cfg Config
fgu := wesktop.NewFormGenDialog([]interface{}{&cfg}, "Config", "OK", "Cancel",
    func(confirmed bool) { /* UI goroutine, AFTER the submit wrote the fields */ },
    w, fyne.NewSize(480, 360))

fgu.ShowScrollableDialog(wesktop.KeepStruct) // or GetDialog / ShowTabbedScrollableDialog / GetWidget
```

Four presentations (flat dialog, scrollable, tabbed by the `tab` tag,
embeddable `widget.Form`) share ONE field-widget set — show one at a time.
Pass struct POINTERS (by-value entries are skipped with a WARN: the copy
could not receive values). `onchange` fires on real user interaction only —
construction, `OverrideEntry`, `ResetStruct` and keep-values syncs never
echo. Entries failing validation are skipped at submit.

Threading: a plain Fyne composite — **UI-goroutine-only, no internal
synchronization**; the bound struct is UI-owned. `OnSubmit`/`onchange` run
on the UI goroutine (`OnSubmit` after the submit writes), which makes them
the safe hand-off point: COPY the fields you need and pass the copy to your
worker. Sharing the live struct across goroutines is caller duty — the next
submit writes through an outside reader (full contract: the
`FormGenUtility` godoc §Threading and ownership; runnable:
`example_formgen`).

Need worker-side consumption without sharing the live structs?
`fgu.EnableDataConnector()` switches on the safe pattern: every CONFIRMED
submit refreshes an internally synchronized snapshot of the tagged fields
and publishes a `NewDataAvaliable()` (FormGenUtility is a
`DataPublisher`); workers `AddListener`, signal their goroutine, and pull
private copies with `fgu.GetData(i)` / `fgu.CopyOut(i, &dest)` /
`wesktop.FormGenCopyOf[T](fgu)` — untagged/unexported fields arrive zero in
the copy. `OnSubmit` keeps working unchanged alongside it. Contract: the
godoc §DataConnector mode.

#### Platform frame — clipboard, picker, save

The single entry points for copy/paste, file open and PNG save that behave
on BOTH wasm and desktop — raw Fyne cannot do this on wasm (its file dialogs
there are silent no-ops that never invoke the callback, and its clipboard
panics the module when `navigator.clipboard` is missing, e.g. over plain
HTTP). `wesktop.CopyText(text, cb)` / `wesktop.PasteText(cb)` report every
outcome through `cb` (sentinels `ErrClipboardUnavailable`,
`ErrClipboardAccessDenied`, `ErrClipboardEmpty`); `wesktop.IsClipboardAvailable()`
probes the insecure-context limit up front. `wesktop.ShowNativeFilePicker`
delivers the picked file as a `fyne.URIReadCloser` — read failures fire the
callback with an error; browser cancel cannot be detected and fires nothing
(the same observable contract as desktop's cancel handling; `WithDone` adds
a mirror callback). `wesktop.SaveImageToFile` shows the native dialog on
desktop and triggers a blob download on wasm; `SaveImageToFileWithDone`
reports capture/write failures to the caller, and the `SaveImageToFileAs`
family names the file (dialog pre-fill on desktop, download name on wasm).
All frame calls run on the UI
goroutine; wasm callbacks are dispatched to it via `fyne.Do` (picker `cb`
excepted: browser goroutine, docs say so). Runnable bench + WASM checklist:
`example_platform`.

### Data Connector

The `dataconnector` subpackage provides the publisher/listener pattern that
powers reactive updates across wesktop (`ActionItem`, ribbons, menus, dashboard
charts, widget refreshers).

| Type | Role |
|------|------|
| `DataPublisher` / `DataPublisherBase` | Notifies registered listeners when data changes (`NewDataAvaliable()`) and manages the listener set |
| `DataListener` / `DataListenerBase` | Receives notifications through `NewDataReader()`; embed the base for `StopListening()` / `IsListening()` |

Notifications are push-then-pull: the publisher signals *that* data changed,
and each listener fetches the fresh state inside `NewDataReader()`. A listener
whose callback returns `false` is unregistered automatically at the end of the
notification pass, so dead listeners clean themselves out of every publisher
they were registered with — no one needs to carry publisher references around.

```go
import "github.com/acs48/wesktop/dataconnector"

type Gauge struct {
    dataconnector.DataListenerBase // provides StopListening() / IsListening()
}

func (g *Gauge) NewDataReader() bool {
    if !g.IsListening() {
        return false // publisher unregisters g after this pass
    }
    // pull fresh data from the publisher and refresh the UI
    return true
}

pub := &dataconnector.DataPublisherBase{}
g := &Gauge{}

pub.AddListener(g)
pub.NewDataAvaliable() // notifies all registered listeners

g.StopListening()      // listener-side teardown: no publisher reference needed,
                       // g is auto-removed on the next notification pass
```

**Why not `fyne.io/fyne/v2/data/binding`?** With Fyne's bindings, every
subscriber must hold a reference to the binding *and* to the exact listener
token and remember to call `RemoveListener` before it dies — if it doesn't,
the binding keeps a strong reference to the dead widget forever. `dataconnector`
inverts the cleanup direction: the listener declares its own death
(`StopListening()`, or returning `false` from `NewDataReader()`) and the
publisher sweeps it away. This removes the reference bookkeeping that makes
long-lived data sources prone to leaking short-lived UI objects. Bindings are
still the better fit when you need typed values or `bind` combinators;
`dataconnector` is for "tell me that something changed, I'll go read it."

The publisher is safe for concurrent use: `AddListener`, `RemoveListener` and
`StopListening` may be called from other goroutines and even from inside a
`NewDataReader()` callback (see the package documentation for the full
notification contract). `RemoveListener` unregisters all registrations of a
listener. Use `RemoveListener` when you need deterministic release — the
automatic sweep happens on the next notification. The method name
`NewDataAvaliable` is a legacy spelling kept for API compatibility.

`dataconnector` itself has **no Fyne dependency**: callbacks run on the
goroutine that called `NewDataAvaliable()`, so the pattern also works in plain
Go programs (background data pumps, headless services). Listeners that touch
Fyne UI state are responsible for wrapping the UI part of their `NewDataReader()`
in `fyne.Do` — the package intentionally does no thread marshalling for you
(see the package documentation for the `DoAndWait` deadlock caveat).

#### UIReceiverBase

For the worker → UI direction, `wesktop.UIReceiverBase` (root package —
`dataconnector` stays Fyne-free by design) is the embeddable receiver
template that owns the `fyne.Do` knowledge for you: the liveness answer
stays synchronous on the publishing goroutine, the work runs on the UI
goroutine from ANY publisher thread, bursts coalesce to one latest-wins
pass, and work queued before `StopListening` is inert. One receiver per
publisher keeps identity and unsubscribe granularity clean.

```go
type statusSink struct{ wesktop.UIReceiverBase } // trivial: implement nothing

sink := &statusSink{}
sink.OnData = func() { label.SetText(worker.LastResult()) } // UI thread only
worker.AddListener(sink)                                    // *UIReceiverBase is a DataListener
// custom receivers, one line:  func (v *view) NewDataReader() bool { return v.Schedule(v.refresh) }
```

The emitter side keeps its own contract: `fyne.Do` orders Fyne access, never
your data — the worker must guard its results with its own mutex, or (best
with coalescing) publish by swapping an immutable snapshot that `OnData`
pulls. Pair it with FormGen's `EnableDataConnector` (above) for the UI →
worker direction: copy out at the boundary, single writer per side, one
marshal point — runnable end to end in `example_formgen` card 6.

#### FormGenWorker

`wesktop.FormGenWorker[In, Out]` wraps that ENTIRE round trip in one
generic object: it listens to a FormGenUtility's DataConnector publishes,
pulls the latest confirmed `In` snapshot on a worker goroutine, runs your
job there, and delivers the latest result back on the UI goroutine — no
channels, locks or `fyne.Do` in user code.

```go
w := wesktop.NewFormGenWorker[ServerConfig, Report](fgu,
    func(cfg ServerConfig, ctx context.Context) Report { return compute(cfg, ctx) }, // worker goroutine — no Fyne
    func(r Report) { label.SetText(r.Summary) },                                     // UI goroutine, coalesced latest-wins
)
w.Start() // Stop()/Start() resumable; Running(), Latest() from any goroutine
```

`Start` enables DataConnector mode and guard-panics when no bound struct
has type `In`. The loop is PREEMPTIVE single-flight: a new confirm cancels
the in-flight job's context and restarts with the newest snapshot — a
replaced job's result is discarded, so the newest confirm always wins and a
stale result can never surface (watch `example_worker` re-confirm while the
job sleeps). A well-behaved job selects on `ctx.Done()`; one that ignores
it cannot corrupt output, only waste CPU. Panicking jobs are WARN-logged
and their cycle dropped (the worker survives); errors belong inside `Out`.
The bridge is itself a `DataPublisher` of `Out` (`Latest()` pull) for your
own listeners. Dedicated runnable: `example_worker`; also demoed in
`example_formgen` card 7.

### Dashboards

The `dashboards` subpackage provides chart and gauge widgets for building web and
desktop dashboards. Works with both desktop and WASM targets.

```go
import "github.com/acs48/wesktop/dashboards"
```

| Widget | Description |
|--------|-------------|
| **BarGraph** | Vertical or horizontal bar chart with animated transitions, auto-scaling, and custom colors |
| **Tachometer** | Gauge/tachometer with configurable colored zones, tick marks, and animated needle |
| **CircularProgress** | Ring/circular progress indicator with percentage display and animated ring |
| **DonutChart** | Donut/pie chart with optional legend, segment labels, and values |
| **RadarChart** | Spider/radar chart supporting multiple data series with grid and legend |
| **BulletGraph** | Performance indicator with qualitative zones, a measure bar, and a target marker |
| **SparkLine** | Line/area chart with 4 modes (line, line+points, filled area, smooth area), grid, labels, min/max markers, and animated drawing |
| **KPICard** | Summary metric card with large value display, delta indicator (up/down/neutral), trend sparkline, status coloring, and animated value transitions |

**BarGraph Example:**

```go
barGraph := dashboards.NewBarGraph("Sales", dashboards.BarOrientationVertical)
barGraph.SetScaleMax(100)
barGraph.SetEntries([]dashboards.BarEntry{
    {Label: "Jan", Value: 20, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
    {Label: "Feb", Value: 40, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
    {Label: "Mar", Value: 60, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
})
// Auto-scale (max based on highest bar): barGraph.SetScaleMax(0)
```

**Tachometer Example:**

```go
tacho := dashboards.NewTachometer("Speed", 0, 240, 120)
tacho.SetUnit(" km/h")
tacho.AddZone(0, 120, color.NRGBA{R: 50, G: 200, B: 50, A: 255})
tacho.AddZone(120, 180, color.NRGBA{R: 255, G: 200, B: 50, A: 255})
tacho.AddZone(180, 240, color.NRGBA{R: 220, G: 50, B: 50, A: 255})
```

See the [`example_dashboards`](example_dashboards/) directory for a complete
working demo, and [dashboards/README.md](dashboards/README.md) for full details.

### Markdown Renderer

The `markdownrenderer` subpackage renders Markdown (via
[goldmark](https://github.com/yuin/goldmark)) into Fyne canvas objects, including
tables and code blocks.

```go
import "github.com/acs48/wesktop/markdownrenderer"

view := markdownrenderer.NewMarkdownContainer(source, myWindow)
```

---

## Building for the Web (WASM)

wesktop keeps its WASM and native builds in sync through build-tag-separated
files (clipboard, picker, save). To produce a browser bundle:

```bash
GOOS=js GOARCH=wasm go build -o site/app.wasm ./example_widgets
```

Then serve `app.wasm` together with Go's `wasm_exec.js` (copy it with
`cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/`) and a small index.html
that instantiates it — the per-example bundles `fyne serve` generates are a
good template. The same code also builds for a native desktop target with a
plain `go build`.

### Live demo site

**▶ [Open the live demo — acs48.github.io/wesktop](https://acs48.github.io/wesktop/)**
(first visit ≈37 MB, WebGL required; needs a browser tab you can focus).

The toolkit's showcase — `example_app` — is a single wasm build published as a
static site via GitHub Pages (Actions deploys; the binary never enters the
repository). It is a MainWindow shell whose left tabs host the seven big
examples (Widgets, Layouts, Searchable list, FormGen, Worker, Platform,
Shell), so the whole demo is one ≈37 MB download. Rebuild locally with
`bash web/build.sh` (output in the gitignored `web/dist/`); the Pages workflow
runs on release tags and manual dispatch.

---

## Android (Experimental)

Fyne cross-compiles wesktop applications to Android APKs. Android support is
**experimental**: the toolkit renders, animates and responds to touch on
Android, but its layouts are desktop-class, so tablets — preferably in
landscape — are the natural fit.

Requirements:

- The [Fyne command line tool](https://docs.fyne.io/started/install):
  `go install fyne.io/tools/cmd/fyne@latest`
- An Android SDK (platform-tools, build-tools) and an **NDK** (r23 or later),
  e.g. `sdkmanager "ndk;28.2.13676358"`
- A JDK (17 or later)

From an example folder that has a `FyneApp.toml` — currently
[`example_flexbutton`](example_flexbutton/) and
[`example_ribbon`](example_ribbon/) — with the SDK at its default location
(PowerShell):

```powershell
$env:ANDROID_HOME="$env:LOCALAPPDATA\Android\Sdk"
$env:ANDROID_SDK_ROOT=$env:ANDROID_HOME
$env:ANDROID_NDK_HOME="$env:LOCALAPPDATA\Android\Sdk\ndk\28.2.13676358"
fyne package -target android --icon Icon.png
```

Use `fyne package`; the current `fyne build -target android` still produces a
host executable. Install and launch the resulting debug APK:

```powershell
& "$env:LOCALAPPDATA\Android\Sdk\platform-tools\adb.exe" install -r FlexButton_Demo.apk
& "$env:LOCALAPPDATA\Android\Sdk\platform-tools\adb.exe" shell monkey -p io.github.acs48.wesktop.exampleflexbutton -c android.intent.category.LAUNCHER 1
```

Known caveats: debug APKs are large (~120 MB), the first cross-build compiles
all CGO dependencies and is slow, and some visual glitches remain. Generated
`*.apk` files are ignored by git, and each example README carries the same
step-by-step instructions.

---

## Usage Examples

Each example can be run independently:

| Example | Command |
|---------|---------|
| **The app** — all demos in one shell | `go run ./example_app` |
| Layouts | `go run ./example_layouts` |
| Widgets | `go run ./example_widgets` |
| Application shell (MainWindow) | `go run ./example_mainwindow` |
| FlexButton | `go run ./example_flexbutton` |
| Ribbon | `go run ./example_ribbon` |
| Native menus from one tree | `go run ./example_menu` |
| Model-driven searchable list | `go run ./example_listablesearchable` |
| Form Generator | `go run ./example_formgen` |
| FormGenWorker round trip | `go run ./example_worker` |
| Platform frame (clipboard/picker/save) | `go run ./example_platform` |
| DateTimePicker | `go run ./example_datetimepicker` |
| Dashboards | `go run ./example_dashboards` |

---

## API Reference

For the complete API documentation, see
[pkg.go.dev](https://pkg.go.dev/github.com/acs48/wesktop).

---

## Built on Fyne

wesktop does not exist without [Fyne](https://fyne.io). It is a companion
layer that builds on Fyne through its public API — not a fork, not a
competitor, and not a replacement for it.

- Fyne — the toolkit, its name and its branding — belongs to the Fyne
  developers and contributors (BSD 3-Clause licensed). wesktop is an
  independent, unofficial project: it is not affiliated with, endorsed by,
  or sponsored by the Fyne project.
- Everything that works well here stands on Fyne's foundation; anything
  that works poorly is wesktop's own fault.
- All wesktop code is original work by its author, written against Fyne's
  public API. The only third-party derivations are the small Go standard
  library helpers listed under [License → Third-Party
  Notices](#third-party-notices).
- Fyne's BSD 3-Clause license expressly permits building, publishing and
  even commercializing software like this, provided attribution is
  preserved — which this page, [LICENSE](LICENSE) and [NOTICE](NOTICE) do.
- If a current Fyne release already offers a built-in way to do something
  wesktop provides, prefer upstream. Fyne moves quickly, and nothing here
  claims to be a better mousetrap than the toolkit it stands on.

---

## A personal project, as-is

wesktop is a personal project — personal applications were and are built
with it — published openly **without warranty and without any support
obligation**. There is no roadmap, no release cadence and no promise of
activity: updates arrive when the author needs them, and issues or pull
requests are read, nothing more.

Publishing it is about keeping it alive, not about a support contract: it
is MIT-licensed, so if the repository ever goes quiet it remains yours to
keep, fork and maintain. The MIT "AS IS" clause is not boilerplate here —
it is the entire deal.

---

## Author

Carlo Seghi ([@acs48](https://github.com/acs48)).

## License

This project is licensed under the MIT License - see the
[LICENSE](LICENSE) file for details.

### Third-Party Notices

wesktop builds on these open source projects, each remaining under its own
license; wesktop copies none of their source — the Go toolchain fetches
every dependency together with its license file:

| Project | License | Where it is used |
|---------|---------|------------------|
| [Fyne](https://fyne.io/) v2 | BSD 3-Clause | the toolkit this project builds on |
| [goldmark](https://github.com/yuin/goldmark) | MIT | Markdown parsing in `markdownrenderer` |
| [logutil](https://github.com/acs48/logutil) | MIT | logging (same author's companion module) |

The only code derived from elsewhere is vendored: portions of
`utility_formgen.go` (the extended duration parsing/formatting helpers) are
derived from the Go standard library `time` package and are used under the
Go BSD-3-Clause license, Copyright (c) 2009 The Go Authors. See the
[NOTICE](NOTICE) file and the attribution comment in that source file for
the full license text.
