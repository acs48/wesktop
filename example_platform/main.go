// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_platform is the dedicated demo and WASM verify harness for the
// platform frame — the single entry points that behave on BOTH wasm and
// desktop where raw Fyne does not:
//
//   - wesktop.CopyText / PasteText — the browser Clipboard API with real
//     result reporting (the fyne clipboard on wasm panics the module when
//     navigator.clipboard is missing and never reports promise rejections).
//     Known limit, as designed: over plain HTTP from a non-localhost origin
//     the browser removes the API entirely — the callbacks report
//     ErrClipboardUnavailable instead of dying. localhost IS a secure
//     context, so `fyne serve` exercises the working path.
//   - wesktop.ShowNativeFilePickerWithDone — on wasm fyne's ShowFileOpen is
//     a silent no-op (fyne TODO #2737) that never invokes its callback; the
//     frame's hidden-input picker feeds a fyne.URIReadCloser instead, and
//     on a failed read the callback NOW fires with an error (previously it
//     hung the caller). Cancel cannot be detected on wasm and fires nothing.
//   - wesktop.SaveImageToFileWithDone — on wasm fyne's ShowFileSave is the
//     same silent no-op (#2738); the frame triggers a blob download and
//     reports capture failures through done.
//
// The log shows every callback with its error class, so the wasm console
// checklist for this arc is exactly "each button appends its line".
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
)

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))

	a := app.New()
	w := a.NewWindow("wesktop — platform frame demo")

	logLabel := widget.NewLabel("press a button — results land here.\n" +
		"clipboard needs HTTPS or localhost (fyne serve qualifies).")
	logLabel.Wrapping = fyne.TextWrapWord
	logLine := func(s string) {
		lines := append([]string{time.Now().Format("15:04:05") + "  " + s}, strings.Split(logLabel.Text, "\n")...)
		if len(lines) > 14 {
			lines = lines[:14]
		}
		logLabel.SetText(strings.Join(lines, "\n"))
	}

	entry := widget.NewEntry()
	entry.SetPlaceHolder("text to copy / paste target")

	// A small off-screen-safe subject for the save demo.
	sample := container.NewStack(
		widget.NewCard("Captured", "sample subject",
			container.NewCenter(widget.NewLabel("Save me as PNG"))),
	)
	sampleSize := fyne.NewSize(320, 200)
	swatches := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	swatches.Resize(fyne.NewSize(320, 6))

	avail := fmt.Sprintf("clipboard available: %v", wesktop.IsClipboardAvailable())

	content := container.NewBorder(
		container.NewVBox(
			widget.NewLabel(avail),
			container.NewHBox(entry,
				widget.NewButton("Copy", func() {
					wesktop.CopyText(entry.Text, func(err error) {
						if err != nil {
							logLine("copy FAILED: " + err.Error())
							return
						}
						logLine(fmt.Sprintf("copy ok (%d bytes)", len(entry.Text)))
					})
				}),
				widget.NewButton("Paste", func() {
					wesktop.PasteText(func(text string, err error) {
						if err != nil {
							logLine("paste FAILED: " + err.Error())
							return
						}
						entry.SetText(text)
						logLine(fmt.Sprintf("paste ok: %q", text))
					})
				}),
			),
			container.NewHBox(
				widget.NewButton("Save sample PNG", func() {
					wesktop.SaveImageToFileAsWithDone(sample, sampleSize, "wesktop-sample.png", w, func(err error) {
						if err != nil {
							logLine("save FAILED: " + err.Error())
							return
						}
						logLine("save ok — download triggered (named on wasm, pre-filled on desktop)")
					})
				}),
				widget.NewButton("Open file", func() {
					wesktop.ShowNativeFilePicker(
						func(r fyne.URIReadCloser, err error) {
							// cb runs on the browser callback goroutine on
							// wasm: plain io reads are fine here, all Fyne
							// access is marshalled with fyne.Do.
							if err != nil {
								fyne.Do(func() { logLine("open FAILED: " + err.Error()) })
								return
							}
							if r == nil {
								fyne.Do(func() { logLine("open cancelled (desktop only — wasm cancel is invisible)") })
								return
							}
							data, rerr := io.ReadAll(r)
							_ = r.Close()
							name := r.URI().Name()
							fyne.Do(func() {
								if rerr != nil {
									logLine("read FAILED: " + rerr.Error())
									return
								}
								logLine(fmt.Sprintf("open ok: %s (%d bytes)", name, len(data)))
							})
						},
						w)
				}),
			),
			container.NewCenter(swatches),
		),
		nil, nil, nil,
		container.NewScroll(logLabel),
	)

	w.SetContent(content)
	w.Resize(fyne.NewSize(640, 480))
	w.ShowAndRun()
}
