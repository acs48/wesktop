// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop/dataconnector"
)

// FormGenTagParser parses the compact formgen tag syntax.
//
// Syntax: key=[value];key2=[value2];flag1;key3=[value3]
//
// Keys are case-insensitive; values may contain "=" and optionally sit in
// surrounding brackets. The split on ";" runs first, so a value cannot
// contain ";". Boolean flags store the value "true"; for duplicate keys the
// last occurrence wins.
//
// Supported keys:
//   - desc: Field description (also the radio / check GROUP key)
//   - label: Option label inside a radio / check group (default: field name).
//     Two members sharing a group label (case-insensitively) are caller
//     misuse: the group renders ONE option, the LAST field owns the binding,
//     and a WARN is logged at construction.
//   - tab: Tab name for the tabbed presentation (default "General")
//   - default: Default value
//   - min: Minimum value (numeric/duration/timestamp)
//   - max: Maximum value (numeric/duration/timestamp)
//   - size: String max length (bytes)
//   - options: Dropdown options (int-based types), separated by |||. Duplicate
//     option texts are caller misuse (construction WARN — the second copy is
//     unreachable, Select.SelectedIndex() resolves the first match).
//   - radio: Marks a bool field as member of the desc-named radio group (value ignored)
//   - check: Marks a bool field as member of the desc-named check group (value ignored)
//   - onchange: Method name on the struct; invoked as func(<field type>, error)
//     on USER interaction only
//
// Boolean flags (no value needed):
//   - include: no-op marker (a tagged field is included by default)
//   - isrequired/required: Field is required
//   - password: Password field (for strings)
//
// Example:
//
//	`formgen:"desc=[Base URL];default=[http://example.com:8080];isrequired"`
//	`formgen:"desc=[Port];default=[8080];min=[1];max=[65535]"`
//	`formgen:"desc=[Log Level];options=[Debug|||Info|||Error]"`
func FormGenTagParser(tag string) map[string]string {
	result := make(map[string]string)
	if tag == "" {
		return result
	}

	parts := strings.Split(tag, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		idx := strings.Index(part, "=")
		if idx == -1 {
			// Boolean flag
			result[strings.ToLower(part)] = "true"
		} else {
			key := strings.TrimSpace(strings.ToLower(part[:idx]))
			value := strings.TrimSpace(part[idx+1:])
			// Remove surrounding brackets if present
			if len(value) >= 2 && value[0] == '[' && value[len(value)-1] == ']' {
				value = value[1 : len(value)-1]
			}
			result[key] = value
		}
	}
	return result
}

// FormGenUtility automatically generates a form from the fields of one or
// more structs, mapping types, labels and behaviours from the field names
// and their `formgen` tags — no other artifact required.
//
// Currently supported types are:
//   - string, *string
//   - int, int8, int16, int32, int64 and their pointer versions
//   - float32, float64 and their pointer versions
//   - bool (checkbox, or radio-group / check-group member) and *bool
//     (three-state select: true / false / default)
//   - time.Time (bound to a MiniDateTimePicker: date popup + HH:MM:SS
//     entry; the default may be "now"; min/max tags enforce the picker's
//     bounds; values round-trip as time.Time, never as text) and
//     time.Duration (see ParseDurationExtended — the stdlib units plus
//     d/w/mo/y)
//   - []string (multi-line entry, one element per line)
//   - int alias for dropdown select entry only, e.g. type weekday int
//     with an options=[A|||B|||C] tag
//
// Unsupported fields (uint family, nested non-embedded structs, interfaces,
// other pointers, untagged fields) are silently skipped.
//
// # What it is
//
// The zero-wrapper typed setter for plain data-holder structs: you tag the
// exported fields, the form is generated — entries, defaults, validators,
// radio/check groups, onchange callbacks and four presentations. The value
// is the UI get/set code you do NOT write. It is a plain Fyne composite
// with no internal synchronization: see §Threading and ownership for what
// that means when other goroutines consume the bound struct.
//
// # Tag syntax
//
// Mainly, the Fyne form inputs are configured via the struct fields' tags,
// using the compact single-`formgen` syntax parsed by FormGenTagParser:
//
//	type Config struct {
//	    BaseURL  string        `formgen:"desc=[Base URL];default=[http://example.com:8080];isrequired"`
//	    Port     int           `formgen:"desc=[Port];default=[8080];min=[1];max=[65535]"`
//	    APIKey   string        `formgen:"desc=[API Key];password;isrequired"`
//	    Enable   bool          `formgen:"desc=[Enable Logging]"`
//	    Timeout  time.Duration `formgen:"desc=[Timeout];default=[30s]"`
//	    LogLevel LogLevel      `formgen:"desc=[Log Level];options=[Debug|||Info|||Error]"`
//	    Advanced bool          `formgen:"desc=[Advanced options];tab=[Advanced]"`
//	}
//
// # Binding contract
//
//   - Pass POINTERs to structs: a struct passed by value is skipped (its
//     copy cannot receive values — two-way binding would panic on submit).
//   - Keep tagged field names unique ACROSS the s entries: two bound
//     structs sharing a tagged field name render two items, but the
//     setter/sync/enable maps are keyed by bare name and the
//     LAST-processed struct owns them — the first field's widget still
//     fires its `onchange`, yet its struct field never receives
//     submitted values.
//   - Embedded structs are flattened — value-kind embeds only (an
//     embedded pointer type such as *Base is NOT flattened; it renders
//     nothing). Tags never flow into an embed: every field of the
//     embedded struct carries its own `formgen` tag; untagged ones are
//     skipped as anywhere else. When a field name shadows an embedded
//     one, the shallowest definition wins (Go selector semantics) and
//     the shadowed field is not rendered. The embedded struct TYPE must
//     be exported: promoted fields of an unexported embedded struct are
//     read-only through reflect, so that whole embed is skipped.
//   - Radio / check groups are bool-only and keyed by `desc`: fields
//     sharing a desc merge into ONE group widget (the tag value is ignored).
//     Enable/Disable and re-sync of one member act on the whole group.
//     Two members sharing desc AND label (case-insensitively — the widgets
//     match options by text) are caller misuse: the group renders ONE option,
//     the LAST processed field owns the option's binding (the first field
//     never updates on confirm and its `onchange` never fires), and a WARN
//     is logged at construction.
//   - `onchange` names a method on the struct (value or pointer receiver)
//     with signature func(<field type>, error); any other signature —
//     including a wrong first-argument type — is rejected and logged
//     (logutil source "formgen", WARN) at construction, never silently
//     skipped per interaction. Callbacks fire ONLY on user interaction:
//     construction, ResetStruct, keep-value re-application and
//     OverrideEntry are programmatic and never echo into the callback. In a
//     radio / check group every member carrying `onchange` is notified with
//     its own new bool state.
//   - time.Time fields render as a MiniDateTimePicker. Syncing a field in
//     (OverrideEntry / keep-struct shows) mirrors the value into the picker
//     WITHOUT firing onchange (SetValue is programmatic-silent); a user
//     commit fires onchange once with the committed value and a nil error
//     (the picker only commits valid, in-range datetimes). Submitting
//     writes the picker's committed value; while the picker is invalid
//     (required-but-empty, out of the min/max bounds, or mid-incomplete
//     input) the field is left untouched and the hosting form/dialog gates
//     its submit button via fyne.Validatable. A zero field with isrequired
//     therefore keeps Ok disabled until the user picks a value.
//   - Every method must run on the UI goroutine — see §Threading and
//     ownership, including what cross-goroutine consumption of the bound
//     structs requires.
//
// # Threading and ownership
//
// The base use is single-threaded: construction, every method, every
// generated widget and every callback run on the UI goroutine, and the
// bound structs are UI-owned. There is no mutex, atomic or copy inside
// FormGen — that is what keeps it simple, and what you must respect if
// another goroutine consumes the same struct.
//
//   - Struct WRITES happen on the UI goroutine in three places: submit (all
//     field setters run, entries failing validation are skipped),
//     OverrideField and ResetStruct. Struct READS happen in the entry syncs
//     (keep-values shows, OverrideEntry, syncAllEntries).
//   - OnSubmit and the onchange callbacks fire on the UI goroutine —
//     OnSubmit runs AFTER the submit wrote the fields. Reading the struct
//     inside them is race-free, which makes them the supported hand-off
//     point: copy the fields you need and pass the COPY to your worker (the
//     go statement or channel send carries the happens-before edge).
//   - Sharing the LIVE struct with another goroutine is caller duty: the
//     next submit (or an OverrideField / ResetStruct) writes the fields
//     underneath an outside reader. Synchronize with your own lock, on both
//     sides — use with care.
//   - Code that mutates a bound struct from a worker must serialize those
//     writes with the UI's AND marshal the follow-up OverrideEntry (or a
//     presentation show) onto the UI goroutine with fyne.Do — fyne.Do
//     orders Fyne access, it does NOT synchronize the field data.
//
// # DataConnector mode
//
// EnableDataConnector switches on a thread-safe consumption pattern that
// needs NO synchronization in user code: FormGenUtility is a
// dataconnector.DataPublisher (push-then-pull, like the rest of wesktop),
// and the UI goroutine stays the ONLY writer of the bound structs.
//
//   - A CONFIRMED submit (any presentation) becomes one atomic step: all
//     field setters run, then an internal mutex-protected snapshot of the
//     bound structs is refreshed, then NewDataAvaliable() publishes the
//     change, and the user's current OnSubmit runs LAST (FG8 semantics —
//     re-assigning fgu.OnSubmit never disables the snapshot/publish).
//     Dismisses publish nothing.
//   - A worker registers with AddListener; its NewDataReader runs on the
//     publishing (UI) goroutine, so it must only SIGNAL its own goroutine
//     (channel) and pull there — never touch Fyne (the standard
//     DataPublisher contract). Pulling means GetData(i) / CopyOut(i, &dest)
//     / FormGenCopyOf[T](fgu): each returns a private value copy of the
//     LAST CONFIRMED snapshot, safe to keep across later submits; pulls
//     never see half-edited entries (later edits update the live structs
//     only, and the snapshot is rewritten wholesale at confirm).
//   - The snapshot copies ONLY the formgen-tagged fields FormGen binds;
//     every other field (untagged, unexported) arrives ZERO in the copy —
//     fine for the base use of pure data-holder structs, a hard limit for
//     hybrid structs (keep using the original pattern then). The copy is
//     shallow per field, which is safe because FormGen assigns whole fresh
//     values on every write — do not hand copy internals (slices,
//     pointers) back to the UI or mutate them yourself.
//   - Two coexisting patterns: ORIGINAL — share the struct pointers and
//     follow §Threading and ownership (copy out inside OnSubmit/onchange);
//     SAFE — share the *FormGenUtility, receive publishes, pull copies.
//     GetData before the first confirmed submit (and for skipped entries:
//     nil, by-value or unsupported) returns ok=false with a warn-once.
//   - Mode is opt-in, idempotent and zero-cost when off (one atomic check
//     per submit); the mutex guards ONLY the snapshot slot — Fyne access
//     and the live structs keep the single UI-goroutine ownership model.
//
// # Presentations
//
// NewFormGenDialog builds all presentations up front over the SAME field
// widgets: the flat dialog.Form (GetDialog), a scrollable custom dialog
// (ShowScrollableDialog), a tabbed scrollable dialog grouped by the `tab`
// tag (ShowTabbedScrollableDialog, all tabs in creation order in the flat
// dialog) and the bare widget.Form for embedding (GetWidget). Sharing the
// entries keeps values consistent across presentations, but only ONE
// presentation may be shown/attached at a time (a Fyne object has a single
// live geometry).
//
// ShowDialog-equivalent behaviour is provided by GetDialog+Show; the first
// show under KeepStructExceptOnFirstShow intentionally displays an empty
// form (tag defaults as placeholders — "new item" flow) and confirming
// untouched required-with-default fields applies those defaults. time.Time
// pickers are the exception: the default is PRE-FILLED into the picker as a
// real value (there is no placeholder state on a picker), so the first show
// already displays it and confirming an untouched field writes it.
type FormGenUtility struct {
	// DataPublisherBase powers §DataConnector mode: EnableDataConnector arms
	// publish-on-confirm; without it the publisher is inert.
	dataconnector.DataPublisherBase

	s []any

	w          fyne.Window
	firstEntry fyne.Focusable

	formItems     []*widget.FormItem
	fieldSetter   map[string]func()
	formClearer   map[string]func()
	entrySetter   map[string]func()
	entryDisabler map[string]func()
	entryEnabler  map[string]func()

	formDialog             *dialog.FormDialog
	scrollableDialog       *dialog.CustomDialog
	tabbedScrollableDialog *dialog.CustomDialog
	scrollMinSize          fyne.Size
	OnSubmit               func(bool)
	formWidget             *widget.Form

	firstShow bool
	// applying marks programmatic entry syncs (construction, keep-values,
	// OverrideEntry) so the onchange callbacks never echo. UI goroutine only.
	applying bool

	// DataConnector mode (§DataConnector mode). dcEnabled is atomic so a
	// worker's pull sees EnableDataConnector race-free; dcLock guards ONLY
	// dcCopies (the snapshot slot) — live structs stay UI-goroutine-owned.
	dcEnabled  atomic.Bool
	dcLock     sync.Mutex
	dcPlans    []fgCopyPlan // immutable after construction, parallel to s
	dcCopies   []any        // last confirmed snapshot, nil slot = skipped entry
	dcWarnOff  atomic.Bool
	dcWarnNone atomic.Bool
	dcWarnType atomic.Bool
}

