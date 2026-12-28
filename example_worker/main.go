// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_worker is the minimalist, dedicated demo of the full FormGen ->
// worker -> UI round trip in one object:
//
//   - "Run job" opens a TABBED FormGenUtility dialog over a plain
//     data-holder struct; the "Duration" field configures how long the
//     worker pretends to think.
//   - Confirming the form publishes a snapshot; the wesktop.FormGenWorker
//     pulls it on a WORKER goroutine and runs the job there.
//   - The job selects on ctx.Done(): confirming AGAIN while a job is still
//     running PREEMPTS it (the old computation is cancelled, the worker
//     restarts with the newest data — never shows a stale result).
//   - Results land in the log area on the UI goroutine, delivered through
//     the worker's internal UIReceiverBase — no channels, no locks and no
//     fyne.Do anywhere in this file.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
)

// JobSettings is the plain data-holder struct the form binds.
// Duration is a time.Duration (stdlib units work; see ParseDurationExtended
// for the d/w/mo/y extensions); the tab tags build the tabbed dialog.
type JobSettings struct {
	Label    string        `formgen:"desc=[Job label];default=[analysis];tab=[Job]"`
	Duration time.Duration `formgen:"desc=[Duration];default=[4s];min=[500ms];max=[30s];tab=[Job]"`
	Verbose  bool          `formgen:"desc=[Extra verbose line];tab=[Job]"`
	Retries  int           `formgen:"desc=[Fake retries];default=[1];min=[0];max=[5];tab=[Extras]"`
}

// JobResult is what the worker computes — errors would ride inside it
// (Result{Value, Err} style); the job signature is pure func(In, ctx) Out.
type JobResult struct {
	Text string
	Took time.Duration
}

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))

	a := app.New()
	w := a.NewWindow("wesktop — FormGenWorker demo")

	logLabel := widget.NewLabel("no results yet — open the form and confirm.\n" +
		"Re-confirm while a job is running: the worker stops the old work and restarts with the newest data.")
	logLabel.Wrapping = fyne.TextWrapWord
	logLine := func(s string) {
		lines := append([]string{time.Now().Format("15:04:05") + "  " + s}, strings.Split(logLabel.Text, "\n")...)
		if len(lines) > 14 {
			lines = lines[:14]
		}
		logLabel.SetText(strings.Join(lines, "\n"))
	}

	settings := &JobSettings{}
	fgu := wesktop.NewFormGenDialog([]interface{}{settings},
		"Job settings", "Run", "Cancel", nil, w, fyne.NewSize(440, 380))

	worker := wesktop.NewFormGenWorker[JobSettings, JobResult](fgu,
		func(in JobSettings, ctx context.Context) JobResult { // worker goroutine — no Fyne!
			start := time.Now()
			tmr := time.NewTimer(in.Duration)
			defer tmr.Stop()
			select {
			case <-tmr.C:
				text := fmt.Sprintf("job %q finished (retries=%d)", in.Label, in.Retries)
				if in.Verbose {
					text += " — took " + in.Duration.String() + " of simulated thinking"
				}
				return JobResult{Text: text, Took: time.Since(start)}
			case <-ctx.Done():
				// Preempted: our result would be discarded anyway — this
				// early return only frees the goroutine sooner.
				return JobResult{Text: "aborted " + in.Label}
			}
		},
		func(r JobResult) { // UI goroutine (internal UIReceiverBase, coalesced)
			logLine(fmt.Sprintf("%s  [%s]", r.Text, r.Took.Round(time.Millisecond)))
		})
	worker.Start() // enables DataConnector mode on fgu; jobs start at the first confirm

	content := container.NewBorder(
		container.NewHBox(
			widget.NewButton("Run job (tabbed form)", func() {
				fgu.ShowTabbedScrollableDialog(wesktop.KeepStruct)
			}),
			widget.NewLabel("confirm repeatedly while it computes — newest wins"),
		),
		nil, nil, nil,
		container.NewScroll(logLabel),
	)

	w.SetContent(content)
	w.Resize(fyne.NewSize(640, 480))
	w.ShowAndRun()
}
