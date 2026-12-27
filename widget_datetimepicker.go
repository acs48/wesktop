// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"
)

// dtpLogSource is the logutil source tag for both datetime pickers.
const dtpLogSource = "datetimepicker"

var (
	_ fyne.Validatable = (*DateTimePicker)(nil)
	_ fyne.Validatable = (*MiniDateTimePicker)(nil)
	_ fyne.Disableable = (*DateTimePicker)(nil)
	_ fyne.Disableable = (*MiniDateTimePicker)(nil)
)

// errDTIncomplete is reported while the display cannot represent a complete
// datetime (no date, or unparseable time text).
var errDTIncomplete = errors.New("incomplete datetime input")

// errDTEmptyRequired is reported for a required picker left empty.
var errDTEmptyRequired = errors.New("empty required field")

// dtDeriveStatus classifies one derive() result.
type dtDeriveStatus int

const (
	dtDerivedOK         dtDeriveStatus = iota // complete, in-range candidate
	dtDerivedEmpty                            // empty display: valid "no value" state
	dtDerivedIncomplete                       // partial/unparseable display
	dtDerivedRange                            // complete display outside min/max
)

// dtValidity is the shared fyne.Validatable surface of the datetime pickers.
// The current error is always recomputable via the owner's Validate(); the
// callback only receives TRANSITIONS (compared by message text, since
// fmt.Errorf errors never compare equal). SetOnValidationChanged registers
// late without replaying the current state — callers read Validate().
type dtValidity struct {
	onValidationChanged func(error)
	lastErrText         string // "" means valid
}

func (v *dtValidity) setError(err error) {
	txt := ""
	if err != nil {
		txt = err.Error()
	}
	if txt == v.lastErrText {
		return
	}
	v.lastErrText = txt
	if v.onValidationChanged != nil {
		v.onValidationChanged(err)
	}
}

// dtRange holds the enforced min/max bounds. A zero bound means "unbounded"
// on that side (the same convention the formgen min/max tags use).
type dtRange struct {
	min, max time.Time
	warned   atomic.Bool
}

func (r *dtRange) check(v time.Time) error {
	if !r.min.IsZero() && v.Before(r.min) {
		return fmt.Errorf("value %s is before the minimum %s", v.Format(time.RFC3339), r.min.Format(time.RFC3339))
	}
	if !r.max.IsZero() && v.After(r.max) {
		return fmt.Errorf("value %s is after the maximum %s", v.Format(time.RFC3339), r.max.Format(time.RFC3339))
	}
	return nil
}

func (r *dtRange) setMin(t time.Time) {
	r.min = t
	r.warnMisuse()
}

func (r *dtRange) setMax(t time.Time) {
	r.max = t
	r.warnMisuse()
}

func (r *dtRange) warnMisuse() {
	if !r.min.IsZero() && !r.max.IsZero() && r.min.After(r.max) && !r.warned.Swap(true) {
		logutil.Warn(dtpLogSource, "min time %s is after max time %s — every value is out of range (warned once)",
			r.min.Format(time.RFC3339), r.max.Format(time.RFC3339))
	}
}

