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

// SaveImageToFileWithTheme renders the object off-screen with the given theme
// and shows a native save dialog so the user can choose where to write the PNG.
// The parent window is required to anchor the dialog.
func SaveImageToFileWithTheme(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window, t fyne.Theme) {
	data, err := CaptureToPNGWithTheme(obj, size, t)
	if err != nil {
		dialog.ShowError(err, parent)
		return
	}

	dialog.ShowFileSave(func(writer fyne.URIWriteCloser, werr error) {
		if werr != nil {
			dialog.ShowError(werr, parent)
			return
		}
		if writer == nil {
			return // user cancelled
		}
		defer writer.Close()
		if _, werr := writer.Write(data); werr != nil {
			dialog.ShowError(fmt.Errorf("write failed: %w", werr), parent)
		}
	}, parent)
}

// SaveImageToFile renders the object off-screen using the dark theme and shows
// a native save dialog. It is a convenience wrapper around
// SaveImageToFileWithTheme. Use the WithTheme variant to choose the theme.
func SaveImageToFile(obj fyne.CanvasObject, size fyne.Size, parent fyne.Window) {
	SaveImageToFileWithTheme(obj, size, parent, theme.DarkTheme())
}
