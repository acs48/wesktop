// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build !js && !wasm

package wesktop

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
)

// saveImageWithDialog captures the PNG and drives the native save dialog.
// done is required and fires exactly once (write, write/close/dialog/capture
// error, or user cancel as nil). name == "" leaves the dialog's own default.
// Rendering is synchronous on the calling goroutine — a large canvas can
// delay the dialog for a noticeable fraction of a second.
func saveImageWithDialog(obj fyne.CanvasObject, size fyne.Size, name string, parent fyne.Window, t fyne.Theme, done func(error)) {
	data, err := CaptureToPNGWithTheme(obj, size, t)
	if err != nil {
		dialog.ShowError(err, parent)
		done(err)
		return
	}

	fd := dialog.NewFileSave(func(writer fyne.URIWriteCloser, werr error) {
		if werr != nil {
			dialog.ShowError(werr, parent)
			done(werr)
			return
		}
		if writer == nil {
			done(nil) // user cancelled
			return
		}
		defer func() {
			if cerr := writer.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				err := fmt.Errorf("save failed: %w", werr)
				dialog.ShowError(err, parent)
				done(err)
			} else {
				done(nil)
			}
		}()
		_, werr = writer.Write(data)
	}, parent)
	if name != "" {
		fd.SetFileName(name)
	}
	fd.Show()
}

// SaveImageToFileWithTheme renders the object off-screen with the given theme
// and shows a native save dialog so the user can choose where to write the PNG.
// The parent window is required to anchor the dialog.
func SaveImageToFileWithTheme(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window, t fyne.Theme) {
	saveImageWithDialog(obj, size, "", parent, t, func(error) {})
}

// SaveImageToFileWithDone is SaveImageToFileWithTheme plus a required done
// callback that reports the outcome to the caller: it fires exactly once with
// a nil error when the PNG was written (or the user cancelled) and with a
// non-nil error when the capture or the write failed — the same errors the
// dialogs show. Errors otherwise only reach the dialog, so headless or
// logging callers use this variant.
func SaveImageToFileWithDone(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window, t fyne.Theme, done func(error)) {
	if done == nil {
		panic("wesktop: SaveImageToFileWithDone requires a non-nil callback")
	}
	saveImageWithDialog(obj, size, "", parent, t, done)
}

// SaveImageToFileAs renders the object off-screen using the dark theme and
// shows a native save dialog pre-filled with the suggested name (empty name
// keeps the dialog default). Use the WithTheme/WithDone variants for theme
// and outcome reporting.
func SaveImageToFileAs(obj fyne.CanvasObject, size fyne.Size, name string, parent fyne.Window) {
	saveImageWithDialog(obj, size, name, parent, theme.DarkTheme(), func(error) {}) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}

// SaveImageToFileAsWithDone is SaveImageToFileAs plus a required done
// callback that fires exactly once (see SaveImageToFileWithDone).
func SaveImageToFileAsWithDone(obj fyne.CanvasObject, size fyne.Size, name string, parent fyne.Window, done func(error)) {
	if done == nil {
		panic("wesktop: SaveImageToFileAsWithDone requires a non-nil callback")
	}
	saveImageWithDialog(obj, size, name, parent, theme.DarkTheme(), done) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}

// SaveImageToFile renders the object off-screen using the dark theme and shows
// a native save dialog. It is a convenience wrapper around
// SaveImageToFileWithTheme. Use the WithTheme variant to choose the theme,
// or the As variants to suggest a file name.
func SaveImageToFile(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window) {
	SaveImageToFileWithTheme(obj, size, parent, theme.DarkTheme()) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}
