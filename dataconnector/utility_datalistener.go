// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Package dataconnector implements the publisher/listener data model that
// drives wesktop's data-bound widgets: a DataPublisher notifies its
// registered DataListeners whenever its data changed, each listener re-reads
// through NewDataReader, and a mark-then-sweep pass drops listeners that
// report themselves dead (returning false) or called StopListening.
package dataconnector

import (
	"sync"
	"sync/atomic"
)

/*
DataListener is an interface for objects that receive data change notifications
from a DataPublisher.

The interface provides:
  - NewDataReader() bool: Called when data is available. Returns false if the
    listener should be removed (e.g., when the listener is being destroyed).
  - StopListening(): Called to signal that the listener no longer wants updates.

This pattern enables a clean publisher-listener relationship where:
 1. Publishers notify all listeners when data changes
 2. Listeners fetch fresh data via NewDataReader()
 3. Dead listeners automatically return false and get cleaned up

# Usage

Implement DataListener in your widget or manager:

```go

	type MyWidget struct {
	    widget.BaseWidget
	    DataListenerBase  // Embed for StopListening() and IsListening()
	}

	func (mw *MyWidget) NewDataReader() bool {
	    if !mw.IsListening() {
	        return false
	    }
	    // Fetch data from publisher and update UI
	    mw.Refresh()
	    return true
	}

// Optionally override to add cleanup

	func (mw *MyWidget) StopListening() {
	    mw.DataListenerBase.StopListening()
	    // Add custom cleanup here
	}

```

Register with a publisher:

```go
publisher.AddListener(myWidget)
```

When data changes:

```go
publisher.NewDataAvailable()  // Notifies all listeners
```

When done:

```go
myWidget.StopListening()  // Or publisher will auto-remove dead listeners
```
*/
type DataListener interface {
	NewDataReader() bool // return false if object is not alive anymore
	StopListening()      // signals to the publisher that the object is garbage
}

/*
DataPublisher is an interface for objects that notify listeners when data changes.

The interface provides:
  - NewDataAvailable(): Notifies all registered listeners of a data change
  - AddListener(listener DataListener): Registers a new listener

# Usage

Embed DataPublisherBase in your struct to get the implementation:

```go

	type MyPublisher struct {
	    DataPublisherBase  // Embed for AddListener() and NewDataAvailable()
	    // your data fields
	}

```

Register listeners:

```go
publisher.AddListener(myListener)
```

Notify when data changes:

```go
publisher.NewDataAvailable()
```

The NewDataAvailable() method automatically cleans up dead listeners
(those that returned false from NewDataReader()).
*/
type DataPublisher interface {
	NewDataAvaliable()
	AddListener(DataListener)
	// RemoveListener unregisters a previously added listener so it no longer
	// receives data change notifications. It is safe to call with a listener
	// that was never added; the call is a no-op in that case.
	RemoveListener(DataListener)
}

/*
DataPublisherBase provides a default implementation of the DataPublisher interface.

Embed this struct in your publisher to get:
  - listeners []DataListener: Slice of registered listeners
  - AddListener(): Register a new listener
  - NewDataAvailable(): Notify all listeners and clean up dead ones

Example:
```go

	type MyPublisher struct {
	    DataPublisherBase
	    data string
	}

	func (mp *MyPublisher) UpdateData(newData string) {
	    mp.data = newData
	    mp.NewDataAvailable()  // Notify all listeners
	}
*/
type DataPublisherBase struct {
	mu        sync.Mutex
	listeners []DataListener
}

