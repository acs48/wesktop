// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// DateTimePicker revision suite (2026-12-27 session, backlog P2-7 datetimepicker
// bullet): first-ever tests. The contract pinned here:
//
//   - onChanged is the USER callback: construction and SetValue never fire it
//     (programmatic echo — LS2/FG6 class); user commits fire it EXACTLY ONCE.
//   - only valid, in-range parses commit; empty/garbage text keeps the last
//     valid value (no silent clamps to the component minimum).
//   - a nil date (the DateEntry text cleared) never panics.
//
// RED-phase tests assert the fixed contract against the broken implementation.

// dtApp creates the test app all picker paths need (Entry.SetText touches the
// theme machinery).
func dtApp(t *testing.T) {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
}

// dtAttach renders the picker in a test window so the fyne DateEntry renderer
// is created — that is when DateEntry installs its internal Entry.OnChanged
// bridge, i.e. when programmatic SetDate starts echoing through the calendar
// handler. This mirrors the real (rendered) app behavior the defect fires in.
func dtAttach(t *testing.T, obj fyne.CanvasObject) {
	t.Helper()
	w := test.NewWindow(obj)
	w.Resize(fyne.NewSize(600, 600))
	obj.Resize(fyne.NewSize(600, 600))
}

// dtCounter is an onChanged recorder.
type dtCounter struct {
	calls []time.Time
}

func (c *dtCounter) fn(t time.Time) { c.calls = append(c.calls, t) }
func (c *dtCounter) n() int         { return len(c.calls) }
func (c *dtCounter) reset()         { c.calls = nil }

func dtAt(y int, mo time.Month, day, h, mi, s int) time.Time {
	return time.Date(y, mo, day, h, mi, s, 0, time.Local)
}

func recovered(fn func()) (panicVal any) {
	defer func() { panicVal = recover() }()
	fn()
	return nil
}

// ---------------------------------------------------------------------------
// PART 0 fact pins (v2.7.4 chain truth, green before AND after the fix —
// they document the firing chain the fix is designed against)
// ---------------------------------------------------------------------------

// TestDTChainPinV274 pins the DateEntry firing chain verified against fyne
// v2.7.4 widget/date_entry.go: once rendered, SetDate(&d) reaches the
// DateEntry.OnChanged handler exactly once with &d, and SetDate(nil) once
// with nil (the inner Entry.SetText bridge). A nil date is a REAL event —
// the widget side must tolerate it.
func TestDTChainPinV274(t *testing.T) {
	dtApp(t)
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), nil)
	dtAttach(t, p)

	var got []*time.Time
	p.calendar.OnChanged = func(d *time.Time) { got = append(got, d) } // pin probe (replaces handler)

	d2 := dtAt(2026, 5, 5, 0, 0, 0)
	p.calendar.SetDate(&d2)
	// the bridge delivers the RE-PARSED text (locale format, UTC zone) —
	// same calendar date, possibly a different instant/location.
	if len(got) != 1 || got[0] == nil || got[0].Year() != 2026 || got[0].Month() != 5 || got[0].Day() != 5 {
		t.Fatalf("SetDate chain fired %d time(s) with %v, want exactly 1 with 2026-05-05", len(got), got)
	}

	p.calendar.SetDate(nil)
	if len(got) != 2 || got[1] != nil {
		t.Fatalf("SetDate(nil) chain fired %d time(s) with %v, want a 2nd call with nil", len(got), got)
	}
}

// ---------------------------------------------------------------------------
// programmatic echo (constructor + SetValue must never fire onChanged)
// ---------------------------------------------------------------------------

func TestDTPConstructionFiresNoCallback(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	_ = NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	if c.n() != 0 {
		t.Errorf("construction fired onChanged %d time(s), want 0 — SetValue's entry SetText chain echoes the user callback", c.n())
	}
}

