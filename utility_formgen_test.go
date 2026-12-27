// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"
)

// Regression harness for the 2026-12-27 FormGenUtility general revision
// (FG1..FG11) plus the backlog P1-5 tests for FormGenTagParser and
// ParseDurationExtended.

// ---------------------------------------------------------------------------
// harness types
// ---------------------------------------------------------------------------

type fgTabA struct {
	A1 string `formgen:"desc=[A1];tab=[Alpha]"`
	A2 string `formgen:"desc=[A2]"`
}

type fgTabB struct {
	B1 string `formgen:"desc=[B1];tab=[Beta]"`
	B2 string `formgen:"desc=[B2]"`
}

// FgShadowBase is EXPORTED on purpose: an unexported embedded type's
// promoted fields are read-only through reflect and are skipped (see
// TestFG3UnexportedEmbeddedSkipped).
type FgShadowBase struct {
	Name string `formgen:"desc=[Base Name]"`
	ID   int    `formgen:"desc=[ID]"`
}

type fgShadowChild struct {
	FgShadowBase
	Name string `formgen:"desc=[Child Name]"`
}

type fgUnexportedEmbed struct {
	fgShadowTiny
	Own string `formgen:"desc=[Own]"`
}

type fgShadowTiny struct {
	Hidden string `formgen:"desc=[Hidden]"`
}

type fgSingle struct {
	S string `formgen:"desc=[S]"`
}

type fgBoolPtr struct {
	P *bool `formgen:"desc=[P]"`
}

type fgLevel int

type fgDrop struct {
	L fgLevel `formgen:"desc=[L];options=[A|||B|||C];default=[1]"`
}

type fgBoolPtrEcho struct {
	P *bool `formgen:"desc=[P];default=[true];onchange=[OnChange]"`
}

func (h *fgBoolPtrEcho) OnChange(v *bool, err error) { fgCbCount++ }

type fgDropCB struct {
	L fgLevel `formgen:"desc=[L];options=[A|||B|||C];onchange=[OnChange]"`
}

func (h *fgDropCB) OnChange(v fgLevel, err error) { fgCbCount++; fgCbLevel = int(v) }

type fgRadio2 struct {
	A bool `formgen:"desc=[RG];label=[a];radio;onchange=[OnA]"`
	B bool `formgen:"desc=[RG];label=[b];radio;onchange=[OnB]"`
}

func (h *fgRadio2) OnA(v bool, err error) { fgCbCount++; fgCbA = v }
func (h *fgRadio2) OnB(v bool, err error) { fgCbCount++; fgCbB = v }

type fgCheck2 struct {
	X bool `formgen:"desc=[CG];label=[x];check;onchange=[OnX]"`
	Y bool `formgen:"desc=[CG];label=[y];check;onchange=[OnY]"`
}

func (h *fgCheck2) OnX(v bool, err error) { fgCbCount++; fgCbA = v }
func (h *fgCheck2) OnY(v bool, err error) { fgCbCount++; fgCbB = v }

// FG17 harness: two members sharing desc AND label (exact and case-variant).
// The second-processed member must own the single binding.
type fgRadioDup struct {
	A bool `formgen:"desc=[RGD];label=[d];radio;onchange=[OnA]"`
	B bool `formgen:"desc=[RGD];label=[d];radio;onchange=[OnB]"`
}

func (h *fgRadioDup) OnA(v bool, err error) { fgCbCount++; fgCbA = v }
func (h *fgRadioDup) OnB(v bool, err error) { fgCbCount++; fgCbB = v }

type fgRadioCaseDup struct {
	A bool `formgen:"desc=[RGC];label=[Fast];radio;onchange=[OnA]"`
	B bool `formgen:"desc=[RGC];label=[fast];radio;onchange=[OnB]"`
}

func (h *fgRadioCaseDup) OnA(v bool, err error) { fgCbCount++; fgCbA = v }
func (h *fgRadioCaseDup) OnB(v bool, err error) { fgCbCount++; fgCbB = v }

type fgCheckDup struct {
	X bool `formgen:"desc=[CGD];label=[d];check;onchange=[OnX]"`
	Y bool `formgen:"desc=[CGD];label=[d];check;onchange=[OnY]"`
}

func (h *fgCheckDup) OnX(v bool, err error) { fgCbCount++; fgCbA = v }
func (h *fgCheckDup) OnY(v bool, err error) { fgCbCount++; fgCbB = v }

type fgCheckCaseDup struct {
	X bool `formgen:"desc=[CGC];label=[Fast];check;onchange=[OnX]"`
	Y bool `formgen:"desc=[CGC];label=[fast];check;onchange=[OnY]"`
}

func (h *fgCheckCaseDup) OnX(v bool, err error) { fgCbCount++; fgCbA = v }
func (h *fgCheckCaseDup) OnY(v bool, err error) { fgCbCount++; fgCbB = v }

type fgDropDupOpt struct {
	L fgLevel `formgen:"desc=[DD];options=[A|||B|||A]"`
}

type fgEcho struct {
	S string `formgen:"desc=[S];onchange=[OnS]"`
	B bool   `formgen:"desc=[B];onchange=[OnB]"`
}

func (h *fgEcho) OnS(s string, err error) { fgCbCount++ }
func (h *fgEcho) OnB(b bool, err error)   { fgCbCount++ }

type fgVal struct {
	N string `formgen:"desc=[N]"`
}

type fgIntMsg struct {
	N int `formgen:"desc=[N]"`
}

type fgFloatDefault struct {
	F64 float64 `formgen:"desc=[F64];default=[abc]"`
	F32 float32 `formgen:"desc=[F32];default=[abc]"`
}

var (
	fgCbCount int
	fgCbLevel int
	fgCbA     bool
	fgCbB     bool
)

func fgReset() {
	fgCbCount, fgCbLevel, fgCbA, fgCbB = 0, 0, false, false
}

// fgCaptureLogs routes the GLOBAL logutil output into a BufferLogger for the
// duration of the test (tests may configure the global logger — library code
// must never, AGENTS §Logging), restoring the previous logger on cleanup.
func fgCaptureLogs(t *testing.T) *logutil.BufferLogger {
	t.Helper()
	prev := logutil.GetGlobalLogger()
	buf := logutil.NewBufferLogger(&logutil.LogFilter{MinLevel: logutil.LevelDebug})
	logutil.SetGlobalLogger(buf)
	t.Cleanup(func() { logutil.SetGlobalLogger(prev) })
	return buf
}

