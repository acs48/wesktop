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
)

// WasmReadCloser mimics fyne.URIReadCloser for browser file payloads.
type WasmReadCloser struct {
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

// jsLog writes a message to the browser console for debugging.
func jsLog(msg string) {
	js.Global().Get("console").Call("log", "[picker_wasm] "+msg)
}

// jsError writes an error message to the browser console.
func jsError(msg string) {
	js.Global().Get("console").Call("error", "[picker_wasm] "+msg)
}

// ShowNativeFilePicker opens a hidden HTML file input on wasm platforms and
// feeds the selected file back through a fyne.URIReadCloser. The parent window
// is unused on wasm but kept for API parity with the desktop implementation.
func ShowNativeFilePicker(cb func(reader fyne.URIReadCloser, err error), parent fyne.Window) {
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
			// User cancelled.
			onChangeFunc.Release()
			document.Get("body").Call("removeChild", input)
			cb(nil, nil)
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

			mockURI, uriErr := storage.ParseURI("file:///" + fileName)
			if uriErr != nil {
				jsError(fmt.Sprintf("storage.ParseURI failed: %v", uriErr))
			}

			cb(&WasmReadCloser{extData: fileData, uri: mockURI}, nil)

			// Clean up all JS funcs and the DOM element.
			onLoadFunc.Release()
			onChangeFunc.Release()
			if !onErrFunc.IsUndefined() {
				onErrFunc.Release()
			}
			document.Get("body").Call("removeChild", input)
			return nil
		})

		onErrFunc = js.FuncOf(func(this js.Value, args []js.Value) any {
			errMsg := reader.Get("error").String()
			jsError(fmt.Sprintf("FileReader.onerror: %s", errMsg))
			onErrFunc.Release()
			onChangeFunc.Release()
			document.Get("body").Call("removeChild", input)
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
	jsLog("file picker triggered")
}
