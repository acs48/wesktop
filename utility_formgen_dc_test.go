// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop/dataconnector"
)

// Regression/semantics suite for the 2026-12-28 DataConnector mode
// (FormGenUtility §DataConnector mode): publish-on-confirm + internally
// synchronized tagged-field snapshots pulled with GetData/CopyOut/
// FormGenCopyOf. Includes the first genuine cross-goroutine -race test in
// the FormGen family.

// ---------------------------------------------------------------------------
// harness
// ---------------------------------------------------------------------------

type fgDcMix struct {
	Tagged   string `formgen:"desc=[Tagged]"`
	Untagged int
	hidden   bool
}

// fgDcListener counts publishes (NewDataReader runs on the caller of
// NewDataAvaliable — synchronous in tests).
type fgDcListener struct {
	dataconnector.DataListenerBase
	n  int
	fn func()
}

func (l *fgDcListener) NewDataReader() bool {
	l.n++
	if l.fn != nil {
		l.fn()
	}
	return true
}

// fgDcSig signals a worker goroutine on a buffered channel (coalescing, the
// supported listener shape) and records the last value it pulled.
type fgDcSig struct {
	dataconnector.DataListenerBase
	ch       chan struct{}
	lastPull atomic.Pointer[string]
}

func (l *fgDcSig) NewDataReader() bool {
	select {
	case l.ch <- struct{}{}:
	default:
	}
	return true
}

// fgDcConfirm drives the real submit path (runFieldSetters + notifySubmit)
// through the embeddable form's buttons.
func fgDcConfirm(fgu *FormGenUtility) {
	fgu.GetWidget(KeepEntry).OnSubmit()
}

func fgDcDismiss(fgu *FormGenUtility) {
	fgu.GetWidget(KeepEntry).OnCancel()
}

// ---------------------------------------------------------------------------
// gating: off by default, idempotent enable
// ---------------------------------------------------------------------------

func TestFGDOffByDefault(t *testing.T) {
	w := p03Window(t)
	var s fgSingle
	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	if _, ok := fgu.GetData(0); ok {
		t.Error("GetData must fail while DataConnector mode is off")
	}
	if _, ok := FormGenCopyOf[fgSingle](fgu); ok {
		t.Error("FormGenCopyOf must fail while DataConnector mode is off")
	}
	var d fgSingle
	if fgu.CopyOut(0, &d) {
		t.Error("CopyOut must fail while DataConnector mode is off")
	}
}

func TestFGDIdempotentEnable(t *testing.T) {
	buf := fgCaptureLogs(t)
	w := p03Window(t)
	var s fgSingle
	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()
	fgu.EnableDataConnector()

	enabled, noop := 0, 0
	for _, e := range buf.GetEntries() {
		if e.Source != "formgen" {
			continue
		}
		if strings.Contains(e.Message, "DataConnector mode enabled") {
			enabled++
		}
		if strings.Contains(e.Message, "already enabled") {
			noop++
		}
	}
	if enabled != 1 || noop != 1 {
		t.Errorf("enable logs: enabled=%d already=%d, want 1/1", enabled, noop)
	}
}

// ---------------------------------------------------------------------------
// submit protocol: publish + snapshot on CONFIRM only, user OnSubmit kept
// ---------------------------------------------------------------------------

func TestFGDPublishOnConfirmNotDismiss(t *testing.T) {
	w := p03Window(t)
	var s fgSingle
	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()
	l := &fgDcListener{}
	fgu.AddListener(l)

	fgDcConfirm(fgu)
	if l.n != 1 {
		t.Errorf("publishes after confirm = %d, want 1", l.n)
	}
	fgDcDismiss(fgu)
	if l.n != 1 {
		t.Errorf("publishes after dismiss = %d, want still 1 — dismiss must publish nothing", l.n)
	}
}

func TestFGDUserOnSubmitCoexistsAndSeesFreshSnapshot(t *testing.T) {
	w := p03Window(t)
	var s fgSingle
	var fgu *FormGenUtility
	userCalls := 0
	sawFresh := false
	fgu = NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", func(bool) {
		userCalls++
		// Pin the ordering: the snapshot is refreshed BEFORE the user handler.
		if v, ok := fgu.GetData(0); ok && v.(fgSingle).S == "fresh" {
			sawFresh = true
		}
	}, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()

	s.S = "fresh"
	fgu.OverrideEntry("S") // entry := "fresh"
	fgDcConfirm(fgu)
	if userCalls != 1 || !sawFresh {
		t.Errorf("user OnSubmit: calls=%d sawFresh=%v, want 1/true — the snapshot must land before the handler, and re-assignment must never disable it", userCalls, sawFresh)
	}

	// FG8 trap pin: replacing OnSubmit AFTER Enable keeps the user path alive
	// AND keeps snapshots refreshing (the overwrite design would have broken
	// exactly here).
	fgu.OnSubmit = func(bool) { userCalls++ }
	fgu.OverrideEntry("S")
	fgDcConfirm(fgu)
	v, ok := fgu.GetData(0)
	if userCalls != 2 || !ok || v.(fgSingle).S != "fresh" {
		t.Errorf("after OnSubmit swap: calls=%d snapshotOk=%v — both must keep working", userCalls, ok)
	}
}

