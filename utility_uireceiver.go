// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"

	"github.com/acs48/wesktop/dataconnector"
)

// UIReceiverBase is the embeddable receiver template for the worker→UI
// direction: it turns a dataconnector publish (or any raw cross-goroutine
// event) into coalesced, goroutine-safe work on the UI goroutine, so user
// code never reasons about fyne.Do or about which thread a notification
// arrived on.
//
// Usage — trivial receiver (implements nothing):
//
//	type statusSink struct{ wesktop.UIReceiverBase }
//
//	sink := &statusSink{}
//	sink.OnData = func() { label.SetText(worker.Result()) } // UI thread only
//	worker.AddListener(sink)                                 // *UIReceiverBase satisfies dataconnector.DataListener
//
// Usage — custom receiver (one line, everything else yours):
//
//	func (v *telemetryView) NewDataReader() bool { return v.Schedule(v.refresh) }
//
// What Schedule guarantees, called from ANY goroutine:
//   - the liveness answer is returned synchronously on the publishing
//     goroutine (the dataconnector sweep contract — never inside a closure),
//     so a StopListening()'d receiver is reaped on that pass;
//   - the work runs on the UI goroutine via fyne.Do regardless of the
//     publisher's thread (fyne.Do — never DoAndWait, per the P0-6 rule);
//   - a burst coalesces to ONE pass running the LATEST scheduled fn — the
//     proven pending-flag shape (Swap before Do, clear at the closure TOP):
//     it is a refresh SIGNAL (latest state wins), not an event queue, so a
//     burst of N publishes runs the newest closure and drops stale ones;
//     no scheduled closure is ever stranded (the flag-reset orders before
//     the work-grab, so a coalesced Schedule is always grabbed by the live
//     pass);
//   - work queued before a StopListening is inert (re-checked inside).
//
// Two contracts the receiver does NOT cover (by design):
//   - OnData/Schedule'd work may touch Fyne objects and pull data, but the
//     EMITTER must synchronize its own results: fyne.Do orders Fyne access,
//     NOT the worker's data. Either guard the results with the worker's own
//     mutex or publish by swapping an immutable snapshot (atomic.Pointer,
//     latest-wins) and pull that — the recommended pairing with coalescing.
//   - One receiver instance per publisher keeps emitter identity and
//     StopListening granularity intact — do not share one receiver across
//     several workers.
//
// It deliberately lives in the root package: dataconnector is Fyne-free by
// contract, this type is Fyne-aware by purpose.
type UIReceiverBase struct {
	dataconnector.DataListenerBase

	// OnData is the UI-goroutine callback used by the base-provided
	// NewDataReader. nil keeps the subscription alive but does nothing —
	// set it before registering (or override NewDataReader and use
	// Schedule directly).
	OnData func()

	pending atomic.Bool
	work    atomic.Pointer[func()]
}

// NewUIReceiver returns a ready *UIReceiverBase wired to onData — the
// anonymous-sink form (register it straight onto a publisher).
func NewUIReceiver(onData func()) *UIReceiverBase {
	r := &UIReceiverBase{}
	r.OnData = onData
	return r
}

// NewDataReader implements dataconnector.DataListener for the base: it
// schedules OnData through Schedule, so the trivial receiver writes no
// threading code at all. The publish pass only ever sees the synchronous
// liveness answer — user code never runs on the publisher's goroutine.
// Embedded types may shadow this method (the outer definition wins) and
// call Schedule themselves.
func (r *UIReceiverBase) NewDataReader() bool {
	return r.Schedule(r.OnData)
}

// Schedule queues fn on the UI goroutine from any goroutine and reports
// liveness (false = receiver stopped, publisher should sweep it). A nil fn
// is a pure liveness check: true with nothing queued. Concurrent calls are
// safe; coalescing keeps only the most recent fn while a pass is pending.
// Execution runs at the next UI queue drain (fyne.Do semantics) — it may
// even be deferred one frame when the caller is already the UI goroutine,
// so never block waiting for it or assume synchronous completion.
func (r *UIReceiverBase) Schedule(fn func()) bool {
	if !r.IsListening() {
		return false
	}
	if fn == nil {
		return true
	}
	r.work.Store(&fn)
	if r.pending.Swap(true) {
		return true // a pass is already queued and will run the latest fn
	}
	fyne.Do(func() {
		r.pending.Store(false) // clear at the closure TOP (R1 rule)
		if !r.IsListening() {
			return // stopped while queued -> inert
		}
		if p := r.work.Swap(nil); p != nil && *p != nil {
			(*p)()
		}
	})
	return true
}
