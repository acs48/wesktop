// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"context"
	"fmt"
	"reflect"
	"sync/atomic"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop/dataconnector"
)

// FormGenWorker wraps the complete UI↔worker round trip around a
// FormGenUtility (DataConnector mode): it listens to the form's publishes,
// runs your job on a worker goroutine against the latest CONFIRMED
// snapshot, and delivers the latest result back on the UI goroutine —
// channel plumbing, locks and fyne.Do marshalling all internal.
//
//	type Report struct{ Summary string }
//
//	w := wesktop.NewFormGenWorker[ServerConfig, Report](fgu,
//	    func(cfg ServerConfig, ctx context.Context) Report { // worker goroutine — no Fyne!
//	        return Report{compute(cfg, ctx)}
//	    },
//	    func(r Report) { label.SetText(r.Summary) },          // UI goroutine, coalesced
//	)
//	w.Start() // later: w.Stop(), w.Start() again is fine
//
// The loop is: fgu confirms -> inbox SIGNAL (never work on the publisher
// goroutine) -> worker pulls the newest copy with FormGenCopyOf[In] ->
// PREEMPTS the running job (cancels its context, starts the new one) ->
// job(in, ctx) -> result stored as an immutable snapshot -> publish ->
// internal UIReceiverBase -> onResult on the UI thread.
//
// Contract:
//   - In must be the type of a struct POINTER bound to fgu (checked by
//     Start, guard-panic); Start enables DataConnector mode on fgu.
//     The first job therefore runs at the first CONFIRM after Start —
//     unconfirmed edits are never computed on.
//   - PREEMPTIVE single flight: a new confirm cancels the in-flight job's
//     context and restarts with the newest snapshot; a replaced job's
//     result is DISCARDED at commit (never published, never mis-ordered).
//     A well-behaved job selects on ctx.Done() to stop its work early —
//     one that ignores ctx cannot corrupt the output, it only wastes CPU
//     until it returns.
//   - job runs on the worker goroutine: it must NOT touch Fyne objects.
//     Errors belong IN Out (a Result{Value, Err} struct) — the signature is
//     pure func(In, context.Context) Out. A panicking job is recovered with
//     a WARN and the cycle is dropped (the worker stays alive).
//   - onResult runs on the UI goroutine via UIReceiverBase (coalesced,
//     latest-wins); it may be nil when you attach your own listeners.
//   - The bridge is itself a dataconnector.DataPublisher of Out: user
//     listeners attached to w receive the signal on the WORKER goroutine
//     and pull with w.Latest() (the standard DataPublisher contract);
//     attach a wesktop.UIReceiverBase for UI-side listeners.
//   - Construction and Start/Stop are UI-goroutine calls (they wire into
//     fgu). Stop cancels any in-flight job, never blocks on it, and gates
//     further callbacks — Latest() keeps the last committed result across
//     Stop/Start.
//   - Several workers may share one fgu (each resolves its own In type);
//     two workers of the same In both run per confirm (documented cost).
//   - One worker binds ONE In block, which composes with fgu's two multi-
//     struct idioms: ENTRY LIST is the optionality vehicle — assemble the
//     []interface{} conditionally and Start() a worker only per present
//     block; EMBEDDING is the identity vehicle — when the job is one
//     record, compose the blocks into a single aggregate struct (embedded
//     structs flatten) and bind it as In. Embedding cannot express
//     absence (an embedded block always renders and always snapshots), so
//     a single worker over conditionally-present blocks needs explicit
//     presence flags inside the aggregate — or the manual receiver pattern
//     pulling every present slot with GetData(i).
type FormGenWorker[In, Out any] struct {
	dataconnector.DataPublisherBase

	fgu      *FormGenUtility
	job      func(In, context.Context) Out
	onResult func(Out)

	inbox *fgwInbox[In, Out]
	pump  *UIReceiverBase

	running atomic.Bool
	seq     atomic.Uint64 // one stamp per started job — commit must own the newest stamp
	signal  chan struct{} // recreated per Start; loop receives its own reference
	done    chan struct{} // closed by Stop
	latest  atomic.Pointer[Out]
}

// fgwInbox is the bridge's signal-only listener on fgu: liveness is the
// running flag (a stopped inbox answers false and fgu sweeps it), the body
// only signals — it runs synchronously on the publishing (UI) goroutine.
type fgwInbox[In, Out any] struct {
	dataconnector.DataListenerBase
	w *FormGenWorker[In, Out]
}

func (i *fgwInbox[In, Out]) NewDataReader() bool {
	if !i.w.running.Load() {
		return false
	}
	select {
	case i.w.signal <- struct{}{}:
	default: // coalesced: the next pull fetches the newest snapshot anyway
	}
	return true
}

// NewFormGenWorker builds the wrapped round trip (guard panics on nil
// fgu/job). In is the bound struct type the job consumes; Out is the
// computed result type. onResult may be nil.
func NewFormGenWorker[In, Out any](fgu *FormGenUtility, job func(In, context.Context) Out, onResult func(Out)) *FormGenWorker[In, Out] {
	if fgu == nil {
		panic("wesktop: NewFormGenWorker: nil FormGenUtility")
	}
	if job == nil {
		panic("wesktop: NewFormGenWorker: nil job")
	}
	w := &FormGenWorker[In, Out]{fgu: fgu, job: job, onResult: onResult}
	w.inbox = &fgwInbox[In, Out]{w: w}
	w.pump = NewUIReceiver(func() {
		if !w.running.Load() || w.onResult == nil {
			return
		}
		if p := w.latest.Load(); p != nil {
			w.onResult(*p)
		}
	})
	w.AddListener(w.pump) // internal: the bridge's own publisher feeds the UI pump
	return w
}

