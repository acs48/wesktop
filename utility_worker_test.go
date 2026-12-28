// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// Contract suite for FormGenWorker (utility_worker.go): the wrapped
// UI→job→UI round trip. The async hops (inbox signal, worker loop) are
// real goroutines under the test driver — tests observe outcomes with
// bounded waits; the fyne.Do execution thread is the test-driver inline
// class (AGENTS §dataconnector), so callbacks must be race-safe in tests.

var _ dataconnector.DataPublisher = (*FormGenWorker[fgSingle, string])(nil)

func fwWaitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 2000; i++ {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

type fwCapture struct {
	mu   sync.Mutex
	vals []string
}

func (c *fwCapture) add(s string) {
	c.mu.Lock()
	c.vals = append(c.vals, s)
	c.mu.Unlock()
}

func (c *fwCapture) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.vals)
}

func (c *fwCapture) snapshot() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.vals...)
}

func fwEntry(t *testing.T, fgu *FormGenUtility) *widget.Entry {
	t.Helper()
	return fgItem(t, fgu, "S").(*widget.Entry)
}

func fwConfirm(fgu *FormGenUtility) {
	fgu.GetWidget(KeepEntry).OnSubmit()
}

func TestFWRoundTripStopResume(t *testing.T) {
	w := p03Window(t)
	s := &fgSingle{}
	fgu := NewFormGenDialog([]interface{}{s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	var cap fwCapture
	worker := NewFormGenWorker[fgSingle, string](fgu,
		func(in fgSingle, _ context.Context) string { return "<" + in.S + ">" },
		func(r string) { cap.add(r) })

	worker.Start()
	if !worker.Running() {
		t.Fatal("Running false after Start")
	}
	if _, ok := worker.Latest(); ok {
		t.Error("Latest before the first job must report false")
	}

	ent := fwEntry(t, fgu)
	ent.SetText("base")
	fwConfirm(fgu)
	fwWaitUntil(t, "first result", func() bool { return cap.count() >= 1 })
	if latest, ok := worker.Latest(); !ok || latest != "<base>" {
		t.Fatalf("latest=%q ok=%v, want \"<base>\" true", latest, ok)
	}

	ent.SetText("two")
	fwConfirm(fgu)
	fwWaitUntil(t, "second result", func() bool {
		l, ok := worker.Latest()
		return ok && l == "<two>"
	})

	// Stop: callbacks stop, Latest survives, loop detaches.
	worker.Stop()
	if worker.Running() {
		t.Error("Running true after Stop")
	}
	n := cap.count()
	ent.SetText("ghost")
	fwConfirm(fgu)
	time.Sleep(30 * time.Millisecond)
	if cap.count() != n {
		t.Errorf("onResult fired %d more time(s) after Stop — silence expected", cap.count()-n)
	}
	if latest, _ := worker.Latest(); latest != "<two>" {
		t.Errorf("Latest after Stop = %q, want the last committed \"<two>\"", latest)
	}

	// Resume: Start re-wires and the loop is live again.
	worker.Start()
	ent.SetText("four")
	fwConfirm(fgu)
	fwWaitUntil(t, "resumed result", func() bool {
		l, ok := worker.Latest()
		return ok && l == "<four>"
	})
	if cap.count() <= n {
		t.Errorf("no callback after resume (count=%d, stopped at %d)", cap.count(), n)
	}
	worker.Stop()
}

func TestFWTypeMismatchStartPanics(t *testing.T) {
	w := p03Window(t)
	var a fgTabA
	fgu := NewFormGenDialog([]interface{}{&a}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	worker := NewFormGenWorker[fgSingle, string](fgu, func(fgSingle, context.Context) string { return "" }, nil)

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		worker.Start()
	}()
	if recovered == nil {
		t.Fatal("Start with an unbound In type must guard-panic")
	}
	if !strings.Contains(fmt.Sprint(recovered), "binds no *wesktop.fgSingle entry") {
		t.Errorf("panic message = %v, want it to name the unbound type", recovered)
	}
	if worker.Running() {
		t.Error("failed Start must leave the bridge not-running")
	}
}

func TestFWNonStructInStartPanics(t *testing.T) {
	w := p03Window(t)
	n := 1 // an *int entry: FormGen SKIPS it at construction (no copy plan/slot)
	fgu := NewFormGenDialog([]interface{}{&n}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	worker := NewFormGenWorker[int, string](fgu, func(int, context.Context) string { return "" }, nil)

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		worker.Start()
	}()
	if recovered == nil {
		t.Fatal("Start with a non-struct In whose pointer is bound-but-skipped must guard-panic (no silent zombie worker)")
	}
	if worker.Running() {
		t.Error("failed Start must leave the bridge not-running")
	}
}

func TestFWNilGuards(t *testing.T) {
	job := func(fgSingle, context.Context) string { return "" }
	for name, f := range map[string]func(){
		"nil-fgu":  func() { NewFormGenWorker[fgSingle, string](nil, job, nil) },
		"nil-job":  func() { NewFormGenWorker[fgSingle, string](&FormGenUtility{}, nil, nil) },
		"bad-fgu2": func() { NewFormGenWorker[fgSingle, string](nil, nil, nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: constructor must guard-panic", name)
				}
			}()
			f()
		}()
	}
}

func TestFWPanicCycleDroppedWorkerAlive(t *testing.T) {
	w := p03Window(t)
	s := &fgSingle{}
	fgu := NewFormGenDialog([]interface{}{s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	var cap fwCapture
	worker := NewFormGenWorker[fgSingle, string](fgu,
		func(in fgSingle, _ context.Context) string {
			if in.S == "boom" {
				panic("job exploded")
			}
			return "!" + in.S
		}, func(r string) { cap.add(r) })
	worker.Start()

	ent := fwEntry(t, fgu)
	ent.SetText("boom")
	fwConfirm(fgu)
	time.Sleep(40 * time.Millisecond)
	if cap.count() != 0 {
		t.Errorf("panicked cycle delivered %d result(s), want 0", cap.count())
	}
	if _, ok := worker.Latest(); ok {
		t.Error("Latest must stay unset when the only cycle panicked")
	}

	ent.SetText("ok")
	fwConfirm(fgu)
	fwWaitUntil(t, "post-panic result", func() bool {
		l, ok := worker.Latest()
		return ok && l == "!ok"
	})
	worker.Stop()
}

func TestFWBurstLatestWins(t *testing.T) {
	w := p03Window(t)
	s := &fgSingle{}
	fgu := NewFormGenDialog([]interface{}{s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))
	var cap fwCapture
	worker := NewFormGenWorker[fgSingle, string](fgu,
		func(in fgSingle, _ context.Context) string { time.Sleep(3 * time.Millisecond); return in.S },
		func(r string) { cap.add(r) })
	worker.Start()

	ent := fwEntry(t, fgu)
	for i := 0; i < 15; i++ {
		ent.SetText(strconv.Itoa(i))
		fwConfirm(fgu)
	}
	ent.SetText("final")
	fwConfirm(fgu)

	fwWaitUntil(t, "final coalesced result", func() bool {
		l, ok := worker.Latest()
		return ok && l == "final"
	})
	if cap.count() > 15 {
		t.Errorf("preemption/coalescing failed: %d commits for 16 confirms with a slow job", cap.count())
	}
	worker.Stop()
}

func TestFWOwnListenerInsteadOfOnResult(t *testing.T) {
	w := p03Window(t)
	s := &fgSingle{}
	fgu := NewFormGenDialog([]interface{}{s}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	worker := NewFormGenWorker[fgSingle, string](fgu, func(in fgSingle, _ context.Context) string { return "R:" + in.S }, nil)

	var hits atomic.Int64
	var last atomic.Pointer[string]
	recv := NewUIReceiver(func() {
		if v, ok := worker.Latest(); ok {
			hits.Add(1)
			last.Store(&v)
		}
	})
	worker.AddListener(recv)
	worker.Start()

	ent := fwEntry(t, fgu)
	ent.SetText("me")
	fwConfirm(fgu)
	fwWaitUntil(t, "own-listener delivery", func() bool { return hits.Load() >= 1 })
	if p := last.Load(); p == nil || *p != "R:me" {
		t.Errorf("own listener saw %v, want \"R:me\"", p)
	}
	worker.Stop()
}

func TestFWTwoWorkersShareOneForm(t *testing.T) {
	w := p03Window(t)
	var a fgSingle
	var b fgTabA
	fgu := NewFormGenDialog([]interface{}{&a, &b}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	var capA fwCapture
	wa := NewFormGenWorker[fgSingle, string](fgu, func(in fgSingle, _ context.Context) string { return "A:" + in.S }, func(r string) { capA.add(r) })
	var capB fwCapture
	wb := NewFormGenWorker[fgTabA, string](fgu, func(in fgTabA, _ context.Context) string { return "B:" + in.A2 }, func(r string) { capB.add(r) })
	wa.Start()
	wb.Start()

	entA := fgItem(t, fgu, "S").(*widget.Entry)
	entB := fgItem(t, fgu, "A2").(*widget.Entry)
	entA.SetText("x")
	entB.SetText("y")
	fwConfirm(fgu)

	fwWaitUntil(t, "worker A result", func() bool { return capA.count() >= 1 })
	fwWaitUntil(t, "worker B result", func() bool { return capB.count() >= 1 })
	if la, _ := wa.Latest(); la != "A:x" {
		t.Errorf("A latest=%q, want \"A:x\"", la)
	}
	if lb, _ := wb.Latest(); lb != "B:y" {
		t.Errorf("B latest=%q, want \"B:y\"", lb)
	}
	wa.Stop()
	wb.Stop()
}

// fgWk drives the preemption pin: S is the result marker, Ms the fake work.
type fgWk struct {
	S  string `formgen:"desc=[S]"`
	Ms int    `formgen:"desc=[Ms]"`
}

func TestFWPreemptRestartsWithLatest(t *testing.T) {
	w := p03Window(t)
	wk := &fgWk{}
	fgu := NewFormGenDialog([]interface{}{wk}, "t", "ok", "no", nil, w, fyne.NewSize(10, 10))

	aborted := make(chan string, 8)
	var cap fwCapture
	worker := NewFormGenWorker[fgWk, string](fgu,
		func(in fgWk, ctx context.Context) string {
			tmr := time.NewTimer(time.Duration(in.Ms) * time.Millisecond)
			defer tmr.Stop()
			select {
			case <-tmr.C:
				return in.S
			case <-ctx.Done():
				aborted <- in.S // cooperative early exit — the pin sees the cancel delivered
				return "ABORT"
			}
		}, func(r string) { cap.add(r) })
	worker.Start()

	entS := fgItem(t, fgu, "S").(*widget.Entry)
	entMs := fgItem(t, fgu, "Ms").(*widget.Entry)
	submit := func(s string, ms int) {
		entS.SetText(s)
		entMs.SetText(strconv.Itoa(ms))
		fgu.GetWidget(KeepEntry).OnSubmit()
	}

	submit("A", 600) // slow job starts
	time.Sleep(30 * time.Millisecond)
	submit("B", 20) // must PREEMPT: cancel A, restart with B

	start := time.Now()
	fwWaitUntil(t, "preempted B result", func() bool {
		l, ok := worker.Latest()
		return ok && l == "B"
	})
	if el := time.Since(start); el > 400*time.Millisecond {
		t.Errorf("B committed after %v — the 600ms job A was not preempted", el)
	}

	select {
	case s := <-aborted:
		if s != "A" {
			t.Errorf("aborted job marker = %q, want \"A\" (ctx cancel must reach the job)", s)
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("job A never observed ctx cancellation")
	}

	time.Sleep(400 * time.Millisecond) // past A's original 600ms finish
	if l, _ := worker.Latest(); l != "B" {
		t.Errorf("Latest after A would have finished = %q, want \"B\" (a replaced job must never commit)", l)
	}
	for _, v := range cap.snapshot() {
		if v == "A" || v == "ABORT" {
			t.Errorf("onResult saw replaced job output %q, want only \"B\"", v)
		}
	}
	worker.Stop()
}
