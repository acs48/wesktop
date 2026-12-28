// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_formgen demonstrates wesktop's FormGenUtility — the zero-wrapper
// typed setter over plain data-holder structs: tag the exported fields and
// the entire form UI is generated (entries, defaults, validators, radio/check
// groups, onchange callbacks, four presentations). The value is the UI
// get/set code you do NOT write.
//
// Contract: UI-goroutine-only, the bound struct is UI-owned, and nothing is
// synchronized internally. OnSubmit/onchange fire on the UI goroutine (see
// handlerA below for the safe worker hand-off point); share the struct
// across goroutines only under your own synchronization — the FormGenUtility
// godoc §Threading and ownership spells it out. Card 6 demonstrates the
// optional DataConnector mode (EnableDataConnector): confirmed submits
// publish + snapshot the tagged fields and workers pull copies safely —
// FormGenUtility §DataConnector mode.
//
// Every card below also exercises one of the fixed 2026-12-27 revision
// behaviors (FG1..FG10 in the repo backlog); the "What to check" card lists
// the expected observations. onchange activity appears in the event log,
// library warnings in the console (stdout).
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
	"github.com/acs48/wesktop/dataconnector"
)

// emit appends a line to the event log; wired in main().
var emit func(string)

func logf(format string, args ...any) {
	if emit != nil {
		emit(fmt.Sprintf(format, args...))
	}
}

// ---------------------------------------------------------------------------
// demo data — one struct exercising every revised path + a second struct
// ---------------------------------------------------------------------------

// LogLevel is a named int type: rendered as a dropdown by the options tag.
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// BasePrefs is EMBEDDED in ServerConfig. The type must be exported:
// promoted fields of an unexported embedded type are read-only through
// reflect and the whole embed is skipped (see "Bad inputs" card).
type BasePrefs struct {
	Owner   string        `formgen:"desc=[Owner (from embedded)];tab=[General]"`
	Name    string        `formgen:"desc=[SHADOWED base Name — must NOT appear anywhere]"`
	Timeout time.Duration `formgen:"desc=[Timeout (from embedded)];default=[1h30m];tab=[Timing]"`
}

// ServerConfig covers the supported types and the revised behaviors.
type ServerConfig struct {
	BasePrefs
	Name      string    `formgen:"desc=[Name];default=[wesktop-app];isrequired;onchange=[OnName]"` // shadows BasePrefs.Name (FG3)
	APIKey    string    `formgen:"desc=[API Key];password"`
	Verbose   bool      `formgen:"desc=[Verbose logging];onchange=[OnVerbose]"`
	OptTri    *bool     `formgen:"desc=[Opt. tri-state];default=[true];onchange=[OnTri]"` // FG4 + typed *bool cb
	rawLevel  LogLevel  // unexported: never rendered — proof untagged/unexported fields are skipped
	Level     LogLevel  `formgen:"desc=[Log level];options=[Debug|||Info|||Warn|||Error];default=[1];onchange=[OnLevel]"` // FG5a
	StartTime time.Time `formgen:"desc=[Start time];default=[now];tab=[Timing]"`

	Port      int      `formgen:"desc=[Port];default=[8080];min=[1];max=[65535];onchange=[OnPort];tab=[Net]"`
	PtrHost   *string  `formgen:"desc=[Host (ptr, starts nil)];size=[32];tab=[Net]"`
	Hosts     []string `formgen:"desc=[Allowed hosts (one per line)];default=[localhost|||10.0.0.1];tab=[Net]"`
	ModeFast  bool     `formgen:"desc=[Mode];label=[fast];radio;onchange=[OnModeFast];tab=[Net]"` // FG5b fanout
	ModeSafe  bool     `formgen:"desc=[Mode];label=[safe];radio;onchange=[OnModeSafe];tab=[Net]"`
	FeatCache bool     `formgen:"desc=[Features];label=[cache];check;onchange=[OnCache];tab=[Net]"` // FG5c fanout
	FeatRetry bool     `formgen:"desc=[Features];label=[retry];check;onchange=[OnRetry];tab=[Net]"`
}