// Start wires the bridge: it guard-panics when fgu has no ACCEPTED *In
// entry (an entry FormGen built a copy plan for — struct, non-nil: the same
// table the pull resolves against, so the guard can never drift from it),
// enables DataConnector mode on fgu (idempotent), attaches the inbox and
// launches the worker loop. Idempotent while running; call it on the UI
// goroutine.
func (w *FormGenWorker[In, Out]) Start() {
	if w.running.Swap(true) {
		return
	}
	inTyp := reflect.TypeOf((*In)(nil)).Elem()
	bound := false
	for _, p := range w.fgu.dcPlans {
		if p.typ == inTyp {
			bound = true // an accepted plan = a snapshot slot the pull resolves
			break
		}
	}
	if !bound {
		w.running.Store(false)
		panic(fmt.Sprintf("wesktop: FormGenWorker[%s].Start: fgu binds no *%s entry — the In type must be one of the bound structs", inTyp, inTyp))
	}
	w.fgu.EnableDataConnector()
	w.signal = make(chan struct{}, 1)
	w.done = make(chan struct{})
	w.fgu.AddListener(w.inbox)
	go w.loop(w.signal, w.done)
	logutil.Debug("worker", "FormGenWorker[%s] started", inTyp)
}

// Stop detaches the inbox from fgu, cancels any in-flight job, signals the
// worker loop to exit and gates further onResult callbacks (never blocks
// on a running job). Idempotent; a later Start re-wires fresh channels and
// a fresh loop. StopListening stays untouched — user listeners on the
// bridge are the user's to manage.
func (w *FormGenWorker[In, Out]) Stop() {
	if !w.running.Swap(false) {
		return
	}
	w.fgu.RemoveListener(w.inbox) // deterministic detach (fgu also sweeps on the next publish)
	close(w.done)
	logutil.Debug("worker", "FormGenWorker stopped")
}

// Running reports whether the loop is wired and running (a useful UI-side
// state for start/stop controls).
func (w *FormGenWorker[In, Out]) Running() bool {
	return w.running.Load()
}

// Latest returns the last COMMITTED result copy — safe from any goroutine,
// any time (it survives Stop/Start). false until the first job has
// completed since construction.
func (w *FormGenWorker[In, Out]) Latest() (Out, bool) {
	var zero Out
	if p := w.latest.Load(); p != nil {
		return *p, true
	}
	return zero, false
}

type fgwOutcome[Out any] struct {
	seq uint64
	out Out
	ok  bool // false = the job panicked (cycle dropped)
}

// loop: the preemptive single-flight coordinator. On every (possibly
// coalesced) signal it pulls the NEWEST confirmed snapshot, cancels the
// in-flight job (its buffered outcome channel is then unreferenced and
// dropped — a replaced job can never commit) and starts the new job on its
// own goroutine. Only the current job's outcome reaches the coordinator,
// and the seq re-check makes the "still current" rule explicit rather than
// structural. The coordinator itself never runs user code — it only starts,
// replaces and commits.
func (w *FormGenWorker[In, Out]) loop(signal, done chan struct{}) {
	var curDone chan fgwOutcome[Out]
	var curCancel context.CancelFunc
	var curSeq uint64

	for {
		var outcome <-chan fgwOutcome[Out] // nil while no job runs
		if curDone != nil {
			outcome = curDone
		}
		select {
		case <-done:
			if curCancel != nil {
				curCancel()
			}
			return

		case <-signal:
			in, ok := FormGenCopyOf[In](w.fgu)
			if !ok {
				continue // nothing confirmed yet / warn-once already fired inside
			}
			if curCancel != nil {
				curCancel() // PREEMPT: the running job loses its race for the slot
			}
			curSeq = w.seq.Add(1)
			ctx, cancel := context.WithCancel(context.Background())
			nd := make(chan fgwOutcome[Out], 1) // buffered: a dropped job exits without a reader
			go func(ctx context.Context, d chan fgwOutcome[Out], in In, seq uint64) {
				out, ok := w.safeJob(in, ctx)
				d <- fgwOutcome[Out]{seq: seq, out: out, ok: ok}
			}(ctx, nd, in, curSeq)
			curDone, curCancel = nd, cancel

		case res := <-outcome:
			curDone, curCancel = nil, nil
			if !res.ok || res.seq != curSeq {
				continue // panicked, or superseded between send and select (defensive)
			}
			select {
			case <-done:
				// Stop closed done while the job finished: the select above may
				// still have picked the ready outcome (random on a tie). A
				// stopped generation must never commit, publish, or surface
				// through a quick Stop->Start restart (Stop gates callbacks).
				return
			default:
			}
			w.latest.Store(&res.out)
			if w.running.Load() {
				w.NewDataAvaliable() // worker-side goroutine — receivers marshal themselves
			}
		}
	}
}

// safeJob runs the user job with panic recovery; ok=false drops the cycle.
func (w *FormGenWorker[In, Out]) safeJob(in In, ctx context.Context) (out Out, ok bool) {
	ok = true
	defer func() {
		if r := recover(); r != nil {
			ok = false
			logutil.Warn("worker", "FormGenWorker job panicked — this result cycle dropped (worker kept alive): %v", r)
		}
	}()
	out = w.job(in, ctx)
	return out, ok
}
