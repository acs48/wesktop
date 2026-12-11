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
)

// jsLogWasm writes a message to the browser console for debugging.
func jsLogWasm(msg string) {
	js.Global().Get("console").Call("log", "[save_wasm] "+msg)
}

// SaveImageToFileWithTheme renders the object off-screen with the given theme
// and triggers a PNG download in the browser via a temporary blob URL and
// anchor click. The parent window is unused on wasm but kept for API parity
// with the desktop implementation.
func SaveImageToFileWithTheme(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window, t fyne.Theme) {
	data, err := CaptureToPNGWithTheme(obj, size, t)
	if err != nil {
		js.Global().Get("console").Call("error", "[save_wasm] capture failed: "+err.Error())
		return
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
	a.Set("download", "dashboard.png")
	document.Get("body").Call("appendChild", a)
	a.Call("click")
	document.Get("body").Call("removeChild", a)
	js.Global().Get("URL").Call("revokeObjectURL", url)
	jsLogWasm("PNG download triggered")
}

// SaveImageToFile renders the object off-screen using the dark theme and
// triggers a PNG download in the browser. It is a convenience wrapper around
// SaveImageToFileWithTheme. Use the WithTheme variant to choose the theme.
func SaveImageToFile(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window) {
	SaveImageToFileWithTheme(obj, size, parent, theme.DarkTheme())
}