func TestDTPSetValueFiresNoCallback(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, p)
	c.reset()

	p.SetValue(dtAt(2026, 5, 6, 7, 8, 9))
	if c.n() != 0 {
		t.Errorf("SetValue fired onChanged %d time(s) with %v, want 0 — programmatic changes must be silent", c.n(), c.calls)
	}
	if v := p.Value(); v.Hour() != 7 || v.Minute() != 8 || v.Second() != 9 || v.Day() != 6 {
		t.Errorf("SetValue value = %v, want 2026-05-06 07:08:09", v)
	}
	if p.hourEntry.Text != "07" {
		t.Errorf("hour entry after SetValue = %q, want \"07\"", p.hourEntry.Text)
	}
}

func TestMiniSetValueFiresNoCallback(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	m := NewMiniDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, m)
	c.reset()

	m.SetValue(dtAt(2026, 5, 6, 7, 8, 9))
	if c.n() != 0 {
		t.Errorf("Mini SetValue fired onChanged %d time(s), want 0 — the rendered DateEntry chain echoes through the calendar handler", c.n())
	}
	if v := m.Value(); v.Hour() != 7 || v.Minute() != 8 || v.Second() != 9 || v.Day() != 6 {
		t.Errorf("Mini SetValue value = %v, want 2026-05-06 07:08:09", v)
	}
	if m.timeEntry.Text != "07:08:09" {
		t.Errorf("Mini time entry after SetValue = %q, want \"07:08:09\"", m.timeEntry.Text)
	}
}

// ---------------------------------------------------------------------------
// user commits fire EXACTLY once (calendar tap must not double-fire)
// ---------------------------------------------------------------------------

func TestDTPCalendarTapFiresOnce(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, p)

	// user types "5" (unpadded) in the hour entry — a legal user commit
	p.hourEntry.SetText("5")
	if c.n() == 0 {
		t.Fatal("user hour edit did not fire onChanged")
	}
	c.reset()

	// user taps 2026-04-12 in the calendar popup (exactly what fyne's
	// setDate does on tap)
	d2 := dtAt(2026, 4, 12, 0, 0, 0)
	p.calendar.SetDate(&d2)

	if c.n() != 1 {
		t.Errorf("calendar tap fired onChanged %d time(s) with %v, want exactly 1 — updateFromCalendar + the entry reformat chain double-fire", c.n(), c.calls)
	}
	v := p.Value()
	if v.Year() != 2026 || v.Month() != 4 || v.Day() != 12 || v.Hour() != 5 || v.Minute() != 30 {
		t.Errorf("value after calendar tap = %v, want 2026-04-12 05:30", v)
	}
	if p.hourEntry.Text != "05" {
		t.Errorf("hour entry after tap = %q, want \"05\" (normalized)", p.hourEntry.Text)
	}
}

func TestDTPNoEchoWhenNothingChanged(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, p)

	d2 := dtAt(2026, 4, 12, 0, 0, 0)
	p.calendar.SetDate(&d2) // tap → commit (one call allowed)
	c.reset()

	d2again := dtAt(2026, 4, 12, 0, 0, 0)
	p.calendar.SetDate(&d2again) // re-tap the same date — nothing changed
	if c.n() != 0 {
		t.Errorf("re-selecting the same date fired onChanged %d time(s), want 0", c.n())
	}
}

// ---------------------------------------------------------------------------
// commit only valid parses: keep-last, no silent clamps, nil-safe
// ---------------------------------------------------------------------------

func TestDTPEmptyEntryKeepsLastValidValue(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, p)

	p.minuteEntry.SetText("10") // user commit 14:10:00
	c.reset()

	p.minuteEntry.SetText("") // user clears the field (legal per the Validator)
	if c.n() != 0 {
		t.Errorf("clearing an entry fired onChanged %d time(s), want 0 — the empty field must not commit", c.n())
	}
	v := p.Value()
	if v.Hour() != 14 || v.Minute() != 10 {
		t.Errorf("value after clearing = %v, want the last valid 14:10 (no silent clamp to 00)", v)
	}
}