// fgCopyPlan is the DataConnector copy recipe for one accepted bound struct:
// its type plus the reflect index paths of every tagged field collected at
// construction (shadowed fields included — distinct memory, both copied).
type fgCopyPlan struct {
	typ   reflect.Type
	paths [][]int
}

// OverrideEntry overrides the content of the entry from the value stored in the specified field.
// Field name must match the field as typed in the struct passed to the FormGenUtility. Use to
// update the entry in the form if the struct is altered, while the form is open. This is a
// programmatic sync: the field's onchange callback does NOT fire.
func (fgu *FormGenUtility) OverrideEntry(fieldName string) {
	if f, ok := fgu.entrySetter[fieldName]; ok {
		prev := fgu.applying
		fgu.applying = true
		defer func() { fgu.applying = prev }()
		f()
	}
}

// OverrideField overrides the value stored in the struct from the value in the dedicated entry.
// Field name must match the field as typed in the struct passed to the FormGenUtility. Use to
// update the struct from the entry before the Confirm button is pressed in the form. An entry
// that currently fails validation leaves the field untouched.
func (fgu *FormGenUtility) OverrideField(fieldName string) {
	if f, ok := fgu.fieldSetter[fieldName]; ok {
		f()
	}
}

// EnableEntry enables the entry in the form.
// Field name must match the field as typed in the struct passed to the FormGenUtility.
// Radio / check group members share one group widget: enabling one enables the group.
func (fgu *FormGenUtility) EnableEntry(fieldName string) {
	if f, ok := fgu.entryEnabler[fieldName]; ok {
		f()
	}
}

// DisableEntry disables the entry in the form.
// Field name must match the field as typed in the struct passed to the FormGenUtility.
// Radio / check group members share one group widget: disabling one disables the group.
func (fgu *FormGenUtility) DisableEntry(fieldName string) {
	if f, ok := fgu.entryDisabler[fieldName]; ok {
		f()
	}
}

// formFieldState holds the shared state for form field processing
type formFieldState struct {
	firstEntrySet       bool
	radioGroupEntries   map[string]*widget.RadioGroup
	radioGroupFields    map[string]map[string]reflect.Value
	radioGroupCallbacks map[string]map[string]reflect.Value
	checkGroupEntries   map[string]*widget.CheckGroup
	checkGroupFields    map[string]map[string]reflect.Value
	checkGroupCallbacks map[string]map[string]reflect.Value
	tabGroupFields      map[string][]*widget.FormItem
	tabGroupList        []string
}

// sameLabelSet compares two option slices as sets (order-insensitive).
func sameLabelSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[string]bool, len(a))
	for _, s := range a {
		set[s] = true
	}
	for _, s := range b {
		if !set[s] {
			return false
		}
	}
	return true
}

// collidingGroupLabel reports whether label collides case-insensitively with
// an option already registered in a radio / check group, returning the
// registered text. The widgets match options by text (CheckGroup with
// strings.EqualFold), so "Fast" and "fast" are ONE option at the widget
// level even though the per-group field/callback maps would hold two keys.
func collidingGroupLabel(registered map[string]reflect.Value, label string) (string, bool) {
	for existing := range registered {
		if strings.EqualFold(existing, label) {
			return existing, true
		}
	}
	return "", false
}

// notifyRadioGroup fans a USER radio-group selection out to every member's
// onchange callback with that member's own new bool state (the group widget
// has one OnChanged shared by all members). Programmatic syncs
// (fgu.applying) never echo into user callbacks.
func (fgu *FormGenUtility) notifyRadioGroup(state *formFieldState, group, selected string) {
	if fgu.applying {
		return
	}
	errZero := reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())
	for _, opt := range state.radioGroupEntries[group].Options {
		if cb, ok := state.radioGroupCallbacks[group][opt]; ok && cb.IsValid() {
			callOnChangeCallback(cb, []reflect.Value{reflect.ValueOf(selected == opt), errZero})
		}
	}
}

// notifyCheckGroup is the CheckGroup counterpart of notifyRadioGroup.
func (fgu *FormGenUtility) notifyCheckGroup(state *formFieldState, group string, mEntry *widget.CheckGroup, selected []string) {
	if fgu.applying {
		return
	}
	errZero := reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())
	sel := make(map[string]bool, len(selected))
	for _, s := range selected {
		sel[s] = true
	}
	for _, opt := range mEntry.Options {
		if cb, ok := state.checkGroupCallbacks[group][opt]; ok && cb.IsValid() {
			callOnChangeCallback(cb, []reflect.Value{reflect.ValueOf(sel[opt]), errZero})
		}
	}
}

// onChangeSignatureOK reports whether t can receive the two arguments
// (<field value>, error) that every onchange call site passes to the
// callback resolved from the `onchange` formgen tag.
func onChangeSignatureOK(t reflect.Type) bool {
	if t.Kind() != reflect.Func || t.NumIn() != 2 || t.IsVariadic() {
		return false
	}
	errorType := reflect.TypeOf((*error)(nil)).Elem()
	in1 := t.In(1)
	return in1.Kind() == reflect.Interface && errorType.Implements(in1)
}

// callOnChangeCallback invokes an onchange callback only when its signature
// actually accepts the provided arguments; mismatches are logged and skipped
// instead of panicking inside entry event handlers.
func callOnChangeCallback(cb reflect.Value, args []reflect.Value) {
	if !cb.IsValid() {
		return
	}
	t := cb.Type()
	if !onChangeSignatureOK(t) || t.NumIn() != len(args) {
		logutil.Debug("formgen", "onchange signature %s incompatible with %d call argument(s) — call skipped", t, len(args))
		return
	}
	for i, a := range args {
		if !a.IsValid() {
			logutil.Debug("formgen", "onchange call argument %d invalid for %s — call skipped", i, t)
			return
		}
		if !a.Type().AssignableTo(t.In(i)) {
			logutil.Debug("formgen", "onchange call argument %d of type %s not assignable to %s — call skipped", i, a.Type(), t.In(i))
			return
		}
	}
	cb.Call(args)
}

