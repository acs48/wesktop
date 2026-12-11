// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build !js && !wasm

package wesktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

// ShowNativeFilePicker opens the native file-open dialog on desktop platforms.
// The callback receives a reader for the selected file, or nil when the user
// cancels. The parent window anchors the dialog.
func ShowNativeFilePicker(cb func(reader fyne.URIReadCloser, err error), parent fyne.Window) {
	dialog.ShowFileOpen(func(r fyne.URIReadCloser, err error) {
		cb(r, err)
	}, parent)
}
