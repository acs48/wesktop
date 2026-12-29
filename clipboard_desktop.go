// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build !js && !wasm

package wesktop

import (
	"fyne.io/fyne/v2"
)

// IsClipboardAvailable always returns true on desktop platforms
// where clipboard access is always available.
func IsClipboardAvailable() bool {
	return true
}

// CopyText places text on the system clipboard and reports the result
// through cb. cb is required and must not be nil. The call must run on the
// UI goroutine (the native clipboard is main-thread-only); it is synchronous
// there and cb receives a nil error on the calling goroutine. This is the
// cross-platform entry point that keeps calling code identical on desktop
// and wasm; on wasm CopyText is asynchronous and can fail, see the
// clipboard_wasm.go documentation.
func CopyText(text string, cb func(error)) {
	if cb == nil {
		panic("wesktop: CopyText requires a non-nil callback")
	}
	fyne.CurrentApp().Clipboard().SetContent(text)
	cb(nil)
}

// PasteText reads the system clipboard and reports the text through cb. cb
// is required and must not be nil. The call must run on the UI goroutine;
// it is synchronous there and cb always receives a nil error. An empty
// clipboard arrives as an empty string, never as ErrClipboardEmpty (that
// sentinel is wasm-only).
func PasteText(cb func(string, error)) {
	if cb == nil {
		panic("wesktop: PasteText requires a non-nil callback")
	}
	cb(fyne.CurrentApp().Clipboard().Content(), nil)
}
