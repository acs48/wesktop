// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

//go:build js || wasm

package wesktop

import (
	"fmt"
	"io"
	"syscall/js"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"github.com/acs48/logutil"
)

// WasmReadCloser mimics fyne.URIReadCloser for browser file payloads.
type WasmReadCloser struct {
	// Deprecated: dead field — WasmReadCloser never uses the embedded
	// js.Value; scheduled for removal at v1.0 (P3, backlog PF-L1).
	*js.Value
	extData []byte
	offset  int
	uri     fyne.URI
}

func (w *WasmReadCloser) Read(p []byte) (n int, err error) {
	if w.offset >= len(w.extData) {
		return 0, io.EOF
	}
	n = copy(p, w.extData[w.offset:])
	w.offset += n
	return n, nil
}

func (w *WasmReadCloser) Close() error  { return nil }
func (w *WasmReadCloser) URI() fyne.URI { return w.uri }

// ShowNativeFilePicker opens a hidden HTML file input on wasm platforms and
// feeds the selected file back through a fyne.URIReadCloser. The parent
// window is unused on wasm but kept for API parity with the desktop
// implementation. cb is required and must not be nil.
//
// Callback contract: cb fires exactly once on a completed pick. When the
// read fails cb fires with a nil reader and a non-nil error. Browser cancel
// CANNOT be detected (a cancelled dialog fires no event), so on cancel cb is
// NOT invoked — the same observable behavior as the desktop implementation.
// The wasm driver never reports a nil reader with a nil error. cb runs on
// the browser callback's goroutine (NOT the UI goroutine): marshal any Fyne
// access inside it through fyne.Do.
func ShowNativeFilePicker(cb func(reader fyne.URIReadCloser, err error), parent fyne.Window) {
	if cb == nil {
		panic("wesktop: ShowNativeFilePicker requires a non-nil callback")
	}
	ShowNativeFilePickerWithDone(func(r fyne.URIReadCloser, err error) { cb(r, err) }, nil, parent)
}

// ShowNativeFilePickerWithDone is ShowNativeFilePicker plus an optional
// done callback invoked exactly when cb is invoked — with a nil error
// alongside a non-nil reader, and with the same non-nil error as a failed
// cb. It may be nil.
func ShowNativeFilePickerWithDone(cb func(reader fyne.URIReadCloser, err error), done func(error), parent fyne.Window) {
	if cb == nil {
		panic("wesktop: ShowNativeFilePickerWithDone requires a non-nil callback")
	}
	fail := func(err error) {
		cb(nil, err)
		if done != nil {
			done(err)
		}
	}
	succeed := func(r fyne.URIReadCloser) {
		cb(r, nil)
		if done != nil {
			done(nil)
		}
	}
	document := js.Global().Get("document")
	input := document.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("style", "display: none;")

	// Retain js.Func references so the Go GC does not collect them before the
	// async file read completes.
	var onChangeFunc js.Func

	onChangeFunc = js.FuncOf(func(this js.Value, args []js.Value) any {
		files := input.Get("files")
		if files.Get("length").Int() == 0 {
			// User cancelled (not observable in browsers — see the contract).
			onChangeFunc.Release()
			document.Get("body").Call("removeChild", input)
			succeed(nil)
			return nil
		}

		file := files.Call("item", 0)
		fileName := file.Get("name").String()

		reader := js.Global().Get("FileReader").New()
		var onLoadFunc js.Func
		var onErrFunc js.Func

		onLoadFunc = js.FuncOf(func(this js.Value, args []js.Value) any {
			uint8Array := js.Global().Get("Uint8Array").New(reader.Get("result"))
			dataLen := uint8Array.Get("length").Int()
			fileData := make([]byte, dataLen)
			js.CopyBytesToGo(fileData, uint8Array)

			// Clean up all JS funcs and the DOM element before invoking the
			// caller, so a panicking or late cb cannot strand the handlers.
			onLoadFunc.Release()
			onChangeFunc.Release()
			document.Get("body").Call("removeChild", input)

			// The mock URI is built without string parsing so any browser
			// file name (spaces, %, ?, #) survives verbatim — a raw
			// "file:///"+name round-trip through ParseURI truncates or
			// rejects such names.
			mockURI := storage.NewFileURI("/" + fileName)

			succeed(&WasmReadCloser{extData: fileData, uri: mockURI})
			logutil.Debug("picker", "picked %s (%d bytes)", fileName, dataLen)
			return nil
		})

		onErrFunc = js.FuncOf(func(this js.Value, args []js.Value) any {
			err := fmt.Errorf("wesktop: browser file read failed: %s", reader.Get("error").String())
			onErrFunc.Release()
			onChangeFunc.Release()
			document.Get("body").Call("removeChild", input)
			logutil.Warn("picker", "%v", err)
			fail(err)
			return nil
		})

		reader.Set("onload", onLoadFunc)
		reader.Set("onerror", onErrFunc)
		reader.Call("readAsArrayBuffer", file)
		return nil
	})

	input.Set("onchange", onChangeFunc)
	document.Get("body").Call("appendChild", input)
	input.Call("click")
	logutil.Debug("picker", "file picker triggered")
}