// ---------------------------------------------------------------------------
// snapshot semantics
// ---------------------------------------------------------------------------

func TestFGDSnapshotIsConfirmFrozen(t *testing.T) {
	w := p03Window(t)
	var s fgSingle
	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()

	// Confirmed once:
	ent := fgItem(t, fgu, "S").(*widget.Entry)
	ent.SetText("one")
	fgDcConfirm(fgu)
	v1, ok := fgu.GetData(0)
	if !ok || v1.(fgSingle).S != "one" {
		t.Fatalf("after first confirm: %v ok=%v, want S=\"one\"", v1, ok)
	}

	// Later edit WITHOUT a confirm must NOT touch the snapshot:
	ent.SetText("two")
	v2, _ := fgu.GetData(0)
	if v2.(fgSingle).S != "one" {
		t.Errorf("unconfirmed edit leaked into the snapshot: S=%q, want \"one\"", v2.(fgSingle).S)
	}

	// The OLD pull stays valid across the next confirm too:
	fgDcConfirm(fgu)
	if v1.(fgSingle).S != "one" {
		t.Errorf("previously returned copy mutated by a later submit: S=%q, want \"one\"", v1.(fgSingle).S)
	}
	v3, _ := fgu.GetData(0)
	if v3.(fgSingle).S != "two" {
		t.Errorf("after second confirm: S=%q, want \"two\"", v3.(fgSingle).S)
	}
}

