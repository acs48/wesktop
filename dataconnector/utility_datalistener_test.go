// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dataconnector

import (
	"sync"
	"testing"
)

type mockListener struct {
	DataListenerBase
	callCount int
}

func (m *mockListener) NewDataReader() bool {
	if !m.IsListening() {
		return false
	}
	m.callCount++
	return true
}

func TestAddAndNotify(t *testing.T) {
	pub := &DataPublisherBase{}
	a := &mockListener{}
	b := &mockListener{}
	pub.AddListener(a)
	pub.AddListener(b)

	pub.NewDataAvaliable()

	if a.callCount != 1 || b.callCount != 1 {
		t.Errorf("expected each listener notified once, got a=%d b=%d", a.callCount, b.callCount)
	}
}

func TestRemoveListener(t *testing.T) {
	pub := &DataPublisherBase{}
	a := &mockListener{}
	b := &mockListener{}
	c := &mockListener{}
	pub.AddListener(a)
	pub.AddListener(b)
	pub.AddListener(c)

	// Remove middle listener
	pub.RemoveListener(b)
	pub.NewDataAvaliable()

	if a.callCount != 1 || c.callCount != 1 {
		t.Errorf("expected a and c notified, got a=%d c=%d", a.callCount, c.callCount)
	}
	if b.callCount != 0 {
		t.Errorf("removed listener b should not be notified, got %d", b.callCount)
	}

	// Remove a listener that was never added - must not panic
	pub.RemoveListener(&mockListener{})
}

func TestRemoveListenerLastAndOnly(t *testing.T) {
	pub := &DataPublisherBase{}
	a := &mockListener{}
	pub.AddListener(a)
	pub.RemoveListener(a)
	// Notify with empty list - must not panic
	pub.NewDataAvaliable()
}

func TestRemoveListenerFirst(t *testing.T) {
	pub := &DataPublisherBase{}
	a := &mockListener{}
	b := &mockListener{}
	pub.AddListener(a)
	pub.AddListener(b)
	pub.RemoveListener(a)
	pub.NewDataAvaliable()
	if a.callCount != 0 || b.callCount != 1 {
		t.Errorf("remove-first failed: a=%d b=%d", a.callCount, b.callCount)
	}
}

func TestDeadListenerAutoRemoved(t *testing.T) {
	pub := &DataPublisherBase{}
	a := &mockListener{}
	b := &mockListener{}
	pub.AddListener(a)
	pub.AddListener(b)

	a.StopListening() // a will return false on next notify
	pub.NewDataAvaliable()

	pub.NewDataAvaliable() // second notify
	if b.callCount != 2 {
		t.Errorf("expected b notified twice, got %d", b.callCount)
	}
	// a was removed after returning false; ensure no panic on further notifies
	pub.NewDataAvaliable()
}

func TestConcurrentNotifyAndRemove(t *testing.T) {
	pub := &DataPublisherBase{}
	for i := 0; i < 20; i++ {
		pub.AddListener(&mockListener{})
	}
	removed := &mockListener{}
	pub.AddListener(removed)
	stopped := &mockListener{}
	pub.AddListener(stopped)
	stopped.StopListening()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			pub.NewDataAvaliable()
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			pub.RemoveListener(removed)
			pub.AddListener(&mockListener{})
		}
	}()
	wg.Wait()

	pub.NewDataAvaliable()

	pub.mu.Lock()
	live := make([]DataListener, len(pub.listeners))
	copy(live, pub.listeners)
	pub.mu.Unlock()

	for _, l := range live {
		if l == DataListener(stopped) {
			t.Fatal("listener that always returns false must be swept even under concurrent add/remove")
		}
	}
	// 20 initial + 100 concurrently added listeners are all alive and must
	// never be dropped by a concurrent notify pass.
	if len(live) < 120 {
		t.Fatalf("concurrent adds were lost: expected at least 120 listeners, got %d", len(live))
	}
}

func TestAddDuringNotifySurvives(t *testing.T) {
	pub := &DataPublisherBase{}
	added := &mockListener{}
	var a *funcListener
	a = &funcListener{fn: func() {
		if a.calls == 1 {
			pub.AddListener(added)
		}
	}}
	pub.AddListener(a)

	pub.NewDataAvaliable()

	pub.mu.Lock()
	n := len(pub.listeners)
	pub.mu.Unlock()
	if n != 2 {
		t.Fatalf("listener added during notify was dropped: got %d listeners, want 2", n)
	}

	pub.NewDataAvaliable()
	if added.callCount != 1 {
		t.Fatalf("listener added during notify should be notified on later passes, got %d calls, want 1", added.callCount)
	}
}