func TestDTPGarbageEntryKeepsLastValidValue(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, p)
	c.reset()

	p.hourEntry.SetText("x") // garbage (a Validator would block this while typing; SetValue-style writes must not commit)
	if c.n() != 0 {
		t.Errorf("garbage hour text fired onChanged %d time(s), want 0", c.n())
	}
	if v := p.Value(); v.Hour() != 14 {
		t.Errorf("value after garbage text = %v, want the last valid hour 14 (no clamp)", v)
	}
}

func TestDTPCalendarClearedNilDoesNotPanic(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, p)
	c.reset()

	// the rendered DateEntry fires its OnChanged(nil) when its text is
	// cleared — the handler dereferences *t unguarded today
	if r := recovered(func() { p.calendar.OnChanged(nil) }); r != nil {
		t.Fatalf("clearing the date panicked: %v", r)
	}
	if c.n() != 0 {
		t.Errorf("clearing the date fired onChanged %d time(s), want 0", c.n())
	}
	v := p.Value()
	if v.Day() != 1 || v.Hour() != 14 {
		t.Errorf("value after clearing the date = %v, want the last valid value kept", v)
	}
}

// ---------------------------------------------------------------------------
// MiniDateTimePicker: same commit discipline on the HH:MM:SS entry
// ---------------------------------------------------------------------------

func TestMiniSubmitGarbageKeepsValueNoEcho(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	m := NewMiniDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, m)
	c.reset()

	// the test driver bypasses the typing Validator — write then Enter a
	// garbage time text
	m.timeEntry.SetText("25:99:99")
	m.timeEntry.OnSubmitted(m.timeEntry.Text) // fyne submits with e.Text
	if c.n() != 0 {
		t.Errorf("garbage submit fired onChanged %d time(s), want 0 — parseTimeEntry fires onChanged even when nothing parsed", c.n())
	}
	v := m.Value()
	if v.Day() != 1 || v.Hour() != 14 || v.Minute() != 30 {
		t.Errorf("value after garbage submit = %v, want the last valid value kept", v)
	}
}

func TestMiniUserCommitsFireOnce(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	m := NewMiniDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, m)

	m.timeEntry.SetText("05:15:00")
	m.timeEntry.OnSubmitted(m.timeEntry.Text) // user types, then presses Enter
	if c.n() != 1 {
		t.Fatalf("time submit fired onChanged %d time(s), want exactly 1", c.n())
	}
	c.reset()

	d2 := dtAt(2026, 4, 12, 0, 0, 0)
	m.calendar.SetDate(&d2) // user taps a date
	if c.n() != 1 {
		t.Errorf("calendar tap fired onChanged %d time(s), want exactly 1", c.n())
	}
	v := m.Value()
	if v.Month() != 4 || v.Day() != 12 || v.Hour() != 5 || v.Minute() != 15 {
		t.Errorf("value after tap = %v, want 2026-04-12 05:15", v)
	}
}

// ---------------------------------------------------------------------------
// min/max enforcement (additive API: Mini SetMinTime/SetMaxTime, both types
// fyne.Validatable + SetRequired)
// ---------------------------------------------------------------------------

