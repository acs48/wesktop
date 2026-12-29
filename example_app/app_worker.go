// Ported from example_worker — the minimalist FormGen ⇄ worker ⇄ UI round
// trip: zero plumbing (no fyne.Do, no channels, no locks) in the demo code.
package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

// wkJobSettings is the plain data-holder struct the form binds.
type wkJobSettings struct {
	Label    string        `formgen:"desc=[Job label];default=[analysis];tab=[Job]"`
	Duration time.Duration `formgen:"desc=[Duration];default=[4s];min=[500ms];max=[30s];tab=[Job]"`
	Verbose  bool          `formgen:"desc=[Extra verbose line];tab=[Job]"`
	Retries  int           `formgen:"desc=[Fake retries];default=[1];min=[0];max=[5];tab=[Extras]"`
}

// wkJobResult is what the worker computes — errors would ride inside it;
// the job signature is pure func(In, ctx) Out.
type wkJobResult struct {
	Text string
	Took time.Duration
}

// buildWorkerTab assembles the example_worker demo.
func buildWorkerTab(w fyne.Window) fyne.CanvasObject {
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

	settings := &wkJobSettings{}
	fgu := wesktop.NewFormGenDialog([]interface{}{settings},
		"Job settings", "Run", "Cancel", nil, w, fyne.NewSize(440, 380))

	worker := wesktop.NewFormGenWorker[wkJobSettings, wkJobResult](fgu,
		func(in wkJobSettings, ctx context.Context) wkJobResult { // worker goroutine — no Fyne!
			start := time.Now()
			tmr := time.NewTimer(in.Duration)
			defer tmr.Stop()
			select {
			case <-tmr.C:
				text := fmt.Sprintf("job %q finished (retries=%d)", in.Label, in.Retries)
				if in.Verbose {
					text += " — took " + in.Duration.String() + " of simulated thinking"
				}
				return wkJobResult{Text: text, Took: time.Since(start)}
			case <-ctx.Done():
				// Preempted: our result would be discarded anyway — this
				// early return only frees the goroutine sooner.
				return wkJobResult{Text: "aborted " + in.Label}
			}
		},
		func(r wkJobResult) { // UI goroutine (internal UIReceiverBase, coalesced)
			logLine(fmt.Sprintf("%s  [%s]", r.Text, r.Took.Round(time.Millisecond)))
		})
	worker.Start() // enables DataConnector mode on fgu; jobs start at the first confirm

	return container.NewBorder(
		container.NewHBox(
			widget.NewButton("Run job (tabbed form)", func() {
				fgu.ShowTabbedScrollableDialog(wesktop.KeepStruct)
			}),
			widget.NewLabel("confirm repeatedly while it computes — newest wins"),
		),
		nil, nil, nil,
		container.NewScroll(logLabel),
	)
}