// Methods must be func(<field type>, error) — the validated contract.
func (c *ServerConfig) OnName(v string, err error)  { logf("onchange OnName(%q, err=%v)", v, err) }
func (c *ServerConfig) OnVerbose(v bool, err error) { logf("onchange OnVerbose(%v, err=%v)", v, err) }
func (c *ServerConfig) OnTri(v *bool, err error)    { logf("onchange OnTri(%v, err=%v)", deref(v), err) }
func (c *ServerConfig) OnLevel(v LogLevel, err error) {
	logf("onchange OnLevel(%d [%T], err=%v) — named int, not the option string", v, v, err)
}
func (c *ServerConfig) OnPort(v int, err error)      { logf("onchange OnPort(%d, err=%v)", v, err) }
func (c *ServerConfig) OnModeFast(v bool, err error) { logf("onchange OnModeFast(%v, err=%v)", v, err) }
func (c *ServerConfig) OnModeSafe(v bool, err error) { logf("onchange OnModeSafe(%v, err=%v)", v, err) }
func (c *ServerConfig) OnCache(v bool, err error)    { logf("onchange OnCache(%v, err=%v)", v, err) }
func (c *ServerConfig) OnRetry(v bool, err error)    { logf("onchange OnRetry(%v, err=%v)", v, err) }

// UIConfig is the SECOND struct in the same form (FG1: multi-struct,
// deterministic tab-ordered accumulation).
type UIConfig struct {
	Theme    string  `formgen:"desc=[Theme];options=[Light|||Dark];tab=[General]"`
	Sidebar  bool    `formgen:"desc=[Show sidebar];default=[true];tab=[General]"`
	FontSize float32 `formgen:"desc=[Font size];default=[12.5];min=[8];max=[32];tab=[General]"`
}

func deref(b *bool) any {
	if b == nil {
		return "nil"
	}
	return *b
}

// dcListener is the DataConnector worker signal: NewDataReader runs on the
// PUBLISHING (UI) goroutine, so it must not pull or log directly — it only
// signals, and the worker goroutine there calls the thread-safe pulls.
type dcListener struct {
	dataconnector.DataListenerBase
	ch chan struct{}
}

func (l *dcListener) NewDataReader() bool {
	select {
	case l.ch <- struct{}{}:
	default: // coalesce: a pull always fetches the LATEST snapshot anyway
	}
	return true
}

// dcResults is the WORKER's return channel — the worker→UI direction of the
// demo. The worker owns the publisher AND its own result lock (fyne.Do
// orders Fyne access, never the data); it publishes from its goroutine and
// a wesktop.UIReceiverBase paints the latest result back on the UI thread
// — the worker code never calls fyne.Do itself.
type dcResults struct {
	dataconnector.DataPublisherBase
	mu   sync.Mutex
	text string
}

func (r *dcResults) publish(text string) {
	r.mu.Lock()
	r.text = text
	r.mu.Unlock()
	r.NewDataAvaliable() // safe from any goroutine
}

func (r *dcResults) last() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.text
}

// --- bad-input harness (construction only; console shows the WARN lines) ----

type badSigCfg struct {
	Age int `formgen:"desc=[Age (onchange disabled, entry OK)];onchange=[OnChange]"`
}

// wrong first-argument type (string for an int field): rejected at
// construction with a WARN, instead of silently skipping every edit.
func (h *badSigCfg) OnChange(s string, err error) {}

type innerPrefs struct {
	secret string
	Shown  string `formgen:"desc=[UNEXPORTED-EMBED field — must NOT render]"`
}

type unexpEmbedCfg struct {
	innerPrefs
	Own string `formgen:"desc=[Own (unexported embed: only this renders)]"`
}

// fwReport is card 7's computed result — errors would ride inside it
// (Result{Value, Err} style): the job signature is pure
// func(In, context.Context) Out.
type fwReport struct {
	text string
}

// ---------------------------------------------------------------------------
// UI
// ---------------------------------------------------------------------------

func newWrappedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func newEventLog() (*widget.Label, func(string)) {
	l := newWrappedLabel("No events yet — edit a field or press a card button.")
	return l, func(msg string) {
		lines := []string{time.Now().Format("15:04:05") + "  " + msg}
		for _, s := range strings.Split(l.Text, "\n") {
			if s != "" && len(lines) < 22 {
				lines = append(lines, s)
			}
		}
		l.SetText(strings.Join(lines, "\n"))
	}
}