// processField processes a single field and creates the appropriate form widget
func (fgu *FormGenUtility) processField(field reflect.StructField, fieldValue reflect.Value, topValue reflect.Value, state *formFieldState) {
	fieldName := field.Name

	fieldSetterFunc, fieldClearerFunc, entrySetterFunc := func() {}, func() {}, func() {} //nolint:ineffassign,staticcheck // defensive no-ops: the map sinks below must never store nil
	entryDisabler, entryEnabler := func() {}, func() {}                                   //nolint:ineffassign,staticcheck // see above

	// Parse compact formgen tag
	formGenTag, ok := field.Tag.Lookup("formgen")
	if !ok {
		return
	}
	tagMap := FormGenTagParser(formGenTag)

	description := tagMap["desc"]
	if description == "" {
		description = fieldName
	}
	label := tagMap["label"]
	if label == "" {
		label = fieldName
	}

	hiLimStr := tagMap["max"]
	loLimStr := tagMap["min"]

	requiredField := false
	if v, ok := tagMap["isrequired"]; ok && strings.ToLower(v) != "false" {
		requiredField = true
	}
	defaultValStrg := tagMap["default"]
	isPassword := false
	if v, ok := tagMap["password"]; ok && strings.ToLower(v) != "false" {
		isPassword = true
	}
	maxSize := tagMap["size"]
	maxSizeI, err := strconv.ParseInt(maxSize, 10, 32)
	if err != nil {
		maxSizeI = -1
	}

	tabName := tagMap["tab"]
	if tabName == "" {
		tabName = "General"
	}

	onChangeCallbackStrg := tagMap["onchange"]
	var onChangeCallbackFunc reflect.Value
	if onChangeCallbackStrg != "" {
		// Try to get method from value first, then from pointer for pointer receivers
		onChangeCallbackFunc = topValue.MethodByName(onChangeCallbackStrg)
		if !onChangeCallbackFunc.IsValid() && topValue.CanAddr() {
			// Try pointer receiver method
			onChangeCallbackFunc = topValue.Addr().MethodByName(onChangeCallbackStrg)
		}
		if onChangeCallbackFunc.IsValid() && !onChangeSignatureOK(onChangeCallbackFunc.Type()) {
			logutil.Warn("formgen", "field %s: onchange %q has signature %s, want func(<value>, error) — callback disabled", fieldName, onChangeCallbackStrg, onChangeCallbackFunc.Type())
			onChangeCallbackFunc = reflect.Value{}
		}
		// The call sites pass the FIELD type as argument 0 (groups fan out
		// bools, dropdowns the named int alias). Validating assignability
		// HERE disables a mismatched callback once, instead of silently
		// skipping every user interaction at call time.
		if onChangeCallbackFunc.IsValid() && !fieldValue.Type().AssignableTo(onChangeCallbackFunc.Type().In(0)) {
			logutil.Warn("formgen", "field %s: onchange %q takes %s, but the form passes the field type %s — callback disabled", fieldName, onChangeCallbackStrg, onChangeCallbackFunc.Type().In(0), fieldValue.Type())
			onChangeCallbackFunc = reflect.Value{}
		}
	}

	dropDown := tagMap["options"]
	dropDownOk := dropDown != ""

	radioGroupName := description
	_, radioGroupOk := tagMap["radio"]
	checkGroupName := description
	_, checkGroupOk := tagMap["check"]

	var entry fyne.CanvasObject
	floatBS := 0
	intBS := -1

	switch fieldValue.Type() {
	case reflect.TypeOf(""):
		mEntry := widget.NewEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		if isPassword {
			mEntry.Password = true
		}

		defaultVal := defaultValStrg
		mEntry.SetPlaceHolder(defaultVal)

		textConverter := func(s string) (string, error) {
			if s == "" {
				if requiredField {
					if defaultVal != "" {
						return defaultVal, nil
					}
					return "", fmt.Errorf("empty required field")
				}
				return defaultVal, nil
			}
			if maxSizeI >= 0 {
				if len(s) > int(maxSizeI) {
					return s[:maxSizeI], fmt.Errorf("string too long")
				}
			}

			return s, nil
		}

		mEntry.Validator = func(s string) error {
			_, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v, err := textConverter(s); err == nil {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
				} else {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.ValueOf(err)})
				}
			}
		}

		fieldSetterFunc = func() {
			if v, err := textConverter(mEntry.Text); err == nil {
				fieldValue.SetString(v)
			}
		}
		fieldClearerFunc = func() {
			fieldValue.SetString("")
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			mEntry.SetText(fieldValue.String())
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	case reflect.TypeOf((*string)(nil)):
		// Mark field as processed (child wins: later definitions override earlier ones)
		mEntry := widget.NewEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		if isPassword {
			mEntry.Password = true
		}

		defaultVal := defaultValStrg
		mEntry.SetPlaceHolder(defaultVal)

		textConverter := func(s string) (*string, error) {
			if s == "" {
				if requiredField {
					if defaultVal != "" {
						return &defaultVal, nil // Has default, return pointer
					}
					return nil, fmt.Errorf("empty required field")
				}
				if defaultVal == "" {
					return nil, nil
				}
				return &defaultVal, nil // No default, return pointer to it
			}
			if maxSizeI >= 0 {
				if len(s) > int(maxSizeI) {
					s = s[:maxSizeI]
				}
			}
			return &s, nil
		}

		mEntry.Validator = func(s string) error {
			_, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v, err := textConverter(s); err == nil {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
				} else {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*string)(nil))), reflect.ValueOf(err)})
				}
			}
		}

		fieldSetterFunc = func() {
			if v, err := textConverter(mEntry.Text); err == nil {
				if v != nil {
					fieldValue.Set(reflect.ValueOf(v))
				} else {
					fieldValue.Set(reflect.Zero(fieldValue.Type()))
				}
			}
		}
		fieldClearerFunc = func() {
			fieldValue.Set(reflect.Zero(fieldValue.Type())) // sets to nil
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			if fieldValue.IsNil() {
				mEntry.SetText("")
			} else {
				mEntry.SetText(fieldValue.Elem().String())
			}
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	case reflect.TypeOf(int(0)):
		intBS = 0
		fallthrough
	case reflect.TypeOf(int8(0)):
		if intBS == -1 {
			intBS = 8
		}
		fallthrough
	case reflect.TypeOf(int16(0)):
		if intBS == -1 {
			intBS = 16
		}
		fallthrough
	case reflect.TypeOf(int32(0)):
		if intBS == -1 {
			intBS = 32
		}
		fallthrough
	case reflect.TypeOf(int64(0)):
		if intBS == -1 {
			intBS = 64
		}

		mEntry := widget.NewEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		var defaultVal, minVal, maxVal int64
		maxVal = math.MaxInt64
		minVal = math.MinInt64

		if v, err := strconv.ParseInt(defaultValStrg, 0, intBS); err == nil {
			defaultVal = v
			mEntry.SetPlaceHolder(defaultValStrg)
		}
		if v, err := strconv.ParseInt(loLimStr, 0, intBS); err == nil {
			minVal = v
		}
		if v, err := strconv.ParseInt(hiLimStr, 0, intBS); err == nil {
			maxVal = v
		}

		textConverter := func(s string) (int, int8, int16, int32, int64, error) {
			if s == "" {
				if requiredField {
					if defaultValStrg == "" {
						return 0, 0, 0, 0, 0, fmt.Errorf("empty required field")
					} else {
						return int(defaultVal), int8(defaultVal), int16(defaultVal), int32(defaultVal), defaultVal, nil
					}

				}
				return int(defaultVal), int8(defaultVal), int16(defaultVal), int32(defaultVal), defaultVal, nil
			}
			if v, err := strconv.ParseInt(s, 10, intBS); err == nil {
				if v > maxVal {
					return int(v), int8(v), int16(v), int32(v), v, fmt.Errorf("out of range, max: %s", hiLimStr)
				}
				if v < minVal {
					return int(v), int8(v), int16(v), int32(v), v, fmt.Errorf("out of range, min: %s", loLimStr)
				}
				return int(v), int8(v), int16(v), int32(v), v, nil
			}
			return 0, 0, 0, 0, 0, fmt.Errorf("invalid int : %s", s)
		}

		mEntry.Validator = func(s string) error {
			_, _, _, _, _, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v, v8, v16, v32, v64, err := textConverter(s); err == nil {
					switch intBS {
					case 0:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 8:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v8), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 16:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v16), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 32:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v32), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 64:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v64), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					}
				} else {
					switch intBS {
					case 0:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.ValueOf(err)})
					case 8:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v8), reflect.ValueOf(err)})
					case 16:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v16), reflect.ValueOf(err)})
					case 32:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v32), reflect.ValueOf(err)})
					case 64:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v64), reflect.ValueOf(err)})
					}
				}
			}
		}

		fieldSetterFunc = func() {
			if _, _, _, _, v64, err := textConverter(mEntry.Text); err == nil {
				fieldValue.SetInt(v64)
			}
		}
		fieldClearerFunc = func() {
			fieldValue.SetInt(0)
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			mEntry.SetText(strconv.FormatInt(fieldValue.Int(), 10))
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	case reflect.TypeOf((*int)(nil)):
		intBS = 0
		fallthrough
	case reflect.TypeOf((*int8)(nil)):
		if intBS == -1 {
			intBS = 8
		}
		fallthrough
	case reflect.TypeOf((*int16)(nil)):
		if intBS == -1 {
			intBS = 16
		}
		fallthrough
	case reflect.TypeOf((*int32)(nil)):
		if intBS == -1 {
			intBS = 32
		}
		fallthrough
	case reflect.TypeOf((*int64)(nil)):
		if intBS == -1 {
			intBS = 64
		}

		mEntry := widget.NewEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		var defaultVal, minVal, maxVal int64
		hasDefault := false
		maxVal = math.MaxInt64
		minVal = math.MinInt64

		if v, err := strconv.ParseInt(defaultValStrg, 0, intBS); err == nil {
			defaultVal = v
			hasDefault = true
			mEntry.SetPlaceHolder(defaultValStrg)
		}
		if v, err := strconv.ParseInt(loLimStr, 0, intBS); err == nil {
			minVal = v
		}
		if v, err := strconv.ParseInt(hiLimStr, 0, intBS); err == nil {
			maxVal = v
		}

		textConverter := func(s string) (*int, *int8, *int16, *int32, *int64, error) {
			if s == "" {
				if requiredField {
					if hasDefault {
						v8 := int8(defaultVal)
						v16 := int16(defaultVal)
						v32 := int32(defaultVal)
						v := int(defaultVal)
						return &v, &v8, &v16, &v32, &defaultVal, nil
					}
					return nil, nil, nil, nil, nil, fmt.Errorf("empty required field")
				}
				return nil, nil, nil, nil, nil, nil // No default, return nil pointers
			}
			if v64, err := strconv.ParseInt(s, 10, intBS); err == nil {
				if v64 > maxVal {
					v8 := int8(v64)
					v16 := int16(v64)
					v32 := int32(v64)
					v := int(v64)
					return &v, &v8, &v16, &v32, &v64, fmt.Errorf("out of range, max: %s", hiLimStr)
				}
				if v64 < minVal {
					v8 := int8(v64)
					v16 := int16(v64)
					v32 := int32(v64)
					v := int(v64)
					return &v, &v8, &v16, &v32, &v64, fmt.Errorf("out of range, min: %s", loLimStr)
				}
				v8 := int8(v64)
				v16 := int16(v64)
				v32 := int32(v64)
				v := int(v64)
				return &v, &v8, &v16, &v32, &v64, nil
			}
			return nil, nil, nil, nil, nil, fmt.Errorf("invalid int : %s", s)
		}

		mEntry.Validator = func(s string) error {
			_, _, _, _, _, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v, v8, v16, v32, v64, err := textConverter(s); err == nil {
					switch intBS {
					case 0:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 8:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v8), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 16:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v16), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 32:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v32), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					case 64:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v64), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					}
				} else {
					switch intBS {
					case 0:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*int)(nil))), reflect.ValueOf(err)})
					case 8:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*int8)(nil))), reflect.ValueOf(err)})
					case 16:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*int16)(nil))), reflect.ValueOf(err)})
					case 32:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*int32)(nil))), reflect.ValueOf(err)})
					case 64:
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*int64)(nil))), reflect.ValueOf(err)})
					}
				}
			}
		}

		fieldSetterFunc = func() {
			if v, v8, v16, v32, v64, err := textConverter(mEntry.Text); err == nil {
				switch intBS {
				case 0:
					fieldValue.Set(reflect.ValueOf(v))
				case 8:
					fieldValue.Set(reflect.ValueOf(v8))
				case 16:
					fieldValue.Set(reflect.ValueOf(v16))
				case 32:
					fieldValue.Set(reflect.ValueOf(v32))
				case 64:
					fieldValue.Set(reflect.ValueOf(v64))
				}
			}
		}
		fieldClearerFunc = func() {
			fieldValue.Set(reflect.Zero(fieldValue.Type())) // sets to nil
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			if fieldValue.IsNil() {
				mEntry.SetText("")
			} else {
				mEntry.SetText(strconv.FormatInt(fieldValue.Elem().Int(), 10))
			}
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	case reflect.TypeOf(float32(0.)):
		floatBS = 32
		fallthrough
	case reflect.TypeOf(float64(0.)):
		if floatBS == 0 {
			floatBS = 64
		}

		mEntry := widget.NewEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		var defaultVal, minVal, maxVal float64
		if v, err := strconv.ParseFloat(defaultValStrg, floatBS); err == nil {
			defaultVal = v
			mEntry.SetPlaceHolder(defaultValStrg)
		}
		minVal = math.Inf(-1)
		if v, err := strconv.ParseFloat(loLimStr, floatBS); err == nil {
			minVal = v
		}
		maxVal = math.Inf(1)
		if v, err := strconv.ParseFloat(hiLimStr, floatBS); err == nil {
			maxVal = v
		}

		textConverter := func(s string) (float64, float32, error) {
			if s == "" {
				if requiredField {
					if defaultValStrg == "" {
						return math.NaN(), float32(math.NaN()), fmt.Errorf("empty required field")
					}
					return defaultVal, float32(defaultVal), nil
				}
				return defaultVal, float32(defaultVal), nil
			}
			if v, err := strconv.ParseFloat(s, floatBS); err == nil {
				if v > maxVal {
					return v, float32(v), fmt.Errorf("out of range, max: %g", maxVal)
				}
				if v < minVal {
					return v, float32(v), fmt.Errorf("out of range, min: %g", minVal)
				}
				return v, float32(v), nil
			}
			return math.NaN(), float32(math.NaN()), fmt.Errorf("not a number : %s", s)
		}

		mEntry.Validator = func(s string) error {
			_, _, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v64, v32, err := textConverter(s); err == nil {
					if floatBS == 32 {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v32), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					} else {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v64), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					}
				} else {
					if floatBS == 32 {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v32), reflect.ValueOf(err)})
					} else {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v64), reflect.ValueOf(err)})
					}
				}
			}
		}

		fieldSetterFunc = func() {
			if v64, _, err := textConverter(mEntry.Text); err == nil {
				fieldValue.SetFloat(v64)
			}
		}
		fieldClearerFunc = func() {
			fieldValue.SetFloat(0.)
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			mEntry.SetText(strconv.FormatFloat(fieldValue.Float(), 'g', -1, floatBS))
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	case reflect.TypeOf((*float32)(nil)):
		floatBS = 32
		fallthrough
	case reflect.TypeOf((*float64)(nil)):
		if floatBS == 0 {
			floatBS = 64
		}

		mEntry := widget.NewEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		var defaultVal, minVal, maxVal float64
		hasDefault := false
		if v, err := strconv.ParseFloat(defaultValStrg, floatBS); err == nil {
			defaultVal = v
			hasDefault = true
			mEntry.SetPlaceHolder(defaultValStrg)
		}
		minVal = math.Inf(-1)
		if v, err := strconv.ParseFloat(loLimStr, floatBS); err == nil {
			minVal = v
		}
		maxVal = math.Inf(1)
		if v, err := strconv.ParseFloat(hiLimStr, floatBS); err == nil {
			maxVal = v
		}

		textConverter := func(s string) (*float64, *float32, error) {
			if s == "" {
				if requiredField {
					if hasDefault {
						if floatBS == 32 {
							f32 := float32(defaultVal)
							return &defaultVal, &f32, nil
						}
						return &defaultVal, nil, nil
					}
					return nil, nil, fmt.Errorf("empty required field")
				}
				return nil, nil, nil // No default, return nil pointers
			}
			if v, err := strconv.ParseFloat(s, floatBS); err == nil {
				if v > maxVal {
					if floatBS == 32 {
						f32 := float32(v)
						return &v, &f32, fmt.Errorf("out of range, max: %g", maxVal)
					}
					return &v, nil, fmt.Errorf("out of range, max: %g", maxVal)
				}
				if v < minVal {
					if floatBS == 32 {
						f32 := float32(v)
						return &v, &f32, fmt.Errorf("out of range, min: %g", minVal)
					}
					return &v, nil, fmt.Errorf("out of range, min: %g", minVal)
				}
				if floatBS == 32 {
					f32 := float32(v)
					return &v, &f32, nil
				}
				return &v, nil, nil
			}
			return nil, nil, fmt.Errorf("not a number : %s", s)
		}

		mEntry.Validator = func(s string) error {
			_, _, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v64, v32, err := textConverter(s); err == nil {
					if floatBS == 32 {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v32), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					} else {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v64), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					}
				} else {
					if floatBS == 32 {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*float32)(nil))), reflect.ValueOf(err)})
					} else {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*float64)(nil))), reflect.ValueOf(err)})
					}
				}
			}
		}

		fieldSetterFunc = func() {
			if v64, v32, err := textConverter(mEntry.Text); err == nil {
				if floatBS == 32 {
					fieldValue.Set(reflect.ValueOf(v32))
				} else {
					fieldValue.Set(reflect.ValueOf(v64))
				}
			}
		}
		fieldClearerFunc = func() {
			fieldValue.Set(reflect.Zero(fieldValue.Type())) // sets to nil
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			if fieldValue.IsNil() {
				mEntry.SetText("")
			} else {
				if floatBS == 32 {
					f32 := fieldValue.Elem().Float()
					mEntry.SetText(strconv.FormatFloat(f32, 'g', -1, 32))
				} else {
					f64 := fieldValue.Elem().Float()
					mEntry.SetText(strconv.FormatFloat(f64, 'g', -1, 64))
				}
			}
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	case reflect.TypeOf(true):
		if checkGroupOk {
			var mEntry *widget.CheckGroup
			dupLabel := false
			if mCheckGroupEntry, ok := state.checkGroupEntries[checkGroupName]; ok {
				mEntry = mCheckGroupEntry
				if canonical, dup := collidingGroupLabel(state.checkGroupFields[checkGroupName], label); dup {
					logutil.Warn("formgen", "field %s: duplicate option label %q in check group %q — one option, last field wins the binding", fieldName, label, checkGroupName)
					label = canonical
					dupLabel = true
				}
			} else {
				mEntry = widget.NewCheckGroup([]string{}, nil)
				mEntry.Horizontal = true
				state.checkGroupEntries[checkGroupName] = mEntry
				state.checkGroupFields[checkGroupName] = make(map[string]reflect.Value)
				state.checkGroupCallbacks[checkGroupName] = make(map[string]reflect.Value)
				mEntry.OnChanged = func(b []string) {
					fgu.notifyCheckGroup(state, checkGroupName, mEntry, b)
				}
				entry = mEntry
			}
			if onChangeCallbackFunc.IsValid() {
				state.checkGroupCallbacks[checkGroupName][label] = onChangeCallbackFunc
			}
			if !dupLabel {
				mEntry.Append(label)
			}
			state.checkGroupFields[checkGroupName][label] = fieldValue

			fieldSetterFunc = func() {
				ttp := mEntry.Selected
				state.checkGroupFields[checkGroupName][label].SetBool(false)
				for _, s := range ttp {
					if s == label {
						state.checkGroupFields[checkGroupName][label].SetBool(true)
					}
				}
			}
			fieldClearerFunc = func() {
				state.checkGroupFields[checkGroupName][label].SetBool(false)
				if len(mEntry.Selected) > 0 {
					mEntry.SetSelected([]string{})
				}
			}
			entrySetterFunc = func() {
				selected := make([]string, 0)
				for s, f := range state.checkGroupFields[checkGroupName] {
					if f.Bool() {
						selected = append(selected, s)
					}
				}
				sort.Strings(selected)
				if !sameLabelSet(mEntry.Selected, selected) {
					mEntry.SetSelected(selected)
				}
			}
			entryDisabler = mEntry.Disable
			entryEnabler = mEntry.Enable

			defaultValL := strings.ToLower(defaultValStrg)
			if defaultValL == "true" {
				mEntry.Selected = append(mEntry.Selected, label)
			}
		} else if radioGroupOk {
			var mEntry *widget.RadioGroup
			dupLabel := false
			if mRadioGroupEntry, ok := state.radioGroupEntries[radioGroupName]; ok {
				mEntry = mRadioGroupEntry
				if canonical, dup := collidingGroupLabel(state.radioGroupFields[radioGroupName], label); dup {
					logutil.Warn("formgen", "field %s: duplicate option label %q in radio group %q — one option, last field wins the binding", fieldName, label, radioGroupName)
					label = canonical
					dupLabel = true
				}
			} else {
				mEntry = widget.NewRadioGroup([]string{}, nil)
				mEntry.Horizontal = true
				state.radioGroupEntries[radioGroupName] = mEntry
				state.radioGroupFields[radioGroupName] = make(map[string]reflect.Value)
				state.radioGroupCallbacks[radioGroupName] = make(map[string]reflect.Value)
				mEntry.OnChanged = func(b string) {
					fgu.notifyRadioGroup(state, radioGroupName, b)
				}
				entry = mEntry
			}
			if onChangeCallbackFunc.IsValid() {
				state.radioGroupCallbacks[radioGroupName][label] = onChangeCallbackFunc
			}
			if !dupLabel {
				mEntry.Append(label)
			}
			state.radioGroupFields[radioGroupName][label] = fieldValue

			fieldSetterFunc = func() {
				ttp := mEntry.Selected
				if ttp == label {
					state.radioGroupFields[radioGroupName][label].SetBool(true)
				} else {
					state.radioGroupFields[radioGroupName][label].SetBool(false)
				}
			}
			fieldClearerFunc = func() {
				state.radioGroupFields[radioGroupName][label].SetBool(false)
				mEntry.SetSelected("")
			}
			entrySetterFunc = func() {
				trues := make([]string, 0, len(state.radioGroupFields[radioGroupName]))
				for s, f := range state.radioGroupFields[radioGroupName] {
					if f.Bool() {
						trues = append(trues, s)
					}
				}
				sort.Strings(trues)
				selected := ""
				if len(trues) > 0 {
					selected = trues[0]
				}
				if mEntry.Selected != selected {
					mEntry.SetSelected(selected)
				}
			}
			entryDisabler = mEntry.Disable
			entryEnabler = mEntry.Enable

			defaultValL := strings.ToLower(defaultValStrg)
			if defaultValL == "true" {
				mEntry.Selected = label
			}
		} else {
			var callbackFunc func(bool)
			if onChangeCallbackFunc.IsValid() {
				callbackFunc = func(b bool) {
					if fgu.applying {
						return
					}
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(b), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
				}
			}

			mEntry := widget.NewCheck(label, callbackFunc)
			if !state.firstEntrySet {
				fgu.firstEntry = mEntry
				state.firstEntrySet = true
			}

			defaultValL := strings.ToLower(defaultValStrg)
			if defaultValL == "true" {
				mEntry.SetChecked(true)
			}
			fieldSetterFunc = func() {
				ttp := mEntry.Checked
				fieldValue.SetBool(ttp)
			}
			fieldClearerFunc = func() {
				fieldValue.SetBool(false)
				mEntry.SetChecked(false)
			}
			entrySetterFunc = func() {
				if mEntry.Checked != fieldValue.Bool() {
					mEntry.SetChecked(fieldValue.Bool())
				}
			}
			entryDisabler = mEntry.Disable
			entryEnabler = mEntry.Enable
			entry = mEntry
		}
	case reflect.TypeOf((*bool)(nil)):
		// *bool supports three states: true, false, nil. Rendered as a
		// Select with options "true" / "false" / "default": a nil field
		// shows "default", which resolves to the tag default when set,
		// otherwise to a nil pointer.
		options := []string{"true", "false", "default"}
		var defaultVal *bool
		hasDefault := false
		if defaultValStrg != "" {
			if v, err := strconv.ParseBool(defaultValStrg); err == nil {
				hasDefault = true
				defaultVal = &v
			}
		}

		textConverter := func(s string) (*bool, error) {
			switch s {
			case "true":
				b := true
				return &b, nil
			case "false":
				b := false
				return &b, nil
			default:
				// "default" or no selection made
				if requiredField {
					return nil, fmt.Errorf("empty required field")
				}
				return defaultVal, nil // nil when no default is set
			}
		}

		var callbackFunc func(string)
		if onChangeCallbackFunc.IsValid() {
			callbackFunc = func(s string) {
				if fgu.applying {
					return
				}
				if v, err := textConverter(s); err == nil {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
				} else {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(reflect.TypeOf((*bool)(nil))), reflect.ValueOf(err)})
				}
			}
		}
		mEntry := widget.NewSelect(options, callbackFunc)
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}
		if hasDefault {
			// Direct field write: the fyne Select fires OnChanged on every
			// SetSelected, even pre-render — construction must not echo.
			mEntry.Selected = options[0]
			if !*defaultVal {
				mEntry.Selected = options[1]
			}
		} else {
			mEntry.PlaceHolder = "Select..."
		}

		fieldSetterFunc = func() {
			if v, err := textConverter(mEntry.Selected); err == nil {
				fieldValue.Set(reflect.ValueOf(v))
			}
		}
		fieldClearerFunc = func() {
			fieldValue.Set(reflect.Zero(fieldValue.Type())) // sets to nil
			if mEntry.Selected != "" {
				mEntry.Selected = ""
				mEntry.Refresh()
			}
		}
		entrySetterFunc = func() {
			selected := options[2]
			if !fieldValue.IsNil() {
				selected = strconv.FormatBool(fieldValue.Elem().Bool())
			}
			// SetSelected("<nil>")/SetSelected("") are no-ops on a fyne
			// Select (value not in Options) — write Selected directly.
			if mEntry.Selected != selected {
				mEntry.Selected = selected
				mEntry.Refresh()
			}
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	case reflect.TypeOf(time.Time{}):
		// time.Time binds to MiniDateTimePicker — the realistic form-ROW
		// widget (the full DateTimePicker's calendar + time rows + status
		// label would dominate a form row). Round-trips are VALUES, not
		// text; SetValue is programmatic-silent on the picker, so this case
		// is echo-free even without the fgu.applying guard (kept anyway).
		picker := NewMiniDateTimePickerWithValue(time.Time{}, nil)

		var defaultVal time.Time
		if strings.ToLower(defaultValStrg) == "now" || defaultValStrg == "" {
			defaultVal = time.Now()
		} else {
			if v, err := time.Parse("02-Jan-2006 15:04:05 MST", defaultValStrg); err == nil {
				defaultVal = v
			} else if v, err := time.ParseInLocation("02-Jan-2006 15:04:05", defaultValStrg, time.Local); err == nil {
				defaultVal = v
			} else {
				logutil.Warn("formgen", "field %s: unparseable default %q for time field — picker starts empty/synced instead", fieldName, defaultValStrg)
			}
		}
		picker.SetValue(defaultVal)

		if hiLimStr != "" {
			if v, err := time.Parse("02-Jan-2006 15:04:05 MST", hiLimStr); err == nil {
				picker.SetMaxTime(v)
			} else if v, err := time.ParseInLocation("02-Jan-2006 15:04:05", hiLimStr, time.Local); err == nil {
				picker.SetMaxTime(v)
			} else {
				logutil.Warn("formgen", "field %s: unparseable max %q — bound not enforced", fieldName, hiLimStr)
			}
		}
		if loLimStr != "" {
			if v, err := time.Parse("02-Jan-2006 15:04:05 MST", loLimStr); err == nil {
				picker.SetMinTime(v)
			} else if v, err := time.ParseInLocation("02-Jan-2006 15:04:05", loLimStr, time.Local); err == nil {
				picker.SetMinTime(v)
			} else {
				logutil.Warn("formgen", "field %s: unparseable min %q — bound not enforced", fieldName, loLimStr)
			}
		}
		picker.SetRequired(requiredField)

		if onChangeCallbackFunc.IsValid() {
			picker.SetOnChanged(func(v time.Time) {
				if fgu.applying {
					return
				}
				// The picker commits only valid, in-range values — the
				// onchange error argument is therefore always nil.
				callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
			})
		}

		fieldSetterFunc = func() {
			if err := picker.Validate(); err != nil {
				return // an invalid picker leaves the field untouched (OverrideField contract)
			}
			fieldValue.Set(reflect.ValueOf(picker.Value()))
		}
		fieldClearerFunc = func() {
			fieldValue.Set(reflect.Zero(fieldValue.Type()))
			picker.SetValue(time.Time{})
		}
		entrySetterFunc = func() {
			v, _ := fieldValue.Interface().(time.Time)
			picker.SetValue(v)
		}
		entryDisabler = picker.Disable
		entryEnabler = picker.Enable
		// The picker is NOT fyne.Focusable — it is excluded from firstEntry
		// (like the radio/check groups) so FocusOnFirstEntry skips the row.
		entry = picker
	case reflect.TypeOf(time.Duration(0)):
		mEntry := widget.NewEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		var defaultVal, minVal, maxVal time.Duration
		minVal = math.MinInt64
		maxVal = math.MaxInt64

		if v, err := ParseDurationExtended(defaultValStrg); err == nil {
			defaultVal = v
			mEntry.SetPlaceHolder(defaultValStrg)
		}
		if v, err := ParseDurationExtended(loLimStr); err == nil {
			minVal = v
		}
		if v, err := ParseDurationExtended(hiLimStr); err == nil {
			maxVal = v
		}

		textConverter := func(s string) (time.Duration, error) {
			if s == "" {
				if requiredField {
					if defaultValStrg == "" {
						return defaultVal, fmt.Errorf("empty required field")
					}
					return defaultVal, nil
				}
				return defaultVal, nil
			}

			if v, err := ParseDurationExtended(s); err == nil {
				if v > maxVal {
					return v, fmt.Errorf("out of range, max: %s", hiLimStr)
				}
				if v < minVal {
					return v, fmt.Errorf("out of range, min: %s", loLimStr)
				}
				return v, nil
			}
			return time.Duration(0), fmt.Errorf("invalid duration : %s", s)
		}

		mEntry.Validator = func(s string) error {
			_, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v, err := textConverter(s); err == nil {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
				} else {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.ValueOf(err)})
				}
			}
		}

		fieldSetterFunc = func() {
			if v, err := textConverter(mEntry.Text); err == nil {
				fieldValue.Set(reflect.ValueOf(v))
			}
		}
		fieldClearerFunc = func() {
			v := time.Duration(0)
			fieldValue.Set(reflect.ValueOf(v))
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			if v, ok := fieldValue.Interface().(time.Duration); ok {
				if v.Nanoseconds() != 0 {
					mEntry.SetText(formatDuration(v))
				} else {
					mEntry.SetText("")
				}
			}
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable

		entry = mEntry
	case reflect.TypeOf([]string{}):
		mEntry := widget.NewMultiLineEntry()
		if !state.firstEntrySet {
			fgu.firstEntry = mEntry
			state.firstEntrySet = true
		}

		defaultVal := make([]string, 0)
		if defaultValStrg != "" {
			// Use ||| as separator for []string default values
			if v := strings.Split(defaultValStrg, "|||"); len(v) > 0 {
				defaultVal = v
				// Convert ||| to actual newlines for display
				displayVal := strings.ReplaceAll(defaultValStrg, "|||", "\n")
				mEntry.SetPlaceHolder(displayVal)
			}
		}

		textConverter := func(s string) ([]string, error) {
			if s == "" {
				if requiredField {
					if defaultValStrg != "" {
						return defaultVal, nil
					}
					return []string{}, fmt.Errorf("empty required field")
				}
				return defaultVal, nil
			}
			retArr := strings.Split(s, "\n")
			for i, s := range retArr {
				retArr[i] = strings.Trim(s, " \r\n\t")
			}
			if retArr[len(retArr)-1] == "" {
				retArr = retArr[:len(retArr)-1]
			}
			return retArr, nil
		}

		mEntry.Validator = func(s string) error {
			_, err := textConverter(s)
			return err
		}

		if onChangeCallbackFunc.IsValid() {
			mEntry.OnChanged = func(s string) {
				if fgu.applying {
					return
				}
				if v, err := textConverter(s); err == nil {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
				} else {
					callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.ValueOf(v), reflect.ValueOf(err)})
				}
			}
		}

		fieldSetterFunc = func() {
			if v, err := textConverter(mEntry.Text); err == nil {
				fieldValue.Set(reflect.ValueOf(v))
			}
		}
		fieldClearerFunc = func() {
			v := make([]string, 0)
			fieldValue.Set(reflect.ValueOf(v))
			mEntry.SetText("")
		}
		entrySetterFunc = func() {
			fs := ""
			if v, ok := fieldValue.Interface().([]string); ok {
				for _, s := range v {
					fs = fs + s + "\n"
				}
			}
			mEntry.SetText(fs)
		}
		entryDisabler = mEntry.Disable
		entryEnabler = mEntry.Enable
		entry = mEntry
	default:
		if fieldValue.Kind() == reflect.TypeOf(int(0)).Kind() && dropDownOk {
			options := strings.Split(dropDown, "|||")
			// Duplicate option texts silently break Select.SelectedIndex()
			// (it scans Options for the Selected text and returns the FIRST
			// match): a field bound to the second copy reads the wrong index.
			seenOption := make(map[string]bool, len(options))
			for _, o := range options {
				if seenOption[o] {
					logutil.Warn("formgen", "field %s: duplicate dropdown option %q in options=[...] — the second copy is unreachable, SelectedIndex() resolves the first match", fieldName, o)
				}
				seenOption[o] = true
			}

			var defaultVal int
			defaultParsed := false
			if v, err := strconv.ParseInt(defaultValStrg, 0, 0); err == nil {
				if v >= 0 && int(v) < len(options) {
					defaultVal = int(v)
					defaultParsed = true
				}
			}

			textConverter := func(id int) (int, error) {
				if id < 0 || id >= len(options) {
					if requiredField {
						return 0, fmt.Errorf("empty required field")
					}
					return defaultVal, nil
				}

				return id, nil
			}

			var callbackFunc func(string)
			if onChangeCallbackFunc.IsValid() {
				callbackFunc = func(sel string) {
					if fgu.applying {
						return
					}
					idx := -1
					for i, o := range options {
						if o == sel {
							idx = i
							break
						}
					}
					// onchange arguments carry the FIELD type (the named
					// int alias), not the option string — the documented
					// and signature-checked contract.
					v, err := textConverter(idx)
					cv := reflect.New(fieldValue.Type()).Elem()
					if err == nil {
						cv.SetInt(int64(v))
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{cv, reflect.Zero(reflect.TypeOf((*error)(nil)).Elem())})
					} else {
						callOnChangeCallback(onChangeCallbackFunc, []reflect.Value{reflect.Zero(fieldValue.Type()), reflect.ValueOf(err)})
					}
				}
			}
			mEntry := widget.NewSelect(options, callbackFunc)
			if !state.firstEntrySet {
				fgu.firstEntry = mEntry
				state.firstEntrySet = true
			}

			if defaultParsed {
				// Direct field write: the fyne Select fires OnChanged on
				// every SetSelected — construction must not echo.
				mEntry.Selected = options[defaultVal]
			} else {
				mEntry.PlaceHolder = "Default: " + options[0]
			}

			fieldSetterFunc = func() {
				if v, err := textConverter(mEntry.SelectedIndex()); err == nil {
					fieldValue.SetInt(int64(v))
				}
			}
			fieldClearerFunc = func() {
				fieldValue.SetInt(int64(0))
				// SetSelected("") is a no-op (empty string is not an
				// option) — clear Selected directly.
				if mEntry.Selected != "" {
					mEntry.Selected = ""
					mEntry.Refresh()
				}
			}
			entrySetterFunc = func() {
				selected := ""
				if idx := int(fieldValue.Int()); idx >= 0 && idx < len(options) {
					selected = options[idx]
				}
				if mEntry.Selected != selected {
					mEntry.Selected = selected
					mEntry.Refresh()
				}
			}
			entryDisabler = mEntry.Disable
			entryEnabler = mEntry.Enable

			entry = mEntry
		} else {
			// Unknown type, skip
			return
		}
	}

	fgu.fieldSetter[fieldName] = fieldSetterFunc
	fgu.formClearer[fieldName] = fieldClearerFunc
	fgu.entrySetter[fieldName] = entrySetterFunc
	fgu.entryEnabler[fieldName] = entryEnabler
	fgu.entryDisabler[fieldName] = entryDisabler

	if entry != nil {
		if _, ok := state.tabGroupFields[tabName]; !ok {
			state.tabGroupList = append(state.tabGroupList, tabName)
		}
		nItem := widget.NewFormItem(description, entry)
		state.tabGroupFields[tabName] = append(state.tabGroupFields[tabName], nItem)
		//fgu.formItems = append(fgu.formItems, nItem)
	}

}

