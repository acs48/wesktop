// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Package wesktop provides extended widgets for Fyne applications.
package wesktop

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// DateTimePicker is a custom widget that combines a calendar with time entries
// for selecting a complete date and time value.
//
// It provides:
//   - A calendar widget for date selection
//   - Three number entries for hour, minute, and second selection
//   - Real-time updates when any component changes
//   - Standard Fyne widget interface compliance
type DateTimePicker struct {
	widget.BaseWidget

	calendar    *widget.DateEntry
	hourEntry   *widget.Entry
	minuteEntry *widget.Entry
	secondEntry *widget.Entry
	label       *widget.Label

	value       time.Time
	onChanged   func(time.Time)
	minTime     time.Time
	maxTime     time.Time
	initialized bool
}

// NewDateTimePicker creates a new DateTimePicker widget.
// You can pass an initial time value to set the picker's starting value.
//
// Example usage:
//
//	picker := wesktop.NewDateTimePicker(func(t time.Time) {
//	    fmt.Println("Selected datetime:", t)
//	})
//
//	picker := wesktop.NewDateTimePickerWithValue(time.Date(2026, time.March, 1, 14, 30, 0, 0, time.Local), func(t time.Time) {
//	    fmt.Println("Selected datetime:", t)
//	})
func NewDateTimePicker(onChanged func(time.Time)) *DateTimePicker {
	return NewDateTimePickerWithValue(time.Now(), onChanged)
}

// NewDateTimePickerWithValue creates a new DateTimePicker widget with a specific initial value.
func NewDateTimePickerWithValue(initialTime time.Time, onChanged func(time.Time)) *DateTimePicker {
	p := &DateTimePicker{
		onChanged:   onChanged,
		value:       initialTime,
		initialized: false,
	}

	// Create calendar widget
	p.calendar = widget.NewDateEntry()
	p.calendar.OnChanged = func(t *time.Time) {
		p.updateFromCalendar(*t)
	}

	// Create time entries with validation
	p.hourEntry = widget.NewEntry()
	p.hourEntry.SetPlaceHolder("HH")
	p.hourEntry.Validator = func(s string) error {
		return validateTimeEntry(s, 0, 23)
	}
	p.hourEntry.OnChanged = func(s string) {
		p.updateFromEntries()
	}

	p.minuteEntry = widget.NewEntry()
	p.minuteEntry.SetPlaceHolder("MM")
	p.minuteEntry.Validator = func(s string) error {
		return validateTimeEntry(s, 0, 59)
	}
	p.minuteEntry.OnChanged = func(s string) {
		p.updateFromEntries()
	}

	p.secondEntry = widget.NewEntry()
	p.secondEntry.SetPlaceHolder("SS")
	p.secondEntry.Validator = func(s string) error {
		return validateTimeEntry(s, 0, 59)
	}
	p.secondEntry.OnChanged = func(s string) {
		p.updateFromEntries()
	}

	// Create status label
	p.label = widget.NewLabel("")

	// Set initial value
	p.initialized = true
	p.SetValue(initialTime)

	// Extend base widget at the end, after all children are created
	p.ExtendBaseWidget(p)

	return p
}

// validateTimeEntry validates a numeric string entry for time components
func validateTimeEntry(s string, minVal, maxVal int) error {
	if s == "" {
		return nil // Allow empty during typing
	}

	var val int
	_, err := fmt.Sscanf(s, "%d", &val)
	if err != nil {
		return fmt.Errorf("invalid number: %s", s)
	}

	if val < minVal || val > maxVal {
		return fmt.Errorf("value must be between %d and %d", minVal, maxVal)
	}

	return nil
}

// updateFromCalendar updates the time entries when calendar date is selected
func (p *DateTimePicker) updateFromCalendar(t time.Time) {
	p.value = time.Date(
		t.Year(),
		t.Month(),
		t.Day(),
		p.value.Hour(),
		p.value.Minute(),
		p.value.Second(),
		p.value.Nanosecond(),
		p.value.Location(),
	)
	p.updateEntries()
	p.callOnChanged()
}