func TestDTPMinMaxUserRejectRestore(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 6, 15, 12, 0, 0), c.fn)
	dtAttach(t, p)
	p.SetMinTime(dtAt(2026, 1, 1, 0, 0, 0))
	p.SetMaxTime(dtAt(2026, 12, 31, 23, 59, 59))
	c.reset()

	// user taps a 2027 date — out of range: reject AND restore
	d := dtAt(2027, 4, 12, 0, 0, 0)
	p.calendar.SetDate(&d)
	if c.n() != 0 {
		t.Errorf("out-of-range tap fired onChanged %d time(s), want 0", c.n())
	}
	v := p.Value()
	if v.Year() != 2026 || v.Month() != 6 || v.Day() != 15 || v.Hour() != 12 {
		t.Errorf("value after out-of-range tap = %v, want the last valid value kept", v)
	}
	if dd := p.calendar.Date; dd == nil || dd.Year() != 2026 || dd.Day() != 15 {
		t.Errorf("calendar display after reject = %v, want restored to 2026-06-15", dd)
	}
	// reject-and-restore leaves a CONSISTENT state (value + display valid),
	// so validation is clean again — the range error is surfaced during the
	// rejected attempt, not as a persistent flag.
	if err := p.Validate(); err != nil {
		t.Errorf("restored state must validate clean: %v", err)
	}

	// a valid user edit clears the error and commits once
	p.hourEntry.SetText("9")
	if c.n() != 1 {
		t.Errorf("valid edit fired onChanged %d time(s), want 1", c.n())
	}
	if err := p.Validate(); err != nil {
		t.Errorf("in-range value rejected: %v", err)
	}
}

func TestDTPSetValueOutOfRangeMirrors(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 6, 15, 12, 0, 0), c.fn)
	dtAttach(t, p)
	p.SetMinTime(dtAt(2026, 1, 1, 0, 0, 0))
	c.reset()

	// SetValue is the programmatic mirror: it APPLIES (even out of range, so
	// the widget can represent a model field) and reports the error.
	p.SetValue(dtAt(2025, 5, 5, 0, 0, 0))
	if c.n() != 0 {
		t.Errorf("SetValue fired onChanged %d time(s), want 0", c.n())
	}
	if v := p.Value(); v.Year() != 2025 {
		t.Errorf("SetValue did not mirror: %v", v)
	}
	if err := p.Validate(); err == nil {
		t.Error("out-of-range mirrored value must report a validation error")
	}

	p.SetValue(dtAt(2026, 7, 1, 0, 0, 0))
	if err := p.Validate(); err != nil {
		t.Errorf("in-range SetValue still failing: %v", err)
	}
}

func TestMiniMinMaxUserRejectRestoreAndMirror(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	m := NewMiniDateTimePickerWithValue(dtAt(2026, 6, 15, 12, 0, 0), c.fn)
	dtAttach(t, m)
	m.SetMinTime(dtAt(2026, 1, 1, 0, 0, 0))
	m.SetMaxTime(dtAt(2026, 12, 31, 23, 59, 59))
	c.reset()

	// user enters a 2027 date — reject and restore
	d := dtAt(2027, 4, 12, 0, 0, 0)
	m.calendar.SetDate(&d)
	if c.n() != 0 {
		t.Errorf("Mini out-of-range tap fired onChanged %d time(s), want 0", c.n())
	}
	if v := m.Value(); v.Year() != 2026 || v.Month() != 6 {
		t.Errorf("Mini value after reject = %v, want last valid kept", v)
	}
	if dd := m.calendar.Date; dd == nil || dd.Year() != 2026 {
		t.Errorf("Mini calendar not restored after reject: %v", dd)
	}
	if err := m.Validate(); err != nil {
		t.Errorf("Mini restored state must validate clean: %v", err)
	}

	// SetValue mirrors an out-of-range value and flags it
	m.SetValue(dtAt(2025, 1, 1, 0, 0, 0))
	if c.n() != 0 {
		t.Errorf("Mini SetValue fired onChanged %d time(s), want 0", c.n())
	}
	if err := m.Validate(); err == nil {
		t.Error("Mini out-of-range mirror must report a validation error")
	}
	m.SetValue(dtAt(2026, 8, 1, 0, 0, 0))
	if err := m.Validate(); err != nil {
		t.Errorf("Mini in-range mirror still failing: %v", err)
	}
}

