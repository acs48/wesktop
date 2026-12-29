// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	oserror "errors"
)

// Sentinel errors reported by CopyText and PasteText. Callers should test
// them with errors.Is; platform implementations may wrap them with more
// detail.
var (
	// ErrClipboardUnavailable means the clipboard cannot be reached at all
	// in the current environment. On wasm this is the insecure-context
	// class: browsers remove navigator.clipboard when the page is served
	// over plain HTTP from a non-localhost origin, and a raw Fyne
	// clipboard call there fails hard (it kills the wasm module).
	// IsClipboardAvailable reports the same condition.
	ErrClipboardUnavailable = oserror.New("wesktop: clipboard not available in this context (needs HTTPS or localhost)")

	// ErrClipboardAccessDenied means the clipboard API exists but the
	// browser refused the operation: a clipboard-write/clipboard-read
	// permission policy, a document without focus, or a user gesture the
	// browser did not count. The operation should be retried from a real
	// user interaction on a focused page.
	ErrClipboardAccessDenied = oserror.New("wesktop: clipboard access denied by the browser")

	// ErrClipboardEmpty means PasteText succeeded but the clipboard holds
	// no text convertible to a string.
	ErrClipboardEmpty = oserror.New("wesktop: clipboard has no text content")
)
