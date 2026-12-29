// Ported from example_platform — the clipboard / file picker / PNG save
// frame. On the wasm build this tab doubles as the platform-frame verify
// harness (see example_platform/README.md for the WASM checklist);
// clipboard access needs HTTPS or localhost (GitHub Pages qualifies).
package main

import (
	"fmt"
	"io"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

// buildPlatformTab assembles the example_platform demo over window w.
func buildPlatformTab(w fyne.Window) fyne.CanvasObject {
	logLabel := widget.NewLabel("press a button — results land here.\n" +
		"clipboard needs HTTPS or localhost (Pages and localhost both qualify).")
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
	return content
}