func TestDTMinGTMaxMisuseNoCrash(t *testing.T) {
	dtApp(t)
	p := NewDateTimePickerWithValue(dtAt(2026, 6, 15, 12, 0, 0), nil)
	p.SetMaxTime(dtAt(2026, 1, 1, 0, 0, 0))
	p.SetMinTime(dtAt(2027, 1, 1, 0, 0, 0)) // min after max — caller misuse (WARN)
	p.SetValue(dtAt(2026, 6, 15, 12, 0, 0))
	if err := p.Validate(); err == nil {
		t.Error("min>max must leave every value out of range")
	}
}

// ---------------------------------------------------------------------------
// fyne.Validatable: required / empty / partial states + form & dialog gating
// ---------------------------------------------------------------------------

func TestDTPRequiredEmptyValidatable(t *testing.T) {
	dtApp(t)
	p := NewDateTimePickerWithValue(time.Time{}, nil)
	dtAttach(t, p)

	if err := p.Validate(); err != nil {
		t.Errorf("empty non-required picker must validate clean: %v", err)
	}
	p.SetRequired(true)
	if err := p.Validate(); !errors.Is(err, errDTEmptyRequired) {
		t.Errorf("empty required picker error = %v, want %v", err, errDTEmptyRequired)
	}

	v := dtAt(2026, 6, 15, 12, 0, 0)
	p.SetValue(v)
	if err := p.Validate(); err != nil {
		t.Errorf("filled required picker must validate clean: %v", err)
	}
	p.SetValue(time.Time{})
	if err := p.Validate(); !errors.Is(err, errDTEmptyRequired) {
		t.Errorf("re-emptied required picker error = %v, want %v", err, errDTEmptyRequired)
	}
	p.SetRequired(false)
	if err := p.Validate(); err != nil {
		t.Errorf("cleared required flag still gating: %v", err)
	}
}

func TestDTValidationCallbackTransitions(t *testing.T) {
	dtApp(t)
	p := NewDateTimePickerWithValue(time.Time{}, nil)
	dtAttach(t, p)

	var events []error
	p.SetOnValidationChanged(func(err error) { events = append(events, err) })

	p.SetRequired(true) // valid -> error
	p.SetValue(dtAt(2026, 6, 15, 12, 0, 0))
	p.SetValue(dtAt(2026, 7, 16, 13, 0, 0)) // error -> nil, then stable
	p.SetRequired(false)                    // still valid — no event

	if len(events) != 2 {
		t.Fatalf("validation events = %d (%v), want exactly 2 (err, nil)", len(events), events)
	}
	if events[0] == nil || events[1] != nil {
		t.Fatalf("validation event sequence = %v, want [err, nil]", events)
	}
}

func TestDTFormValidatePassthrough(t *testing.T) {
	dtApp(t)
	m := NewMiniDateTimePickerWithValue(time.Time{}, nil)
	dtAttach(t, m)
	m.SetRequired(true)

	form := widget.NewForm(widget.NewFormItem("When", m))
	if err := form.Validate(); err == nil {
		t.Error("Form.Validate did not surface the picker's required error")
	}
	m.SetValue(dtAt(2026, 6, 15, 12, 0, 0))
	if err := form.Validate(); err != nil {
		t.Errorf("Form.Validate after filling the picker: %v", err)
	}
}

// TestDTDialogSubmitGating pins the submit-gating contract: a dialog.Form
// holding an empty required picker blocks Submit, and fixing the picker
// re-enables it. Note widget.NewForm registers the per-item validation
// hooks lazily at first renderer creation — the MinSize() call below is
// what dialog sizing and NewFormGenDialog (formDialog.MinSize()) perform,
// so real flows always have the channel active.
func TestDTDialogSubmitGating(t *testing.T) {
	dtApp(t)
	w := test.NewWindow(nil)

	p := NewDateTimePickerWithValue(time.Time{}, nil)
	p.SetRequired(true)
	fired := 0
	d := dialog.NewForm("t", "OK", "Cancel",
		[]*widget.FormItem{widget.NewFormItem("When", p)},
		func(ok bool) { fired++ }, w)
	_ = d.MinSize()

	d.Submit() // empty required — Ok disabled, no response
	if fired != 0 {
		t.Fatalf("Submit on an invalid form invoked the callback %d time(s)", fired)
	}

	p.SetValue(dtAt(2026, 6, 15, 12, 0, 0))
	d.Submit()
	if fired != 1 {
		t.Fatalf("Submit after fixing the picker fired %d time(s), want 1", fired)
	}
}

