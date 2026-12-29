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
// cb is required and must not be nil. The callback receives a reader for the
// selected file and a nil error, or (nil, nil) when the user cancels; on a
// dialog error it receives a nil reader and a non-nil error. The parent
// window anchors the dialog.
func ShowNativeFilePicker(cb func(reader fyne.URIReadCloser, err error), parent fyne.Window) {
	if cb == nil {
		panic("wesktop: ShowNativeFilePicker requires a non-nil callback")
	}
	ShowNativeFilePickerWithDone(func(r fyne.URIReadCloser, err error) { cb(r, err) }, nil, parent)
}

// ShowNativeFilePickerWithDone is ShowNativeFilePicker plus an optional
// done callback invoked exactly when cb is invoked — with a nil error
// alongside a non-nil reader or a (nil, nil) cancel, and with the same
// non-nil error as a failed cb. It may be nil.
func ShowNativeFilePickerWithDone(cb func(reader fyne.URIReadCloser, err error), done func(error), parent fyne.Window) {
	if cb == nil {
		panic("wesktop: ShowNativeFilePickerWithDone requires a non-nil callback")
	}
	dialog.ShowFileOpen(func(r fyne.URIReadCloser, err error) {
		cb(r, err)
		if done != nil {
			done(err)
		}
	}, parent)
}