func main() {
	// The logutil contract: ONLY main configures logging; the library emits
	// source-tagged messages (here "formgen") through the global logger.
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))
	logutil.Info("main", "wesktop FormGen test bench starting")

	a := app.New()
	w := a.NewWindow("wesktop — FormGen test bench")
	logLabel, ev := newEventLog()
	emit = ev

	cfg := &ServerConfig{}
	cfg.Owner = "carlo"
	cfg.Name = "base-name-from-embedded" // shadowed field: must NOT render or bind
	ui := &UIConfig{Sidebar: true}

	var onB bool
	// OnSubmit runs on the UI goroutine AFTER the submit wrote every valid
	// entry into the struct — reading cfg here is race-free. This is the
	// supported hand-off point for worker goroutines: copy the fields you
	// need and pass the COPY out (a go statement / channel send orders it).
	// A worker holding the LIVE cfg would race the next submit — sharing it
	// that way is user duty to synchronize.
	handlerA := func(b bool) { logf("OnSubmit handler A ran (confirmed=%v)", b) }
	handlerB := func(b bool) { logf("OnSubmit handler B ran (confirmed=%v)", b) }

	fgu := wesktop.NewFormGenDialog([]interface{}{cfg, ui},
		"Server + UI config", "Confirm", "Discard", handlerA, w, fyne.NewSize(640, 640))

	// DataConnector round trip, both directions:
	// UI -> worker: confirm publishes, dcListener only SIGNALS, the worker
	// pulls the snapshot copy off-UI (fgu.GetData — thread-safe by contract).
	// worker -> UI: the worker posts its result through its OWN publisher +
	// mutex-protected data; the wesktop.UIReceiverBase coalesces and runs
	// the paint on the UI goroutine — the worker code never calls fyne.Do.
	results := &dcResults{}
	resLabel := widget.NewLabel("worker→UI: nothing confirmed yet")
	results.AddListener(wesktop.NewUIReceiver(func() {
		resLabel.SetText(results.last())
		logf("UIReceiver: worker result painted on the UI thread (coalesced)")
	}))

	dcCh := make(chan struct{}, 1)
	dcL := &dcListener{ch: dcCh}
	go func() {
		for range dcCh {
			v, ok := fgu.GetData(0) // thread-safe copy of cfg (index 0)
			if !ok {
				continue
			}
			snap := v.(ServerConfig)
			results.publish(fmt.Sprintf("worker job done — Name=%q Port=%d Level=%d", snap.Name, snap.Port, snap.Level))
		}
	}()

	// --- left: intro card / embedded presentation -------------------------

	checklist := newWrappedLabel(
		"What FormGen is: tag a plain data-holder struct, get the whole typed\n" +
			"form for free — the UI setter code is the part you never write.\n" +
			"UI-goroutine-only, no internal sync: the struct is UI-owned; hand\n" +
			"data to workers by COPYING it out at OnSubmit/onchange (see godoc).\n\n" +
			"What to check (numbers = backlog FG items)\n\n" +
			"FG1  Flat dialog: fields appear in tab-creation order (General, Timing,\n" +
			"     Net) across BOTH structs, once each — stable across rebuilds.\n" +
			"FG2  Scrollable dialog opens AT LEAST 640x640 (minSize is a minimum,\n" +
			"     both axes — the old height clamp could not be exceeded).\n" +
			"FG3  The 'SHADOWED base Name' field must not appear in any presentation;\n" +
			"     editing 'Name' and confirming writes ServerConfig.Name, not the base.\n" +
			"FG4  Tri-state: pick true/false, then press the sync button with the\n" +
			"     struct set to nil — the select shows 'default'. ResetStruct CLEARS\n" +
			"     the dropdown and tri-state (no stale selection).\n" +
			"FG5  Dropdown logs a LogLevel value (named int), radio/check fan out to\n" +
			"     BOTH members' callbacks with their own bool — every time, not just\n" +
			"     the last member.\n" +
			"FG6  The sync/reset buttons change entries WITHOUT any onchange lines;\n" +
			"     typing/clicking in the form DOES log them.\n" +
			"FG8  'Swap OnSubmit' then confirm in ANY presentation (form buttons too):\n" +
			"     the CURRENT handler runs.\n" +
			"FG9  'Build bad-input form' logs nothing except 2 items; the console shows\n" +
			"     the WARN skip/disable lines (also watch the startup DEBUG summary).\n\n" +
			"DP   The 'Start time' row (Timing tab) is a MiniDateTimePicker: pick a\n" +
			"     date or type HH:MM:SS + Enter to commit; the sync/reset buttons push\n" +
			"     values into it WITHOUT any log lines, and it never steals the\n" +
			"     initial keyboard focus (not Focusable).\n\n" +
			"DC   Card 6 runs the full worker round trip: confirm publishes + snapshots\n" +
			"     the tagged fields, the worker pulls a safe copy (untagged/unexported\n" +
			"     arrive zero) and posts its result BACK — a wesktop.UIReceiverBase\n" +
			"     coalesces it onto the UI thread. OnSubmit keeps running throughout.\n\n" +
			"FW   Card 7 wraps that same round trip in one type-safe object\n" +
			"     (wesktop.FormGenWorker): Start, confirm, done — job off-UI, result\n" +
			"     on-UI, zero plumbing code in user hands.\n\n" +
			"Presentations SHARE one set of widgets — show ONE at a time; close any\n" +
			"dialog before pressing 'Embed'.")
	infoCard := widget.NewCard("wesktop FormGen — the zero-wrapper typed setter",
		"struct↔UI tag binding test bench — UI goroutine only (2026-12-27 revision)", checklist)
	infoWrap := container.NewScroll(infoCard)

	embedForm := fgu.GetWidget(wesktop.KeepStruct) // consumes the first-show flag
	embedWrap := container.NewBorder(
		widget.NewLabelWithStyle("Embedded via GetWidget(KeepStruct) — shared widgets with the dialogs",
			fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil, container.NewScroll(embedForm))
	embedWrap.Hide()
	left := container.NewStack(infoWrap, embedWrap)

	// --- right: control cards ---------------------------------------------

	embedded := false
	presentCard := widget.NewCard("1. Presentations (one at a time — shared widgets)",
		"FG1/FG2 order + min sizing; the embedded form shows the submit/cancel buttons too",
		container.NewVBox(
			container.NewHBox(
				widget.NewButton("Flat dialog", func() {
					fgu.GetDialog(wesktop.KeepStruct).Show()
				}),
				widget.NewButton("Scrollable", func() { fgu.ShowScrollableDialog(wesktop.KeepStruct) }),
				widget.NewButton("Tabbed", func() { fgu.ShowTabbedScrollableDialog(wesktop.KeepStruct) }),
			),
			widget.NewButton("Embed / un-embed in this window", func() {
				if embedded {
					embedWrap.Hide()
					infoWrap.Show()
					canvas.Refresh(infoWrap)
					logf("embedded view hidden")
				} else {
					infoWrap.Hide()
					embedWrap.Show()
					canvas.Refresh(embedWrap)
					logf("form embedded — the shared entries update live from the dialogs too")
				}
				embedded = !embedded
			}),
		))

	syncCard := widget.NewCard("2. Programmatic sync — expect NO onchange lines",
		"FG6: struct→entry sync never echoes into user callbacks (construction/Reset/OverrideEntry)",
		container.NewHBox(
			widget.NewButton("Mutate struct + OverrideEntry", func() {
				n := time.Now().Second() % 60
				cfg.Name = fmt.Sprintf("mutated-%02d", n)
				cfg.Port = 7000 + n
				tr := true
				cfg.OptTri = &tr
				cfg.Level = LogLevelWarn
				cfg.ModeFast, cfg.ModeSafe = false, true
				host := "mutated.host"
				cfg.PtrHost = &host
				cfg.Hosts = []string{"alpha.host", "beta.host"}
				for _, fn := range []string{"Name", "Port", "OptTri", "Level", "ModeFast", "ModeSafe", "PtrHost", "Hosts"} {
					fgu.OverrideEntry(fn)
				}
				logf("mutated 8 fields + OverrideEntry — entries above changed; NO 'onchange' lines must appear")
			}),
			widget.NewButton("Nil the tri-state + sync (expect 'default')", func() {
				cfg.OptTri = nil
				fgu.OverrideEntry("OptTri")
				logf("OptTri set to nil in the struct — the select must now read 'default' (FG4)")
			}),
			widget.NewButton("Reset (ResetStruct)", func() {
				fgu.GetWidget(wesktop.ResetStruct)
				logf("ResetStruct: fields cleared, dropdown + tri-state must CLEAR, no onchange lines")
			}),
		))

	onchangeCard := widget.NewCard("3. User interaction — onchange MUST log (with the FIELD type)",
		"FG5: typed dropdown args + per-member group fanout; P0-3 signature contract",
		newWrappedLabel(
			"Type in Name/Port, toggle Verbose/radio/checks, pick a Log level\n"+
				"or the tri-state select: each fires a line in the event log.\n\n"+
				"Radio 'Mode' and check 'Features' fire BOTH member callbacks\n"+
				"(the one selected true and the one now false)."))

	submitCard := widget.NewCard("4. OnSubmit swap (FG8)",
		"confirm in ANY presentation — flat dialog, tabbed Ok, embedded form buttons",
		widget.NewButton("Swap handler A ⇄ B", func() {
			onB = !onB
			if onB {
				fgu.OnSubmit = handlerB
				logf("OnSubmit → handler B — confirm in any presentation to see it run")
			} else {
				fgu.OnSubmit = handlerA
				logf("OnSubmit → handler A")
			}
		}))

	badCard := widget.NewCard("5. Bad inputs (FG9) — check the console",
		"nil / int / nil-pointer / by-value struct / wrong-arg onchange / unexported embed",
		container.NewHBox(
			widget.NewButton("Build bad-input form", func() {
				bad := wesktop.NewFormGenDialog([]interface{}{
					nil,
					42,
					(*ServerConfig)(nil),
					ServerConfig{},
					&badSigCfg{Age: 7},
					&unexpEmbedCfg{Own: "x"},
				}, "Bad-input form", "OK", "Cancel", nil, w, fyne.NewSize(200, 100))
				bad.GetDialog(wesktop.KeepStruct).Show()
				logf("bad-input form shown: it must contain ONLY 'Age' + 'Own' — the console holds 5 WARN skip/disable lines")
			}),
		))

	dcAttached := false
	dcCard := widget.NewCard("6. DataConnector mode — two-way worker/UI, zero fyne.Do in the worker",
		"UI→worker: confirm publishes + the worker pulls a tagged-field copy via GetData. worker→UI: the worker posts to its own publisher + mutex, a UIReceiverBase coalesces and paints on the UI thread",
		container.NewVBox(
			widget.NewButton("Enable DataConnector + attach listener", func() {
				if dcAttached {
					logf("listener already attached — AddListener does not dedupe, so re-adding would double the signals")
					return
				}
				dcAttached = true
				fgu.EnableDataConnector()
				fgu.AddListener(dcL)
				logf("DataConnector ON — confirm the form now: the round trip runs, the label below updates")
			}),
			resLabel,
			newWrappedLabel("The line above is painted by a wesktop.UIReceiverBase (its OnData runs on the UI goroutine, coalesced). "+
				"The worker only pulled a copy and posted to its own publisher — it never touched Fyne or called fyne.Do. "+
				"Press 'Swap handler' too: OnSubmit keeps working (the snapshot/publish is not the user callback).")))

	worker7Label := widget.NewLabel("FormGenWorker: not started")
	worker7 := wesktop.NewFormGenWorker[ServerConfig, fwReport](fgu,
		func(cfg ServerConfig, _ context.Context) fwReport {
			return fwReport{fmt.Sprintf("job done — %s:%d level=%d owner=%s", cfg.Name, cfg.Port, cfg.Level, cfg.Owner)}
		},
		func(r fwReport) { worker7Label.SetText(r.text) })
	worker7Card := widget.NewCard("7. FormGenWorker — the same round trip in 5 lines",
		"confirm → typed snapshot pull → job on a worker goroutine → result painted on the UI thread: no channels, locks or fyne.Do in user code",
		container.NewVBox(
			container.NewHBox(
				widget.NewButton("Start worker", func() {
					worker7.Start()
					logf("FormGenWorker started — confirm the form: the label below repaints on its own")
				}),
				widget.NewButton("Stop worker", func() {
					worker7.Stop()
					logf("FormGenWorker stopped — Latest() stays available, Start again re-wires it")
				}),
			),
			worker7Label,
			newWrappedLabel("Shares ONE FormGenUtility with card 6: each confirm drives both the manual wiring and the wrapped worker. Unconfirmed edits are never computed on; re-confirming while the job runs PREEMPTS it and restarts with the newest data (see the dedicated example_worker).")))

	controls := container.NewVBox(presentCard, syncCard, onchangeCard, submitCard, badCard, dcCard, worker7Card)
	logPanel := container.NewBorder(
		widget.NewLabelWithStyle("Event log", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil, logLabel)

	rightSplit := container.NewVSplit(container.NewScroll(controls), logPanel)
	rightSplit.Offset = 0.6

	split := container.NewHSplit(left, rightSplit)
	split.Offset = 0.52

	w.SetContent(split)
	w.Resize(fyne.NewSize(1250, 760))
	w.ShowAndRun()
}