// fgWarnMessages returns the formgen WARN entries whose message contains substr.
func fgWarnMessages(buf *logutil.BufferLogger, substr string) []string {
	var out []string
	for _, e := range buf.GetEntries() {
		if e.Level == logutil.LevelWarn && e.Source == "formgen" && strings.Contains(e.Message, substr) {
			out = append(out, e.Message)
		}
	}
	return out
}

func fgItem(t *testing.T, fgu *FormGenUtility, desc string) fyne.CanvasObject {
	t.Helper()
	for _, it := range fgu.formItems {
		if it.Text == desc {
			return it.Widget
		}
	}
	t.Fatalf("no form item with description %q", desc)
	return nil
}

func fgDescs(fgu *FormGenUtility) []string {
	out := make([]string, len(fgu.formItems))
	for i, it := range fgu.formItems {
		out[i] = it.Text
	}
	return out
}

// ---------------------------------------------------------------------------
// FG1 — flat form built from a map inside the struct loop: duplicated items
// (O(N²)) and nondeterministic order.
// ---------------------------------------------------------------------------

func TestFG1FormItemsCountAndOrder(t *testing.T) {
	w := p03Window(t)
	var a fgTabA
	var b fgTabB
	want := []string{"A1", "A2", "B2", "B1"}

	for run := 0; run < 3; run++ {
		fgu := NewFormGenDialog([]interface{}{&a, &b}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
		got := fgDescs(fgu)
		if len(got) != len(want) || strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("run %d: form items = %v, want %v", run, got, want)
		}
	}
}

// ---------------------------------------------------------------------------
// FG3 — shadowed embedded field: the base field and the child field both
// render and the later setter silently wins.
// ---------------------------------------------------------------------------

func TestFG3ShadowedEmbeddedField(t *testing.T) {
	w := p03Window(t)
	child := fgShadowChild{}
	child.Name = "top"

	fgu := NewFormGenDialog([]interface{}{&child}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	got := fgDescs(fgu)
	if len(got) != 2 {
		t.Fatalf("form items = %v, want exactly the shallowest [ID Child Name]", got)
	}
	for _, d := range got {
		if d == "Base Name" {
			t.Fatalf("shadowed base field still rendered: %v", got)
		}
	}

	ent, ok := fgItem(t, fgu, "Child Name").(*widget.Entry)
	if !ok {
		t.Fatal("child Name field did not produce an Entry")
	}
	ent.SetText("zz")
	fgu.OverrideField("Name")
	if child.Name != "zz" {
		t.Errorf("OverrideField bound the wrong field: child.Name=%q, want %q (base shadowed field must not steal the binding)", child.Name, "zz")
	}
	if child.FgShadowBase.Name != "" {
		t.Errorf("shadowed base field was written: %q", child.FgShadowBase.Name)
	}
}

func TestFG3UnexportedEmbeddedSkipped(t *testing.T) {
	w := p03Window(t)
	v := &fgUnexportedEmbed{}

	fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	got := fgDescs(fgu)
	if len(got) != 1 || got[0] != "Own" {
		t.Fatalf("form items = %v, want [Own] only — promoted fields of an unexported embedded type are read-only in reflect and must not render", got)
	}
}

// ---------------------------------------------------------------------------
// FG2 — scrollMinSize height uses a min() clamp (inverted): a caller minSize
// larger than the computed height is ignored, a smaller one wins.
// ---------------------------------------------------------------------------

func TestFG2ScrollMinSizeIsMax(t *testing.T) {
	w := p03Window(t)
	var s fgSingle

	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 5000))
	if fgu.scrollMinSize.Height != 5000 {
		t.Errorf("scrollMinSize.Height = %v, want 5000 (minSize must act as a minimum, max(computed, minSize))", fgu.scrollMinSize.Height)
	}
	if fgu.scrollMinSize.Width < 10 {
		t.Errorf("scrollMinSize.Width = %v, want >= 10", fgu.scrollMinSize.Width)
	}
}

// ---------------------------------------------------------------------------
// FG4 — Select paths: "<nil>"/"" SetSelected are no-ops in fyne v2.7.4
// (value not in Options), and construction-time SetSelectedIndex fires
// OnChanged.
// ---------------------------------------------------------------------------

