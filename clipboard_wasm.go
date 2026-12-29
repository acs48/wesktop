// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build js || wasm

package wesktop

import (
	"fmt"
	"syscall/js"

	"fyne.io/fyne/v2"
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

// CopyText places text on the system clipboard via the browser Clipboard API
// and reports the result through cb, which is required and must not be nil.
// CopyText must be called from the UI goroutine; cb is dispatched to the UI
// goroutine via fyne.Do (synchronously pre-Run, queued during Run) and is
// invoked exactly once. Call it from a user interaction on a focused page:
// without that gesture, or under a clipboard-write permission policy, the
// browser rejects and cb receives an error wrapping
// ErrClipboardAccessDenied. When the page is served over plain HTTP from a
// non-localhost origin (or navigator.clipboard is otherwise missing) cb
// receives ErrClipboardUnavailable — this guards the raw Fyne clipboard
// path, which panics (killing the wasm module) when navigator.clipboard is
// undefined.
func CopyText(text string, cb func(error)) {
	if cb == nil {
		panic("wesktop: CopyText requires a non-nil callback")
	}
	if !IsClipboardAvailable() {
		fyne.Do(func() { cb(ErrClipboardUnavailable) })
		return
	}
	clipboard := js.Global().Get("navigator").Get("clipboard")
	promise := clipboard.Call("writeText", text)
	settleClipboardPromise(promise, func(_ string, err error) { cb(err) },
		func(_ js.Value) (string, error) { return "", nil })
}

// PasteText reads the system clipboard via the browser Clipboard API and
// reports the text through cb, which is required and must not be nil.
// PasteText must be called from the UI goroutine; cb is dispatched to the UI
// goroutine via fyne.Do and is invoked exactly once. An empty clipboard
// reports ErrClipboardEmpty; permission-policy denial or an unfocused
// document report an error wrapping ErrClipboardAccessDenied, and an
// unavailable Clipboard API reports ErrClipboardUnavailable (the guard that
// keeps the raw Fyne path from panicking the module).
func PasteText(cb func(string, error)) {
	if cb == nil {
		panic("wesktop: PasteText requires a non-nil callback")
	}
	if !IsClipboardAvailable() {
		fyne.Do(func() { cb("", ErrClipboardUnavailable) })
		return
	}
	clipboard := js.Global().Get("navigator").Get("clipboard")
	read := clipboard.Get("readText")
	if read.IsUndefined() {
		fyne.Do(func() { cb("", ErrClipboardUnavailable) })
		return
	}
	promise := clipboard.Call("readText")
	settleClipboardPromise(promise, cb, func(v js.Value) (string, error) {
		text := v.String()
		if text == "" {
			return "", ErrClipboardEmpty
		}
		return text, nil
	})
}

// settleClipboardPromise resolves a Clipboard API promise exactly once: the
// first handler to fire releases both js.Func wrappers (so the pair cannot
// outlive the settled promise), maps the value through mapValue, and
// dispatches cb to the UI goroutine via fyne.Do; the rejection path converts
// the JavaScript error via jsErrToError.
func settleClipboardPromise(promise js.Value, cb func(string, error), mapValue func(js.Value) (string, error)) {
	var onOK, onFail js.Func
	settle := func(text string, err error) {
		onOK.Release()
		onFail.Release()
		fyne.Do(func() { cb(text, err) })
	}
	onOK = js.FuncOf(func(this js.Value, args []js.Value) any {
		text, err := mapValue(args[0])
		settle(text, err)
		return nil
	})
	onFail = js.FuncOf(func(this js.Value, args []js.Value) any {
		settle("", jsErrToError(args[0]))
		return nil
	})
	promise.Call("then", onOK).Call("catch", onFail)
}

// jsErrToError converts a JavaScript rejection value (Error, DOMException or
// string) into a Go error. Clipboard rejections are permission/focus
// failures, so the result always wraps ErrClipboardAccessDenied.
func jsErrToError(v js.Value) error {
	msg := ""
	switch v.Type() {
	case js.TypeUndefined, js.TypeNull:
		msg = "no detail"
	case js.TypeString:
		msg = v.String()
	default:
		message := v.Get("message")
		if message.Type() == js.TypeString {
			msg = message.String()
		} else {
			msg = v.Call("String").String()
		}
	}
	return fmt.Errorf("%w: %s", ErrClipboardAccessDenied, msg)
}
