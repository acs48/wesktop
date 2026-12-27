// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_datetimepicker demonstrates the wesktop DateTimePicker and
// MiniDateTimePicker widgets: change callbacks, SetValue and reading the
// current Value().
// Run with: go run .
package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

func main() {
	myApp := app.New()
	w := myApp.NewWindow("DateTimePicker Example")
	w.Resize(fyne.NewSize(600, 400))

	// Example 1: DateTimePicker with detailed time entries
	fmt.Println("Creating DateTimePicker...")
	dtp1 := wesktop.NewDateTimePicker(func(t time.Time) {
		fmt.Printf("DateTimePicker changed: %s\n", t.Format("2006-01-02 15:04:05"))
	})

	// Set initial value
	initialTime := time.Date(2026, time.March, 1, 14, 30, 0, 0, time.Local)
	dtp1.SetValue(initialTime)

	// Example 2: MiniDateTimePicker (compact version)
	fmt.Println("Creating MiniDateTimePicker...")
	dtp2 := wesktop.NewMiniDateTimePicker(func(t time.Time) {
		fmt.Printf("MiniDateTimePicker changed: %s\n", t.Format("2006-01-02 15:04:05"))
	})

	// Set initial value
	dtp2.SetValue(initialTime)

	// Create a form with both pickers
	form := container.NewVBox(
		dtp1,
		dtp2,
	)

	// Add a button to show current values
	showButton := widget.NewButton("Show Current Values", func() {
		fmt.Printf("DateTimePicker value: %s\n", dtp1.Value().Format("2006-01-02 15:04:05"))
		fmt.Printf("MiniDateTimePicker value: %s\n", dtp2.Value().Format("2006-01-02 15:04:05"))
	})

	content := container.NewVBox(
		form,
		widget.NewSeparator(),
		showButton,
	)

	w.SetContent(content)
	w.ShowAndRun()
}