// NewDataAvaliable notifies all registered listeners that data has changed.
// It calls NewDataReader() on each listener and removes those that returned
// false (indicating they are no longer alive).
//
// This method should be called after any data change that listeners need to know about.
// For ActionItem, property changes call this automatically via setter methods,
// but structural changes require calling this on the root item manually.
//
// # Concurrency and re-entrancy contract
//
// Callbacks run without holding the publisher lock, so a listener may safely
// call AddListener, RemoveListener or StopListening (directly or re-entrantly,
// including calling NewDataAvaliable again) from inside NewDataReader():
//   - A listener added during a notification pass is not called during that
//     pass, but it is retained for all subsequent passes.
//   - A listener removed during a pass may still receive the in-flight
//     callback, but it is never notified again afterwards: a removal that
//     happened during the pass is never undone, even if the in-flight
//     callback returned true.
//   - Listeners whose callback returned false are removed at the end of the
//     pass (this includes listeners re-added during the same pass: returning
//     false means "dead"; re-register requires a fresh AddListener once the
//     listener is alive again).
//   - Registration order is preserved.
//
// Concurrent calls to NewDataAvaliable from multiple goroutines are safe, but
// their callbacks may interleave; there is no ordering guarantee across
// goroutines.
//
// # Threading and Fyne independence
//
// This package deliberately has no dependency on Fyne: NewDataReader() runs on
// whatever goroutine called NewDataAvaliable(), and the mechanism works
// identically in plain Go programs with no UI at all. It therefore performs no
// UI-thread marshalling. A listener whose callback touches Fyne UI state is
// responsible for marshalling that work itself, by wrapping the UI part of
// NewDataReader() in fyne.Do (or fyne.DoAndWait). When doing so:
//   - keep the liveness check (IsListening() / the early "return false")
//     outside the fyne.Do closure, so the publisher's dead-listener sweep
//     stays synchronous;
//   - never use fyne.DoAndWait from a callback when the notification may
//     originate from the Fyne main thread (e.g. an ActionItem setter invoked
//     by a UI event): the main thread cannot pump its queue while blocked, so
//     DoAndWait would deadlock. fyne.Do is always safe.
func (dpb *DataPublisherBase) NewDataAvaliable() {
	dpb.mu.Lock()
	if len(dpb.listeners) == 0 {
		dpb.mu.Unlock()
		return
	}
	snapshot := make([]DataListener, len(dpb.listeners))
	copy(snapshot, dpb.listeners)
	dpb.mu.Unlock()

	dead := make([]DataListener, 0, len(snapshot))
	for _, r := range snapshot {
		if !r.NewDataReader() {
			dead = append(dead, r)
		}
	}
	if len(dead) == 0 {
		return
	}

	// Mark-then-sweep: remove only the listeners that reported themselves
	// dead from the *current* slice. Never overwrite the live slice, so
	// listeners added or removed by callbacks above are preserved.
	dpb.mu.Lock()
	defer dpb.mu.Unlock()
	n := 0
	for _, l := range dpb.listeners {
		isDead := false
		for _, d := range dead {
			if l == d {
				isDead = true
				break
			}
		}
		if !isDead {
			dpb.listeners[n] = l
			n++
		}
	}
	clear(dpb.listeners[n:])
	dpb.listeners = dpb.listeners[:n]
}

// AddListener registers a new listener to receive data change notifications.
//
// Each call registers one notification per NewDataAvaliable() pass: adding the
// same listener twice makes it receive two callbacks per pass, and each
// registration is unregistered by one RemoveListener call (RemoveListener
// removes every matching registration). Duplicate registration is allowed but
// rarely useful - deduplicate on the caller side if unintended.
//
// A nil DataListener interface value is ignored (no-op). A typed-nil listener
// (e.g. (*MyListener)(nil)) cannot be detected here and will panic when
// notified - never register typed-nil listeners.
func (dpb *DataPublisherBase) AddListener(listener DataListener) {
	if listener == nil {
		return
	}
	dpb.mu.Lock()
	defer dpb.mu.Unlock()
	if dpb.listeners == nil {
		dpb.listeners = make([]DataListener, 0)
	}
	dpb.listeners = append(dpb.listeners, listener)
}

// RemoveListener unregisters a previously added listener. All matching
// registrations are removed, so a listener added multiple times is fully
// unregistered by a single call. It is safe to call with a listener that was
// never added or already removed; the call is a no-op in that case.
//
// It is safe to call RemoveListener from inside a NewDataReader() callback,
// including to remove the currently notified listener: at most the in-flight
// callback still happens, never a later one.
func (dpb *DataPublisherBase) RemoveListener(listener DataListener) {
	if listener == nil {
		return
	}
	dpb.mu.Lock()
	defer dpb.mu.Unlock()
	n := 0
	for _, r := range dpb.listeners {
		if r == listener {
			continue
		}
		dpb.listeners[n] = r
		n++
	}
	clear(dpb.listeners[n:])
	dpb.listeners = dpb.listeners[:n]
}

/*
DataListenerBase provides a default implementation for the DataListener interface.

Embed this struct in your listener to get:
  - stopListening atomic.Bool: Lock-free flag tracking listening state
  - StopListening(): Set the flag to stop receiving updates
  - IsListening(): Check if still listening

StopListening and IsListening are safe to call from any goroutine: a
StopListening() that races with an in-flight NewDataReader() callback on
another goroutine is always seen (the flag is read/written atomically), and
the publisher removes the listener on the next notification pass.
The embedded struct must be used through a pointer (as all listeners are);
atomic.Bool must not be copied after first use.

Example:
```go

	type MyListener struct {
	    widget.BaseWidget
	    DataListenerBase  // Provides StopListening() and IsListening()
	}

	func (ml *MyListener) NewDataReader() bool {
	    if !ml.IsListening() {
	        return false
	    }
	    // Process data update
	    return true
	}
*/
type DataListenerBase struct {
	stopListening atomic.Bool
}

// StopListening signals that this listener should no longer receive updates.
// After calling this, IsListening() will return false.
//
// Call this when the listener is being destroyed or no longer needs updates.
// The publisher will automatically remove dead listeners during NewDataAvailable().
// StopListening is safe to call concurrently with notification passes running
// on other goroutines.
func (dlb *DataListenerBase) StopListening() {
	dlb.stopListening.Store(true)
}

// IsListening returns true if this listener is still active and should receive updates.
// Returns false if StopListening() has been called. The result of a concurrent
// StopListening() is observed atomically.
func (dlb *DataListenerBase) IsListening() bool {
	return !dlb.stopListening.Load()
}
