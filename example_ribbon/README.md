# Ribbon example

Interactive showcase of the wesktop `Ribbon` widget: a toolbar rebuilt
from an `ActionItem` hierarchy. Demonstrates the two ribbon tabs with the
opposite tooltip paths (2 s hover popups on the Home tab, descriptions
routed to a status-bar `ToolTipper` binding on the File tab), MiniWidget
groups, the **auto-layout nesting walk** (the "Levels" group: group →
vertical stack → horizontal sub-row → deepest inline buttons, with
level-5+ items collapsing into popup submenus — "Deep" — and `isContainer`
forcing a popup ("Forced"), plus live promote/demote buttons showing the
`lines`/`cols` thresholds crossing), nested popup submenus (`Save/Export`,
`Import`), a stateful toggle item, hidden/disabled items, live structural
and property updates (`SetActions` / `AppendActions` + root publish,
`SetName`, `Disable`, `Hide`, `SetState`; property-only publishes are
revision-gated no-ops) and the ribbon lifecycle (`Dispose` then rebuild).

## Desktop (native)

From this folder:

```sh
go run .
```

or build a binary first:

```sh
go build .
./example_ribbon        # example_ribbon.exe on Windows
```

## WebAssembly (browser)

Requires the Fyne command line tool (once):

```sh
go install fyne.io/tools/cmd/fyne@latest
```

Then run, from within this example folder:

```sh
fyne serve
```

`fyne serve` compiles the app to WebAssembly, (re)generates the `wasm/`
folder next to `main.go` and serves it at <http://localhost:8080> — use
`--http-port` to pick another port, `Ctrl+C` to stop. There is no separate
"wasm-folder-only" command in the fyne CLI: `fyne serve` is what creates
and refreshes the `wasm/` folder.

## Android (experimental)

Requires the Fyne CLI, an Android SDK (platform-tools and build-tools) plus
an **NDK** (r23 or later) and a JDK 17+. With everything in its default
Windows location (PowerShell), from this folder:

```powershell
$env:ANDROID_HOME="$env:LOCALAPPDATA\Android\Sdk"
$env:ANDROID_SDK_ROOT=$env:ANDROID_HOME
$env:ANDROID_NDK_HOME="$env:LOCALAPPDATA\Android\Sdk\ndk\28.2.13676358"
fyne package -target android --icon Icon.png
```

This produces `Ribbon_Demo.apk` (the app id and name come from
`FyneApp.toml`). Use `fyne package`, not `fyne build` — the current fyne CLI
still emits a host executable for `fyne build -target android`. Install and
start it on a connected device or a running emulator:

```powershell
$adb = "$env:LOCALAPPDATA\Android\Sdk\platform-tools\adb.exe"
& $adb install -r Ribbon_Demo.apk
& $adb shell monkey -p io.github.acs48.wesktop.exampleribbon -c android.intent.category.LAUNCHER 1
```

Notes: debug APKs are large (~120 MB) and gitignored; the ribbon is a
desktop-class widget that shines on tablets — for landscape on the emulator,
run `& $adb shell settings put system user_rotation 1` first.

## Repository notes

- The generated `wasm/` folder is build output and is ignored by git
  (`example_*/wasm/`), so it is not published to GitHub.