// fgPendingField is one collected candidate form field with its embedding
// depth (0 = top-level struct) and its reflect index path from the top
// struct (needed by the DataConnector copy plan).
type fgPendingField struct {
	field reflect.StructField
	value reflect.Value
	depth int
	path  []int
}

// collectStructFields flattens the struct, recursing into embedded
// (anonymous) structs — enabling inheritance support. Only tagged fields
// are collected (untagged fields neither render nor shadow).
func (fgu *FormGenUtility) collectStructFields(structValue reflect.Value, structType reflect.Type, depth int, prefix []int, out *[]fgPendingField) {
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		if !field.IsExported() {
			continue
		}

		fieldValue := structValue.Field(i)

		// Check if this is an embedded (anonymous) struct
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			// Recursively collect (embedded) struct fields, extending the
			// index path with this embed's field index.
			fgu.collectStructFields(fieldValue, field.Type, depth+1, joinIndexPath(prefix, i), out)
			continue
		}

		if _, ok := field.Tag.Lookup("formgen"); !ok {
			continue
		}
		*out = append(*out, fgPendingField{field: field, value: fieldValue, depth: depth, path: joinIndexPath(prefix, i)})
	}
}

// joinIndexPath returns a fresh index path = prefix + [i] (copied so each
// collected field owns an independent slice — the recursion reuses prefix).
func joinIndexPath(prefix []int, i int) []int {
	p := make([]int, len(prefix)+1)
	copy(p, prefix)
	p[len(prefix)] = i
	return p
}

