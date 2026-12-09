# MyGo 1.0 trial: should Hive move from our 0.x fork to upstream 1.0?

**Status:** trial, never lands. Branch `mygo-v1-trial` on `githubnext/mygo`
(this lane). Written 2026-12-07.
**Base:** upstream `v1.0.0-beta.4` (`12323e49`), plus the fork patches Hive
calls that port to it, one commit each.
**Other half:** the Hive Lead ported Hive's transcript to 1.0 in Hive lane
`mygo-1-trial-transcript` (commit `3589b254`, against plain beta.4). Its
results are folded in below.

## Recommendation

**Decided (Nate, 2026-12-07): port now, ship after the macOS e2e passes.**
Hive ports to 1.0 on this branch, and engine work on 0.x stops.

**Port now, ship when the Mac says so; don't own 0.x.** Start Hive's port
to 1.0 on this branch now, stop new engine work on 0.x (partial
re-rendering included), and ship Hive on 1.0 once the macOS GUI tests pass
on this branch and Hive's own e2e passes on the port. Don't wait for 1.0
final to start.

Why:

- **The performance problem 0.x has, 1.0 solved.** On 1.0 a frame costs
  what changed: flat from 4k to 24k elements, where 0.x rebuilds and lays
  out every element (20-21 ms a frame at 24k for nothing or one label, 41
  ms a key). Hive's own transcript: a keystroke 4-5 ms → 10 µs, a scroll
  step 11.4 ms → 80 µs, a streaming delta 6.3 → 0.9 ms on beta.4 and 0.5
  ms on this branch. Owning 0.x means building that ourselves: the partial
  re-rendering proposal is the start of what upstream already shipped as
  1.0, and it would leave us alone on a frozen line.
- **The fork shrinks.** Of today's 46 patches, 29 port (most clean, a few
  by hand) and one more is redesigned and on the branch (#17), 9 need
  redesigns (sketched in section 1), and 8 are gone: 6 upstream's or moot
  on 1.0, 2 without a caller (half of #7 is gone too, and half of #25 waits
  on a redesign). On Linux the ported patches add no failure, and the
  branch merges with beta.5, out a day after beta.4, without a conflict.
- **Upstream is responsive.** Bugs filed on Dec 7 were confirmed with fix
  PRs the same day, including the one Hive's port hit hardest (#2995, fixed
  here too).

What holds the ship date, not the start:

- **The Mac hasn't said yes yet, but the 7 "1.0-only" failures are
  explained and fixed** (2026-12-09, "Step 3" under section 2, macOS): they
  were the tests' own, not 1.0's. One test's alert, left up on macOS 27,
  covered the next tests' windows, and 1.0 rightly drew nothing for them.
  The full macOS run is still to come, on a Mac set aside for it.
- **Patch #2 needs its build tag** (iOS vet fails on 0.x `main` and the
  lane). Its "nothing brings the app forward" behavior also fails 12 of
  upstream's GUI tests, as it does on 0.x today: Hive's e2e can live with
  that, but MyGo's own GUI tests can't gate on the fork until those are run
  without it or marked.
- **It's a beta, with open bugs that a port this size will meet:** removed
  elements' bindings writing into freed nodes (#3045) and the diff
  viewer's parts leaking bindings (#3046), both with fix PRs open.
- **The redesigns left:** #6 Markdown find and #47 `SetReduceMotion` are
  now redesigned on the branch (`ccf0c156`, `e7400e09`/`f7bd22c5`); #14,
  #19, #24, #25's `PopupShown`, #30, #39 and #43 remain.
- **The port is a rewrite of Hive's views**, each a function that runs once
  over signals. That is the real cost, and it is Hive's, not MyGo's.

Not "port at 1.0 final": beta.5 came a day after beta.4 and merges clean,
so following the betas looks cheap, and the port's size means waiting only moves
the work later. Not "own 0.x": its performance ceiling is what Hive is
fighting, and every 0.x engine change is a change upstream will never
share.

## 1. Patch triage

Of the 46 active patches in `PATCHES.md` (and the two unnumbered commits):

