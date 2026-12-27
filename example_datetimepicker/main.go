// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_datetimepicker demonstrates the wesktop DateTimePicker and
// MiniDateTimePicker widgets: the USER-only onChanged contract (SetValue is
// silent), enforced min/max bounds (out-of-range edits are rejected and
// restored), the fyne.Validatable status line, and the empty/required
// semantics.
// Run with: go run .
package main

import (
	"fmt"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
)

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))

	myApp := app.New()
	w := myApp.NewWindow("DateTimePicker Example")
	w.Resize(fyne.NewSize(700, 640))

	// Bounds this year: picking 2025/2027 dates or committing an
	// out-of-bounds time is REJECTED and the display snaps back.
	now := time.Now()
	minT := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, time.Local)
	maxT := time.Date(now.Year(), time.December, 31, 23, 59, 59, 0, time.Local)

	// Example 1: DateTimePicker with detailed time entries
	dtp1 := wesktop.NewDateTimePickerWithValue(
		time.Date(now.Year(), time.March, 1, 14, 30, 0, 0, time.Local),
		func(t time.Time) {
			// USER changes only — this line must NEVER appear for SetValue.
			fmt.Printf("DateTimePicker user-change: %s\n", t.Format("2006-01-02 15:04:05"))
		},
	)
	dtp1.SetMinTime(minT)
	dtp1.SetMaxTime(maxT)

	dtp1Status := widget.NewLabel("validation: ok")
	dtp1.SetOnValidationChanged(func(err error) {
		if err != nil {
			dtp1Status.SetText("validation: " + err.Error())
			return
		}
		dtp1Status.SetText("validation: ok")
	})

	// Example 2: MiniDateTimePicker (compact version, HH:MM:SS + Enter)
	dtp2 := wesktop.NewMiniDateTimePicker(func(t time.Time) {
		fmt.Printf("MiniDateTimePicker user-change: %s\n", t.Format("2006-01-02 15:04:05"))
	})
	dtp2.SetMinTime(minT)
	dtp2.SetMaxTime(maxT)
	dtp2.SetValue(now)

	dtp2Status := widget.NewLabel("validation: ok")
	dtp2.SetOnValidationChanged(func(err error) {
		if err != nil {
			dtp2Status.SetText("validation: " + err.Error())
			return
		}
		dtp2Status.SetText("validation: ok")
	})

	// Controls: programmatic SetValue + required toggles
	var required1, required2 *widget.Check
	setBtns := container.NewHBox(
		widget.NewButton("SetValue(now) on both — console must stay SILENT", func() {
			dtp1.SetValue(time.Now())
			dtp2.SetValue(time.Now())
			fmt.Println("SetValue issued on both pickers — by contract NO user-change line may follow")
		}),
		widget.NewButton("SetValue(out of range) on both — shows mirror + range error", func() {
			out := time.Date(now.Year()-2, time.June, 1, 12, 0, 0, 0, time.Local)
			dtp1.SetValue(out)
			dtp2.SetValue(out)
			fmt.Println("out-of-range SetValue: applied (mirror) + validation error above")
		}),
	)
	required1 = widget.NewCheck("DateTimePicker required", func(on bool) {
		dtp1.SetRequired(on)
	})
	required2 = widget.NewCheck("MiniDateTimePicker required", func(on bool) {
		dtp2.SetRequired(on)
	})

	showButton := widget.NewButton("Show Current Values", func() {
		fmt.Printf("DateTimePicker value: %s\n", dtp1.Value().Format("2006-01-02 15:04:05"))
		fmt.Printf("MiniDateTimePicker value: %s\n", dtp2.Value().Format("2006-01-02 15:04:05"))
	})

	content := container.NewVScroll(container.NewVBox(
		widget.NewLabelWithStyle("Bounds: "+minT.Format("2006-01-02")+" .. "+maxT.Format("2006-01-02")+
			" — out-of-range user edits snap back; the value never leaves the bounds",
			fyne.TextAlignLeading, fyne.TextStyle{Italic: true}),
		widget.NewLabelWithStyle("DateTimePicker", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		dtp1,
		dtp1Status,
		widget.NewSeparator(),
		widget.NewLabelWithStyle("MiniDateTimePicker (type HH:MM:SS, press Enter)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		dtp2,
		dtp2Status,
		widget.NewSeparator(),
		container.NewHBox(required1, required2),
		setBtns,
		showButton,
	))

	w.SetContent(content)
	w.ShowAndRun()
}