// updateFromEntries updates the value when time entries change
func (p *DateTimePicker) updateFromEntries() {
	hour := entryToInt(p.hourEntry.Text, 0, 23)
	minute := entryToInt(p.minuteEntry.Text, 0, 59)
	second := entryToInt(p.secondEntry.Text, 0, 59)

	p.value = time.Date(
		p.value.Year(),
		p.value.Month(),
		p.value.Day(),
		hour,
		minute,
		second,
		0,
		p.value.Location(),
	)

	p.updateLabel()
	p.callOnChanged()
}

// entryToInt converts an entry text to int with bounds checking
func entryToInt(s string, minVal, maxVal int) int {
	var val int
	_, err := fmt.Sscanf(s, "%d", &val)
	if err != nil || val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

// updateEntries updates the time entries from the current value
func (p *DateTimePicker) updateEntries() {
	p.hourEntry.SetText(fmt.Sprintf("%02d", p.value.Hour()))
	p.minuteEntry.SetText(fmt.Sprintf("%02d", p.value.Minute()))
	p.secondEntry.SetText(fmt.Sprintf("%02d", p.value.Second()))
	p.updateLabel()
}

// updateLabel updates the status label with formatted datetime
func (p *DateTimePicker) updateLabel() {
	p.label.SetText(p.value.Format("2006-01-02 15:04:05"))
}

// callOnChanged invokes the changed callback
func (p *DateTimePicker) callOnChanged() {
	if p.onChanged != nil {
		p.onChanged(p.value)
	}
}

// SetValue sets the datetime value of the picker
func (p *DateTimePicker) SetValue(t time.Time) {
	p.value = t
	p.calendar.SetDate(&t)
	p.updateEntries()
}

// Value returns the current datetime value
func (p *DateTimePicker) Value() time.Time {
	return p.value
}

// SetMinTime sets the minimum selectable date
func (p *DateTimePicker) SetMinTime(t time.Time) {
	p.minTime = t
	// Note: Fyne Calendar doesn't have built-in min/max,
	// you may want to validate in onChanged callback
}

// SetMaxTime sets the maximum selectable date
func (p *DateTimePicker) SetMaxTime(t time.Time) {
	p.maxTime = t
	// Note: Fyne Calendar doesn't have built-in min/max,
	// you may want to validate in onChanged callback
}

// SetOnChanged sets the callback function for value changes
func (p *DateTimePicker) SetOnChanged(callback func(time.Time)) {
	p.onChanged = callback
}

// CreateRenderer returns a custom renderer for the DateTimePicker
func (p *DateTimePicker) CreateRenderer() fyne.WidgetRenderer {
	// Create the time row container with labels and entries
	timeRow := container.New(
		&EquallySpacedPaddedHBox{},
		container.New(
			&ExpandingLastUnpaddedHBox{},
			widget.NewLabel("Hour:"),
			p.hourEntry,
		),
		container.New(
			&ExpandingLastUnpaddedHBox{},
			widget.NewLabel("Min:"),
			p.minuteEntry,
		),
		container.New(
			&ExpandingLastUnpaddedHBox{},
			widget.NewLabel("Sec:"),
			p.secondEntry,
		),
	)

	// Create the main layout
	content := container.NewVBox(
		widget.NewLabel("Select Date:"),
		p.calendar,
		widget.NewSeparator(),
		widget.NewLabel("Set Time:"),
		timeRow,
		widget.NewSeparator(),
		p.label,
	)

	return widget.NewSimpleRenderer(content)

}

// MiniDateTimePicker is a more compact version of DateTimePicker
// that displays the time entries in a single row below the calendar.
type MiniDateTimePicker struct {
	widget.BaseWidget

	calendar  *widget.DateEntry
	timeEntry *widget.Entry
	onChanged func(time.Time)
	value     time.Time
}

// NewMiniDateTimePicker creates a compact datetime picker with a single
// text entry for time input in HH:MM:SS format.
//
// Example usage:
//
//	picker := wesktop.NewMiniDateTimePicker(func(t time.Time) {
//	    fmt.Println("Selected datetime:", t)
//	})
//
//	picker := wesktop.NewMiniDateTimePickerWithValue(time.Date(2026, time.March, 1, 14, 30, 0, 0, time.Local), func(t time.Time) {
//	    fmt.Println("Selected datetime:", t)
//	})
func NewMiniDateTimePicker(onChanged func(time.Time)) *MiniDateTimePicker {
	return NewMiniDateTimePickerWithValue(time.Now(), onChanged)
}

// NewMiniDateTimePickerWithValue creates a new MiniDateTimePicker widget with a specific initial value.
func NewMiniDateTimePickerWithValue(initialTime time.Time, onChanged func(time.Time)) *MiniDateTimePicker {
	p := &MiniDateTimePicker{
		onChanged: onChanged,
		value:     initialTime,
	}

	p.calendar = widget.NewDateEntry()
	p.calendar.OnChanged = func(t *time.Time) {
		p.value = time.Date(
			t.Year(), t.Month(), t.Day(),
			p.value.Hour(), p.value.Minute(), p.value.Second(),
			0, t.Location(),
		)
		p.updateTimeEntry()
		if p.onChanged != nil {
			p.onChanged(p.value)
		}
	}

	p.timeEntry = widget.NewEntry()
	p.timeEntry.SetPlaceHolder("HH:MM:SS")
	p.timeEntry.Validator = p.validateTime
	p.timeEntry.OnSubmitted = func(s string) {
		p.parseTimeEntry(s)
	}

	p.SetValue(initialTime)

	// Extend base widget at the end, after all children are created
	p.ExtendBaseWidget(p)

	return p
}

// validateTime validates the time entry format (HH:MM:SS)
func (p *MiniDateTimePicker) validateTime(s string) error {
	if s == "" {
		return nil
	}

	_, err := time.Parse("15:04:05", s)
	if err != nil {
		_, err = time.Parse("15:04", s)
		if err != nil {
			return fmt.Errorf("invalid time format, use HH:MM:SS or HH:MM")
		}
	}
	return nil
}

// parseTimeEntry parses the time entry and updates the value
func (p *MiniDateTimePicker) parseTimeEntry(s string) {
	date := p.calendar.Date

	// Try parsing with seconds first
	if t, err := time.Parse("15:04:05", s); err == nil {
		p.value = time.Date(
			date.Year(), date.Month(), date.Day(),
			t.Hour(), t.Minute(), t.Second(),
			0, date.Location(),
		)
	} else if t, err := time.Parse("15:04", s); err == nil {
		p.value = time.Date(
			date.Year(), date.Month(), date.Day(),
			t.Hour(), t.Minute(), 0,
			0, date.Location(),
		)
	}

	p.updateTimeEntry()
	if p.onChanged != nil {
		p.onChanged(p.value)
	}
}

// updateTimeEntry updates the time entry display
func (p *MiniDateTimePicker) updateTimeEntry() {
	p.timeEntry.SetText(p.value.Format("15:04:05"))
}

// SetValue sets the datetime value
func (p *MiniDateTimePicker) SetValue(t time.Time) {
	p.value = t
	p.calendar.SetDate(&t)
	p.updateTimeEntry()
}

// Value returns the current datetime value
func (p *MiniDateTimePicker) Value() time.Time {
	return p.value
}

// SetOnChanged sets the callback for value changes
func (p *MiniDateTimePicker) SetOnChanged(callback func(time.Time)) {
	p.onChanged = callback
}

// CreateRenderer returns the renderer for MiniDateTimePicker
func (p *MiniDateTimePicker) CreateRenderer() fyne.WidgetRenderer {
	content := container.NewVBox(
		widget.NewLabel("Select Date:"),
		p.calendar,
		widget.NewSeparator(),
		container.New(
			&ExpandingLastUnpaddedHBox{},
			widget.NewLabel("Time:"),
			p.timeEntry,
		),
	)

	return widget.NewSimpleRenderer(content)
}