| Outcome | Patches |
|---|---|
| **(a) In 1.0 or moot** | #10, #13, #18, #22, #46, #48, and the Tester half of #7 |
| **(b) Still needed, ported, on the branch** | #1, #2, #4, #5, #7 (Terminal half), #8, #9, #12, #15, #16, #20, #21, #23, #25 (Window half), #26, #27, #28, #29, #31, #33, #34, #35, #36, #37, #38, #40, #41, #44, #45, and `f2e3ffc8` |
| **(c) Still needed, redesigned and on the branch** | #6, #14, #17, #19, #24, #25 (Context half), #47 |
| **(c) Still needed, needs a redesign (not on the branch)** | #30, #39, #43 |
| **Not ported: no Hive caller** | #11, #42 |
| **Upkeep, moot** | `ee87a456` (its test files and table are gone; 1.0's table is generated) |

"Hive caller" means Hive's `origin/main` at `713fda09` (grepped read-only).
"In" gives the commit on the branch.

| # | Patch | Verdict | Evidence on 1.0 | Hive caller | On branch |
|---|---|---|---|---|---|
| 1 | Stay in the background when launched there | b, clean | 1.0 has only `MYGO_DEV_BACKGROUND`, ignored in production (`dev.go:53-62`) | `MYGO_BACKGROUND=1`: `scripts/e2e.sh:140`, `internal/app/logs.go:17`, `cmd/hive-perf/run.go:47` | `8fef8a00` |
| 2 | Nothing the app does by itself brings it forward | b, clean on #1 | no `behind.go` in 1.0 | behavior (`scripts/check-focus.sh`, `internal/app/automation_e2e.go:146`) | `2dae7df8` |
| 4 | `ui.PrewarmGPU` | b, clean | 1.0's `PrecompileShader` (`ui/precompile.go:20`) covers custom shaders only | `internal/app/app.go:636` | `beaaacd5` |
| 5 | `Secrets.NoUI` | b, clean | nothing like it in `secrets.go:72-124` | `internal/app/accounts_app.go:30,38,42`, `extensions_seal.go:42,219` | `923c72b0` |
| 6 | Markdown find (`Options.Find`, `Matches`, `TextMatches`) | **c**, redesigned | no find in `ui/markdown`; paragraphs are retained span signals (`view.go:784-875`) | `internal/markdown/markdown.go:102-177`, `find_markdown.go:42`, `find_conversation.go:151`, `find_panes.go:353`, … | `ccf0c156`: `Options.Find` is a `func() Find` (see below) |
| 7 | `Terminal.DropFiles`; `Tester.DragDataOver`/`DropData` | Tester half **a**; Terminal half b | 1.0 has `Tester.DragData`/`DropData` (`ui/tester_platform.go:149,159`); `dropFiles` still unexported (`plugins/terminal/paste.go:302`) | `internal/app/drop.go:99` | `51fb109f` |
| 8 | Code block's copy button is an icon | b, hand port | 1.0's `CopyButton` still has a text label (`ui/markdown/code.go:235-272`) | every code block | `a40e61ec` |
| 9 | Diff find highlights (`Old/NewBackgrounds`, `CollapsedLines`) + fix `61eed3e0` | b, context conflict | not in 1.0; internals there (`diffview.go:657`, `difflayout.go:368`) | `internal/app/find_panes.go:128,242-255` | `3ace52cd` (Hive calls `Refresh()` after setting backgrounds: 1.0 reads `DiffState` as it mounts) |
| 10 | `FitContent` editors out of view build no blocks | **a** | `e1e12707` (`Element.Shown`), `ui/editor/mount.go:258-266`; no per-frame build since `b3f534cb` | — | — |
| 11 | Incremental rewrap of long soft-wrapped lines | b, clean | `wrapBreaks` unchanged (`ui/editor/view.go:1336`) | **none**: every Hive editor and diff is unwrapped | not ported |
| 12 | Lock touchpad scroll gestures to their axis | b, hand port | 1.0 has no axis lock (`ui/input.go:420`); the new test fails on beta.4 | behavior | `6b436811`, tests `cd446d9a`, `99c6e50a` |
| 13 | Tester rasterizes lazily | **a** | `b3f534cb`: `present` keeps the frame, `Image()` draws on demand (`ui/tester.go:94-101,994-1004`) | — | — |
| 14 | Settle doesn't wait on endless `Loop` | **c**, redesigned | a running `Loop` keeps `needsFrame` true (`ui/engine.go:859,902-907`), so `FramePending` never clears (`ui/automation.go:87-96`) | implicit, via `--settle`; Loops in `pages.go:139`, `calls_pill.go:179`, `projci.go:153`, `meetings.go:295,383` | `1b4ffcd8`: not moot under #15, since `NonMotion` pulses and repeating timelines go on under Reduce Motion, and Hive's `MYGO_REDUCE_MOTION=0` recordings and live automation run with motion on (`TestAutomationSettlesWithEndlessLoops`) |
| 15 | `MYGO_REDUCE_MOTION=1` | b, moved | `ui/preferences.go` gone; now in `platformPreferences` (`ui/window.go:221`), real windows only | `e2e/app_test.go:645`, `screens_test.go:256` | `5636e22d` |
| 16 | `mygo-automation` in-process | b, clean | `internal/automationcli/cli.go:56` same signature | `e2e/app_test.go:50,786` | `a94bc0dd` |
| 17 | Build the pending frame before key input | **c, done** | 0.x's general case (a key against a view not yet built) is gone: 1.0 applies state at once. But `AutoFocus` still waits for the next frame's layout (`ui/focus.go:24`, `ui/engine.go:978`): a key that opens a field and the next key, typed before that frame, went to the old focus. Shown by `TestKeysBeforeTheFrameReachAutoFocus`, which fails on beta.4 | composer `AutoFocus()` (also in the port, `trial/mygo1/transcript.go:541`), `annotate.go` | `81bb1519` |
| 18 | Commit pending text edits before a window closes | **a** | edits commit at once (`ui/textedit_input.go:108-111,180`; `e8f69328` removed the queue) | — | — |
| 19 | `Window.CaptureSettled`, `Context.Capturing` | **c**, redesigned | only `conn.Capture` (`ui/window.go:142,816`) | `internal/app/seetools.go:72`; `Capturing` in `toasts.go:197`, `view.go:269`, `wayfinder.go:325` | `2277dc48`: `Capturing() Reader[bool]` |
| 20 | End file drag when a data target takes it | b, hand port | `ui/drop.go:237-242` never cleared `fileOver` for data drags | `internal/app/drop.go:166`, `attachments.go:466`; tests `drop_test.go:279-297` | `cbffa1b1` (with `Tester.DragFiles(p, paths...)`, `DropDraggedFiles`, `LeaveDrag`) |
| 21 | `Window.ShowWindowButtons` | b, clean | only `HideWindowButtons` (`window.go:149`) | `internal/app/app.go:758`, `chrome.go:70` | `bc84cd63` |
| 22 | Settle ignores deferred frames in covered windows | **a** | `bbfdff99`, `77f9a8db`; `ui/automation.go:91-92` | — | — |
| 23 | `MYGO_RELAUNCH_ENV` across relaunches | b, clean on #1 | — | `scripts/upgrade-gate.sh:110,120` | `d4f6aaab` |
| 24 | `AttachTo` panels clear of title-bar controls | **c**, redesigned | `attachedAt` gone; `engine.layoutLayer` (`ui/layer.go:362-478`) ignores the title bar | `.AttachTo` in `bgwork.go:14`, `notifications.go:325`, `projci.go:176`, `tabcard.go:57`, `annotate.go:236` | `399d8366`: in `engine.layoutLayer`, for every anchored layer |
| 25 | `Window.PopupMenuOpen`; `Context.PopupShown` | Window half b; Context half **c**, redesigned | popups are layers (`ui/layer.go:164,209`), not per-frame builds | `PopupMenuOpen`: `ext_theme.go:90,143`; `PopupShown`: `ext_theme.go:140` | `ea316b7d` (Window half), `3e3bb8fb` (Context half: `PopupShown() Reader[bool]`) |
| 26 | `MenuItem.Trailing` in macOS menus | b, menu hunk by hand | `ui/menu.go` still says system menus show the label alone | `projecthead.go:602`, `projectsidebar.go:223`, `threadview.go:248` | `7e55c455` |
| 27 | Alt+Enter inserts a newline | b, one line | `textedit_input.go:566` took Enter with no modifier only | `composer.go:335-336`, `composer_test.go:56-73` | `b2986a9d` |
| 28 | `close-window`, `reopen` automation commands | b, clean | — | `e2e/windowclose_test.go:88,108,117` | `e2bf15a3` |
| 29 | No autolink of email-like path segments | b, clean | `parser/autolink.go` unchanged | `internal/markdown/autolink_test.go:11-28` | `3a5b00e9` |
| 30 | Wrap wide Markdown table columns to the view | **c** | columns are capped (`table.go:46,84`) but never fit to the view; the 0.x patch re-ran a build on `AnimationFrame` | every Markdown table | no: sketch below |
| 31 | Automation input to an embedded `WKWebView` | b, clean on #28 | `plugins/automation/automation.go:211-219` sends to native UI only | `e2e/annotate_test.go:68-72` | `790bade5` |
| 33 | `QuitEvent.Relaunch` | b, clean | `events.go:28-35` has `SessionEnding` only | `internal/app/outbox.go:540` | `e66ba47a` |
| 34 | `PageOptions.Untrusted` turns off file-URL cross-access | b, Linux hunk moved | `Untrusted` exists (`page.go:389`) but file access is always on | `artifactthumbs.go:119,191`, `pagecapture.go:75` | `e0ef75ab` |
| 35 | Refuse an update whose bundle isn't newer (+ `f2e3ffc8`) | b, clean | `updater.go:253` checks the manifest only | `appupdate.go:71,75` | `a8775831`, `09168446` |
| 36 | `MYGO_AUTOMATION_NATIVE_KEYS=1` | b, clean on #31 | — | `cmd/hive-perf/typing.go:87,107` | `7cc7a18f` |
| 37 | `mygo.IsBackground()` | b, clean on #1 | — | `internal/app/firstrun.go:74` | `cf26e5cb` |
| 38 | `mygo build -compile-only`, `-binary` | b, clean | — | `scripts/release.sh:398-399` | `ab5b1ebd` |
| 39 | Cmd+Z passes through an empty undo history | **c** | `engine.command` falls through only for non-text or read-only editors (`ui/hooks.go:255-263`); `textedit_input.go:557` always takes Cmd+Z | `view_keys.go:76`, `menus.go:277`, `cardundo_test.go:223` | no: sketch below |
| 40 | `MYGO_DRAW_COVERED=1` | b, clean | `internal/darwin/surface.go:631` unchanged | `e2e/annotate_test.go:55`, `design_test.go:421`, `panels_test.go:291` | `0b59b2fd` |
| 41 | Load Metal symbols before the pool in `Prewarm` | b, clean on #4 | — | via #4 | `9d0812bf` |
| 42 | `Element.ScrollFreely` | **not ported** | 1.0 has no axis lock to opt out of; on the branch only #12 locks | **none**, in `origin/main` or the port's `3589b254` (Hive added it in `af1b81f5`, removed it in `372cc08c`) | — (about 30 lines on `engine.scroll`, `ui/input.go:1484`, if a 2D-panning surface needs it) |
| 43 | No tooltip flashing across adjacent edges | **c**, small | `tipState.update` shows the next tip at once while one shows (`ui/tooltip.go:252-330`) | behavior | no: sketch below |
| 44 | `WebView.Unfocus` | b, clean | `webview.go:136` has `Focus` only | `internal/app/annotate.go:143` | `b6d47ec5` |
| 45 | Timer instead of display link under `MYGO_DRAW_COVERED` | b, clean on #40 | `internal/darwin/surface.go:456` | with #40 | `d9bfaad9` |
| 46 | No per-frame allocations in `GlyphRun`, Markdown | **a** | `GlyphRun` has no callers in 1.0; the per-frame rebuild is gone (`b3f534cb`) | — | — |
| 47 | `ui.SetReduceMotion` over the desktop's | **c** | 1.0 has only the test helper `Tester.SetReduceMotion(bool)` (`ui/transition.go:1656`); preferences are pushed per window (`ui/window.go:318`). Upstream issue [#2949](https://github.com/egoist/mygo/issues/2949) asks for the same | `internal/app/settings_accessibility.go:42` (`ui.SetReduceMotion(ui.ReduceMotionSystem…)`) | reviewed in `f7bd22c5`; a main-loop callback refreshes the existing windows |
| 48 | Terminal output repaints without building the window | **a** | output invalidates rows, which repaint (`plugins/terminal/view.go:391,660-672`; `e0265cb8`) | — | — |

Where the Hive port and this triage disagreed, this is what the code says:
`ScrollFreely` (#42) has no caller anywhere; the `SetReduceMotion` on 1.0 is
`Tester`'s, not the app-wide one Hive calls (#47); #17 is not moot, as its
test shows; #9 is on the branch.

### New on the branch, not a fork patch

- `752fc6cf` **a list measures its rows at the width it lays them out at.**
  Hive's port found 78% of a streamed delta in `virtual.scrollTo → full →
  size → text shaping`. `virtual.full` asked `measure`, whose fitted width
  shapes the row's max- and min-content widths, twice more each time the
  streaming paragraph grew, for a width `place` never uses (every row is
  arranged at `rowWidth()`). Now it asks the height at `rowWidth()`.
  `TestFollowEndDeltaShapesOnce` counts it (20 shapings for 10 deltas
  before, 10 after). It is upstream issue
  [#2995](https://github.com/egoist/mygo/issues/2995), confirmed there, with
  the same fix in upstream PR #3015 (open): drop ours when it merges.
- `189ba01f` regenerates `internal/uimigrate/uiapi.go` for `ui.PrewarmGPU`.

### Design sketches for the (c) patches

- **#6 Markdown find (done, `ccf0c156`).** As built: `Options.Find` is a
  `func() Find` read as the view is made and followed by a `ui.Watch`;
  each text (paragraph, heading, cell) and code chunk is a unit that keeps
  its text, the query's matches and its selected one, and a piece's spans
  are set only as its raw spans or its highlights change. An update
  searches the units it rebuilt, a query change all units' cached text
  without shaping those whose matches stay. `ViewElement.Matches` counts.
  The sketch it followed: Port `TextMatches` and `Matches` as they are (pure
  parser code), with `Background` becoming `Style: style.Background(c)`
  (`ui/richtext.go:16-25`). `Options.Find` becomes a reader. A `ui.Watch` on
  Find and the view's text walks `st.texts` (`ui/markdown/view.go:309`) and
  the code chunks in order, writing each row a `found` signal; `piece()`
  (`view.go:1146`) and the code block's `Body` (`code.go:295`) pass
  `ui.Spans(func() []ui.Span { … })` joining the row's spans and its
  matches, so only rows with matches shape again. `Reveal` calls
  `ScrollIntoView` (`ui/scrollto.go:42`) on the row holding the current match,
  as `scrollToBlock` does (`view.go:1501`). The biggest of the redesigns, and
  Hive's find leans on it (`find_markdown.go`, `find_conversation.go`).
- **#14 Settle with endless loops (done, `1b4ffcd8`; see `PATCHES.md`).** The sketch it followed: Give `FrameLoop` an `endless` flag, set
  when an `Animated` plays with `RepeatForever` and cleared as it settles; an
  `engine.onlyEndless()` says nothing but endless loops asks for frames; in
  sight, `FramePending` is `(asked && !onlyEndless()) || unshown ||
  deferred`. May be unneeded: Hive's e2e sets `MYGO_REDUCE_MOTION=1` (#15),
  under which 1.0's `Loop` stops unless it is `NonMotion`.
- **#19 `CaptureSettled`, `Capturing` (done, `2277dc48`; see `PATCHES.md`).** The sketch it followed: `windowHost.captureSettled` beside
  `capture` (`ui/window.go:816`), on `conn` (`:142`): clear `e.hovered`, set
  `e.instant`, set a `capturing` flag that `tipState.update`
  (`ui/tooltip.go:252`) and `startExit` (`ui/transition.go:1303`) honor, frame,
  rasterize, restore. `Context.Capturing` becomes a `Reader[bool]` on an
  engine signal, bound by views (`.Hidden(c.Capturing)`), since nothing
  rebuilds per frame to check it.
- **#24 `AttachTo` clear of title-bar controls (done, `399d8366`; see `PATCHES.md`).** The sketch it followed: In `engine.layoutLayer`
  (`ui/layer.go:362`), once a layer's side and box are final: take the
  controls' areas from `e.titleBar(h)` (`ui/zoom.go:194`), padded by
  `l.place.margin()`; on overlap flip the side (updating it for
  `AttachedPlacement`), else move below or beside the area, clamped. Skip fill
  layers and point layers (context menus). One hook covers popovers,
  tooltips, menus, selects and `ui.AttachTo`. Hive's callers move to 1.0's
  `ui.AttachTo(target, Placement, fn)` (`ui/overlay.go:114`) anyway.
- **#25 `Context.PopupShown` (done, `3e3bb8fb`; see `PATCHES.md`).** The sketch it followed: A count signal on the engine, raised in
  `pushLayer` (`ui/layer.go:164`) and lowered in `popLayer` (`:209`), leaving
  out toasts (`layerTop`) and the inspector (`layerUncounted`); `PopupShown`
  reads it, so Hive's `ext_theme.go:140` reads it in a `Watch`.
- **#30 Table columns fit the view.** In `table()` (`ui/markdown/table.go:119`),
  let the ScrollX column stretch with `MinWidth(0)`, read its width with
  `col.Size()` (`ui/elsize.go:28`), and make `fitted :=
  ui.NewMemoFunc(func() []float32 { … fitColumns(w, width-2, em(6)) …
  }, slices.Equal)`; cells read `fitted` in their `style.Dynamic` (`:153`).
  `fitColumns` ports as it is.
- **#39 Undo passes through.** In `engine.command` (`ui/hooks.go:260`), fall
  through also for `undo`/`redo` (`textEdit.Command` declines them on an empty
  history, `textedit_input.go:663-670`); on the key path, guard
  `textedit_input.go:557` (and Ctrl+Y, `:559`) with a non-empty history and
  return false otherwise, so `shortcutFor` (`ui/input.go:1260`) gets it.
- **#43 Tooltip flashing.** In `tipState.update` (`ui/tooltip.go:252`), when a
  tip shows and the pointer chose another element less than 120 ms after
  hovering began, keep the old tip and `e.schedule` an update at 120 ms,
  cancelled by the next update.
- **#47 `ui.SetReduceMotion`.** The reviewed port (`f7bd22c5`) applies
  the override as a window reads the desktop preferences. A change posts
  a main-loop refresh through MyGo's existing live-window list. Testers
  sample the setting at frame boundaries. Release counter-native grows
  by 16 bytes on darwin/arm64 and 4,096 bytes on linux/amd64. The hello
  webview binary has the same size on both targets as before the patch.

## 2. The beta's state

### Linux (workbox)

Run on workbox (Ubuntu 24.04, x86-64, 8 cores, Go 1.27.4) at the brief's
change of plan, to keep load off the Mac. No Docker there, so the Linux GUI
tests ran natively under `xvfb-run -a dbus-run-session --`, as upstream's CI
runs them, after installing what the container would have:
`libwebkit2gtk-4.1-0` (0.x), `libwebkitgtk-6.0-4` (1.0 moved Linux to GTK 4
and WebKitGTK 6.0), and GStreamer's `libav` and `bad` plugins.
"Lane" is this branch at `189ba01f` (the commits after it touch only this
report and its files).

| Check | 0.x `main` (`ebea6a01`) | beta.4 | Lane |
|---|---|---|---|
| `go build ./...`: linux, darwin, windows | pass | pass | pass |
| `go vet ./...`: linux, darwin, windows | pass | pass | pass |
| `go vet -tags mygo_noinspector ./...` | pass | pass | pass |
| `GOOS=js GOARCH=wasm go vet` (all but the CLI) | pass | pass | pass |
| iOS vet (Xcode) | see macOS below: **fail** | pass | **fail** |
| Android vet | not run (no NDK on workbox) | not run | not run |
| `go test ./...` | 1 failure | 4 failures (3 once GStreamer's libav is in) | 2 failures |
| Linux GUI tests (`MYGO_E2E=1`) | 192 pass, 1 fail, 56 skip | 190 pass, 10 fail, 53 skip | 190 pass, 10 fail, 53 skip: **the same 10 as beta.4** |
| macOS GUI tests | see macOS below | see macOS below | see macOS below |

What failed, and whose it is:

| Failure | 0.x | beta.4 | Lane | Reading |
|---|---|---|---|---|
| `plugins/terminal/internal/pty` `TestClose` ("the process outlived its terminal") | fail | fail | fail | this machine |
| e2e `TestTextLanguage` | fail | fail | fail | this machine |
| `internal/text` `TestBreakAllEngine/devanagari` (a caret outside its line) | pass | **fail** | **fail** | **1.0 only**, same machine and fonts: a 1.0 regression in break-all for Devanagari, or an expectation tied to newer fonts; not investigated |
| `internal/uimigrate` `TestUIAPI` (`uiapi.go` out of date) | pass | **fail** | pass | beta.4 shipped a stale table; upstream regenerated it in `a110e00b` (beta.5); the lane regenerates it too (`189ba01f`) |
| `ui/video` (10 tests, "Internal data stream error") | — | fail, then pass | pass | GStreamer's decoders weren't installed |
| e2e: 7 tests of assistive technology (`TestAccessGrid`, `…KeyShortcuts`, `…ListBox`, `…DescribedByErrorOrientationSearch`, `…LandmarksAndLiveRegions`, `…BusyAndCurrent`, `…ControlsPopupSortSelected`), 6 of them by their one-minute guard | pass (GTK 3) | **fail** | **fail** | 1.0 only: 1.0 reads GTK 4's AT-SPI; workbox has GTK 4.14, and the suite itself says it reads less "before 4.18" (`access_focus_linux_test.go:39`). Probably the machine; unconfirmed without upstream's Debian 13 image |
| e2e `TestAutoHideMenuBar` (F10 shows no menu bar), `TestTitleBarRoomFollowsButtons` (103 px of the title bar unaccounted for) | pass | **fail** | **fail** | 1.0 only, GTK 4 under Xvfb with no window manager; unconfirmed |
| `ui` `TestPointerScrollSwipe`, `ui/editor` `TestShiftWheelScrollsSideways`, `plugins/terminal` `TestHorizontalScrollPassesToOuterHandler` | — | pass | pass at the tip | failed at `6b436811` (#12's axis lock), fixed on the branch (`cd446d9a`, `99c6e50a`), as the 0.x patch fixed its tests |

So on Linux the patches add no failure, and 1.0 brings four of its own (one
in text, three in GTK 4 windows) beside seven of assistive technology that
are likely this machine's older GTK.

### macOS (Nate's Mac)

Run on Nate's Mac (Apple silicon, macOS 27.2, Xcode's iPhoneOS 27.2 SDK, Go
1.27.4), at his go-ahead, on the lane at `d2f0499e`, plain beta.4 and 0.x
`main` (`ebea6a01`), each in a worktree of its own. That was before the
#6 and #47 redesigns landed on the branch (`ccf0c156` to `ae93467d`),
which this run doesn't cover. The Mac was in use: the
GUI tests' windows shared the screen with other apps the whole time.

| Check | 0.x `main` | beta.4 | Lane | Lane without #2 (diagnostic) |
|---|---|---|---|---|
| iOS vet (the AGENTS.md line) | **fail** | pass | **fail** | — |
| `go test ./...` | 1 failure (`TestListBuildInputs`) | 2 failures (`TestListBuildInputs`, `TestUIAPI`) | **pass** | — |
| macOS GUI tests, 252 (`MYGO_E2E=1 go test ./internal/e2e`) | 18 failed of the first 172, then a panic | 14 of 172, then a panic | 23 of 172, then a panic | — |
| … the 31 that failed anywhere, again | — | 13 fail | 18 fail | **13 fail: beta.4's 13** |
| … the 80 after the panic (with it skipped) | 8 fail | 1 fail | 15 fail; 8 on a rerun | 1 fail: beta.4's |
| Release sizes (the AGENTS.md build line, native) | counter-native 10,277,154; hello 9,952,690 | — | counter-native 9,471,474 (−7.8%); hello 9,953,138 (+448) | — |

Every GUI run stopped at the same panic: `TestFlyoutFitNativeContent` reads
a page that is nil once its wait has failed (`fit_content_test.go:35`).
That is a test's bug, in 0.x and 1.0 alike. It ended each run after 172
tests, so the 80 after it ran apart, with it skipped. The failures were run
a second time on beta.4, on the lane, and on a copy of the lane with patch
#2 reverted. That copy was a local diagnostic, never pushed.

What failed, and whose it is:

| Failure | 0.x | beta.4 | Lane | Whose |
|---|---|---|---|---|
| iOS vet: `internal/darwin/behind.go:42: undefined: Backend` | fail | pass | fail | **Fork patch #2** (`64ea5f73`): its new file is tagged `darwin`, while the package's other files are `darwin && !ios`. It is broken on 0.x `main` today too, and the fix is its build tag |
| GUI: `TestClick`, `TestFirstClick`, `TestUserInitiated`, `TestHideInFrame`, `TestContentWindowTextSelection`, `TestPanel`, `TestPanelNativeUI`, `TestContentWindowResizeRightAfterFrame`, `TestRichTextEditor`, `TestSessionState`, `TestSessionStateHiddenWindow`, `TestTabFocusesLinks` (12) | fail | pass | fail, twice | **Fork patch #2** ("nothing the app does by itself brings it forward"): with it reverted, the lane passes all 12. These upstream tests expect the test app to come forward while another app is in front, which is what #2 stops on purpose, for Hive. They fail on 0.x `main` today too |
| GUI: `TestDockMenu`, `TestMenuActivation`, `TestContentWindow` ("a frame after the label changed never happened"), `TestContentWindowTextKeys`, `TestContentWindowComposingReturn`, `TestContentWindowAccessibility`, `TestContentWindowVibrancy` (7) | pass | fail, twice | fail, twice (also without #2) | **1.0 on this Mac.** 0.x passed them in the same session. Most wait for a native UI window's frame or input that never comes. 1.0 draws no frames for a window out of sight (`77f9a8db`), and on a screen in use the test windows may be covered. Likely the busy screen meeting 1.0's occlusion, **not confirmed**: they need a run on a Mac at rest. Hive leans on all of these: menus, the Dock menu, typing, input methods, frames |
| GUI: `TestDialogFromClick`, `TestDocumentWindow`, `TestNativeGlassOverWebView`, `TestContentWindowEditMenuEnabled`, `TestDraggableByDragging`, `TestConsumeActivationClick` (6) | fail | fail | fail | this Mac's session, or the tests: they fail on 0.x too |
| GUI: `TestFlyoutFitNativeContent` (panics) | fail | fail | fail | the test (above), 0.x and 1.0 |
| GUI: `TestTrayPopoverToggle` | fail | fail | fail | upstream's known flake ([#2459](https://github.com/egoist/mygo/issues/2459)) |
| `cmd/mygo` `TestListBuildInputs` | fail | fail | pass | **this trial's setup**: the 0.x and beta.4 worktrees were under `/tmp`, which macOS resolves to `/private/tmp`, and the test compares the paths as strings. The lane, under `/Users`, passes |
| `internal/uimigrate` `TestUIAPI` | pass | fail | pass | beta.4's stale table, as on Linux |
| GUI, once only, passing on a rerun: `TestBackgroundThrottling`, `TestGlass`, `TestMessageButtonRoles`, the four `TestChild…Above…`/`…OrderByFocus`, `TestContentPolylineFrames`, `TestContentWindowAnimationFrames`, `TestContentWindowObserved`, the four `TestContentWindowWebView…`, `TestWindowActive`, `TestDragRegionMovesWindow`, `TestWindowHiddenBuildsAsItHides` (lane); `TestCloseInFrame`, `TestContentWindowInputMethod`, `TestNativeDataRepresentations` (0.x, not rerun) | | | | flaky on a screen in use |

**On the Mac, the lane adds no failure of its own.** Everything that fails on
the lane and not on beta.4 is fork patch #2, and it fails the same way on
0.x `main` today. What 1.0 brings is 7 GUI tests that 0.x passes on the same
screen. Until a run on a Mac at rest says whether they are the busy screen
or 1.0, they hold the ship date.

### Step 3: the macOS failures settled (2026-12-09)

Worked test by test on Nate's Mac (macOS 27.2), in single runs and small
groups, while the Mac was in use. Partway through, its displays changed:
a Studio Display became the main display, with the built-in beside it.
The full run started at `bf2c131c` and was stopped at test 57 of 252, when
Nate needed the screen back. It had 52 passes, 4 skips and 1 failure.
GUI runs resume on a Mac set aside for them.

**One cause behind most of it.** On macOS 27 an NSAlert draws in a child
`AppKit._NSGlassEffectWindow`. The `_NSAlertPanel` itself never reaches
the window server, and its `occlusionState` is 0x2000, without the visible
bit. `TestDialogFromClick` checked that bit, so its two message cases
waited out their minute and failed. Neither dismissed its alert. The
app-modal one, 410×326 at the screen's centre, then covered every later
test window of 400×300 or less, also centred, and 1.0 rightly draws no
frames for a covered window (`77f9a8db`). Its modal session also kept the
menus from the tests after it. All the surface's timers and its display
link run in the common run-loop modes, so the modal session alone stops no
frames. The old binary reproduces it: `TestDialogFromClick` then
`TestContentWindow` fails with the trial's "a frame after the label
changed never happened", and `TestDockMenu` with "clicking the Dock menu
item did not reach its handler". How far the cascade reached varied by run
(later tests' keys probably dismissed the alert sooner), which is why 0.x
seemed to pass some of these.

Status: **fixed** means the fix landed and the test passed here in single
runs or small groups. **Verdict** means not fixed, with the reason.

| Test | Cause | Fix / verdict | Status |
|---|---|---|---|
| `TestDialogFromClick` (message cases) | macOS 27's alert shows through its glass child window, never saying it's visible | `b854c057`: `TestModal` counts a child window on screen | fixed |
| `TestDockMenu`, `TestMenuActivation`, `TestContentWindow`, `TestContentWindowTextKeys`, `TestContentWindowComposingReturn`, `TestContentWindowAccessibility`, `TestContentWindowVibrancy` (the "1.0-only" 7) | the leftover alert above, covering their windows; not 1.0 | `b854c057`; `ea4f3c40` fails the test that leaves a dialog running, by name, and dismisses it (`TestLeftBehindDialog`) | fixed: pass alone, and in the full run's order after `TestDialogFromClick`, and after it fails on purpose |
| `TestDocumentWindow`, `TestNativeGlassOverWebView`, `TestContentWindowEditMenuEnabled`, `TestDraggableByDragging`, `TestConsumeActivationClick` (failed on 0.x too) | the same leftover alert | as above | fixed |
| `TestMessageButtonRoles`, `TestGlass`, `TestContentWindowObserved`, `TestCloseInFrame`, `TestContentWindowInputMethod` (once only) | the same: each ran after `TestDialogFromClick` | as above | fixed: 3 of 3 passes |
| `TestFlyoutFitNativeContent` (the panic) | `waitSize`'s failure message read a nil page of native UI; the wait failed only after the leftover alert | `a324ecf8`: says there's no page | fixed |
| `TestFlyoutFitNativeContentHidden` | the same helper | `a324ecf8` | **fix written, not run here** |
| `TestClick`, `TestFirstClick`, `TestUserInitiated`, `TestHideInFrame`, `TestContentWindowTextSelection`, `TestPanel`, `TestPanelNativeUI`, `TestContentWindowResizeRightAfterFrame`, `TestRichTextEditor`, `TestSessionState`, `TestSessionStateHiddenWindow`, `TestTabFocusesLinks` (#2's 12) | fork patch #2 keeps the app behind, which upstream's tests don't expect | `02b58379`: `darwin.TestSetStaysBehind`, off in e2e's `TestMain` | fixed: all 12 pass |
| `TestStaysBehindAnotherApp` (new) | checks #2 itself, in a process launched behind (`MYGO_BACKGROUND=1`) | `02b58379` | passes; with #2 off it reports all four checks |
| `TestBackgroundThrottling`, `TestContentPolylineFrames`, `TestContentWindowAnimationFrames`, the four `TestChild…Above…`/`…OrderByFocus`, `TestNativeDataRepresentations` (once only, before the dialog) | not reproduced | verdict: the busy screen | 3 of 3 passes |
| `TestPanelHoverWhileInactive`, `TestContentWindowResizeFromFirstFrame`, `TestContentWindowWebViewTab`, `…EditMenu`, `…UnhandledKeys`, `…UnhandledKeysInFrame`, `TestWindowActive`, `TestDragRegionMovesWindow`, `TestWindowHiddenBuildsAsItHides` | not reproduced | verdict: the busy screen | 3 of 3 passes |
| `TestTrayPopoverToggle` | upstream's flake [#2459](https://github.com/egoist/mygo/issues/2459), rare on macOS 26 but every run on macOS 27 here. The menu bar draws the icon pressed and holds the press, and the app's local `NSEvent` monitor doesn't reliably see presses once the menu bar is involved. The harness waits for each press, so it hangs. `tray.Bounds()` is right | **not fixed**: not waiting for the icon's press gets both open-and-close rounds passing, but presses on the test's own window then go missing too. The harness needs a signal other than the app's local monitor | open: upstream's, on macOS 27 |
| `TestContentWindowWebViewRoundedScaled` | failed 1 of 3 (new): "the window did not show on screen in 1m0s", then the page's two animation frames never ran. That was at 09:35, as this Mac's displays changed | verdict: the machine | 2 of 3 passes |
| `TestChildWindowFollowsFullScreenParent` | new in the partial full run: "the parent out of full screen never happened" | **not started** | — |
| `internal/text` `TestBreakAllEngine/devanagari` | passes on macOS (Core Text); failed on Linux (Pango) | **Linux only, for later** | — |
| Windows CI: `ui` `TestAutomationSettlesWithEndlessLoops`, `TestFileDragEndsAtDataTarget`, `TestMenuSeparatorStyle` | Windows' clock moves in ticks, so frames run back to back shared a time; `/tmp/a` isn't absolute there; a 1-DIP line sampled above itself | `6da80448`, `bb4e18d2`, `99728a2f` (upstream `029d0003`'s hunk) | landed; reproduced and fixed on macOS with a truncated clock; Windows CI pending at writing |

Still to do on the dedicated Mac: the full run, once, with
`TestFlyoutFitNativeContentHidden` and `TestChildWindowFollowsFullScreenParent`
read in it. Leave `TestTrayPopoverToggle` failing until #2459 has a harness
that doesn't depend on the local monitor.

### Upstream issues that would bite Hive

Upstream moves fast and answers within the day: of the bugs below filed on
Dec 7, most were confirmed with a fix PR the same day, and beta.5 shipped on
Dec 8, a day after beta.4 (this branch merges with it without a conflict:
`git merge-tree` of `HEAD` and `bd9a7409`). Open ones that touch what Hive
does:

| Issue | What | Hive exposure | State |
|---|---|---|---|
| [#2995](https://github.com/egoist/mygo/issues/2995) | A List row is measured for widths it isn't laid out at | the transcript's streaming (78% of a delta in the port) | confirmed; fix PR #3015 open; on this branch as `752fc6cf` |
| [#3045](https://github.com/egoist/mygo/issues/3045) | A Show, For or Dynamic inside a removed element writes into its freed node when it runs again (panics, writes into another element, hangs) | any view that removes elements holding Show/For: likely in a port this size | confirmed; fix PR #3055 open |
| [#3046](https://github.com/egoist/mygo/issues/3046) | A diff viewer's parts (annotations, separators) and the editor's blocks keep their bindings after they go | Hive's diffs and editors (no `RenderAnnotation` today, but the editor's blocks too) | confirmed; fix PR #3055 open |
| [#2949](https://github.com/egoist/mygo/issues/2949) | No runtime override of the OS's Reduce Motion | Hive's own Motion setting (#47) | open, no answer |
| [#2809](https://github.com/egoist/mygo/issues/2809) | `OnTextKey` on a `SearchField` never sees keys | Hive uses `OnTextKey` in 5 places (`find_bar.go:53`, `search.go:294`, …) and `SearchField` in 10: check each in the port | open |
| [#2950](https://github.com/egoist/mygo/issues/2950) | Paint-only animation gaps, including a text cursor's blink rebuilding the input | the composer's caret | open, filed against 0.10, said to be on main |
| [#2128](https://github.com/egoist/mygo/issues/2128) | O(n²) shaping cliff in very long rich-text paragraphs | long replies, the notes editor | reproduced upstream, open |
| [#1471](https://github.com/egoist/mygo/issues/1471) | In a virtual list, a long Markdown reply is one row, built whole, and a selection is lost as rows recycle | the transcript (one row a message) | open since Nov 7 |
| [#3051](https://github.com/egoist/mygo/issues/3051) | Theme switch cross-fades ignore `DisableAnimations` | theme changes in tests and screenshots | confirmed, fix said done |

Linux only, not Hive's platform but this trial's: Ubuntu 24.04's GTK 4.14 is
older than the 4.18 that upstream's accessibility tests read (see above).

## 3. Performance

**Where:** workbox, Linux, x86-64, no GPU: `ui.Tester`, headless, which
lays out and paints to a scene and draws pixels only when asked, so these
are the engine's own costs (build, layout, paint), not Metal's. Medians of
6 runs (`-count 6`). **Work counts first**; milliseconds second.
`MYGO_FRAME_STATS` logs real windows' frames and doesn't apply to a
`Tester`. The fixtures are the same on both sides (`trial0x_bench_test.go`,
`trial1x_bench_test.go`): upstream's frame-cost fixture, n rows of a label
and a button (four elements a row) under a text input, not virtualized,
in an 800×600 window; 1,000, 3,000 and 6,000 rows are 4k, 12k and 24k
elements.

The engines count different things: 0.x builds the whole view each frame,
so its work is views built, elements built and elements laid out; 1.0 runs
views once, so its work is bindings run, nodes measured, texts shaped and
nodes painted.

| Frame | Elements | 0.x work | 0.x | 1.0 work | 1.0 |
|---|---|---|---|---|---|
| Nothing changed (a frame asked for) | 4k / 12k / 24k | 1 build: 4,004 / 12,004 / 24,004 elements built and laid out | 1.09 / 8.75 / 20.3 ms | no frame: 0 bindings, 0 measured, 0 painted | 4.3 / 4.3 / 4.4 µs |
| One label changed, in view | 4k / 12k / 24k | 1 build: every element built and laid out | 1.20 / 9.05 / 21.5 ms | 1 binding, 3 measured, 1 shaped, 5 painted, 16 subtrees reused | 13.5 / 13.8 / 14.0 µs |
| One label changed, out of view | 4k / 12k / 24k | the same as in view | 1.14 / 8.70 / 20.9 ms | 1 binding, no frame | 4.6 / 4.5 / 4.4 µs |
| A key typed in the input above the rows | 4k / 12k / 24k | 2.5 builds a key: 10k / 30k / 60k elements built, 6k / 18k / 37k laid out | 2.20 / 16.6 / 40.8 ms | 1 binding, 1 frame, 1 shaped, 3 painted | 7.5 / 7.5 / 7.6 µs |
| A row appended to the rows (a column, not a List) | 4k / 12k / 24k, growing a row an op | 1 build: 7.6k / 12.5k / 24.2k built, 5.8k / 12.3k / 24.1k laid out | 2.66 / 9.31 / 21.1 ms | 1 binding, 5 made, **12.8k / 22.8k / 42.9k measured**, 2 shaped | 1.29 / 2.30 / 4.40 ms |
| A key typed in a text area | 1,000 / 10,000 lines | 3 laid out | 0.73 / 0.80 ms | 1 binding, 1 shaped, 2 painted | 0.12 / 0.18 ms |
| A word streamed into a 300-word reply, last of a FollowEnd `List` | 1,000 / 3,000 rows | 1 build: 37 elements built and laid out | 0.42 / 0.43 ms | 1.5 bindings, 3 measured, 1.5 shaped | 0.41 / 0.40 ms |
| A row appended to a FollowEnd `List` | 1,000 / 3,000 rows | 1 build: 55 built and laid out | 98 / 97 µs | 2 made, 2 measured, 1 shaped | 26 / 27 µs |

What it shows:

- **On 1.0, a frame costs what changed.** Its work is flat from 4k to 24k
  elements in every case but one; 0.x's grows with the tree, 20 to 41 ms a
  frame at 24k elements, past two refreshes of a 60 Hz display, for a frame
  with nothing in it or one label changed.
- **Typing is the starkest:** 0.x builds the whole view 2.5 times a key
  (60k elements at 24k); 1.0 runs one binding and shapes one text, flat.
- **The exception:** appending to a plain column (not a `List`) measures
  every row again on 1.0 (12.8k → 42.9k nodes measured an append). It is
  still 2-5× faster than 0.x, but it grows with the rows. Hive's transcript
  is a `List`, which doesn't (2 measured an append); a long non-virtual
  column that grows (a log, a feed) would. Worth an upstream issue.
- **Streaming into a `List`** costs the same on both here, because both
  shape the 300-word paragraph with Pango on Linux and that is most of the
  frame. 1.0's count is with `752fc6cf`; without it each delta shaped the
  paragraph twice more (`TestFollowEndDeltaShapesOnce`, and 1.04 → 0.20 ms a
  Markdown delta on the Mac). The 0.x figure here is the list alone: in
  Hive, 0.x also builds the rest of the window each delta, which 1.0 doesn't.
  (`results/bench-v1.txt` holds an earlier run of this case with the reply
  growing without bound, which compared texts of different lengths; it is
  superseded by `results/bench2-*.txt`.)

**Hive's own transcript** (the Hive Lead's port, `3589b254`, 2,000 events,
median of 3, 0.x → 1.0, on plain beta.4 on workbox):

| | 0.x | 1.0 |
|---|---|---|
| A keystroke | 4-5 ms, 2 builds | 9.9 µs, 1 frame |
| A scroll step | 11.4 ms, 40 builds | 80 µs |
| A streaming delta | 6.31 ms | 0.88 ms (78% of it the row measure that `752fc6cf` removes) |
| The first build | 2.57 ms, 16.3k allocations | 3.94 ms, 38.5k allocations (the adapter's signal per row, up front) |

It re-ran on this branch at `752fc6cf`, in the same session as its 0.x and
beta.4 runs on workbox:

| | beta.4 | `752fc6cf` | 0.x for reference |
|---|---|---|---|
| A streaming delta, 2,000 events | 0.96-1.32 ms, 2.2k allocations, 25.6 measured | 0.49-0.81 ms (0.50 quiet), 273 allocations, 12.5 measured | about 0.45 ms a build |
| A streaming delta, 320 events | 0.85-1.57 ms | 0.36-0.53 ms | the gate: about 0.35 ms a build |
| A scroll step, a keystroke | 78-142 µs, 11-14 µs | unchanged | |

What is left of the delta is mostly Hive's side: about 28% is the trial's
adapter walking all 1,000 rows each delta, and about 34% is shaping the
growing reply. Hive tracks it in hive/hive#485.

Upstream's own Mac comparison, the same dashboard in both (`benchmarks/README.md`,
an M5 at 60 Hz, 3,000 rows, 33k elements), says the same on Metal: hover
60.7 → 2.5 ms, a filter click 74.2 → 7.9 ms, a sort 91.4 → 10.5 ms.

**Binary sizes** (release builds as the benchmarks make them: `-trimpath
-tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `CGO_ENABLED=0`;
darwin is arm64, cross-compiled):

| App | 0.x `main` | 1.0 (lane) | Change |
|---|---|---|---|
| `examples/counter-native`, darwin | 10,276,610 | 9,470,930 | −805,680 (−7.8%) |
| `examples/counter-native`, linux | 10,547,463 | 9,830,663 | −716,800 (−6.8%) |
| `examples/hello`, darwin | 9,952,146 | 9,952,562 | +416 |
| `examples/hello`, linux | 10,084,615 | 10,068,231 | −16,384 |

## 4. What Hive's port needs from MyGo

From MyGo, for the port to ship:

1. **The 31 fork patches on this branch** (30 commits of ported patches,
   counting `f2e3ffc8`, and #17's redesign), carried as a 1.0 fork the way
   0.x's are, moved to each beta (beta.5 merges clean).
2. **The redesigns, in the order Hive meets them:**
   - #6 Markdown find: redesigned on the branch (`ccf0c156`, see
     `PATCHES.md`); Hive's `find_markdown.go` and `find_conversation.go`
     give views a `func() markdown.Find` over signals in place of a
     `*Find` they mutate.
   - #24 `AttachTo` clear of the title bar, and #25's `PopupShown`: every
     popover near the window controls, and the extension theme.
   - #47 `ui.SetReduceMotion`: redesigned (branch `v1-redesign-47`);
     propose it upstream for #2949 rather than carry it.
   - #19 `CaptureSettled`/`Capturing`: screenshots for the agents' "see" tools.
   - #39 undo passing through, #30 tables fitting, #43 tooltips: smaller.
   - #14 settle with endless loops: check whether Hive's e2e needs it at all
     under `MYGO_REDUCE_MOTION=1` before writing it.
3. **Upstream fixes to take as they merge:** #3015 (then drop `752fc6cf`) and
   #3055 (removed elements' bindings, #3045 and #3046).
4. **A macOS run of the GUI tests on this branch on a Mac at rest**, to
   settle the 7 that fail on 1.0 on a screen in use (section 2, macOS),
   and Hive's own e2e against the port. Fork patch #2 needs its `!ios`
   build tag before iOS vet passes.

From the port itself (Hive's side, noted for scale): every view becomes a
function that runs once, with state in signals. The API moves Hive meets
first are `ui.AttachTo(target, Placement, fn)`, Point-based `Tester`
methods (`DragFiles(p, paths...)`, `DropData(p, data, ops)`, `Scroll(p,
dx, dy)`), `DiffState.Refresh()` after setting its fields, and `For`/`List`
keyed rows. The port's initial build costs more on 1.0 (2.57 → 3.94 ms,
16.3k → 38.5k allocations), mostly its adapter making a signal for every
row up front: making them as rows show, or a `ForStore` over one store,
should take that back.

## Reproducing

- Checks: `docs/proposals/mygo-1.0-trial/checks.sh <tree> <outdir>` (the
  AGENTS.md commands, GUI tests under `xvfb-run -a dbus-run-session`), on
  Linux; on the Mac, `docs/proposals/mygo-1.0-trial/mac.sh`, whose logs'
  results are in `results/mac-*.txt`.
- Frame costs: copy `mygo-1.0-trial/trial0x_bench_test.go.txt` into `ui/trial0x_bench_test.go` of a 0.x checkout
  and `mygo-1.0-trial/trial1x_bench_test.go.txt` into `ui/trial1x_bench_test.go` of this branch, then
  `go test ./ui -run '^$' -bench Trial -count 6`.