// dedupeShadowedFields applies Go selector semantics to collected fields:
// the SHALLOWEST definition of a field name wins (a shadowed embedded field
// is dropped — it would otherwise render a duplicate form item and steal or
// leak the name-keyed setter bindings); equal depths keep the first
// occurrence.
func dedupeShadowedFields(fields []fgPendingField) []fgPendingField {
	claimed := make(map[string]int, len(fields))
	dropped := make(map[int]bool)
	for i, pf := range fields {
		name := pf.field.Name
		j, ok := claimed[name]
		if !ok {
			claimed[name] = i
			continue
		}
		if pf.depth < fields[j].depth {
			dropped[j] = true
			claimed[name] = i
		} else {
			dropped[i] = true
		}
	}
	if len(dropped) == 0 {
		return fields
	}
	out := make([]fgPendingField, 0, len(fields)-len(dropped))
	for i, pf := range fields {
		if !dropped[i] {
			out = append(out, pf)
		}
	}
	return out
}

// processStructFields processes all tagged fields in a struct, including
// embedded structs (see collectStructFields / dedupeShadowedFields), and
// returns the index paths of ALL collected tagged fields (the DataConnector
// copy plan — shadowed fields included, they are distinct memory).
func (fgu *FormGenUtility) processStructFields(structValue reflect.Value, structType reflect.Type, topValue reflect.Value, state *formFieldState) [][]int {
	var collected []fgPendingField
	fgu.collectStructFields(structValue, structType, 0, nil, &collected)
	for _, pf := range dedupeShadowedFields(collected) {
		fgu.processField(pf.field, pf.value, topValue, state)
	}
	paths := make([][]int, 0, len(collected))
	for _, pf := range collected {
		paths = append(paths, pf.path)
	}
	return paths
}