func TestRemoveDuringNotifyNotResurrected(t *testing.T) {
	pub := &DataPublisherBase{}
	b := &mockListener{}
	var a *funcListener
	a = &funcListener{fn: func() {
		if a.calls == 1 {
			pub.RemoveListener(b)
		}
	}}
	pub.AddListener(a)
	pub.AddListener(b)

	pub.NewDataAvaliable()

	pub.mu.Lock()
	n := len(pub.listeners)
	pub.mu.Unlock()
	if n != 1 {
		t.Fatalf("listener removed during notify was resurrected: got %d listeners, want 1", n)
	}

	pub.NewDataAvaliable()
	if b.callCount != 1 {
		t.Fatalf("removed listener got %d calls after RemoveListener, want only its 1 in-flight call", b.callCount)
	}
}

func TestSelfRemoveDuringNotify(t *testing.T) {
	pub := &DataPublisherBase{}
	var b *funcListener
	b = &funcListener{fn: func() {
		pub.RemoveListener(b)
	}}
	pub.AddListener(b)

	pub.NewDataAvaliable()

	pub.mu.Lock()
	n := len(pub.listeners)
	pub.mu.Unlock()
	if n != 0 {
		t.Fatalf("listener that removed itself during notify is still registered: %d listeners", n)
	}

	pub.NewDataAvaliable()
	if b.calls != 1 {
		t.Fatalf("self-removed listener got %d calls, want only its 1 in-flight call", b.calls)
	}
}

func TestReentrantNotifyKeepsAddsAndSweepsDead(t *testing.T) {
	pub := &DataPublisherBase{}
	late := &mockListener{}
	dead := &mockListener{}
	var a *funcListener
	a = &funcListener{fn: func() {
		if a.calls == 1 {
			dead.StopListening()
			pub.NewDataAvaliable() // re-entrant notify pass
			pub.AddListener(late)
		}
	}}
	pub.AddListener(a)
	pub.AddListener(dead)

	pub.NewDataAvaliable()

	pub.mu.Lock()
	live := make([]DataListener, len(pub.listeners))
	copy(live, pub.listeners)
	pub.mu.Unlock()

	for _, l := range live {
		if l == DataListener(dead) {
			t.Fatal("listener that returned false during a re-entrant notify was resurrected")
		}
	}
	found := false
	for _, l := range live {
		if l == DataListener(late) {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("listener added during a re-entrant notify pass was dropped")
	}
}

func TestStopListeningDuringNotifyIsRaceFree(t *testing.T) {
	pub := &DataPublisherBase{}
	l := &mockListener{}
	pub.AddListener(l)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			pub.NewDataAvaliable()
		}
	}()
	go func() {
		defer wg.Done()
		l.StopListening()
	}()
	wg.Wait()

	pub.NewDataAvaliable()

	pub.mu.Lock()
	n := len(pub.listeners)
	pub.mu.Unlock()
	if n != 0 {
		t.Fatalf("listener stopped from another goroutine was not auto-removed: %d listeners remain", n)
	}
}

func TestNilListenerNoOp(t *testing.T) {
	pub := &DataPublisherBase{}
	pub.AddListener(nil)
	pub.mu.Lock()
	n := len(pub.listeners)
	pub.mu.Unlock()
	if n != 0 {
		t.Fatalf("nil listener was registered: %d listeners", n)
	}
	pub.RemoveListener(nil)
	pub.NewDataAvaliable()
}

func TestDuplicateAddAndRemoveUnregistersAll(t *testing.T) {
	pub := &DataPublisherBase{}
	l := &mockListener{}
	pub.AddListener(l)
	pub.AddListener(l)

	pub.NewDataAvaliable()
	if l.callCount != 2 {
		t.Fatalf("duplicated listener got %d calls per pass, want 2 (one per registration)", l.callCount)
	}

	pub.RemoveListener(l)
	pub.mu.Lock()
	n := len(pub.listeners)
	pub.mu.Unlock()
	if n != 0 {
		t.Fatalf("RemoveListener left %d copies of a duplicated listener, want 0", n)
	}

	pub.NewDataAvaliable()
	if l.callCount != 2 {
		t.Fatalf("unregistered listener got %d calls, want no further calls", l.callCount)
	}
}

func TestNotifyOrderPreserved(t *testing.T) {
	pub := &DataPublisherBase{}
	var order []string
	for _, name := range []string{"a", "b", "c"} {
		n := name
		pub.AddListener(&funcListener{fn: func() { order = append(order, n) }})
	}
	pub.NewDataAvaliable()
	pub.NewDataAvaliable()
	want := "a b c a b c"
	got := ""
	for _, o := range order {
		if got != "" {
			got += " "
		}
		got += o
	}
	if got != want {
		t.Fatalf("notify order changed: got %q, want %q", got, want)
	}
}

type funcListener struct {
	DataListenerBase
	fn    func()
	calls int
}

func (f *funcListener) NewDataReader() bool {
	if !f.IsListening() {
		return false
	}
	f.calls++
	if f.fn != nil {
		f.fn()
	}
	return true
}