func TestFG4NilBoolEntryShowsDefault(t *testing.T) {
	w := p03Window(t)
	var v fgBoolPtr

	fgu := NewFormGenDialog([]interface{}{&v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	sel, ok := fgItem(t, fgu, "P").(*widget.Select)
	if !ok {
		t.Fatal("*bool field did not produce a Select")
	}

	fgu.OverrideEntry("P")
	if sel.Selected != "default" {
		t.Errorf("nil *bool sync selected %q, want %q (SetSelected(\"<nil>\") is a no-op: not one of the widget options)", sel.Selected, "default")
	}

	isTrue := true
	v.P = &isTrue
	fgu.OverrideEntry("P")
	if sel.Selected != "true" {
		t.Errorf("*bool=true sync selected %q, want \"true\"", sel.Selected)
	}

	isFalse := false
	v.P = &isFalse
	fgu.OverrideEntry("P")
	if sel.Selected != "false" {
		t.Errorf("*bool=false sync selected %q, want \"false\"", sel.Selected)
	}
}

func TestFG4DropdownResetClearsSelection(t *testing.T) {
	w := p03Window(t)
	d := &fgDrop{}

	fgu := NewFormGenDialog([]interface{}{d}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	sel, ok := fgItem(t, fgu, "L").(*widget.Select)
	if !ok {
		t.Fatal("dropdown field did not produce a Select")
	}
	if sel.Selected != "B" {
		t.Fatalf("construction default selection = %q, want \"B\"", sel.Selected)
	}

	fgu.GetDialog(ResetStruct)
	if sel.Selected != "" {
		t.Errorf("ResetStruct left dropdown selected %q, want cleared (SetSelected(\"\") is a no-op: not one of the widget options)", sel.Selected)
	}
	if d.L != 0 {
		t.Errorf("ResetStruct left field %d, want 0", d.L)
	}
}

func TestFG4NoConstructionOnChangeEcho(t *testing.T) {
	w := p03Window(t)
	fgReset()
	v := &fgBoolPtrEcho{}

	_ = NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	if fgCbCount != 0 {
		t.Errorf("construction fired onchange %d time(s), want 0 (default selection must not invoke the user callback)", fgCbCount)
	}
}

// ---------------------------------------------------------------------------
// FG5 — onchange argument type for dropdown / radio / check fields: the call
// sites pass string/[]string while the documented (and signature-validated)
// contract is the FIELD type, so callbacks on these fields never run; the
// group OnChanged is also clobbered by the last processed member.
// ---------------------------------------------------------------------------

func TestFG5DropdownTypedOnchange(t *testing.T) {
	w := p03Window(t)
	d := &fgDropCB{}

	fgu := NewFormGenDialog([]interface{}{d}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	sel, ok := fgItem(t, fgu, "L").(*widget.Select)
	if !ok {
		t.Fatal("dropdown field did not produce a Select")
	}

	fgReset()
	sel.SetSelected("B")
	if fgCbCount != 1 {
		t.Fatalf("dropdown onchange fired %d time(s), want 1 — the call site passes a string, which never matches the documented func(fieldType, error) signature", fgCbCount)
	}
	if fgCbLevel != 1 {
		t.Errorf("dropdown onchange got %d, want 1 (option index)", fgCbLevel)
	}
}

func TestFG5RadioGroupFanout(t *testing.T) {
	w := p03Window(t)
	r := &fgRadio2{}

	fgu := NewFormGenDialog([]interface{}{r}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	rg, ok := fgItem(t, fgu, "RG").(*widget.RadioGroup)
	if !ok {
		t.Fatal("radio field did not produce a RadioGroup")
	}

	fgReset()
	rg.SetSelected("b")
	if fgCbCount != 2 {
		t.Fatalf("radio selection fired %d member callback(s), want 2 (every member's onchange must see its own new bool state)", fgCbCount)
	}
	if !fgCbB || fgCbA {
		t.Errorf("radio fanout states: A=%v B=%v, want A=false B=true", fgCbA, fgCbB)
	}
}

func TestFG5CheckGroupFanout(t *testing.T) {
	w := p03Window(t)
	c := &fgCheck2{}

	fgu := NewFormGenDialog([]interface{}{c}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	cg, ok := fgItem(t, fgu, "CG").(*widget.CheckGroup)
	if !ok {
		t.Fatal("check field did not produce a CheckGroup")
	}

	fgReset()
	cg.SetSelected([]string{"x"})
	if fgCbCount != 2 {
		t.Fatalf("check selection fired %d member callback(s), want 2", fgCbCount)
	}
	if !fgCbA || fgCbB {
		t.Errorf("check fanout states: X=%v Y=%v, want X=true Y=false", fgCbA, fgCbB)
	}
}

// ---------------------------------------------------------------------------
// FG6 — programmatic sync echoes the onchange callback: OverrideEntry /
// keep-values paths push struct values INTO the entries, which fires the
// user callbacks as if the user had typed them.
// ---------------------------------------------------------------------------

func TestFG6ProgrammaticSyncNoEcho(t *testing.T) {
	w := p03Window(t)
	e := &fgEcho{}

	fgu := NewFormGenDialog([]interface{}{e}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgReset()

	e.S = "external"
	fgu.OverrideEntry("S")
	e.B = true
	fgu.OverrideEntry("B")
	if fgCbCount != 0 {
		t.Errorf("OverrideEntry fired onchange %d time(s), want 0 (programmatic sync must not echo user callbacks)", fgCbCount)
	}

	ent, ok := fgItem(t, fgu, "S").(*widget.Entry)
	if !ok {
		t.Fatal("string field did not produce an Entry")
	}
	if ent.Text != "external" {
		t.Errorf("entry text = %q, want %q (sync itself must still work)", ent.Text, "external")
	}

	// Sanity: the user path must still fire.
	fgReset()
	ent.OnChanged("typed")
	if fgCbCount != 1 {
		t.Errorf("user-path OnChanged fired %d time(s), want 1", fgCbCount)
	}
}

// ---------------------------------------------------------------------------
// FG8 — OnSubmit reassignment: the dialog.Form path captured the
// constructor callback, the widget paths read the mutable field.
// ---------------------------------------------------------------------------

func TestFG8OnSubmitReassignment(t *testing.T) {
	w := p03Window(t)
	var s fgSingle
	first, second := 0, 0

	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", func(bool) { first++ }, w, fyne.NewSize(10, 10))
	fgu.OnSubmit = func(b bool) { second++ }

	fw := fgu.GetWidget(KeepEntry)
	fw.OnSubmit()
	fw.OnCancel()

	if first != 0 || second != 2 {
		t.Errorf("submit callbacks: first=%d second=%d, want 0/2 — every path must call the CURRENT fgu.OnSubmit", first, second)
	}
}

// ---------------------------------------------------------------------------
// FG9 — struct passed by value builds a form whose setters panic on
// confirm (reflect Set* on a non-addressable copy).
// ---------------------------------------------------------------------------

func TestFG9ValueStructSkipped(t *testing.T) {
	w := p03Window(t)

	fgu := NewFormGenDialog([]interface{}{fgVal{N: "v"}}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	if len(fgu.formItems) != 0 {
		t.Errorf("a struct passed by value built %d form item(s), want 0 — two-way binding needs a pointer; the copy's setters panic on submit", len(fgu.formItems))
	}

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("OverrideField panicked on the by-value copy: %v", r)
			}
		}()
		fgu.OverrideField("N")
	}()
}

// ---------------------------------------------------------------------------
// FG7 — copy-paste error message on int fields; float paths set the
// placeholder even when the default fails to parse.
// ---------------------------------------------------------------------------

func TestFG7IntValidationMessage(t *testing.T) {
	w := p03Window(t)
	var v fgIntMsg

	fgu := NewFormGenDialog([]interface{}{&v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	ent, ok := fgItem(t, fgu, "N").(*widget.Entry)
	if !ok {
		t.Fatal("int field did not produce an Entry")
	}
	err := ent.Validator("zz")
	if err == nil || !strings.Contains(err.Error(), "invalid int") {
		t.Errorf("int validator error = %v, want it to mention \"invalid int\" (not a duration)", err)
	}
}

func TestFG7FloatBadDefaultNoPlaceholder(t *testing.T) {
	w := p03Window(t)
	var v fgFloatDefault

	fgu := NewFormGenDialog([]interface{}{&v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	for _, tc := range []struct {
		desc string
		want string
	}{{"F64", ""}, {"F32", ""}} {
		ent, ok := fgItem(t, fgu, tc.desc).(*widget.Entry)
		if !ok {
			t.Fatalf("%s did not produce an Entry", tc.desc)
		}
		if ent.PlaceHolder != tc.want {
			t.Errorf("%s placeholder = %q, want %q — an unparseable default must not be shown as placeholder", tc.desc, ent.PlaceHolder, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// type coverage (backlog P1-5): round-trip every supported type through
// OverrideEntry (struct → entry) and OverrideField (entry → struct).
// ---------------------------------------------------------------------------

type fgKinds struct {
	Str  string        `formgen:"desc=[Str]"`
	PStr *string       `formgen:"desc=[PStr]"`
	I8   int8          `formgen:"desc=[I8];min=[-10];max=[10]"`
	I    int           `formgen:"desc=[I];min=[1];max=[100]"`
	PI   *int          `formgen:"desc=[PI]"`
	F64  float64       `formgen:"desc=[F64]"`
	PF64 *float64      `formgen:"desc=[PF64]"`
	TS   time.Time     `formgen:"desc=[TS]"`
	DUR  time.Duration `formgen:"desc=[DUR]"`
	LIST []string      `formgen:"desc=[LIST]"`
	SM   string        `formgen:"desc=[SM];size=[3]"`
	RQ   string        `formgen:"desc=[RQ];isrequired"`
	PW   string        `formgen:"desc=[PW];password"`
}

func fgEntryFor(t *testing.T, fgu *FormGenUtility, desc string) *widget.Entry {
	t.Helper()
	ent, ok := fgItem(t, fgu, desc).(*widget.Entry)
	if !ok {
		t.Fatalf("%s did not produce an Entry", desc)
	}
	return ent
}

// fgPickerFor returns the MiniDateTimePicker a time.Time field renders as
// (2026-12-27: time.Time rows are value-bound pickers, not text entries).
func fgPickerFor(t *testing.T, fgu *FormGenUtility, desc string) *MiniDateTimePicker {
	t.Helper()
	p, ok := fgItem(t, fgu, desc).(*MiniDateTimePicker)
	if !ok {
		t.Fatalf("%s did not produce a MiniDateTimePicker", desc)
	}
	return p
}

func TestFG12TypeRoundTrips(t *testing.T) {
	w := p03Window(t)
	v := &fgKinds{}

	fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	// struct → entries (time.Time syncs into its picker as a VALUE)
	pStr := "ptr"
	i := 7
	f := 1.5
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	v.Str = "plain"
	v.PStr = &pStr
	v.I8 = 5
	v.I = 42
	v.PI = &i
	v.F64 = -2.25
	v.PF64 = &f
	v.TS = ts
	v.DUR = 90 * time.Minute
	v.LIST = []string{"a", "b"}
	for _, name := range []string{"Str", "PStr", "I8", "I", "PI", "F64", "PF64", "DUR", "LIST"} {
		fgu.OverrideEntry(name)
	}
	fgu.OverrideEntry("TS")
	if got := fgPickerFor(t, fgu, "TS").Value(); !got.Equal(ts) {
		t.Errorf("TS picker value = %v, want %v", got, ts)
	}

	wantTexts := map[string]string{
		"Str": "plain", "PStr": "ptr", "I8": "5", "I": "42", "PI": "7",
		"F64": "-2.25", "PF64": "1.5", "DUR": "1h30m0s", "LIST": "a\nb\n",
	}
	for desc, want := range wantTexts {
		if got := fgEntryFor(t, fgu, desc).Text; got != want {
			t.Errorf("%s entry text = %q, want %q", desc, got, want)
		}
	}

	// entries → struct
	fgEntryFor(t, fgu, "Str").SetText("one")
	fgEntryFor(t, fgu, "PStr").SetText("two")
	fgEntryFor(t, fgu, "I8").SetText("-9")
	fgEntryFor(t, fgu, "I").SetText("99")
	fgEntryFor(t, fgu, "PI").SetText("8")
	fgEntryFor(t, fgu, "F64").SetText("0.5")
	fgEntryFor(t, fgu, "PF64").SetText("3.25")
	ts2 := time.Date(2026, 2, 3, 10, 0, 0, 0, time.UTC)
	fgPickerFor(t, fgu, "TS").SetValue(ts2) // value round-trip (was a text round-trip)
	fgEntryFor(t, fgu, "DUR").SetText("2d")
	fgEntryFor(t, fgu, "LIST").SetText("x\ny")
	for _, name := range []string{"Str", "PStr", "I8", "I", "PI", "F64", "PF64", "TS", "DUR", "LIST"} {
		fgu.OverrideField(name)
	}

	if v.Str != "one" || v.I8 != -9 || v.I != 99 || v.F64 != 0.5 {
		t.Errorf("scalar fields: Str=%q I8=%d I=%d F64=%v", v.Str, v.I8, v.I, v.F64)
	}
	if v.PStr == nil || *v.PStr != "two" {
		t.Errorf("PStr = %v, want ptr to \"two\"", v.PStr)
	}
	if v.PI == nil || *v.PI != 8 {
		t.Errorf("PI = %v, want ptr to 8", v.PI)
	}
	if v.PF64 == nil || *v.PF64 != 3.25 {
		t.Errorf("PF64 = %v, want ptr to 3.25", v.PF64)
	}
	if !v.TS.Equal(time.Date(2026, 2, 3, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("TS = %v, want 03-Feb-2026 10:00 UTC", v.TS)
	}
	if v.DUR != 48*time.Hour {
		t.Errorf("DUR = %v, want 48h", v.DUR)
	}
	if strings.Join(v.LIST, "|") != "x|y" {
		t.Errorf("LIST = %q, want [x y]", v.LIST)
	}
}

func TestFG12PointerAndEmptySemantics(t *testing.T) {
	w := p03Window(t)
	v := &fgKinds{}

	fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	// nil pointers / zero values sync to empty texts (zero time → empty picker)
	for _, name := range []string{"PStr", "PI", "PF64", "DUR"} {
		fgu.OverrideEntry(name)
	}
	for _, desc := range []string{"PStr", "PI", "PF64", "DUR"} {
		if got := fgEntryFor(t, fgu, desc).Text; got != "" {
			t.Errorf("%s empty-value entry text = %q, want \"\"", desc, got)
		}
	}
	fgu.OverrideEntry("TS")
	pTS := fgPickerFor(t, fgu, "TS")
	if !pTS.Value().IsZero() || pTS.calendar.Date != nil || pTS.timeEntry.Text != "" {
		t.Errorf("zero time field did not empty the picker: value=%v date=%v text=%q",
			pTS.Value(), pTS.calendar.Date, pTS.timeEntry.Text)
	}

	// cleared entries reset the pointer fields to nil
	pStr := "z"
	v.PStr = &pStr
	fgEntryFor(t, fgu, "PStr").SetText("")
	fgu.OverrideField("PStr")
	if v.PStr != nil {
		t.Errorf("PStr after clearing entry = %q, want nil", *v.PStr)
	}
}

func TestFG12ValidationBounds(t *testing.T) {
	w := p03Window(t)
	v := &fgKinds{}

	fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	if err := fgEntryFor(t, fgu, "I").Validator("0"); err == nil {
		t.Error("int below min accepted")
	}
	if err := fgEntryFor(t, fgu, "I").Validator("101"); err == nil {
		t.Error("int above max accepted")
	}
	if err := fgEntryFor(t, fgu, "I").Validator("50"); err != nil {
		t.Errorf("in-range int rejected: %v", err)
	}
	if err := fgEntryFor(t, fgu, "I8").Validator("200"); err == nil {
		t.Error("int8 above width-bound max accepted")
	}
	if err := fgEntryFor(t, fgu, "F64").Validator("abc"); err == nil {
		t.Error("non-numeric float accepted")
	}
	// time.Time picker: value-bound, no text validator — an invalid pick
	// leaves the committed value intact (the picker reports its own state
	// via Validate()). Sync the zero field first (construction prefilled the
	// picker with the implicit "now" default).
	fgu.OverrideEntry("TS")
	pTS := fgPickerFor(t, fgu, "TS")
	if err := pTS.Validate(); err != nil {
		t.Errorf("empty non-required picker rejected: %v", err)
	}
	pTS.timeEntry.SetText("25:99")
	pTS.timeEntry.OnSubmitted(pTS.timeEntry.Text) // garbage submit
	if !pTS.Value().IsZero() {
		t.Errorf("garbage submit changed the value: %v", pTS.Value())
	}
	fgu.OverrideField("TS")
	if !v.TS.IsZero() {
		t.Errorf("OverrideField wrote the unchanged-zero picker: TS=%v", v.TS)
	}
	if err := fgEntryFor(t, fgu, "DUR").Validator("7"); err == nil {
		t.Error("unit-less duration accepted")
	}

	// required: empty rejected, filled accepted
	if err := fgEntryFor(t, fgu, "RQ").Validator(""); err == nil {
		t.Error("empty required field accepted")
	}
	if err := fgEntryFor(t, fgu, "RQ").Validator("x"); err != nil {
		t.Errorf("filled required field rejected: %v", err)
	}

	// size: longer than the cap rejected; OverrideField leaves the field
	// untouched while invalid
	if err := fgEntryFor(t, fgu, "SM").Validator("abcd"); err == nil {
		t.Error("string above size accepted")
	}
	fgEntryFor(t, fgu, "SM").SetText("abcd")
	fgu.OverrideField("SM")
	if v.SM != "" {
		t.Errorf("OverrideField wrote an invalid entry: SM=%q, want unchanged", v.SM)
	}

	// password flag renders a concealed entry
	if !fgEntryFor(t, fgu, "PW").Password {
		t.Error("password tag did not produce a password Entry")
	}
}

// ---------------------------------------------------------------------------
// EnableEntry / DisableEntry (group members act on the whole group widget)
// ---------------------------------------------------------------------------

type fgEnDis struct {
	S  string `formgen:"desc=[S]"`
	RA bool   `formgen:"desc=[G];label=[a];radio"`
	RB bool   `formgen:"desc=[G];label=[b];radio"`
}

func TestFG13EnableDisableEntry(t *testing.T) {
	w := p03Window(t)
	v := &fgEnDis{}

	fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	ent := fgEntryFor(t, fgu, "S")
	fgu.DisableEntry("S")
	if !ent.Disabled() {
		t.Error("DisableEntry left the entry enabled")
	}
	fgu.EnableEntry("S")
	if ent.Disabled() {
		t.Error("EnableEntry left the entry disabled")
	}

	rg, ok := fgItem(t, fgu, "G").(*widget.RadioGroup)
	if !ok {
		t.Fatal("radio member did not produce a RadioGroup")
	}
	fgu.DisableEntry("RA")
	if !rg.Disabled() {
		t.Fatal("disabling one radio member must disable the shared group widget")
	}
	fgu.EnableEntry("RB")
	if rg.Disabled() {
		t.Error("enabling a member must re-enable the group")
	}
}

// ---------------------------------------------------------------------------
// FormGenKeepValueOption contract + first-show semantics
// ---------------------------------------------------------------------------

type fgKeep struct {
	Name string `formgen:"desc=[Name]"`
}

func TestFG14KeepOptions(t *testing.T) {
	t.Run("KeepStruct syncs every show", func(t *testing.T) {
		w := p03Window(t)
		v := &fgKeep{Name: "first"}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

		fgu.GetDialog(KeepStruct)
		if got := fgEntryFor(t, fgu, "Name").Text; got != "first" {
			t.Fatalf("after KeepStruct entry = %q, want \"first\"", got)
		}
		v.Name = "second"
		fgu.GetDialog(KeepStruct)
		if got := fgEntryFor(t, fgu, "Name").Text; got != "second" {
			t.Errorf("after second KeepStruct entry = %q, want \"second\"", got)
		}
	})

	t.Run("KeepEntry leaves entries", func(t *testing.T) {
		w := p03Window(t)
		v := &fgKeep{Name: "struct-val"}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

		fgu.GetDialog(KeepEntry)
		if got := fgEntryFor(t, fgu, "Name").Text; got != "" {
			t.Errorf("after KeepEntry entry = %q, want untouched \"\"", got)
		}
	})

	t.Run("KeepStructExceptOnFirstShow", func(t *testing.T) {
		w := p03Window(t)
		v := &fgKeep{Name: "preset"}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

		fgu.GetWidget(KeepStructExceptOnFirstShow)
		if got := fgEntryFor(t, fgu, "Name").Text; got != "" {
			t.Errorf("first show = %q, want the empty placeholder-only \"new item\" form", got)
		}
		v.Name = "later"
		fgu.GetWidget(KeepStructExceptOnFirstShow)
		if got := fgEntryFor(t, fgu, "Name").Text; got != "later" {
			t.Errorf("second show = %q, want \"later\"", got)
		}
	})

	t.Run("ResetStruct clears field and entry", func(t *testing.T) {
		w := p03Window(t)
		v := &fgKeep{Name: "value"}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
		fgu.GetDialog(KeepStruct)

		fgu.GetDialog(ResetStruct)
		if v.Name != "" || fgEntryFor(t, fgu, "Name").Text != "" {
			t.Errorf("after ResetStruct field=%q entry=%q, want both empty", v.Name, fgEntryFor(t, fgu, "Name").Text)
		}
	})
}

// ---------------------------------------------------------------------------
// presentation smoke tests (layout/visual truth is WASM-verified; here only
// "construct + show + focus" must be clean under the test driver)
// ---------------------------------------------------------------------------

func TestFG15ShowPresentations(t *testing.T) {
	w := p03Window(t)
	v := &fgKeep{Name: "n"}
	fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(300, 200))

	fgu.ShowScrollableDialog(KeepStruct)
	if len(w.Canvas().Overlays().List()) < 1 {
		t.Error("ShowScrollableDialog produced no overlay")
	}
	fgu.FocusOnFirstEntry()
	if w.Canvas().Focused() == nil {
		t.Error("FocusOnFirstEntry left the canvas without focus")
	}
	fgu.GetDialog(KeepEntry).Hide()
	fgu.scrollableDialog.Hide()

	fgu.ShowTabbedScrollableDialog(KeepStruct)
	if len(w.Canvas().Overlays().List()) < 1 {
		t.Error("ShowTabbedScrollableDialog produced no overlay")
	}
	fgu.tabbedScrollableDialog.Hide()
}

// ---------------------------------------------------------------------------
// P1-5 — FormGenTagParser
// ---------------------------------------------------------------------------

func TestFormGenTagParser(t *testing.T) {
	cases := []struct {
		name string
		tag  string
		want map[string]string
	}{
		{"empty", "", map[string]string{}},
		{"bracketed values", `desc=[Base URL];default=[http://example.com:8080]`,
			map[string]string{"desc": "Base URL", "default": "http://example.com:8080"}},
		{"boolean flags lowercased", `isrequired;Password;INCLUDE`,
			map[string]string{"isrequired": "true", "password": "true", "include": "true"}},
		{"value keeps inner equals", `default=[a=b];min=[5]`,
			map[string]string{"default": "a=b", "min": "5"}},
		{"unbracketed value", `size=10`, map[string]string{"size": "10"}},
		{"whitespace trimmed", `  desc = [ spaced ] ; default=[ 7 ]  `,
			map[string]string{"desc": " spaced ", "default": " 7 "}},
		{"empty parts skipped", `;flag1;;desc=[x];`,
			map[string]string{"flag1": "true", "desc": "x"}},
		{"options separator kept raw", `options=[A|||B|||C]`,
			map[string]string{"options": "A|||B|||C"}},
		{"empty brackets", `desc=[]`, map[string]string{"desc": ""}},
		{"later duplicate wins", `desc=[a];desc=[b]`, map[string]string{"desc": "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormGenTagParser(tc.tag)
			if len(got) != len(tc.want) {
				t.Fatalf("FormGenTagParser(%q) = %v, want %v", tc.tag, got, tc.want)
			}
			for k, wv := range tc.want {
				gv, ok := got[k]
				if !ok || gv != wv {
					t.Fatalf("FormGenTagParser(%q)[%q] = %q (present=%v), want %q", tc.tag, k, gv, ok, wv)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// P1-5 — ParseDurationExtended / formatDuration (stdlib-derived, extended
// units d/w/mo/y)
// ---------------------------------------------------------------------------

func TestParseDurationExtended(t *testing.T) {
	okCases := []struct {
		s    string
		want time.Duration
	}{
		{"300ms", 300 * time.Millisecond},
		{"1h30m", 90 * time.Minute},
		{"-1.5h", -90 * time.Minute},
		{"+3s", 3 * time.Second},
		{"0", 0},
		{"1.5s", 1500 * time.Millisecond},
		{".5s", 500 * time.Millisecond},
		{"1ns", time.Nanosecond},
		{"1us", time.Microsecond},
		{"1µs", time.Microsecond},
		{"1d", 24 * time.Hour},
		{"2w", 14 * 24 * time.Hour},
		{"1mo", 30 * 24 * time.Hour},
		{"1y", 365 * 24 * time.Hour},
		{"1d12h", 36 * time.Hour},
		{"0.5h", 30 * time.Minute},
	}
	for _, tc := range okCases {
		got, err := ParseDurationExtended(tc.s)
		if err != nil {
			t.Errorf("ParseDurationExtended(%q) error: %v", tc.s, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseDurationExtended(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}

	// Standard-library-compatible units must agree with time.ParseDuration.
	for _, s := range []string{"300ms", "1h30m", "-1.5h", "1ns", "1.5s"} {
		std, stdErr := time.ParseDuration(s)
		ext, extErr := ParseDurationExtended(s)
		if (stdErr == nil) != (extErr == nil) || std != ext {
			t.Errorf("ParseDurationExtended(%q) = (%v, %v), time.ParseDuration = (%v, %v)", s, ext, extErr, std, stdErr)
		}
	}

	errCases := []string{"", "abc", "1", "s", "1x", "-", ".s", "1h1", "1000000000000000d", "1..2s"}
	for _, s := range errCases {
		if _, err := ParseDurationExtended(s); err == nil {
			t.Errorf("ParseDurationExtended(%q) accepted an invalid duration", s)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "0s"},
		{500 * time.Nanosecond, "500ns"},
		{3 * time.Microsecond, "3µs"},
		{1500 * time.Nanosecond, "1.5µs"},
		{90 * time.Minute, "1h30m0s"},
		{25 * time.Hour, "1d1h0m0s"},
		{24 * 365 * time.Hour, "1y0d0h0m0s"},
		{-90 * time.Minute, "-1h30m0s"},
	}
	for _, tc := range cases {
		if got := formatDuration(tc.d); got != tc.want {
			t.Errorf("formatDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// harness self-check
// ---------------------------------------------------------------------------

func TestFGHarnessTypes(t *testing.T) {
	v := reflect.ValueOf(fgDropCB{}).Field(0)
	if v.Type() != reflect.TypeOf(fgLevel(0)) {
		t.Fatalf("harness drift: fgDropCB.L type = %v", v.Type())
	}
}

// ---------------------------------------------------------------------------
// time.Time → MiniDateTimePicker binding (2026-12-27 datetimepicker session)
// ---------------------------------------------------------------------------

type fgTimeCB struct {
	TS time.Time `formgen:"desc=[TS];min=[01-Jan-2026 00:00:00];max=[31-Dec-2026 23:59:59];isrequired;onchange=[OnTS]"`
	S  string    `formgen:"desc=[S]"`

	calls int
}

func (f *fgTimeCB) OnTS(v time.Time, err error) { f.calls++ }

func TestFG16TimePickerBinding(t *testing.T) {
	t.Run("programmatic syncs stay silent, user commit fires once", func(t *testing.T) {
		w := p03Window(t)
		v := &fgTimeCB{TS: dtAt(2026, 6, 1, 12, 0, 0)}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
		if v.calls != 0 {
			t.Fatalf("construction fired onchange %d time(s)", v.calls)
		}

		fgu.GetWidget(KeepStruct) // syncs the picker from the field
		fgu.OverrideEntry("TS")
		p := fgPickerFor(t, fgu, "TS")
		if v.calls != 0 {
			t.Fatalf("keep-values syncs fired onchange %d time(s), want 0", v.calls)
		}
		if !p.Value().Equal(v.TS) {
			t.Errorf("picker not synced: %v, want %v", p.Value(), v.TS)
		}

		p.timeEntry.SetText("10:11:12")
		p.timeEntry.OnSubmitted(p.timeEntry.Text) // user commit
		if v.calls != 1 {
			t.Fatalf("user commit fired onchange %d time(s), want exactly 1", v.calls)
		}
		got := p.Value()
		if got.Hour() != 10 || got.Minute() != 11 || got.Second() != 12 {
			t.Errorf("picker after user commit = %v", got)
		}
	})

	t.Run("min/max tags gate via picker validation, invalid leaves field untouched", func(t *testing.T) {
		w := p03Window(t)
		v := &fgTimeCB{TS: dtAt(2025, 1, 1, 0, 0, 0)} // below min
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
		form := fgu.GetWidget(KeepStruct)

		p := fgPickerFor(t, fgu, "TS")
		if err := p.Validate(); err == nil {
			t.Error("out-of-min picker validates clean")
		}
		if err := form.Validate(); err == nil {
			t.Error("form did not surface the picker's range error (submit must gate)")
		}

		fgu.OverrideField("TS")
		if v.TS.Year() != 2025 {
			t.Errorf("OverrideField wrote an invalid picker value: %v", v.TS)
		}

		p.SetValue(dtAt(2026, 5, 5, 8, 0, 0)) // programmatic fix (mirror)
		if err := form.Validate(); err != nil {
			t.Fatalf("in-range value still gating: %v", err)
		}
		fgu.OverrideField("TS")
		if !v.TS.Equal(dtAt(2026, 5, 5, 8, 0, 0)) {
			t.Errorf("TS = %v, want the in-range picker value", v.TS)
		}
	})

	t.Run("isrequired zero picker gates the form", func(t *testing.T) {
		w := p03Window(t)
		v := &fgTimeCB{}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
		form := fgu.GetWidget(KeepStruct) // syncs zero → empty picker

		p := fgPickerFor(t, fgu, "TS")
		if err := p.Validate(); err == nil {
			t.Error("required empty picker validates clean")
		}
		if err := form.Validate(); err == nil {
			t.Error("form did not surface the required-empty picker error")
		}
		p.SetValue(dtAt(2026, 7, 1, 0, 0, 0))
		if err := form.Validate(); err != nil {
			t.Errorf("after picking a value form still gates: %v", err)
		}
	})

	t.Run("FocusOnFirstEntry skips the picker row", func(t *testing.T) {
		w := p03Window(t)
		v := &fgTimeCB{}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
		fgu.GetWidget(KeepStruct)

		ent, ok := fgu.firstEntry.(*widget.Entry)
		if !ok {
			t.Fatalf("firstEntry is %T, want the string Entry (picker is not Focusable)", fgu.firstEntry)
		}
		if ent != fgEntryFor(t, fgu, "S") {
			t.Error("firstEntry did not land on the first plain field after the picker")
		}
	})

	t.Run("Disable/Entry act on the whole picker", func(t *testing.T) {
		w := p03Window(t)
		v := &fgTimeCB{}
		fgu := NewFormGenDialog([]interface{}{v}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
		p := fgPickerFor(t, fgu, "TS")

		fgu.DisableEntry("TS")
		if !p.Disabled() || !p.timeEntry.Disabled() || !p.calendar.Disabled() {
			t.Error("DisableEntry did not reach the picker composite")
		}
		fgu.EnableEntry("TS")
		if p.Disabled() || p.timeEntry.Disabled() {
			t.Error("EnableEntry did not re-enable the picker composite")
		}
	})
}

// ---------------------------------------------------------------------------
// FG17 — group label collision: two radio/check members sharing desc AND
// label overwrite the group's field/callback map slots while appending a
// SECOND duplicate-text option (fyne CheckGroup/RadioGroup match options by
// text — CheckGroup with strings.EqualFold, so "Fast"/"fast" collide too).
// Construction must WARN once, render ONE option, and keep last-wins binding.
// ---------------------------------------------------------------------------

func TestFG17RadioLabelCollisionSingleOption(t *testing.T) {
	w := p03Window(t)
	r := &fgRadioDup{}

	fgu := NewFormGenDialog([]interface{}{r}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	rg, ok := fgItem(t, fgu, "RGD").(*widget.RadioGroup)
	if !ok {
		t.Fatal("radio field did not produce a RadioGroup")
	}
	if len(rg.Options) != 1 {
		t.Fatalf("radio group options = %v, want ONE option — two members sharing desc+label must not append a duplicate-text option", rg.Options)
	}
	if descs := fgDescs(fgu); len(descs) != 1 {
		t.Fatalf("form items = %v, want the single shared group item", descs)
	}

	fgReset()
	rg.SetSelected("d")
	if fgCbCount != 1 || !fgCbB || fgCbA {
		t.Errorf("fanout fired %d callback(s) A=%v B=%v, want exactly 1 with only the last-registered member B=true (documented last-wins ownership)", fgCbCount, fgCbA, fgCbB)
	}

	fgu.OverrideField("A")
	if r.A || !r.B {
		t.Errorf("confirm: A=%v B=%v, want A=false B=true — the colliding first field never owns the binding, the last field wins", r.A, r.B)
	}
}

func TestFG17RadioLabelCollisionWarns(t *testing.T) {
	w := p03Window(t)
	buf := fgCaptureLogs(t)

	r := &fgRadioDup{}
	_ = NewFormGenDialog([]interface{}{r}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	if got := fgWarnMessages(buf, `"d"`); len(got) != 1 {
		t.Fatalf("duplicate radio label warned %d time(s), want exactly 1 construction WARN naming the label — %v", len(got), got)
	}

	buf.Clear()
	rc := &fgRadioCaseDup{}
	fgu := NewFormGenDialog([]interface{}{rc}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	if got := fgWarnMessages(buf, `"fast"`); len(got) != 1 {
		t.Fatalf("case-variant duplicate warned %d time(s), want exactly 1 — \"Fast\" and \"fast\" are ONE option at the widget level — %v", len(got), got)
	}
	rg, ok := fgItem(t, fgu, "RGC").(*widget.RadioGroup)
	if !ok {
		t.Fatal("radio field did not produce a RadioGroup")
	}
	if len(rg.Options) != 1 {
		t.Fatalf("case-variant options = %v, want one option", rg.Options)
	}
	fgReset()
	rg.SetSelected("Fast")
	if fgCbCount != 1 || !fgCbB || fgCbA {
		t.Errorf("case-variant fanout fired %d callback(s) A=%v B=%v, want exactly 1 with only last member B=true", fgCbCount, fgCbA, fgCbB)
	}
}

func TestFG17CheckLabelCollisionSingleOption(t *testing.T) {
	w := p03Window(t)
	c := &fgCheckCaseDup{}

	fgu := NewFormGenDialog([]interface{}{c}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	cg, ok := fgItem(t, fgu, "CGC").(*widget.CheckGroup)
	if !ok {
		t.Fatal("check field did not produce a CheckGroup")
	}
	// The case-variant is the visible class for CheckGroup: fyne's own
	// update() dedupes EXACT duplicate texts, but "Fast"/"fast" survive it
	// and render twice (and the widget matches options with EqualFold).
	if len(cg.Options) != 1 {
		t.Fatalf("check group options = %v, want ONE option — case-variant duplicate texts are one option at the widget level", cg.Options)
	}
	if descs := fgDescs(fgu); len(descs) != 1 {
		t.Fatalf("form items = %v, want the single shared group item", descs)
	}

	fgReset()
	cg.SetSelected([]string{"Fast"})
	if fgCbCount != 1 || !fgCbB || fgCbA {
		t.Errorf("fanout fired %d callback(s) X=%v Y=%v, want exactly 1 with only the last-registered member Y=true (documented last-wins ownership)", fgCbCount, fgCbA, fgCbB)
	}

	fgu.OverrideField("X")
	if c.X || !c.Y {
		t.Errorf("confirm: X=%v Y=%v, want X=false Y=true — the colliding first field never owns the binding, the last field wins", c.X, c.Y)
	}
}

func TestFG17CheckLabelCollisionWarns(t *testing.T) {
	w := p03Window(t)
	buf := fgCaptureLogs(t)

	c := &fgCheckDup{}
	_ = NewFormGenDialog([]interface{}{c}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	if got := fgWarnMessages(buf, `"d"`); len(got) != 1 {
		t.Fatalf("duplicate check label warned %d time(s), want exactly 1 construction WARN naming the label — %v", len(got), got)
	}

	buf.Clear()
	cc := &fgCheckCaseDup{}
	fgu := NewFormGenDialog([]interface{}{cc}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	if got := fgWarnMessages(buf, `"fast"`); len(got) != 1 {
		t.Fatalf("case-variant duplicate warned %d time(s), want exactly 1 — the fyne CheckGroup itself matches options with strings.EqualFold — %v", len(got), got)
	}
	cg, ok := fgItem(t, fgu, "CGC").(*widget.CheckGroup)
	if !ok {
		t.Fatal("check field did not produce a CheckGroup")
	}
	if len(cg.Options) != 1 {
		t.Fatalf("case-variant options = %v, want one option", cg.Options)
	}
	fgReset()
	cg.SetSelected([]string{"Fast"})
	if fgCbCount != 1 || !fgCbB || fgCbA {
		t.Errorf("case-variant fanout fired %d callback(s) X=%v Y=%v, want exactly 1 with only last member Y=true", fgCbCount, fgCbA, fgCbB)
	}
}

func TestFG17DropdownDuplicateOptionWarns(t *testing.T) {
	w := p03Window(t)
	buf := fgCaptureLogs(t)

	d := &fgDropDupOpt{}
	fgu := NewFormGenDialog([]interface{}{d}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	if got := fgWarnMessages(buf, `"A"`); len(got) != 1 {
		t.Fatalf("duplicate dropdown option warned %d time(s), want exactly 1 construction WARN naming the text — %v", len(got), got)
	}
	sel, ok := fgItem(t, fgu, "DD").(*widget.Select)
	if !ok {
		t.Fatal("dropdown field did not produce a Select")
	}
	if strings.Join(sel.Options, ",") != "A,B,A" {
		t.Errorf("dropdown options = %v, want unchanged (WARN only, no behavior change)", sel.Options)
	}
}

// ---------------------------------------------------------------------------
// benchmarks — form generation is construction-time work; price the
// multi-struct path (FG1) and the keep-values re-application loop.
// ---------------------------------------------------------------------------

func BenchmarkFormGenTagParser(b *testing.B) {
	tag := `desc=[Base URL];default=[http://example.com:8080];min=[1];max=[65535];isrequired;options=[A|||B|||C]`
	b.ReportAllocs()
	for b.Loop() {
		_ = FormGenTagParser(tag)
	}
}

func BenchmarkFormGenBuildSingleStruct(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	w := test.NewWindow(nil)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		var v fgEcho
		var d fgDrop
		var r fgRadio2
		_ = NewFormGenDialog([]interface{}{&v, &d, &r}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	}
}

func BenchmarkFormGenApplyKeep(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	w := test.NewWindow(nil)
	var v fgEcho
	var d fgDrop
	var r fgRadio2
	fgu := NewFormGenDialog([]interface{}{&v, &d, &r}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		fgu.GetWidget(KeepStruct)
	}
}