// parseTimeComponent converts entry text to a bounded int. Empty text is
// legal mid-typing (the entry Validator allows it): it KEEPS the previous
// component value instead of silently clamping to the minimum. A failed or
// out-of-range parse reports ok=false so the commit is rejected.
func parseTimeComponent(s string, fallback, minVal, maxVal int) (int, bool) {
	if s == "" {
		return fallback, true
	}
	var v int
	if _, err := fmt.Sscanf(s, "%d", &v); err != nil || v < minVal || v > maxVal {
		return fallback, false
	}
	return v, true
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

// DateTimePicker is a composite widget combining a fyne DateEntry calendar
// with hour/minute/second entries and a formatted status label. It is a
// plain UI-goroutine composite: it holds no dataconnector listener, every
// method must run on the UI goroutine, and nothing is marshalled on its
// behalf.
//
// # Firing contract
//
// onChanged is the USER callback:
//   - construction and SetValue never fire it (programmatic mirror);
//   - every user commit (calendar selection or a time-entry edit) that
//     changes the value fires it EXACTLY ONCE, with the new value.
//
// # Commit model
//
// The value is the last COMMITTED, complete, in-range datetime; the zero
// time.Time is the "no value" state (date and entries display empty). A user
// edit commits only when the display yields a complete candidate:
//   - empty time text keeps the previous component (no silent clamp to 00)
//     and never fires onChanged;
//   - unparseable text or a missing date keeps the last valid value and
//     surfaces a validation error instead;
//   - a candidate outside [min, max] is REJECTED AND RESTORED: the display
//     snaps back to the last valid value, onChanged does not fire and a
//     validation error is reported.
//
// # Min/max
//
// SetMinTime/SetMaxTime are enforced on every commit AND on Validate(). A
// zero bound means unbounded. SetValue always mirrors the caller's value —
// even an out-of-range one (so the widget can represent a model field) —
// and then reports the range error through fyne.Validatable so a
// widget.Form/dialog gates submission until the value is fixed.
//
// The widget implements fyne.Validatable (widget.Form honors it on item
// widgets, so an empty required or out-of-range picker disables the
// dialog's submit button) and fyne.Disableable (Disable/Enable propagate to
// the inner calendar and entries; the status label does not dim).
type DateTimePicker struct {
	widget.BaseWidget

	calendar    *widget.DateEntry
	hourEntry   *widget.Entry
	minuteEntry *widget.Entry
	secondEntry *widget.Entry
	label       *widget.Label

	value     time.Time
	onChanged func(time.Time)
	rng       dtRange
	required  bool
	applying  bool // set while the widget syncs its OWN children (echo guard)
	disabled  bool

	dtValidity
}

// NewDateTimePicker creates a new DateTimePicker starting at the current
// time. onChanged fires on USER value changes only — see the type doc
// firing contract.
//
// Example usage:
//
//	picker := wesktop.NewDateTimePicker(func(t time.Time) {
//	    fmt.Println("Selected datetime:", t)
//	})
func NewDateTimePicker(onChanged func(time.Time)) *DateTimePicker {
	return NewDateTimePickerWithValue(time.Now(), onChanged)
}

// NewDateTimePickerWithValue creates a new DateTimePicker with a specific
// initial value. A zero initialTime starts the picker in the empty state.
// Construction never fires onChanged.
func NewDateTimePickerWithValue(initialTime time.Time, onChanged func(time.Time)) *DateTimePicker {
	p := &DateTimePicker{onChanged: onChanged}

	p.calendar = widget.NewDateEntry()
	p.calendar.OnChanged = p.handleCalendarChange

	p.hourEntry = widget.NewEntry()
	p.hourEntry.SetPlaceHolder("HH")
	p.hourEntry.Validator = func(s string) error {
		return validateTimeEntry(s, 0, 23)
	}
	p.hourEntry.OnChanged = p.handleEntryChange

	p.minuteEntry = widget.NewEntry()
	p.minuteEntry.SetPlaceHolder("MM")
	p.minuteEntry.Validator = func(s string) error {
		return validateTimeEntry(s, 0, 59)
	}
	p.minuteEntry.OnChanged = p.handleEntryChange

	p.secondEntry = widget.NewEntry()
	p.secondEntry.SetPlaceHolder("SS")
	p.secondEntry.Validator = func(s string) error {
		return validateTimeEntry(s, 0, 59)
	}
	p.secondEntry.OnChanged = p.handleEntryChange

	p.label = widget.NewLabel("")

	// Extend base widget at the end, after all children are created
	p.ExtendBaseWidget(p)

	p.applyValue(initialTime)

	return p
}

// handleCalendarChange is the DateEntry event: a tap in the calendar popup
// or a typed locale date fires it with the (re-parsed) date; clearing the
// entry text fires it with nil. Both are USER interactions.
func (p *DateTimePicker) handleCalendarChange(t *time.Time) {
	if p.applying {
		return
	}
	if t == nil {
		logutil.Debug(dtpLogSource, "date cleared — input incomplete, last valid value kept")
		p.pushValidation()
		return
	}
	p.commit()
}

// handleEntryChange is the time-entry event (fires on every keystroke; the
// entry Validators already block invalid syntax while typing).
func (p *DateTimePicker) handleEntryChange(string) {
	if p.applying {
		return
	}
	p.commit()
}

// derive classifies the CURRENT display (calendar date + entry texts) into a
// candidate value plus status. Empty entry text keeps the current component
// (mid-typing is legal); a missing date or unparseable text is incomplete.
func (p *DateTimePicker) derive() (time.Time, dtDeriveStatus) {
	hour, hOK := parseTimeComponent(p.hourEntry.Text, p.value.Hour(), 0, 23)
	minute, mOK := parseTimeComponent(p.minuteEntry.Text, p.value.Minute(), 0, 59)
	second, sOK := parseTimeComponent(p.secondEntry.Text, p.value.Second(), 0, 59)
	if !hOK || !mOK || !sOK {
		return time.Time{}, dtDerivedIncomplete
	}

	d := p.calendar.Date
	if d == nil {
		if p.value.IsZero() && p.hourEntry.Text == "" && p.minuteEntry.Text == "" && p.secondEntry.Text == "" {
			return time.Time{}, dtDerivedEmpty
		}
		return time.Time{}, dtDerivedIncomplete
	}

	loc := p.value.Location()
	if p.value.IsZero() {
		loc = d.Location()
	}
	cand := time.Date(d.Year(), d.Month(), d.Day(), hour, minute, second, 0, loc)
	if err := p.rng.check(cand); err != nil {
		return cand, dtDerivedRange
	}
	return cand, dtDerivedOK
}

// commit applies a user interaction: accept an in-range candidate (fire
// onChanged once), reject-and-restore an out-of-range one, or keep the last
// valid value while the display is incomplete.
func (p *DateTimePicker) commit() {
	cand, st := p.derive()
	switch st {
	case dtDerivedOK:
		if !cand.Equal(p.value) {
			p.value = cand
			p.syncTimeDisplay()
			p.updateLabel()
			logutil.Debug(dtpLogSource, "user commit: value -> %s", cand.Format("2006-01-02 15:04:05"))
			p.pushValidation()
			p.callOnChanged()
			return
		}
	case dtDerivedRange:
		p.applyValue(p.value) // reject-and-restore the display
		logutil.Debug(dtpLogSource, "user edit rejected: %v", p.rng.check(cand))
	}
	p.pushValidation()
}

// syncTimeDisplay reformats the time entries from the current value without
// re-entering the user handlers (echo guard).
func (p *DateTimePicker) syncTimeDisplay() {
	prev := p.applying
	p.applying = true
	defer func() { p.applying = prev }()

	p.hourEntry.SetText(fmt.Sprintf("%02d", p.value.Hour()))
	p.minuteEntry.SetText(fmt.Sprintf("%02d", p.value.Minute()))
	p.secondEntry.SetText(fmt.Sprintf("%02d", p.value.Second()))
	p.updateLabel()
}

// updateLabel updates the status label with formatted datetime
func (p *DateTimePicker) updateLabel() {
	if p.value.IsZero() {
		p.label.SetText("")
		return
	}
	p.label.SetText(p.value.Format("2006-01-02 15:04:05"))
}

// callOnChanged invokes the changed callback
func (p *DateTimePicker) callOnChanged() {
	if p.onChanged != nil {
		p.onChanged(p.value)
	}
}

// applyValue writes value + display in one guarded (echo-free) step.
func (p *DateTimePicker) applyValue(t time.Time) {
	prev := p.applying
	p.applying = true
	defer func() { p.applying = prev }()

	p.value = t
	if t.IsZero() {
		p.calendar.SetDate(nil)
		p.hourEntry.SetText("")
		p.minuteEntry.SetText("")
		p.secondEntry.SetText("")
	} else {
		d := t
		p.calendar.SetDate(&d)
		p.hourEntry.SetText(fmt.Sprintf("%02d", t.Hour()))
		p.minuteEntry.SetText(fmt.Sprintf("%02d", t.Minute()))
		p.secondEntry.SetText(fmt.Sprintf("%02d", t.Second()))
	}
	p.updateLabel()
	p.pushValidation()
}

// SetValue mirrors t into the picker WITHOUT firing onChanged (it is the
// programmatic path — user edits are the callback's only source). A zero t
// shows the empty state. An out-of-range t is still applied (the widget
// mirrors its caller's model) and reported via Validate() so forms gate
// submission.
func (p *DateTimePicker) SetValue(t time.Time) {
	p.applyValue(t)
}

// Value returns the current committed datetime; the zero time.Time means the
// picker is empty.
func (p *DateTimePicker) Value() time.Time {
	return p.value
}

// SetMinTime enforces a lower bound on committed values (zero = unbounded).
// It re-checks the current value and reports the validation state.
func (p *DateTimePicker) SetMinTime(t time.Time) {
	p.rng.setMin(t)
	p.pushValidation()
}

// SetMaxTime enforces an upper bound on committed values (zero = unbounded).
// It re-checks the current value and reports the validation state.
func (p *DateTimePicker) SetMaxTime(t time.Time) {
	p.rng.setMax(t)
	p.pushValidation()
}

// SetRequired marks the picker as required: while it is EMPTY (zero value,
// empty display) Validate() reports "empty required field", which disables
// the submit button of a hosting widget.Form / dialog.
func (p *DateTimePicker) SetRequired(required bool) {
	p.required = required
	p.pushValidation()
}

// SetOnChanged sets the callback function for USER value changes (it never
// fires from SetValue — see the type doc firing contract).
func (p *DateTimePicker) SetOnChanged(callback func(time.Time)) {
	p.onChanged = callback
}

// Validate reports the CURRENT display/value state: "empty required field"
// for an empty required picker, "incomplete datetime input" while partial or
// unparseable, a range message outside min/max, nil otherwise
// (fyne.Validatable — widget.Form and dialog.Form gate submission on it).
func (p *DateTimePicker) Validate() error {
	cand, st := p.derive()
	switch st {
	case dtDerivedEmpty:
		if p.required {
			return errDTEmptyRequired
		}
		return nil
	case dtDerivedIncomplete:
		return errDTIncomplete
	case dtDerivedRange:
		return p.rng.check(cand)
	}
	if p.required && cand.IsZero() {
		return errDTEmptyRequired
	}
	return nil
}

// SetOnValidationChanged registers the fyne.Validatable callback. It fires
// on validation transitions only; the current state is Validate().
func (p *DateTimePicker) SetOnValidationChanged(callback func(error)) {
	p.onValidationChanged = callback
}

// pushValidation recomputes the error and notifies on transition.
func (p *DateTimePicker) pushValidation() {
	p.setError(p.Validate())
}

// Disable greys out and blocks the calendar and time entries (fyne
// Disableable). UI goroutine only. The status label does not dim.
func (p *DateTimePicker) Disable() {
	if p.disabled {
		return
	}
	p.disabled = true
	p.calendar.Disable()
	p.hourEntry.Disable()
	p.minuteEntry.Disable()
	p.secondEntry.Disable()
}

// Enable re-enables the picker after Disable. UI goroutine only.
func (p *DateTimePicker) Enable() {
	if !p.disabled {
		return
	}
	p.disabled = false
	p.calendar.Enable()
	p.hourEntry.Enable()
	p.minuteEntry.Enable()
	p.secondEntry.Enable()
}

// Disabled reports whether Disable has been called (without a later Enable).
func (p *DateTimePicker) Disabled() bool {
	return p.disabled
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

// MiniDateTimePicker is a compact composite: a fyne DateEntry calendar over
// ONE HH:MM:SS entry that commits on Enter (OnSubmitted — typing never
// commits). It is the realistic form-ROW datetime widget (widget.Form rows
// or dialogs): compact, min/max-capable and fyne.Validatable so a hosting
// form gates submission. Plain UI-goroutine composite, no dataconnector
// listener; every method runs on the UI goroutine.
//
// The firing/commit model is identical to DateTimePicker (see its type doc):
// onChanged fires EXACTLY ONCE per user commit, never from construction or
// SetValue; empty/unparseable text keeps the last valid value; out-of-range
// commits are rejected and restored; SetValue mirrors unconditionally and
// reports range errors through Validate(); zero time.Time is the empty
// state.
type MiniDateTimePicker struct {
	widget.BaseWidget

	calendar  *widget.DateEntry
	timeEntry *widget.Entry

	onChanged func(time.Time)
	value     time.Time
	rng       dtRange
	required  bool
	applying  bool
	disabled  bool

	dtValidity
}

// NewMiniDateTimePicker creates a compact datetime picker starting at the
// current time. onChanged fires on USER value changes only.
//
// Example usage:
//
//	picker := wesktop.NewMiniDateTimePicker(func(t time.Time) {
//	    fmt.Println("Selected datetime:", t)
//	})
func NewMiniDateTimePicker(onChanged func(time.Time)) *MiniDateTimePicker {
	return NewMiniDateTimePickerWithValue(time.Now(), onChanged)
}

// NewMiniDateTimePickerWithValue creates a MiniDateTimePicker with a
// specific initial value. A zero initialTime starts it empty. Construction
// never fires onChanged.
func NewMiniDateTimePickerWithValue(initialTime time.Time, onChanged func(time.Time)) *MiniDateTimePicker {
	p := &MiniDateTimePicker{onChanged: onChanged}

	p.calendar = widget.NewDateEntry()
	p.calendar.OnChanged = p.handleCalendarChange

	p.timeEntry = widget.NewEntry()
	p.timeEntry.SetPlaceHolder("HH:MM:SS")
	p.timeEntry.Validator = p.validateTime
	p.timeEntry.OnChanged = p.handleTyping
	p.timeEntry.OnSubmitted = p.handleSubmit

	// Extend base widget at the end, after all children are created
	p.ExtendBaseWidget(p)

	p.applyValue(initialTime)

	return p
}

// validateTime validates the time entry format (HH:MM:SS or HH:MM)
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

// handleCalendarChange is the DateEntry event (tap or typed date; nil on
// cleared text) — a USER interaction.
func (p *MiniDateTimePicker) handleCalendarChange(t *time.Time) {
	if p.applying {
		return
	}
	if t == nil {
		logutil.Debug(dtpLogSource, "mini: date cleared — input incomplete, last valid value kept")
		p.pushValidation()
		return
	}
	p.commit()
}

// handleTyping keeps the validation state live while the user edits the
// time entry; the VALUE only commits on Enter (OnSubmitted).
func (p *MiniDateTimePicker) handleTyping(string) {
	if p.applying {
		return
	}
	p.pushValidation()
}

// handleSubmit is the Enter-key commit of the time entry — a USER
// interaction.
func (p *MiniDateTimePicker) handleSubmit(string) {
	if p.applying {
		return
	}
	p.commit()
}

// derive classifies the CURRENT display (calendar date + HH:MM:SS text).
// Empty text keeps the committed time components; a missing date or
// unparseable text is incomplete.
func (p *MiniDateTimePicker) derive() (time.Time, dtDeriveStatus) {
	txt := p.timeEntry.Text
	hour, minute, second := p.value.Hour(), p.value.Minute(), p.value.Second()
	if txt != "" {
		if t, err := time.Parse("15:04:05", txt); err == nil {
			hour, minute, second = t.Hour(), t.Minute(), t.Second()
		} else if t, err := time.Parse("15:04", txt); err == nil {
			hour, minute, second = t.Hour(), t.Minute(), 0
		} else {
			return time.Time{}, dtDerivedIncomplete
		}
	}

	d := p.calendar.Date
	if d == nil {
		if p.value.IsZero() && txt == "" {
			return time.Time{}, dtDerivedEmpty
		}
		return time.Time{}, dtDerivedIncomplete
	}

	loc := p.value.Location()
	if p.value.IsZero() {
		loc = d.Location()
	}
	cand := time.Date(d.Year(), d.Month(), d.Day(), hour, minute, second, 0, loc)
	if err := p.rng.check(cand); err != nil {
		return cand, dtDerivedRange
	}
	return cand, dtDerivedOK
}

// commit applies a user interaction with the same accept / reject-and-restore
// / keep-last rules as DateTimePicker.
func (p *MiniDateTimePicker) commit() {
	cand, st := p.derive()
	switch st {
	case dtDerivedOK:
		if !cand.Equal(p.value) {
			p.value = cand
			p.syncTimeDisplay()
			logutil.Debug(dtpLogSource, "mini: user commit: value -> %s", cand.Format("2006-01-02 15:04:05"))
			p.pushValidation()
			p.callOnChanged()
			return
		}
	case dtDerivedRange:
		p.applyValue(p.value)
		logutil.Debug(dtpLogSource, "mini: user edit rejected: %v", p.rng.check(cand))
	}
	p.pushValidation()
}

// syncTimeDisplay reformats the time entry from the current value under the
// echo guard.
func (p *MiniDateTimePicker) syncTimeDisplay() {
	prev := p.applying
	p.applying = true
	defer func() { p.applying = prev }()

	if p.value.IsZero() {
		p.timeEntry.SetText("")
		return
	}
	p.timeEntry.SetText(p.value.Format("15:04:05"))
}

// callOnChanged invokes the changed callback
func (p *MiniDateTimePicker) callOnChanged() {
	if p.onChanged != nil {
		p.onChanged(p.value)
	}
}

// applyValue writes value + display in one guarded (echo-free) step.
func (p *MiniDateTimePicker) applyValue(t time.Time) {
	prev := p.applying
	p.applying = true
	defer func() { p.applying = prev }()

	p.value = t
	if t.IsZero() {
		p.calendar.SetDate(nil)
		p.timeEntry.SetText("")
	} else {
		d := t
		p.calendar.SetDate(&d)
		p.timeEntry.SetText(t.Format("15:04:05"))
	}
	p.pushValidation()
}

// SetValue mirrors t into the picker WITHOUT firing onChanged. A zero t shows
// the empty state. An out-of-range t is applied (mirror contract) and
// reported via Validate().
func (p *MiniDateTimePicker) SetValue(t time.Time) {
	p.applyValue(t)
}

// Value returns the current committed datetime; the zero time.Time means the
// picker is empty.
func (p *MiniDateTimePicker) Value() time.Time {
	return p.value
}

// SetMinTime enforces a lower bound on committed values (zero = unbounded).
func (p *MiniDateTimePicker) SetMinTime(t time.Time) {
	p.rng.setMin(t)
	p.pushValidation()
}

// SetMaxTime enforces an upper bound on committed values (zero = unbounded).
func (p *MiniDateTimePicker) SetMaxTime(t time.Time) {
	p.rng.setMax(t)
	p.pushValidation()
}

// SetRequired marks the picker as required: while EMPTY (zero value, empty
// display) Validate() reports "empty required field", gating the hosting
// form/dialog submit button.
func (p *MiniDateTimePicker) SetRequired(required bool) {
	p.required = required
	p.pushValidation()
}

// SetOnChanged sets the callback for USER value changes (never fired from
// SetValue).
func (p *MiniDateTimePicker) SetOnChanged(callback func(time.Time)) {
	p.onChanged = callback
}

// Validate reports "empty required field" / "incomplete datetime input" /
// range errors / nil — see DateTimePicker.Validate (fyne.Validatable).
func (p *MiniDateTimePicker) Validate() error {
	cand, st := p.derive()
	switch st {
	case dtDerivedEmpty:
		if p.required {
			return errDTEmptyRequired
		}
		return nil
	case dtDerivedIncomplete:
		return errDTIncomplete
	case dtDerivedRange:
		return p.rng.check(cand)
	}
	if p.required && cand.IsZero() {
		return errDTEmptyRequired
	}
	return nil
}

// SetOnValidationChanged registers the fyne.Validatable callback. It fires
// on validation transitions only; the current state is Validate().
func (p *MiniDateTimePicker) SetOnValidationChanged(callback func(error)) {
	p.onValidationChanged = callback
}

// pushValidation recomputes the error and notifies on transition.
func (p *MiniDateTimePicker) pushValidation() {
	p.setError(p.Validate())
}

// Disable greys out and blocks the calendar and time entry (fyne
// Disableable). UI goroutine only.
func (p *MiniDateTimePicker) Disable() {
	if p.disabled {
		return
	}
	p.disabled = true
	p.calendar.Disable()
	p.timeEntry.Disable()
}

// Enable re-enables the picker after Disable. UI goroutine only.
func (p *MiniDateTimePicker) Enable() {
	if !p.disabled {
		return
	}
	p.disabled = false
	p.calendar.Enable()
	p.timeEntry.Enable()
}

// Disabled reports whether Disable has been called (without a later Enable).
func (p *MiniDateTimePicker) Disabled() bool {
	return p.disabled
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
