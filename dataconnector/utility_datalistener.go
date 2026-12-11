// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dataconnector

import "sync"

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

// NewDataAvailable notifies all registered listeners that data has changed.
// It calls NewDataReader() on each listener and automatically removes those
// that return false (indicating they are no longer alive).
//
// This method should be called after any data change that listeners need to know about.
// For ActionItem2, property changes call this automatically via setter methods,
// but structural changes require calling this on the root item manually.
func (dpb *DataPublisherBase) NewDataAvaliable() {
	dpb.mu.Lock()
	if len(dpb.listeners) == 0 {
		dpb.mu.Unlock()
		return
	}
	snapshot := make([]DataListener, len(dpb.listeners))
	copy(snapshot, dpb.listeners)
	dpb.mu.Unlock()

	aliveReceivers := make([]DataListener, 0, len(snapshot))
	for _, r := range snapshot {
		if r.NewDataReader() {
			aliveReceivers = append(aliveReceivers, r)
		}
	}

	dpb.mu.Lock()
	dpb.listeners = aliveReceivers
	dpb.mu.Unlock()
}

// AddListener registers a new listener to receive data change notifications.
// Duplicate listeners are not prevented - ensure you don't add the same listener twice.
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

// RemoveListener unregisters a previously added listener. It is safe to call
// with a listener that was never added; the call is a no-op in that case.
func (dpb *DataPublisherBase) RemoveListener(listener DataListener) {
	if listener == nil {
		return
	}
	dpb.mu.Lock()
	defer dpb.mu.Unlock()
	for i, r := range dpb.listeners {
		if r == listener {
			dpb.listeners = append(dpb.listeners[:i], dpb.listeners[i+1:]...)
			return
		}
	}
}

/*
DataListenerBase provides a default implementation for the DataListener interface.

Embed this struct in your listener to get:
  - stopListening bool: Internal flag tracking listening state
  - StopListening(): Set the flag to stop receiving updates
  - IsListening(): Check if still listening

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
	stopListening bool
}

// StopListening signals that this listener should no longer receive updates.
// After calling this, IsListening() will return false.
//
// Call this when the listener is being destroyed or no longer needs updates.
// The publisher will automatically remove dead listeners during NewDataAvailable().
func (dlb *DataListenerBase) StopListening() {
	dlb.stopListening = true
}

// IsListening returns true if this listener is still active and should receive updates.
// Returns false if StopListening() has been called.
func (dlb *DataListenerBase) IsListening() bool {
	return !dlb.stopListening
}
