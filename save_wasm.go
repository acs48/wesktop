// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build js || wasm

package wesktop

import (
	"syscall/js"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/acs48/logutil"
)

// defaultWasmDownloadName is used when no file name is supplied (the
// historical fixed name of every wasm save).
const defaultWasmDownloadName = "dashboard.png"

// saveImageToBrowserDownload captures the PNG and triggers a browser
// download via a temporary blob URL and anchor click. done is required and
// fires exactly once and synchronously (capture failure or download
// triggered). name == "" keeps the default download name.
func saveImageToBrowserDownload(obj fyne.CanvasObject, size fyne.Size, name string, t fyne.Theme, done func(error)) {
	data, err := CaptureToPNGWithTheme(obj, size, t)
	if err != nil {
		logutil.Warn("save", "capture failed: %v", err)
		done(err)
		return
	}
	if name == "" {
		name = defaultWasmDownloadName
	}

	// Move the PNG bytes into a JavaScript Uint8Array.
	uint8Array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(uint8Array, data)

	// Wrap in a Blob of MIME type image/png.
	blobParts := js.Global().Get("Array").New(uint8Array)
	blob := js.Global().Get("Blob").New(blobParts, map[string]any{"type": "image/png"})

	// Create a temporary object URL and an anchor to trigger the download.
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	document := js.Global().Get("document")
	a := document.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", name)
	document.Get("body").Call("appendChild", a)
	a.Call("click")
	document.Get("body").Call("removeChild", a)

	// Revoking in the SAME task as the click can race the browser's download
	// start (PF-L3): defer one timer turn while the fetch begins.
	var revokeFunc js.Func
	revokeFunc = js.FuncOf(func(this js.Value, args []js.Value) any {
		js.Global().Get("URL").Call("revokeObjectURL", url)
		revokeFunc.Release()
		return nil
	})
	js.Global().Call("setTimeout", revokeFunc, 1000)

	logutil.Debug("save", "PNG download triggered (%s, %d bytes)", name, len(data))
	done(nil)
}

// SaveImageToFileWithTheme renders the object off-screen with the given theme
// and triggers a PNG download in the browser via a temporary blob URL and
// anchor click. The parent window is unused on wasm but kept for API parity
// with the desktop implementation. Rendering is synchronous on the calling
// (UI) goroutine — a large canvas can block it for a noticeable fraction of
// a second.
func SaveImageToFileWithTheme(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window, t fyne.Theme) {
	saveImageToBrowserDownload(obj, size, "", t, func(error) {})
}

// SaveImageToFileWithDone is SaveImageToFileWithTheme plus a required done
// callback that reports the outcome to the caller: it fires exactly once and
// synchronously, with a nil error when the download was triggered and with a
// non-nil error when the off-screen capture failed. On wasm a failed save is
// otherwise invisible to the caller (there is no dialog and the browser never
// rejects the download), so headless or logging callers use this variant.
func SaveImageToFileWithDone(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window, t fyne.Theme, done func(error)) {
	if done == nil {
		panic("wesktop: SaveImageToFileWithDone requires a non-nil callback")
	}
	saveImageToBrowserDownload(obj, size, "", t, done)
}

// SaveImageToFileAs renders the object off-screen using the dark theme and
// triggers a PNG download named name (empty name keeps the default
// "dashboard.png"). Rendering is synchronous on the calling goroutine;
// report failures through SaveImageToFileAsWithDone.
func SaveImageToFileAs(obj fyne.CanvasObject, size fyne.Size, name string, parent fyne.Window) {
	saveImageToBrowserDownload(obj, size, name, theme.DarkTheme(), func(error) {}) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}

// SaveImageToFileAsWithDone is SaveImageToFileAs plus a required done
// callback that fires exactly once (see SaveImageToFileWithDone).
func SaveImageToFileAsWithDone(obj fyne.CanvasObject, size fyne.Size, name string, parent fyne.Window, done func(error)) {
	if done == nil {
		panic("wesktop: SaveImageToFileAsWithDone requires a non-nil callback")
	}
	saveImageToBrowserDownload(obj, size, name, theme.DarkTheme(), done) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}

// SaveImageToFile renders the object off-screen using the dark theme and
// triggers a PNG download in the browser. It is a convenience wrapper around
// SaveImageToFileWithTheme. Use the WithTheme variant to choose the theme,
// or the As variants to name the download.
func SaveImageToFile(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window) {
	SaveImageToFileWithTheme(obj, size, parent, theme.DarkTheme()) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}
