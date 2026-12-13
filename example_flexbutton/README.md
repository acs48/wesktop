# FlexButton example

Interactive showcase of the wesktop `FlexButton` widget: layout variants
(vertical, horizontal, icon-only, "more" indicator, disabled), per-state
icons driven by an `ActionItem`, live updates via `ActionItem` setters, and
both tooltip paths (2 s hover popup, and a `ToolTipper` binding routed to
the status bar). See `README.md` of `example_ribbon` for the widget in its
toolbar context.

## Desktop (native)

From this folder:

```sh
go run .
```

or build a binary first:

```sh
go build .
./example_flexbutton        # example_flexbutton.exe on Windows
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

This produces `FlexButton_Demo.apk` (the app id and name come from
`FyneApp.toml`). Use `fyne package`, not `fyne build` — the current fyne CLI
still emits a host executable for `fyne build -target android`. Install and
start it on a connected device or a running emulator:

```powershell
$adb = "$env:LOCALAPPDATA\Android\Sdk\platform-tools\adb.exe"
& $adb install -r FlexButton_Demo.apk
& $adb shell monkey -p io.github.acs48.wesktop.exampleflexbutton -c android.intent.category.LAUNCHER 1
```

Notes: debug APKs are large (~120 MB) and gitignored; desktop-class layouts
suit tablets best — for landscape on the emulator, run
`& $adb shell settings put system user_rotation 1` first.

## Repository notes

- The generated `wasm/` folder is build output and is ignored by git
  (`example_*/wasm/`), so it is not published to GitHub.