func (fgu *FormGenUtility) createFormItems() (map[string][]*widget.FormItem, []string) {
	state := &formFieldState{
		firstEntrySet:       false,
		radioGroupEntries:   make(map[string]*widget.RadioGroup),
		radioGroupFields:    make(map[string]map[string]reflect.Value),
		radioGroupCallbacks: make(map[string]map[string]reflect.Value),
		checkGroupEntries:   make(map[string]*widget.CheckGroup),
		checkGroupFields:    make(map[string]map[string]reflect.Value),
		checkGroupCallbacks: make(map[string]map[string]reflect.Value),
		tabGroupFields:      make(map[string][]*widget.FormItem),
		tabGroupList:        make([]string, 0),
	}

	// Construction applies initial values (defaults, placeholder sync) —
	// never echo the onchange callbacks.
	prevApplying := fgu.applying
	fgu.applying = true
	defer func() { fgu.applying = prevApplying }()

	// DataConnector copy plans, parallel to s (a nil-typ plan marks a
	// skipped entry — its snapshot slot stays empty).
	plans := make([]fgCopyPlan, 0, len(fgu.s))

	for i := range fgu.s {
		if fgu.s[i] == nil {
			logutil.Warn("formgen", "entry %d is nil — skipped", i)
			plans = append(plans, fgCopyPlan{})
			continue
		}
		v := reflect.Indirect(reflect.ValueOf(fgu.s[i]))
		if !v.IsValid() || v.Kind() != reflect.Struct {
			logutil.Warn("formgen", "entry %d is %T (not a struct or a nil struct pointer) — skipped", i, fgu.s[i])
			plans = append(plans, fgCopyPlan{})
			continue
		}
		if !v.CanAddr() {
			logutil.Warn("formgen", "entry %d is %T (struct value, not a pointer — the copy cannot receive submitted values) — skipped", i, fgu.s[i])
			plans = append(plans, fgCopyPlan{})
			continue
		}
		t := v.Type()

		// Process all fields including embedded structs
		paths := fgu.processStructFields(v, t, v, state)
		plans = append(plans, fgCopyPlan{typ: t, paths: paths})
	}
	fgu.dcPlans = plans

	// Accumulate the flat form ONCE, tabs in first-seen order (iterating
	// the tab map — let alone once per struct — gave nondeterministic,
	// duplicated items for multi-struct forms).
	for _, tab := range state.tabGroupList {
		fgu.formItems = append(fgu.formItems, state.tabGroupFields[tab]...)
	}

	logutil.Debug("formgen", "built %d form item(s) in %d tab(s) from %d source entrie(s)", len(fgu.formItems), len(state.tabGroupList), len(fgu.s))

	return state.tabGroupFields, state.tabGroupList
}

// NewFormGenDialog is a utility function for dynamically generating a form
// dialog. It takes one or more structs and creates all form presentations
// (flat dialog, scrollable dialog, tabbed dialog, embeddable widget — see
// FormGenUtility §Presentations) based on the structs' exported fields that
// carry the `formgen` tag.
//
// Parameters:
//   - s ([]interface{}): pointers to the structs the form will be created
//     from (a struct passed by value is skipped — see FormGenUtility).
//   - title (string): The title of the form dialog.
//   - confirm (string): The label for the confirm button (flat dialog).
//   - dismiss (string): The label for the dismiss button (flat dialog).
//   - onSubmit (func(bool)): Callback called when the form is submitted
//     (true=confirmed). Re-assigning fgu.OnSubmit later replaces it on
//     every presentation path.
//   - w (fyne.Window): The parent window for the dialogs.
//   - minSize (fyne.Size): Minimum size; each presentation is at least as
//     large as both this and its own computed content size.
//
// Returns:
//
// - *FormGenUtility: A pointer to the FormGenUtility instance.
//
// Example Usage:
//
//	type User struct {
//	    Name string `formgen:"desc=[Name];isrequired"`
//	    Age  int    `formgen:"desc=[Age];default=[25];min=[0]"`
//	}
//
//	user := User{Name: "John", Age: 25}
//
//	fgu := NewFormGenDialog([]interface{}{&user}, "User Form", "OK", "Cancel", func(b bool) {
//	    if b {
//	        fmt.Println("Form Submitted")
//	    } else {
//	        fmt.Println("Form Dismissed")
//	    }
//	}, window, fyne.NewSize(300, 200))
func NewFormGenDialog(s []interface{}, title, confirm, dismiss string, onSubmit func(bool), w fyne.Window, minSize fyne.Size) *FormGenUtility {
	fgu := &FormGenUtility{
		s:             s,
		w:             w,
		formItems:     make([]*widget.FormItem, 0),
		fieldSetter:   make(map[string]func()),
		formClearer:   make(map[string]func()),
		entrySetter:   make(map[string]func()),
		entryEnabler:  make(map[string]func()),
		entryDisabler: make(map[string]func()),
		OnSubmit:      onSubmit,
		firstShow:     true,
	}

	tabbedFormItems, tabOrder := fgu.createFormItems()

	fgu.formDialog = dialog.NewForm(title, confirm, dismiss, fgu.formItems, func(b bool) {
		if b {
			fgu.runFieldSetters()
		}
		fgu.notifySubmit(b)
	}, w)

	fgu.formWidget = widget.NewForm(fgu.formItems...)

	fgu.formWidget.OnSubmit = func() {
		fgu.runFieldSetters()
		fgu.notifySubmit(true)
		fgu.scrollableDialog.Hide()
	}
	fgu.formWidget.OnCancel = func() {
		fgu.notifySubmit(false)
		fgu.scrollableDialog.Hide()
	}

	mw, mh := fgu.formDialog.MinSize().Width, fgu.formDialog.MinSize().Height
	if minSize.Width > mw {
		mw = minSize.Width
	}
	if minSize.Height > mh {
		mh = minSize.Height
	}
	fgu.formDialog.Resize(fyne.NewSize(mw, mh))

	// Pre-instantiate scrollable dialog
	scroll := container.NewScroll(fgu.formWidget)

	content := container.NewStack(scroll)

	fgu.scrollableDialog = dialog.NewCustomWithoutButtons(title, content, w)
	mw, mh = fgu.formWidget.MinSize().Width, fgu.formWidget.MinSize().Height+110
	if minSize.Width > mw {
		mw = minSize.Width
	}
	if minSize.Height > mh {
		mh = minSize.Height
	}
	fgu.scrollMinSize = fyne.NewSize(mw, mh)

	// groupedForms
	tabItems := make([]*container.TabItem, len(tabbedFormItems))

	okButton := widget.NewButton("Ok", func() {
		fgu.runFieldSetters()
		fgu.notifySubmit(true)
		fgu.tabbedScrollableDialog.Hide()
	})
	cancelButton := widget.NewButton("Cancel", func() {
		fgu.notifySubmit(false)
		fgu.tabbedScrollableDialog.Hide()
	})

	validations := make([]error, len(tabOrder))
	validationFunc := func(idx int, e error) {
		validations[idx] = e
		for k := range validations {
			if validations[k] != nil {
				okButton.Disable()
				return
			}
		}
		okButton.Enable()
	}

	for i, name := range tabOrder {
		if items, ok := tabbedFormItems[name]; ok && len(items) > 0 {
			formWidget := widget.NewForm(items...)
			tabItems[i] = container.NewTabItem(name, container.NewVScroll(formWidget))

			internalI := i
			validationFunc(internalI, formWidget.Validate())
			formWidget.SetOnValidationChanged(func(err error) {
				validationFunc(internalI, err)
			})
		}
	}

	appTab := container.NewAppTabs(tabItems...)
	fgu.tabbedScrollableDialog = dialog.NewCustomWithoutButtons(title, appTab, w)

	fgu.tabbedScrollableDialog.SetButtons(
		[]fyne.CanvasObject{
			okButton,
			cancelButton,
		},
	)

	return fgu
}

