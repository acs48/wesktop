// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build js

package wesktop

import (
	"syscall/js"
)

// isClipboardAvailable checks if the browser's Clipboard API is available
// and can be used. Returns false if running in an insecure context (HTTP
// non-localhost) where clipboard access is blocked by the browser.
func IsClipboardAvailable() bool {
	window := js.Global()
	//document := window.Get("document")

	// Check if navigator.clipboard exists
	clipboard := window.Get("navigator").Get("clipboard")
	if clipboard.IsUndefined() {
		return false
	}

	// Check if writeText method exists
	writeText := clipboard.Get("writeText")
	if writeText.IsUndefined() {
		return false
	}

	// Additional safety check: try to detect if we're in a secure context
	// Browsers block clipboard API in non-secure contexts (HTTP except localhost)
	isSecureContext := window.Get("isSecureContext")
	if !isSecureContext.IsUndefined() {
		if !isSecureContext.Bool() {
			return false
		}
	}

	return true
}
