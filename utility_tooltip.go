// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"github.com/acs48/logutil"
)

// tooltipDelay is the hover dwell before a wesktop tooltip popup is shown
// (FlexButton descriptions and SizableLabel full-text popups). It is a
// package variable so tests can shorten timing.
var tooltipDelay = 2 * time.Second

// tooltipSubject is a widget that can hold an armed tooltip countdown: the
// scheduler reaps it once disposed and dispatches showTooltip on the UI
// goroutine when the countdown expires. Implemented by FlexButton and
// SizableLabel.
type tooltipSubject interface {
	tooltipIsDisposed() bool
	// showTooltip displays the widget's tooltip popup; pos is the armed
	// mouse position RELATIVE TO THE WIDGET (as in desktop.MouseEvent).
	// Converting it and placing the popup is the subject's own choice —
	// FlexButton anchors via ShowAtRelativePosition, SizableLabel converts
	// to absolute coordinates and clamps to the canvas origin.
	showTooltip(pos fyne.Position)
}

// tooltipEntry is one armed tooltip countdown for a single widget.
type tooltipEntry struct {
	due time.Time
	pos fyne.Position
}

// tooltipFire is a due entry captured for dispatch outside the scheduler lock.
type tooltipFire struct {
	subj tooltipSubject
	pos  fyne.Position
}

// tooltipScheduler is the package-level, lazily started tooltip timer. It
// replaces the former per-button goroutine+ticker pair: one shared worker
// tracks the earliest armed deadline and dispatches the actual popup show on
// the UI goroutine via fyne.Do.
//
// Concurrency contract (mirrors dataconnector.DataPublisherBase's
// self-cleaning listener registry, pointed at time instead of data):
//   - arm and disarm are safe from any goroutine, including from inside a
//     show callback.
//   - Arming the same subject again keeps only the most recent due/pos
//     (one entry per widget, latest mouse position wins).
//   - Entries whose subject has been Disposed are reaped mark-then-sweep
//     style on the next pass; the entry set is never replaced wholesale.
//   - The worker goroutine starts lazily on the first arm and exits by
//     itself once the entry set empties.
//
// The armed position is copied under the mutex and only used inside the
// fyne.Do callback, so no tooltip state is ever touched off the UI
// goroutine, which is what previously made the per-button tooltipLoop
// goroutine race with MouseMoved.
type tooltipScheduler struct {
	mu      sync.Mutex
	entries map[tooltipSubject]tooltipEntry
	wake    chan struct{}
	running bool
}

var tooltipClock = &tooltipScheduler{
	entries: make(map[tooltipSubject]tooltipEntry),
	wake:    make(chan struct{}, 1),
}

// arm (re)starts the tooltip countdown for subj, anchored at pos.
func (s *tooltipScheduler) arm(subj tooltipSubject, pos fyne.Position) {
	if subj == nil {
		return
	}
	s.mu.Lock()
	wasEmpty := len(s.entries) == 0
	s.entries[subj] = tooltipEntry{due: time.Now().Add(tooltipDelay), pos: pos}
	start := !s.running
	s.running = true
	s.mu.Unlock()

	if wasEmpty {
		logutil.Debug("tooltip", "first countdown armed (delay %s)", tooltipDelay)
	}
	if start {
		go s.run()
		return
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// disarm cancels the tooltip countdown for subj. It is a no-op for widgets
// without an armed countdown.
func (s *tooltipScheduler) disarm(subj tooltipSubject) {
	if subj == nil {
		return
	}
	s.mu.Lock()
	_, wasArmed := s.entries[subj]
	delete(s.entries, subj)
	s.mu.Unlock()

	if wasArmed {
		logutil.Debug("tooltip", "countdown disarmed")
		select {
		case s.wake <- struct{}{}:
		default:
		}
	}
}

// run is the single shared worker. It recomputes the earliest deadline after
// every wake/expiry, fires everything that came due, and exits (clearing
// running under the same lock arm uses to spawn) once no entries remain.
func (s *tooltipScheduler) run() {
	timer := time.NewTimer(time.Hour)
	timer.Stop()

	logutil.Info("tooltip", "scheduler worker started")

	fires := make([]tooltipFire, 0, 8)
	for {
		fires = fires[:0]
		var next time.Time

		s.mu.Lock()
		now := time.Now()
		for subj, e := range s.entries {
			if subj.tooltipIsDisposed() {
				delete(s.entries, subj) // reap disposed while armed
				logutil.Debug("tooltip", "reaped countdown of disposed widget")
				continue
			}
			if !e.due.After(now) {
				fires = append(fires, tooltipFire{subj: subj, pos: e.pos})
				delete(s.entries, subj)
				continue
			}
			if next.IsZero() || e.due.Before(next) {
				next = e.due
			}
		}
		empty := len(s.entries) == 0
		if empty {
			s.running = false
		}
		s.mu.Unlock()

		if len(fires) > 0 {
			logutil.Debug("tooltip", "dispatching %d due tooltip(s) to the UI thread", len(fires))
		}
		for _, f := range fires {
			subj, pos := f.subj, f.pos
			fyne.Do(func() {
				subj.showTooltip(pos)
			})
		}

		if empty {
			logutil.Info("tooltip", "scheduler worker exiting: entry set empty")
			return
		}
		if len(fires) > 0 {
			continue // sweep remaining entries immediately
		}

		timer.Reset(time.Until(next))
		select {
		case <-timer.C:
		case <-s.wake:
			timer.Stop()
		}
	}
}

// disposable is implemented by wesktop widgets that hold resources needing
// explicit release (refresher registrations, tooltip countdowns). Fyne v2.7
// has no automatic-dispose hook: widgets removed from a canvas are never
// notified, so their owner must call Dispose (see each widget's Dispose doc).
type disposable interface {
	Dispose()
}

// disposeTree calls Dispose on obj if it is disposable, recursing into the
// direct children of plain *fyne.Container objects. Composite widgets walk
// their own internals in their Dispose implementations. Children are disposed
// before their container. disposeTree is idempotent for well-behaved widgets
// (their Dispose calls are expected to guard against double disposal).
func disposeTree(obj fyne.CanvasObject) {
	if obj == nil {
		return
	}
	if c, ok := obj.(*fyne.Container); ok {
		for _, child := range c.Objects {
			disposeTree(child)
		}
	}
	if d, ok := obj.(disposable); ok {
		d.Dispose()
	}
}