// runFieldSetters writes the current entry contents back into the bound
// struct fields; fields whose entries currently fail validation are skipped
// (the entry stays flagged invalid by the form/dialog).
func (fgu *FormGenUtility) runFieldSetters() {
	for _, o := range fgu.fieldSetter {
		o()
	}
}

// notifySubmit implements the §DataConnector mode submit step (confirmed +
// enabled → snapshot, publish) and then invokes the CURRENT fgu.OnSubmit
// (read at submit time, so it can be replaced after construction on every
// presentation path — replacing it never disables the snapshot/publish).
func (fgu *FormGenUtility) notifySubmit(b bool) {
	if b && fgu.dcEnabled.Load() {
		fgu.snapshotCopies()
		fgu.NewDataAvaliable()
	}
	if fgu.OnSubmit != nil {
		fgu.OnSubmit(b)
	}
}

// EnableDataConnector arms the thread-safe DataConnector consumption
// pattern (see FormGenUtility §DataConnector mode): every CONFIRMED submit
// refreshes an internal mutex-protected snapshot of the tagged struct
// fields and publishes a NewDataAvaliable() before the user's OnSubmit
// runs. Workers attach with AddListener, signal their own goroutine from
// NewDataReader (it runs on the UI goroutine) and pull last-confirmed
// copies with GetData / CopyOut / FormGenCopyOf. Idempotent; inert (and
// zero-cost) until called. The bound structs must keep being mutated ONLY
// from the UI goroutine — the snapshot, not the live structs, is the
// goroutine-safe channel.
func (fgu *FormGenUtility) EnableDataConnector() {
	if fgu.dcEnabled.Swap(true) {
		logutil.Debug("formgen", "EnableDataConnector: already enabled — no-op")
		return
	}
	logutil.Debug("formgen", "DataConnector mode enabled — confirmed submits snapshot the tagged fields and publish")
}

// snapshotCopies rebuilds every bound struct's copy from the live tagged
// fields. Runs on the UI goroutine inside a submit (UI owns the live
// structs); only the slot swap takes dcLock.
func (fgu *FormGenUtility) snapshotCopies() {
	copies := make([]any, len(fgu.dcPlans))
	total := 0
	for i := range fgu.dcPlans {
		plan := fgu.dcPlans[i]
		if plan.typ == nil {
			continue // skipped entry: nil slot — pulls report ok=false
		}
		src := reflect.Indirect(reflect.ValueOf(fgu.s[i]))
		dst := reflect.New(plan.typ).Elem()
		for _, p := range plan.paths {
			dst.FieldByIndex(p).Set(src.FieldByIndex(p))
		}
		copies[i] = dst.Interface()
		total += len(plan.paths)
	}
	fgu.dcLock.Lock()
	fgu.dcCopies = copies
	fgu.dcLock.Unlock()
	logutil.Debug("formgen", "DataConnector snapshot refreshed — %d field copy(ies) across %d struct(s)", total, len(fgu.dcPlans))
}

// snapshotAt returns the stored i-th snapshot. Callers must hold dcLock.
func (fgu *FormGenUtility) snapshotAt(i int) (any, bool) {
	if !fgu.dcEnabled.Load() {
		if fgu.dcWarnOff.CompareAndSwap(false, true) {
			logutil.Warn("formgen", "GetData/CopyOut: DataConnector mode is not enabled (call EnableDataConnector) — no snapshots")
		}
		return nil, false
	}
	if i < 0 || i >= len(fgu.dcCopies) || fgu.dcCopies[i] == nil {
		if fgu.dcWarnNone.CompareAndSwap(false, true) {
			logutil.Warn("formgen", "GetData/CopyOut: no snapshot at index %d — no confirmed submit yet, a skipped entry, or index out of range (bound entries: %d)", i, len(fgu.s))
		}
		return nil, false
	}
	return fgu.dcCopies[i], true
}

// GetData returns a private value copy of the i-th bound struct's LAST
// CONFIRMED snapshot (DataConnector mode, index = position in the s slice
// passed to NewFormGenDialog). Safe from any goroutine; touches no Fyne
// object. Only tagged fields are populated — untagged/unexported arrive
// zero. Returns ok=false (warn-once) when the mode is off, nothing was
// confirmed yet, the slot belongs to a skipped entry or i is out of range.
// The returned value stays valid across later submits.
func (fgu *FormGenUtility) GetData(i int) (any, bool) {
	fgu.dcLock.Lock()
	defer fgu.dcLock.Unlock()
	src, ok := fgu.snapshotAt(i)
	if !ok {
		return nil, false
	}
	sv := reflect.ValueOf(src)
	out := reflect.New(sv.Type()).Elem()
	out.Set(sv)
	return out.Interface(), true
}

// CopyOut is the no-interface-boxing form of GetData: it assigns the i-th
// last-confirmed snapshot into *dest (a pointer to the bound struct type —
// no type assertion needed on the worker side). Returns false (warn-once)
// when GetData would fail or dest is not a settable pointer of an
// assignable type. Safe from any goroutine.
func (fgu *FormGenUtility) CopyOut(i int, dest any) bool {
	dv := reflect.ValueOf(dest)
	if !dv.IsValid() || dv.Kind() != reflect.Pointer || dv.IsNil() {
		if fgu.dcWarnType.CompareAndSwap(false, true) {
			logutil.Warn("formgen", "CopyOut: dest must be a non-nil pointer to the bound struct type")
		}
		return false
	}
	fgu.dcLock.Lock()
	defer fgu.dcLock.Unlock()
	src, ok := fgu.snapshotAt(i)
	if !ok {
		return false
	}
	sv := reflect.ValueOf(src)
	ed := dv.Elem()
	if !ed.CanSet() || !sv.Type().AssignableTo(ed.Type()) {
		if fgu.dcWarnType.CompareAndSwap(false, true) {
			logutil.Warn("formgen", "CopyOut: snapshot of type %s is not assignable to dest element %s", sv.Type(), ed.Type())
		}
		return false
	}
	ed.Set(sv)
	return true
}

// FormGenCopyOf is the generic sugar over the DataConnector snapshot: it
// returns the last-confirmed copy of the bound struct of type T (found by
// type — no index, no assertion), auto-resolving the slot among the s
// entries. (Go methods cannot carry type parameters, hence the package
// level form.) Returns ok=false warn-once when the mode is off, nothing
// was confirmed or no bound struct of type T exists.
func FormGenCopyOf[T any](fgu *FormGenUtility) (T, bool) {
	var out T
	fgu.dcLock.Lock()
	defer fgu.dcLock.Unlock()
	if !fgu.dcEnabled.Load() {
		if fgu.dcWarnOff.CompareAndSwap(false, true) {
			logutil.Warn("formgen", "FormGenCopyOf: DataConnector mode is not enabled (call EnableDataConnector) — no snapshots")
		}
		return out, false
	}
	want := reflect.TypeOf(out)
	if want != nil {
		for _, c := range fgu.dcCopies {
			if c == nil {
				continue
			}
			sv := reflect.ValueOf(c)
			if sv.Type() == want {
				reflect.ValueOf(&out).Elem().Set(sv)
				return out, true
			}
		}
	}
	if fgu.dcWarnNone.CompareAndSwap(false, true) {
		logutil.Warn("formgen", "FormGenCopyOf[%s]: no last-confirmed snapshot of this type bound — not enabled, nothing confirmed yet, or wrong T", want)
	}
	return out, false
}

// FormGenKeepValueOption selects how a presentation syncs entry contents
// and struct values when it is retrieved or shown.
type FormGenKeepValueOption int

const (
	// KeepStructExceptOnFirstShow shows an untouched (placeholder-only)
	// form the first time and syncs entries FROM the struct on every later
	// show — the "new item, then edit" flow.
	KeepStructExceptOnFirstShow FormGenKeepValueOption = iota
	// KeepStruct syncs entries FROM the struct on every show.
	KeepStruct
	// KeepEntry leaves both entries and struct untouched.
	KeepEntry
	// ResetStruct clears the struct fields AND the entries.
	ResetStruct
)

// applyKeepValues implements the FormGenKeepValueOption contract shared by
// every presentation entry point. It is a programmatic sync: onchange
// callbacks never fire from here.
func (fgu *FormGenUtility) applyKeepValues(keepStructValues FormGenKeepValueOption) {
	prev := fgu.applying
	fgu.applying = true
	defer func() { fgu.applying = prev }()

	switch keepStructValues {
	case KeepStructExceptOnFirstShow:
		if !fgu.firstShow {
			fgu.syncAllEntries()
		}
	case KeepStruct:
		fgu.syncAllEntries()
	case ResetStruct:
		for _, o := range fgu.formClearer {
			o()
		}
	}

	fgu.firstShow = false
}

// syncAllEntries pushes every struct field value into its entry.
func (fgu *FormGenUtility) syncAllEntries() {
	for _, o := range fgu.entrySetter {
		o()
	}
}

// GetDialog applies the keep-values option and returns the generated flat
// dialog.Form. Only one FormGenUtility presentation may be shown/attached
// at a time (they share the same field widgets).
//
// Example Usage:
//
//	fgu := NewFormGenDialog([]interface{}{&user}, "User Form", "OK", "Cancel", onSubmitFunc, window, fyne.NewSize(300, 200))
//	fgu.GetDialog(KeepStruct).Show()
func (fgu *FormGenUtility) GetDialog(keepStructValues FormGenKeepValueOption) *dialog.FormDialog {
	fgu.applyKeepValues(keepStructValues)
	return fgu.formDialog
}

// GetWidget applies the keep-values option and returns the generated bare
// widget.Form. Differently from the dialog presentations (GetDialog), the
// widget can be added to a custom CanvasObject and further customized where
// necessary. It embeds its own submit/cancel buttons driven by OnSubmit /
// OnCancel (which also hide the scrollable dialog — harmless when unused);
// set both to nil to hide them and drive the form manually.
// Only one FormGenUtility presentation may be shown/attached at a time
// (they share the same field widgets).
//
// Example Usage:
//
//	fgu := NewFormGenDialog([]interface{}{&user}, "User Form", "OK", "Cancel", onSubmitFunc, window, fyne.NewSize(300, 200))
//	form := fgu.GetWidget(KeepStruct)
func (fgu *FormGenUtility) GetWidget(keepStructValues FormGenKeepValueOption) *widget.Form {
	fgu.applyKeepValues(keepStructValues)
	return fgu.formWidget
}

// FocusOnFirstEntry sets the keyboard focus on the first entry field of the
// form. Radio / check group widgets and time.Time MiniDateTimePickers do not
// register as the first entry (they are not fyne.Focusable), so the focus
// lands on the first plain field (entries, checks, checkboxes and selects
// included); it is a no-op when the form has only groups, time fields or no
// fields at all. Useful right after showing a presentation so the user can
// type without clicking.
//
// Example Usage:
//
//	fgu := NewFormGenDialog([]interface{}{&user}, "User Form", "OK", "Cancel", onSubmitFunc, window, fyne.NewSize(300, 200))
//	fgu.ShowScrollableDialog(KeepStruct)
//	fgu.FocusOnFirstEntry()
func (fgu *FormGenUtility) FocusOnFirstEntry() {
	if fgu.firstEntry != nil {
		fgu.w.Canvas().Focus(fgu.firstEntry)
	}
}

