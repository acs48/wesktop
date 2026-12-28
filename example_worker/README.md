# example_worker — FormGen ⇄ worker ⇄ UI round trip

The minimalist, dedicated demo of the whole chain: a **tabbed FormGenUtility**
collects plain data-holder struct fields, a **wesktop.FormGenWorker** runs a
job on a background goroutine, and results land back in the **UI log** — with
no channels, mutexes or `fyne.Do` written in this example at all.

## Run

```bash
go run ./example_worker          # native
cd example_worker && fyne serve  # WASM (http://localhost:8080) — drive with the MOUSE only
```

## What it shows

| Element | Behavior |
|---------|----------|
| **Run job** button | Opens the tabbed form (`Job` / `Extras` tabs come from the `tab=` tags) over `JobSettings` — string, `time.Duration`, bool, int, all `formgen`-tagged. |
| **Duration** field | Configures the fake work (500ms–30s). `default=[4s]` prefills it. |
| The worker | `NewFormGenWorker[JobSettings, JobResult](fgu, job, onResult)` + `Start()`. `job` runs on the worker goroutine and `select`s on `ctx.Done()`; `onResult` runs on the UI goroutine. |
| **Confirm** | Publishes the snapshot → the worker pulls the newest copy → the job runs → the log gets a line when it finishes. |
| **Re-confirm while it runs** | PREEMPTS the in-flight job: its context is cancelled, its (would-be) result is discarded, and the worker restarts with the newest data. The last confirm always wins — you never see a stale result. |

## Why it stays this small

`FormGenWorker` internalizes the entire pattern documented in the repo
notes: DataConnector publish-on-confirm (UI → worker, `GetData`/`FormGenCopyOf`
thread-safe pull), a coalescing inbox, the `context` preemption, and an
internal `wesktop.UIReceiverBase` for the worker → UI hop. The example is just
the struct, the pure job function, and the UI callback.

Console (stdout) carries the `logutil` pipeline: `worker` start/stop DEBUG and
the `formgen` DataConnector DEBUG/WARN lines.
