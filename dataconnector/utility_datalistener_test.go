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
}