// ShowScrollableDialog applies the keep-values option and shows the
// scrollable form dialog. Unlike the standard dialog.Form, which does not
// scroll when content exceeds the viewport, this custom dialog wraps the
// form in a scroll container (sized at least minSize, see
// NewFormGenDialog), then focuses the first entry.
//
// Example Usage:
//
//	fgu := NewFormGenDialog([]interface{}{&config}, "Config", "Save", "Cancel", onSubmitFunc, window, fyne.NewSize(400, 300))
//	fgu.ShowScrollableDialog(KeepStruct)
func (fgu *FormGenUtility) ShowScrollableDialog(keepStructValues FormGenKeepValueOption) {
	fgu.applyKeepValues(keepStructValues)

	if fgu.scrollableDialog != nil {
		fgu.scrollableDialog.Resize(fgu.scrollMinSize)
		fgu.scrollableDialog.Show()
	}

	fgu.FocusOnFirstEntry()
}

// ShowTabbedScrollableDialog applies the keep-values option and shows the
// tabbed scrollable dialog: one tab per distinct `tab` tag value (all
// fields default to "General"), each tab a scrollable form over the fields'
// shared widgets, closed by its own Ok/Cancel buttons. Ok applies all field
// setters (invalid entries are skipped); the button stays disabled while
// any tab fails validation. It then focuses the first entry.
//
// Example Usage:
//
//	fgu := NewFormGenDialog([]interface{}{&config}, "Config", "Save", "Cancel", onSubmitFunc, window, fyne.NewSize(400, 300))
//	fgu.ShowTabbedScrollableDialog(KeepStruct)
func (fgu *FormGenUtility) ShowTabbedScrollableDialog(keepStructValues FormGenKeepValueOption) {
	fgu.applyKeepValues(keepStructValues)

	if fgu.tabbedScrollableDialog != nil {
		fgu.tabbedScrollableDialog.Resize(fgu.scrollMinSize)
		fgu.tabbedScrollableDialog.Show()
	}

	fgu.FocusOnFirstEntry()
}

// --------------------------------------------------------------------------------
// Derived-code notice:
//
// The duration helpers below (errLeadingInt, leadingInt, leadingFraction, unitMap,
// ParseDurationExtended, formatDuration, fmtFrac, fmtInt) are adapted from the Go
// standard library "time" package (time/duration.go and time/format.go),
// Copyright (c) 2009 The Go Authors, and are used here under the Go BSD-3-Clause
// license. They have been modified for this project (extra duration units
// "d", "w", "mo", "y"), but retain substantial portions of the original source.
// The original copyright notice and this set of conditions must be retained in
// any redistribution. See https://golang.org/LICENSE and
// https://golang.org/CONTRIBUTORS, and the NOTICE file at the repository root.
//
// Copyright (c) 2009 The Go Authors. All rights reserved.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google LLC nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
// --------------------------------------------------------------------------------

var errLeadingInt = fmt.Errorf("time: bad [0-9]*") // never printed

// leadingInt consumes the leading [0-9]* from s.
func leadingInt[bytes []byte | string](s bytes) (x uint64, rem bytes, err error) {
	i := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		if x > 1<<63/10 {
			// overflow
			return 0, rem, errLeadingInt
		}
		x = x*10 + uint64(c) - '0'
		if x > 1<<63 {
			// overflow
			return 0, rem, errLeadingInt
		}
	}
	return x, s[i:], nil
}

// leadingFraction consumes the leading [0-9]* from s.
// It is used only for fractions, so does not return an error on overflow,
// it just stops accumulating precision.
func leadingFraction(s string) (x uint64, scale float64, rem string) {
	i := 0
	scale = 1
	overflow := false
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		if overflow {
			continue
		}
		if x > (1<<63-1)/10 {
			// It's possible for overflow to give a positive number, so take care.
			overflow = true
			continue
		}
		y := x*10 + uint64(c) - '0'
		if y > 1<<63 {
			overflow = true
			continue
		}
		x = y
		scale *= 10
	}
	return x, scale, s[i:]
}

var unitMap = map[string]uint64{
	"ns": uint64(time.Nanosecond),
	"us": uint64(time.Microsecond),
	"µs": uint64(time.Microsecond), // U+00B5 = micro symbol
	"μs": uint64(time.Microsecond), // U+03BC = Greek letter mu
	"ms": uint64(time.Millisecond),
	"s":  uint64(time.Second),
	"m":  uint64(time.Minute),
	"h":  uint64(time.Hour),
	"d":  uint64(time.Hour) * 24,
	"w":  uint64(time.Hour) * 24 * 7,
	"mo": uint64(time.Hour) * 24 * 30,
	"y":  uint64(time.Hour) * 24 * 365,
}

// ParseDurationExtended parses a duration string.
// A duration string is a possibly signed sequence of
// decimal numbers, each with optional fraction and a unit suffix,
// such as "300ms", "-1.5h" or "2h45m".
// Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h",
// plus the extensions "d" (24h), "w" (7d), "mo" (30d) and "y" (365d).
func ParseDurationExtended(s string) (time.Duration, error) {
	// [-+]?([0-9]*(\.[0-9]*)?[a-z]+)+
	orig := s
	var d uint64
	neg := false

	// Consume [-+]?
	if s != "" {
		c := s[0]
		if c == '-' || c == '+' {
			neg = c == '-'
			s = s[1:]
		}
	}
	// Special case: if all that is left is "0", this is zero.
	if s == "0" {
		return 0, nil
	}
	if s == "" {
		return 0, fmt.Errorf("time: invalid duration: %s", orig)
	}
	for s != "" {
		var (
			v, f  uint64      // integers before, after decimal point
			scale float64 = 1 // value = v + f/scale
		)

		var err error

		// The next character must be [0-9.]
		if s[0] != '.' && (s[0] < '0' || s[0] > '9') {
			return 0, fmt.Errorf("time: invalid duration: %s", orig)
		}
		// Consume [0-9]*
		pl := len(s)
		v, s, err = leadingInt(s)
		if err != nil {
			return 0, fmt.Errorf("time: invalid duration: %s", orig)
		}
		pre := pl != len(s) // whether we consumed anything before a period

		// Consume (\.[0-9]*)?
		post := false
		if s != "" && s[0] == '.' {
			s = s[1:]
			pl := len(s)
			f, scale, s = leadingFraction(s)
			post = pl != len(s)
		}
		if !pre && !post {
			// no digits (e.g. ".s" or "-.s")
			return 0, fmt.Errorf("time: invalid duration %s", orig)
		}

		// Consume unit.
		i := 0
		for ; i < len(s); i++ {
			c := s[i]
			if c == '.' || '0' <= c && c <= '9' {
				break
			}
		}
		if i == 0 {
			return 0, fmt.Errorf("time: missing unit in duration: %s", orig)
		}
		u := s[:i]
		s = s[i:]
		unit, ok := unitMap[u]
		if !ok {
			return 0, fmt.Errorf("time: unknown unit %s in duration : %s", u, orig)
		}
		if v > 1<<63/unit {
			// overflow
			return 0, fmt.Errorf("time: invalid duration :%s", orig)
		}
		v *= unit
		if f > 0 {
			// float64 is needed to be nanosecond accurate for fractions of hours.
			// v >= 0 && (f*unit/scale) <= 3.6e+12 (ns/h, h is the largest unit)
			v += uint64(float64(f) * (float64(unit) / scale))
			if v > 1<<63 {
				// overflow
				return 0, fmt.Errorf("time: invalid duration %s", orig)
			}
		}
		d += v
		if d > 1<<63 {
			return 0, fmt.Errorf("time: invalid duration: %s", orig)
		}
	}
	if neg {
		return -time.Duration(d), nil
	}
	if d > 1<<63-1 {
		return 0, fmt.Errorf("time: invalid duration, %s", orig)
	}
	return time.Duration(d), nil
}

// formatDuration formats the representation of d into the end of buf and
// returns the offset of the first character. Extended over the stdlib
// original: it emits days and years units (25h renders "1d1h0m0s").
func formatDuration(d time.Duration) string {
	// Largest time is 2540400h10m10.000000000s
	w := 200
	buf := make([]byte, w)

	u := uint64(d)
	neg := d < 0
	if neg {
		u = -u
	}

	if u < uint64(time.Second) {
		// Special case: if duration is smaller than a second,
		// use smaller units, like 1.2ms
		var prec int
		w--
		buf[w] = 's'
		w--
		switch {
		case u == 0:
			buf[w] = '0'
			return string(buf[w:])
		case u < uint64(time.Microsecond):
			// print nanoseconds
			prec = 0
			buf[w] = 'n'
		case u < uint64(time.Millisecond):
			// print microseconds
			prec = 3
			// U+00B5 'µ' micro sign == 0xC2 0xB5
			w-- // Need room for two bytes.
			copy(buf[w:], "µ")
		default:
			// print milliseconds
			prec = 6
			buf[w] = 'm'
		}
		w, u = fmtFrac(buf[:w], u, prec)
		w = fmtInt(buf[:w], u)
	} else {
		w--
		buf[w] = 's'

		w, u = fmtFrac(buf[:w], u, 9)

		// u is now integer seconds
		w = fmtInt(buf[:w], u%60)
		u /= 60

		// u is now integer minutes
		if u > 0 {
			w--
			buf[w] = 'm'
			w = fmtInt(buf[:w], u%60)
			u /= 60

			// u is now integer hours
			if u > 0 {
				w--
				buf[w] = 'h'
				w = fmtInt(buf[:w], u%24)
				u /= 24

				// u is now integer days
				if u > 0 {
					w--
					buf[w] = 'd'
					w = fmtInt(buf[:w], u%365)
					u /= 365

					// u is now integer years
					if u > 0 {
						w--
						buf[w] = 'y'
						w = fmtInt(buf[:w], u)
					}
				}
			}
		}
	}

	if neg {
		w--
		buf[w] = '-'
	}

	return string(buf[w:])
}

// fmtFrac formats the fraction of v/10**prec (e.g., ".12345") into the
// tail of buf, omitting trailing zeros. It omits the decimal
// point too when the fraction is 0. It returns the index where the
// output bytes begin and the value v/10**prec.
func fmtFrac(buf []byte, v uint64, prec int) (nw int, nv uint64) {
	// Omit trailing zeros up to and including decimal point.
	w := len(buf)
	print := false
	for i := 0; i < prec; i++ {
		digit := v % 10
		print = print || digit != 0
		if print {
			w--
			buf[w] = byte(digit) + '0'
		}
		v /= 10
	}
	if print {
		w--
		buf[w] = '.'
	}
	return w, v
}

// fmtInt formats v into the tail of buf.
// It returns the index where the output begins.
func fmtInt(buf []byte, v uint64) int {
	w := len(buf)
	if v == 0 {
		w--
		buf[w] = '0'
	} else {
		for v > 0 {
			w--
			buf[w] = byte(v%10) + '0'
			v /= 10
		}
	}
	return w
}
