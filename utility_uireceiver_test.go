// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/acs48/wesktop/dataconnector"
)

// Contract pins for UIReceiverBase (§worker→UI template). The test driver
// runs fyne.Do INLINE on the caller goroutine (AGENTS §dataconnector), so
// the MARSHALLING path is native/WASM-verify-only; these tests pin the
// flag/liveness/sweep contract, which is driver-independent.

var _ dataconnector.DataListener = (*UIReceiverBase)(nil)

// fgPub is a minimal publisher to drive end-to-end registration/sweep.
type fgPub struct {
	dataconnector.DataPublisherBase
}

func TestUIReceiverTrivialOnData(t *testing.T) {
	ran := 0
	r := NewUIReceiver(func() { ran++ })

	if !r.NewDataReader() {
		t.Fatal("a fresh receiver must report liveness true")
	}
	if ran != 1 {
		t.Errorf("OnData ran %d times, want 1 (test driver runs fyne.Do inline)", ran)
	}
}

func TestUIReceiverLiveness(t *testing.T) {
	ran := 0
	r := NewUIReceiver(func() { ran++ })

	r.StopListening()
	if r.NewDataReader() {
		t.Error("NewDataReader must answer false after StopListening (sweep contract)")
	}
	if r.Schedule(func() { ran++ }) {
		t.Error("Schedule must answer false after StopListening")
	}
	if ran != 0 {
		t.Errorf("stopped receiver executed work (%d), want 0", ran)
	}
}

func TestUIReceiverNilNoop(t *testing.T) {
	r := &UIReceiverBase{} // OnData unset
	if !r.NewDataReader() {
		t.Error("nil OnData must keep the subscription alive (true, no-op)")
	}
	if !r.Schedule(nil) {
		t.Error("Schedule(nil) must be a pure liveness true")
	}
}

func TestUIReceiverPublisherSweep(t *testing.T) {
	ran := 0
	pub := &fgPub{}
	r := NewUIReceiver(func() { ran++ })
	pub.AddListener(r)

	pub.NewDataAvaliable()
	if ran != 1 {
		t.Fatalf("after publish ran=%d, want 1", ran)
	}

	r.StopListening()
	pub.NewDataAvaliable() // answers false -> mark-then-sweep removes it
	if ran != 1 {
		t.Errorf("stopped receiver still executed (ran=%d), want 1", ran)
	}
	// The sweep really removed it: one more publish must be inert with the
	// listener gone from the registry (would re-invoke if resurrected).
	pub.NewDataAvaliable()
	if ran != 1 {
		t.Errorf("dead listener resurrected (ran=%d), want 1", ran)
	}
}

// fgSink shadows the base reader to pin the custom-receiver shape.
type fgSink struct {
	UIReceiverBase
	seen atomic.Int64
}

func (s *fgSink) NewDataReader() bool { return s.Schedule(func() { s.seen.Add(1) }) }

func TestUIReceiverCustomReader(t *testing.T) {
	pub := &fgPub{}
	s := &fgSink{}
	pub.AddListener(s)

	pub.NewDataAvaliable()
	if s.seen.Load() != 1 {
		t.Fatalf("custom reader runs=%d, want 1", s.seen.Load())
	}
	s.StopListening()
	pub.NewDataAvaliable()
	if s.seen.Load() != 1 {
		t.Errorf("custom reader after stop runs=%d, want 1", s.seen.Load())
	}
}

// TestUIReceiverConcurrentSchedule is a -race stress for the internal state
// machine. Schedule is a coalescing refresh SIGNAL (latest-wins), so a
// concurrent burst may legitimately collapse fns: every call must report
// liveness, something must run, nothing may strand — the final quiescent
// Schedule must land exactly.
func TestUIReceiverConcurrentSchedule(t *testing.T) {
	const n = 200
	var got atomic.Int64
	r := NewUIReceiver(nil)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !r.Schedule(func() { got.Add(1) }) {
				t.Error("Schedule reported a stopped receiver")
			}
		}()
	}
	wg.Wait()

	if landed := got.Load(); landed < 1 || landed > n {
		t.Errorf("coalescing out of bounds: %d of %d landed", landed, n)
	}

	// Quiescence: with no other callers, the last closure must always run
	// (a stranded-slot bug would miss it).
	var last atomic.Bool
	if !r.Schedule(func() { last.Store(true) }) {
		t.Fatal("quiescent Schedule reported a stopped receiver")
	}
	if !last.Load() {
		t.Error("quiescent Schedule did not run — stranded work slot")
	}
	if final := r.work.Load(); final != nil {
		t.Error("work slot not drained after a synchronous pass")
	}
}