// ---------------------------------------------------------------------------
// empty state, disable propagation
// ---------------------------------------------------------------------------

func TestDTEmptyStateRoundTrip(t *testing.T) {
	dtApp(t)
	c := &dtCounter{}
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), c.fn)
	dtAttach(t, p)

	p.SetValue(time.Time{})
	if p.calendar.Date != nil || p.hourEntry.Text != "" || p.minuteEntry.Text != "" || p.secondEntry.Text != "" {
		t.Fatalf("zero SetValue must clear the display: date=%v texts=%q/%q/%q",
			p.calendar.Date, p.hourEntry.Text, p.minuteEntry.Text, p.secondEntry.Text)
	}
	if !p.Value().IsZero() {
		t.Error("Value() after clearing is not zero")
	}

	// from empty, a date-only tap commits midnight and fires once
	c.reset()
	d := dtAt(2026, 4, 12, 0, 0, 0)
	p.calendar.SetDate(&d)
	if c.n() != 1 {
		t.Fatalf("date-only commit from empty fired %d time(s), want 1", c.n())
	}
	v := p.Value()
	if v.Month() != 4 || v.Day() != 12 || v.Hour() != 0 {
		t.Errorf("date-only commit value = %v, want 2026-04-12 00:00", v)
	}
	if p.hourEntry.Text != "00" {
		t.Errorf("hour entry after date-only commit = %q, want \"00\"", p.hourEntry.Text)
	}
}

func TestMiniEmptyState(t *testing.T) {
	dtApp(t)
	m := NewMiniDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), nil)
	dtAttach(t, m)

	m.SetValue(time.Time{})
	if m.calendar.Date != nil || m.timeEntry.Text != "" {
		t.Errorf("Mini zero SetValue must clear the display: date=%v text=%q", m.calendar.Date, m.timeEntry.Text)
	}
	if err := m.Validate(); err != nil {
		t.Errorf("empty non-required Mini must validate clean: %v", err)
	}
	m.SetRequired(true)
	if err := m.Validate(); !errors.Is(err, errDTEmptyRequired) {
		t.Errorf("empty required Mini error = %v, want %v", err, errDTEmptyRequired)
	}
}

func TestDTDisableEnablePropagates(t *testing.T) {
	dtApp(t)
	p := NewDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), nil)
	dtAttach(t, p)

	p.Disable()
	if !p.Disabled() || !p.hourEntry.Disabled() || !p.minuteEntry.Disabled() ||
		!p.secondEntry.Disabled() || !p.calendar.Disabled() {
		t.Error("DateTimePicker.Disable did not reach all children")
	}
	p.Enable()
	if p.Disabled() || p.hourEntry.Disabled() || p.calendar.Disabled() {
		t.Error("DateTimePicker.Enable did not re-enable the children")
	}

	m := NewMiniDateTimePickerWithValue(dtAt(2026, 3, 1, 14, 30, 0), nil)
	dtAttach(t, m)
	m.Disable()
	if !m.Disabled() || !m.timeEntry.Disabled() || !m.calendar.Disabled() {
		t.Error("MiniDateTimePicker.Disable did not reach the children")
	}
	m.Enable()
	if m.Disabled() || m.timeEntry.Disabled() {
		t.Error("MiniDateTimePicker.Enable did not re-enable the children")
	}
}