func TestFGDOnlyTaggedFieldsCopied(t *testing.T) {
	w := p03Window(t)
	s := &fgDcMix{Tagged: "live", Untagged: 7, hidden: true}
	fgu := NewFormGenDialog([]interface{}{s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()

	fgu.OverrideEntry("Tagged") // entry := live struct value
	fgDcConfirm(fgu)

	v, ok := fgu.GetData(0)
	if !ok {
		t.Fatal("no snapshot after confirm")
	}
	c := v.(fgDcMix)
	if c.Tagged != "live" {
		t.Errorf("Tagged=%q, want \"live\"", c.Tagged)
	}
	if c.Untagged != 0 || c.hidden {
		t.Errorf("untagged/unexported leaked into the copy (Untagged=%d hidden=%v), want zero — documented contract", c.Untagged, c.hidden)
	}
}

func TestFGDShadowedFieldsBothCopied(t *testing.T) {
	w := p03Window(t)
	child := &fgShadowChild{}
	child.FgShadowBase.Name = "base-name" // qualified on purpose: child.Name shadows it
	child.ID = 5
	child.Name = "child-name"
	fgu := NewFormGenDialog([]interface{}{child}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()

	fgu.OverrideEntry("Name") // bound (surviving) field: the child's Name
	fgu.OverrideEntry("ID")
	fgDcConfirm(fgu)

	v, ok := fgu.GetData(0)
	if !ok {
		t.Fatal("no snapshot after confirm")
	}
	c := v.(fgShadowChild)
	if c.Name != "child-name" || c.FgShadowBase.Name != "base-name" || c.ID != 5 {
		t.Errorf("copy = %+v (base.Name=%q), want both shadowed memory slots copied", c, c.FgShadowBase.Name)
	}
}

func TestFGDSkippedSlotsPreSubmitFalse(t *testing.T) {
	w := p03Window(t)
	var s fgSingle
	fgu := NewFormGenDialog([]interface{}{&s, nil, fgVal{}}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()

	// Pre-confirm: nothing fetchable anywhere.
	if _, ok := fgu.GetData(0); ok {
		t.Error("GetData before the first confirmed submit must fail")
	}
	fgDcConfirm(fgu)

	if _, ok := fgu.GetData(0); !ok {
		t.Error("valid slot 0 must fetch after confirm")
	}
	for _, i := range []int{1, 2, -1, 99} {
		if _, ok := fgu.GetData(i); ok {
			t.Errorf("GetData(%d) must fail (skipped entry / out of range)", i)
		}
	}
}

func TestFGDMultiStructIndicesAndTypeResolution(t *testing.T) {
	w := p03Window(t)
	var a fgTabA
	var b fgTabB
	fgu := NewFormGenDialog([]interface{}{&a, &b}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()

	for desc, val := range map[string]string{"A2": "a2", "B1": "b1", "B2": "b2"} {
		fgItem(t, fgu, desc).(*widget.Entry).SetText(val)
	}
	fgDcConfirm(fgu)

	v0, ok0 := fgu.GetData(0)
	v1, ok1 := fgu.GetData(1)
	if !ok0 || !ok1 {
		t.Fatalf("slots must fetch: ok0=%v ok1=%v", ok0, ok1)
	}
	if a2 := v0.(fgTabA).A2; a2 != "a2" {
		t.Errorf("slot0.A2=%q, want \"a2\"", a2)
	}
	if b1 := v1.(fgTabB).B1; b1 != "b1" {
		t.Errorf("slot1.B1=%q, want \"b1\"", b1)
	}

	var bb fgTabB
	if !fgu.CopyOut(1, &bb) || bb.B2 != "b2" {
		t.Errorf("CopyOut(1) failed or wrong data: %+v", bb)
	}
	var wrong fgTabA
	if fgu.CopyOut(1, &wrong) {
		t.Error("CopyOut with a mismatched dest type must fail")
	}
	if fgu.CopyOut(0, nil) {
		t.Error("CopyOut(nil) must fail")
	}
	got, ok := FormGenCopyOf[fgTabB](fgu)
	if !ok || got.B1 != "b1" {
		t.Errorf("FormGenCopyOf[fgTabB] = %+v ok=%v, want slot1 by type", got, ok)
	}
	if _, ok := FormGenCopyOf[fgDcMix](fgu); ok {
		t.Error("FormGenCopyOf for an unbound type must fail")
	}
}

func TestFGDWarnOnce(t *testing.T) {
	buf := fgCaptureLogs(t)
	w := p03Window(t)
	var s fgSingle
	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	for range 4 {
		fgu.GetData(0)
	}
	fgu.EnableDataConnector()
	for range 4 {
		fgu.GetData(0)
	}

	off, none := 0, 0
	for _, e := range buf.GetEntries() {
		if e.Level != logutil.LevelWarn || e.Source != "formgen" {
			continue
		}
		if strings.Contains(e.Message, "is not enabled") {
			off++
		}
		if strings.Contains(e.Message, "no snapshot at index") {
			none++
		}
	}
	if off != 1 || none != 1 {
		t.Errorf("warn-once classes: not-enabled=%d no-snapshot=%d, want 1/1", off, none)
	}
}

// ---------------------------------------------------------------------------
// the genuine concurrency proof (runs under -race)
// ---------------------------------------------------------------------------

func TestFGDWorkerConcurrentPullRace(t *testing.T) {
	w := p03Window(t)
	var s fgSingle
	fgu := NewFormGenDialog([]interface{}{&s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()

	ch := make(chan struct{}, 1)
	sig := &fgDcSig{ch: ch}
	fgu.AddListener(sig)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range ch {
			if v, ok := fgu.GetData(0); ok {
				str := v.(fgSingle).S
				sig.lastPull.Store(&str)
			}
			if _, ok := FormGenCopyOf[fgSingle](fgu); !ok {
				t.Errorf("worker pull failed while confirmed data exists")
				return
			}
		}
	}()

	ent := fgItem(t, fgu, "S").(*widget.Entry)
	for i := 0; i < 300; i++ {
		ent.SetText(strconv.Itoa(i))
		fgDcConfirm(fgu)
	}

	// Keep confirming until the worker's pull of the final value lands (the
	// coalesced signal always guarantees one more wake-up per drop window,
	// and every pull reads the latest snapshot).
	want := "final"
	for {
		ent.SetText(want)
		fgDcConfirm(fgu)
		if p := sig.lastPull.Load(); p != nil && *p == want {
			break
		}
	}
	close(ch)
	<-done

	v, _ := fgu.GetData(0)
	if v.(fgSingle).S != want {
		t.Errorf("final snapshot S=%q, want %q", v.(fgSingle).S, want)
	}
}

// ---------------------------------------------------------------------------
// cost of the mode
// ---------------------------------------------------------------------------

func BenchmarkFGDSnapshotCopies(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	w := test.NewWindow(nil)
	var e fgEcho
	var d fgDrop
	var r fgRadio2
	fgu := NewFormGenDialog([]interface{}{&e, &d, &r}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	fgu.EnableDataConnector()
	b.ReportAllocs()
	for b.Loop() {
		fgu.snapshotCopies()
	}
}
