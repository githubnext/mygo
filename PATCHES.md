# Hive MyGo Fork Patches (1.0)

This repository (`github.com/githubnext/mygo`) is Hive's fork of
[`github.com/egoist/mygo`](https://github.com/egoist/mygo).

- **Upstream 1.0 base:** `v1.0.0-beta.8` (`c4f77ec2`), merged into `main` in `2e23c09f` (never rebased) on top of the patches made against `v1.0.0-beta.4` (`12323e49`). See [Merging beta.8](#merging-beta8) for the conflicts and the patches it made moot.
- **0.x patch stack ended at:** `ebea6a01` (`ebea6a013553754c432c480e4a3a267f0c331c1a`, upstream 0.x base `e577a4d7`). The 0.x root write-ups `ISSUE-47-reduce-motion-override.md` and `ISSUE-48-terminal-repaint-only.md` were dropped when `main` moved to 1.0 (they remain in history at `ebea6a01`; #47 is redesigned on 1.0 and tracked upstream in #2949, and #48 is moot on 1.0).
- **Trial branch:** `mygo-v1-trial` (tip `790e2fef`) was merged into `main` and is now retired. Detailed patch triage and benchmarks are in [docs/proposals/mygo-1.0-trial.md](docs/proposals/mygo-1.0-trial.md).

## 0.x Patch Stack Status on 1.0

Every patch from the 0.x `PATCHES.md` (#1–#48 plus upkeep `ee87a456`):

| # | Status | 1.0 Commit(s) | 0.x Commit | Summary |
|---|---|---|---|---|
| 1 | **ported** | `8fef8a00` | `1114a2e4` | macOS: stay in the background when launched there |
| 2 | **ported** | `2dae7df8`, `53085053` | `64ea5f73` | macOS: nothing the app does by itself brings it forward (`53085053` adds `!ios` tag) |
| 3 | **dropped** | — | — | `sfsymbols-mask.patch`: superseded upstream prior to fork extraction |
| 4 | **ported** | `beaaacd5`, `189ba01f` | `cf3ed83c` | macOS: prewarm GPU pipelines as the program starts (`ui.PrewarmGPU`; `189ba01f` updates `uiapi.go`, which the beta.8 merge regenerates) |
| 5 | **ported** | `923c72b0` | `971503f7` | Secrets that never show UI (`Secrets.NoUI`) |
| 6 | **redesigned** | `ccf0c156`, `4422aa11` | `a9a2fe6a` | Markdown: find in a view's text (`Options.Find` as `func() Find`, `Matches`, `TextMatches`, `ViewElement.Matches`) |
| 7 | **ported** / **moot** | `51fb109f` | `1a80b990` | Terminal half (`Terminal.DropFiles`) ported; Tester half moot (1.0 has `Tester.DragData`/`DropData`) |
| 8 | **ported** | `a40e61ec` | `29be65d6` | Markdown: a code block's copy button is an icon |
| 9 | **ported** | `3ace52cd` | `a08c371d` + `61eed3e0` | Diffs: find highlights in both texts and collapsed lines (`OldBackgrounds`, `NewBackgrounds`, `CollapsedLines`) |
| 10 | **moot** | — | `b228ce56` | `FitContent` editors out of view build no blocks (1.0 `Element.Shown`, no per-frame build) |
| 11 | **dropped** | — | `a0bf66a8` | Incremental rewrap for edits in long soft-wrapped lines (no Hive caller) |
| 12 | **ported** | `6b436811`, `cd446d9a`, `99c6e50a` | `629fd37e` | Lock touchpad scroll gestures to their starting axis |
| 13 | **moot** | — | `9cafb840` | `Tester` rasterizes frames lazily (in 1.0 `Image()` draws on demand) |
| 14 | **redesigned** | `1b4ffcd8` | `6987469b` | Automation settle does not wait on endless loops (`FrameLoop.endless`, `FramePending`) |
| 15 | **ported** | `5636e22d` | `7b1c5fbc` | `MYGO_REDUCE_MOTION=1` enables `ReduceMotion` without changing OS settings |
| 16 | **ported** | `a94bc0dd` | `e2c30555` | Run `mygo-automation` commands in-process via `plugins/automation/cli` |
| 17 | **redesigned** | `81bb1519` | `2ace9da6` | Keys typed before the frame reach the field `AutoFocus` focuses |
| 18 | **moot** | — | `b3a180fd` | Commit pending text edits before a window closes (1.0 commits edits immediately) |
| 19 | **redesigned** | `2277dc48` | `37feba71` | `Window.CaptureSettled`, `ui.Context.Capturing() Reader[bool]`, `Tester.CaptureSettled` |
| 20 | **ported** | `cbffa1b1` | `37381567` | End file drag when a data target handles the drag |
| 21 | **ported** | `bc84cd63` | `696b3dbc` | Add `Window.ShowWindowButtons(minimize, zoom)` |
| 22 | **moot** | — | `e011b9a9` | Automation settle ignores deferred frames in covered windows (in 1.0) |
| 23 | **ported** | `d4f6aaab` | `c6572410` | Preserve `MYGO_RELAUNCH_ENV` variables across macOS relaunches |
| 24 | **redesigned** | `399d8366`, `f1833c6c`, `fbefb4b9` | `0e7d581f` | Anchored layers keep clear of window title bar controls (`f1833c6c`/`fbefb4b9`: macOS test) |
| 25 | **ported** / **redesigned** | `ea316b7d`, `3e3bb8fb` | `13ccbbc3` | `Window.PopupMenuOpen` ported (`ea316b7d`); `ui.Context.PopupShown() Reader[bool]` redesigned (`3e3bb8fb`) |
| 26 | **ported** | `7e55c455` | `c8389d65` | Render `ui.MenuItem.Trailing` in macOS native menus |
| 27 | **ported** | `b2986a9d` | `1328515b` | Insert newline on `Alt+Enter` in multi-line text areas |
| 28 | **ported** | `e2bf15a3` | `98f0cbef` | Add `close-window` and `reopen` commands to automation |
| 29 | **ported** | `3a5b00e9` | `5f819666` | Do not autolink email-like file path segments in Markdown |
| 30 | **redesigned** | `1a97c1d3` | `3ff65125` | Wrap wide Markdown table columns to fit the view width |
| 31 | **ported** | `790bade5` | `87b4aac3` | Route automation input to embedded `WKWebView` on macOS |
| 32 | **dropped** | — | — | `zindex-once`: fixed upstream in `ed285c3f` (PR `#2436`) |
| 33 | **ported** | `e66ba47a` | `f44bb0bc` | Expose `QuitEvent.Relaunch` on quit listeners |
| 34 | **ported** | `e0ef75ab` | `74678562` | Add `PageOptions.Untrusted` to disable file URL cross-access |
| 35 | **ported** | `a8775831`, `09168446` | `43d387bf` + `f2e3ffc8` | Verify extracted update bundle version is newer than running app (`09168446`: `!js` tag on test) |
| 36 | **ported** | `7cc7a18f` | `16efcc60` | Route automation keys through AppKit under `MYGO_AUTOMATION_NATIVE_KEYS=1` |
| 37 | **ported** | `cf26e5cb` | `68470bc5` | Expose `IsBackground()` for apps launched in the background |
| 38 | **ported** | `ab5b1ebd` | `c6c04f5a` | Add `-compile-only` and `-binary` flags to `mygo build` |
| 39 | **redesigned** | `39c614ba` | `72a746a9` | Yield `Cmd+Z`/`Shift+Cmd+Z` when text field has empty undo history |
| 40 | **ported** | `0b59b2fd`, `0e997bbf` | `646a72bb` | Draw covered windows under `MYGO_DRAW_COVERED=1` (`0e997bbf`: macOS animation test) |
| 41 | **ported** | `9d0812bf` | `fef78d21` | Load Metal symbols before pushing autorelease pool in `Prewarm` |
| 42 | **dropped** | — | `dadfc7bb` | `Element.ScrollFreely`: no Hive caller |
| 43 | **redesigned** | `8a683c03` | `e1135e3a` | Prevent rapid tooltip flashing across adjacent element edges |
| 44 | **ported** | `b6d47ec5` | `fe851475` | Add `WebView.Unfocus` to return keyboard focus to window content |
| 45 | **ported** | `d9bfaad9` | `29d88b63` | Use timer path instead of display link under `MYGO_DRAW_COVERED=1` |
| 46 | **moot** | — | `19dfb52f` | Eliminate per-frame allocations in `GlyphRun`, Markdown (per-frame rebuild and `GlyphRun` callers gone in 1.0) |
| 47 | **redesigned** | `e7400e09`, `f7bd22c5`, `7b7750f1`, `119aa7e7` | `2b08155b` | App-wide reduced motion (`ui.SetReduceMotion`) through the existing window list |
| 48 | **moot** | — | `3cb10388` | Terminal output repaints without building the window (1.0 invalidates rows directly) |
| upkeep | **moot** | — | `ee87a456` | 0.x test/API-table upkeep (test files gone; 1.0's `uiapi.go` is generated) |

## Redesigned for 1.0

| # | Commit | 0.x commit | Summary |
|---|---|---|---|
| 6 | `ccf0c156`, `4422aa11` | `a9a2fe6a` | Markdown: find in a view's text (`Options.Find`, `Matches`, `TextMatches`, `ViewElement.Matches`) |
| 14 | `1b4ffcd8` | `6987469b` | Automation's settle doesn't wait on loops that never end (`FrameLoop` endless, `FramePending`) |
| 17 | `81bb1519` | `2ace9da6` | Keys typed before the frame reach the field `AutoFocus` focuses |
| 19 | `2277dc48` | `37feba71` | `Window.CaptureSettled`, `ui.Context.Capturing() Reader[bool]`, `Tester.CaptureSettled` |
| 24 | `399d8366` | `0e7d581f` | Anchored layers (popovers, tooltips, menus, selects, `ui.AttachTo`) keep clear of the title bar's controls |
| 25 | `3e3bb8fb` | `13ccbbc3` | `ui.Context.PopupShown() Reader[bool]` (the Window half, `PopupMenuOpen`, is `ea316b7d`) |
| 30 | `1a97c1d3` | `3ff65125` | Wrap wide Markdown table columns to fit the view width (`Element.Size`, `fitColumns`) |
| 39 | `39c614ba` | `72a746a9` | Yield `Cmd+Z`/`Shift+Cmd+Z` (and `Ctrl+Y` off macOS) when a text field's undo/redo history is empty |
| 43 | `8a683c03` | `e1135e3a` | Prevent rapid tooltip flashing across adjacent element edges (`tooltipSwitch`) |
| 47 | `e7400e09`, `f7bd22c5`, `7b7750f1`, `119aa7e7` | `2b08155b` | App-wide reduced motion through the existing window list |

### #6: what changed from 0.x

- `Options.Find` was a `*Find` the view read on every build; it is now a
  `func() Find`, read once as the view is made and then followed in a
  binding. Views sharing `Options` can still be given their own as they
  are made.
- `Find` (`Query`, `Selected`, `Reveal`), `TextMatches(text, query)`,
  `Matches(src, ext, query)` and `Theme.Found`/`FoundSelected` are
  unchanged.
- New: `ViewElement.Matches() ui.Reader[int]`, the count a view
  highlights.
- Reveal scrolls the selected match's text (or code chunk) to the center,
  with `ScrollIntoViewOptions{Align: style.Center}`.

### #14: what changed from 0.x

- Still needed on 1.0. `TestAutomationSettlesWithEndlessLoops` fails
  without it for a `ui.Loop` with motion on, for a `NonMotion` pulse
  (`Keyframes` with `RepeatForever`) with Reduce Motion on or off, and for
  a `Timeline` repeating for ever. Only a plain `ui.Loop` under Reduce
  Motion (`MYGO_REDUCE_MOTION=1`) already settled, because 1.0's Loop rests
  there.
- 0.x flagged frames asked for by `Element.Loop`. 1.0 has no per-frame
  build, so the flag is on the frame loop: `FrameLoop.endless`, set by an
  `Animated` playing `RepeatForever` keyframes and by a `Timeline`
  repeating forwards for ever. A frame asked for only by endless loops is
  marked `engine.endless`, which any other wake clears. `FramePending`
  and `Settle` ignore it. The loops still get their frames.
- No API. Hive changes nothing.

### #19: what changed from 0.x

- `mygo.Window.CaptureSettled() ([]byte, error)` is unchanged.
- `ui.Context.Capturing` was a `bool` read while a frame was built. It is
  now `Capturing() ui.Reader[bool]`, true only while the capture's frame
  is made. Views bind it: `.Hidden(c.Capturing().Get)`. With `Hidden`, the
  element comes back at once after the capture. A `Show` would remake it
  and play its Enter.
- The capture's frame: the hover is cleared (and `rehover` keeps it
  cleared during the frame), tips are hidden (the keyboard focus's tip
  too), `DisableAnimations` is on, and motion tracks finish, so elements
  that are leaving are gone. Endless loops keep going. Afterwards, the
  hover and what the view hid come back at once (also under
  `DisableAnimations`), and the window draws its next frame. `OnHover`
  hears the pointer leave and come back.
- New: `ui.Tester.CaptureSettled() *image.RGBA`.

### #24: what changed from 0.x

- 0.x did it in `attachedAt`, which 1.0 removed. 1.0 installs clearance
  when it opens an anchored layer, so it covers popovers,
  tooltips, menus drawn in the window, selects' options, combo boxes and
  `ui.AttachTo`. Fill layers and menus at a point (context menus) stay
  where they are.
- The controls' rooms come from `TitleBar` (`Left`/`Right`, `Bottom` or
  `Height`), padded by the placement's `EdgeMargin` (4 by default; 0.x used
  `windowMargin`). A panel that overlaps them first tries the other side
  of its anchor, which updates `AttachedPlacement`. Otherwise it takes
  the smallest in-bounds move that clears both sides, or stays in its
  original position if no such move fits.
- No API. Hive's callers move to 1.0's `ui.AttachTo(target, Placement,
  fn)` as part of the port.
- A title-bar change that doesn't also resize the window or lay something
  out (for example `ShowWindowButtons` while a popover is open) moves the
  panel only at the next layout.

### #25: what changed from 0.x

- `ui.Context.PopupShown` was a `bool` meaning "this frame built a popup so
  far". It is now `PopupShown() ui.Reader[bool]`: true while a popover, a
  menu drawn in the window (and its submenus), a combo box's options or a
  dialog is open and not hidden with whatever opened it. Tooltips, toasts,
  preview cards, overlays and `AttachTo` panels don't count. The signal
  is made the first time a view asks for it. Before that, nothing is
  counted.
- Hive reads it with `.Peek()` in its idle check (`ext_theme.go`'s
  `uiIdle`), or with `.Get()` in a `ui.Effect`/`Watch`.

### #30: what changed from 0.x

- 0.x read `scroll.Bounds().W` on every build and requested an
  `AnimationFrame` to re-run the table builder when the width changed.
- 1.0 sets `style.MinWidth(0)` on the `ScrollX` column in `table()`,
  reads its width via `scroll.Size()`, memoizes the available width
  (`Width - 2` for the grid border) so height-only changes from wrapping
  do not re-run `fitColumns`, and feeds cells from a `ui.NewMemoFunc`
  comparing column slices with `slices.Equal`. Columns narrow down to a
  `6em` floor and scroll horizontally past it.
- No API change. Hive changes nothing.

### #39: what changed from 0.x

- On the key path (`textEdit.editKey`), `takeBack` now returns a `bool`
  indicating whether an edit was undone or redone, so `Cmd+Z`,
  `Shift+Cmd+Z`, and (off macOS) `Ctrl+Y` return `false` when the field's
  history is empty (or the field is read-only) and fall through to
  `engine.shortcutFor`.
- On the Edit menu command path (`engine.command`), `"undo"` and `"redo"`
  now fall through to `engine.commandKey` when `*textEdit` declines them,
  enabling and invoking the window's `Cmd+Z` / `Shift+Cmd+Z` shortcuts on
  macOS while keeping them disabled when no shortcut matches.
- No API change. Hive changes nothing.

### #43: what changed from 0.x

- 0.x held `t.shown` inside `engine.showTooltip` on each frame when
  `now.Sub(t.hoverSince) < 120ms`.
- 1.0 keeps the currently shown hover tooltip layer pushed in
  `tipState.update` and schedules a switch after `tooltipSwitch` (120 ms)
  when moving directly onto another tipped element or link run. Returning
  to the shown element before 120 ms cancels the timer without hiding or
  rebuilding the tooltip layer; keyboard focus and leaving tipped elements
  still act immediately.
- No API change. Hive changes nothing.

## New on 1.0

Fixes the trial needed that 0.x has no patch for, each upstreamable on
its own.

| Commit | Summary |
|---|---|
| `752fc6cf` | **Moot in beta.8:** a virtual list measures its rows at the width it lays them out at. Upstream made the same change in `9b445241` ([#3160](https://github.com/egoist/mygo/pull/3160), fixing #3159; PR #3015 itself didn't merge). `ui/virtual.go` is beta.8's. Our test `TestFollowEndDeltaShapesOnce` stays and passes |
| `c356e52b` | A web view in a window of native UI takes no keyboard while hidden (a page's autofocus as it loads), `WebView.Focus` of a hidden one waits until it shows, and `Element.Focus`/`AutoFocus` of the content takes the keyboard back from a page (`TestContentWindowWebViewAutofocusKeepsTheKeyboard`) |
| `2d626784` | `Tester.Click` clicks a row round a label at its middle that gives its click to a control outside it (`LabelledBy`), the same on every platform: before, which of the row and the label it clicked followed where the platform's font put the text (`TestClickRowWhoseMiddleIsALabelOfAnother`) |
| `53085053` | #2's `internal/darwin/behind.go` is tagged `darwin && !ios`, as the package's other files, for iOS vet |
| `a983dd4d` | Settled capture flushes capture bindings in event handlers and resets readers created during a capture (#19). |
| `b6e17827`, `f9a83de6` | Capture in a paint callback uses the last completed frame instead of re-entering the frame (#19). |
| `71d71f59` | Settling rechecks running loops that switch between endless and finite (#14). |
| `b8902bf6` | Label click forwarding follows the node's lifetime and is cleared when `OnClick` replaces it. |
| `9f8d21e4` | Retained `PopupShown` readers reset when the window closes (#25). |
| `61a1c45c` | Anchored layers stay in bounds and clear both controls' rooms where possible; apps without anchored layers need not link the clearance logic (#24). |
| `d1a8f57c` | Native focus can reclaim the keyboard from a retired web view before its placement is removed. |
| `639ec492` | Attaching native UI no longer links settled capture; the public capture entry point asks for it (#19). |
| `eb88f393` | Closing a window without a `PopupShown` reader does not link its signal updates (#25). |
| `7eed3762` | A settled capture stops safely if reacting to `Capturing` closes the window (#19). |
| `02b58379` | #2 gets a test-only switch (`darwin.TestSetStaysBehind`): MyGo's own GUI tests run without it, as upstream's expect, and `TestStaysBehindAnotherApp` checks #2 itself in a process launched behind |
| `b854c057` | e2e: an NSAlert shows through its glass child window on macOS 27, whose own panel never says it's visible (`TestDialogFromClick`) — upstreamable |
| `6da80448`, `bb4e18d2` | Windows: #14's and #20's tests no longer lean on `time.Now()` advancing between frames or on `/tmp/a` being absolute |
| `99728a2f` | **Moot in beta.8:** `TestMenuSeparatorStyle` samples the line at its middle. It is the hunk of upstream `029d0003` and `a110e00b` (#3016), which merged clean, so the file is beta.8's |
| `ea4f3c40`, `a324ecf8` | e2e: a test that leaves a dialog running fails by name and the dialog goes (`watchLeftBehind`); a native flyout's size wait fails without reading a nil page — upstreamable |
| `93f44a6c` | A window closing disposes its components with its context current, as a frame or handler does: a cleanup calling `ui.Current` (Hive's composer giving up the keyboard) panicked only on close, inside `prepareQuit`, so the process exited 2 before `finish` and an update's `Relaunch` never reopened the app (`TestClosingWindowCleanupsHaveItsContext`) — upstreamable |
| `779c0e67` | Terminal: a family list naming no generic family ends in `monospace`, as Ghostty falls back to its own monospaced font: a family not installed fell to the system's proportional font, each letter alone in cells as wide as its widest (`TestMissingFamilyFallsBackToMonospace`). macOS's `CTFontManagerFontChangedNotification` reaches windows of native UI (`AppHandler.FontsChanged`, `surface.Conn.FontsChanged`, `Tester.FontsChanged`): the text system forgets the fonts it found (`text.System.SystemFontsChanged`) and windows lay out again, and a terminal measures its grid anew when the text system's generation moved, so a family installed while the app runs takes over (`TestFamilyInstalledLaterRemeasures`) — upstreamable |
| `135e761d` | `Element.TooltipOptions`: a tip's placement (any side, flipping like a popover; `AttachedPlacement` says where it went, for a beak) and its delay and warm time, over the default above-and-centred tip (`TestTooltipOptions`). Hive's rail names its buttons out to the right — upstreamable |
| `450efe06` | `Menu.HighlightStyle` and `PopoverMenuButtonOptions.Highlight`: a drawn menu's highlighted row takes an app's look over the theme's Accent fill, in its submenus too; muted text stays muted on it, a danger item red (`TestPopoverMenuButtonHighlight`). Hive's sidebar project menu highlights on its neutral hover pill — upstreamable |
| `55567005` | `WindowOptions.TrafficLightOffset`: a fraction of a point added to `TrafficLightPosition`, so the close button's middle lands on a half point (Hive's rail axis, x 24.5, from a 14-point button at 17.5); `TestTrafficLightPosition` — upstreamable |
| `c3a2ae89e` | Metal: a drawable whose IOSurface the system discarded draws whole (`IOSurfaceSetPurgeable` says it was empty), and a memory-pressure dispatch source (made once, one callback) forgets every drawable's age as pressure changes and draws whole while it is above normal: partial frames over discarded drawables showed cut words at old positions, rows of an earlier scroll offset and gaps to what is behind the window (Hive, a long sidebar scrolling with the disk full). `TestPartialFramesOfADiscardedDrawable`, `TestPartialFramesUnderMemoryPressure`, `TestPartialFramesOfAMaskedScroll` — upstreamable |
| `47b75bcc8` | Metal: a direct or queued submission without a drawable schedules a paced retry of the latest scene even if the UI is idle. The retry draws whole, a failed prefetch does not wait a second time on the main thread, and `MYGO_FRAME_STATS` counts drawable misses. `TestFrameRetriesWithoutDrawable`, `TestAsynchronousFrameMissResubmitsIdleScene` — upstreamable |
| `fde22e5a9` | Native UI: defer display ticks and queued GPU presents delivered by a nested native loop during build, layout or a frame. Re-arm consumed ticks after the outer update; report attempts in Tester and inspector Issues. `CompileContentRules` refuses a synchronous main-thread wait during a UI update. `TestFrameWaitsForDynamicBuild`, `TestContentRulesRejectsCompileDuringMount`, `TestInspectorReportsReentrantFrameDuringLayout` — upstreamable |
| `0d9cf891c` | `ui` + opt-in `ui/move`: `AccessInfo.Key` and `Tester.AccessByKey` / `AccessInKey` / `FindKey` / `ClickKey` (`TestTesterKeyLookupsAndClick`, `TestTesterClickKeyBlockedByModalLayer`), plus opt-in package `ui/move` (`Bind`, `Place`, `CommandItem`, `Unclaimed`, `Audit`; `TestBindReactiveEligibilityAndSingleDispatch`, `TestAuditCatchesUnclaimedDriftAndMissing`) binding controls to typed actions with reactive eligibility and headless Tester audits; 0 B growth on `examples/counter-native` — upstreamable |
| `d2ff04bca` | The Differ damages a subpixel glyph (ClearType, LCD: Windows, Linux) where the color atlas it is drawn from changed: `sameGlyphs` and `glyphsUntouched` looked for changes in the mask atlas unless a glyph was `Colored`, so one whose pixels changed in place kept its old ones on screen. Found tracing the glyph path for Hive's missing letters (not their cause: macOS draws no subpixel glyphs). Sizes unchanged (`TestDamageOfSubpixelGlyphWhereItsAtlasChanged`, both comparison modes) — queued upstream, branch `upstream-subpixel-glyph-damage` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `d9c327505` | A frame built outside one the surface asked for (a capture, an automation Settle, a window fitting its content), shown by the next frame the surface asks for, is painted again first when another window made room in the glyph atlases they share meanwhile: it was presented as built, its glyphs pointing where others are now. Captures already did so (#1920). Sizes unchanged (`TestFrameShownAfterAtlasMoved`) — queued upstream, branch `upstream-present-atlas-moved` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)); the upstream version also checks `atlasesWritten` (#750), as upstream's captures do, and its test binds the label through a `Text` (upstream's `Draw` doesn't follow signals, `10910c2d4`) |
| `9f980eaf5` | Test only: `TestSharedAtlasesAcrossRenderers` (Metal) draws with two renderers sharing one text system's atlases, one steady and one bursting new sizes, weights, shades and emoji so the atlases grow, make room and start over with frames in flight, each frame against the CPU render of its scene as built. One glyph left out differs at 79 pixels. Added while ruling out the glyph atlas for Hive's missing letters (it came back clean) |
| `98043ba60` | Testers told to keep every text system an ended Tester leaves (`keepIdleTesterTexts`) keep them past `testerTextsRoom` (256): `leaveTesterText` dropped the one `TestTestersReuseTextSystems` waits for when hundreds of earlier Testers ended in the collection it forces, and the test waited a minute in vain (CI on macOS at `0962487e1`; locally the pool read 256 idle and the system collected). Test-only path: sizes unchanged (`TestTestersKeepTheTextSystemsTheyAreToldTo` fills the room as a Tester ends, fails at once without the change) — queued upstream, branch `upstream-tester-texts-room` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `817ccaebb` | A web view takes the pointer again where what covered it went without moving a box: placements (and their `Covers`) were made again only in frames that moved boxes, so a pointer-taking element removed or made `Invisible` over a still page left it showing but unclickable until a resize (Hive's decision sheet closing). Retiring a node that takes the pointer, or flipping its `Invisible`, marks the placements dirty (`engine.coversChanged`). `TestWebViewCoverGoneWithoutMoving` — upstreamable |
| `bf38ded82` | `ui.SetFontSmoothing(false)` draws the app's text without font smoothing whatever the user's setting (Core Text fonts made unshaded: thinner, as a browser's antialiased), and `ui.SetFontFeatures(family, list)` gives a registered family house OpenType features (Hive: Inter's `cv11`), a style's own features applying after them. macOS only; nothing calls into them unless the app does — upstreamable |
| `af3d26058` | Regenerate the API list for `mygo migrate-ui` so it recognizes `ui.SetFontFeatures` and `ui.SetFontSmoothing`. |

Tests added on the branch for fork patches whose authors couldn't check
them on macOS: `TestTitleBarRoomIsTheTrafficLights` (#24's room is
where AppKit has the traffic lights) and `TestDrawCoveredRunsAnimations`
(#40: a covered window's animations run under `MYGO_DRAW_COVERED=1`).

## Merging beta.8

`2e23c09f` merges upstream `v1.0.0-beta.8` (`c4f77ec2`, 105 commits on
beta.4) with `--no-ff`. Six files conflicted:

| File | Patches | Resolution |
|---|---|---|
| `internal/darwin/window.go` (`windowDidEnterFullScreen:`) | #21 | Both: #21's `applyWindowButtons([2]bool{})` first, then upstream's hide-after-full-screen handling |
| `ui/engine.go` (`wake`) | #14 | Both: `e.endless = false` stays first (any wake clears it), then upstream's early return split around `unpace` |
| `ui/engine.go` (`frame`, twice) | #14, #19 | Both resets: `e.instant, e.keepLoops = false, false`, then upstream's `e.themeFades = e.themeFades[:0]` |
| `ui/overlay.go` (`popoverBase`, `DialogFor`, `dialog`) | #25 | Upstream's `refusable` dismiss (#3154, a refused dismissal keeps the layer), with #25's `layerPopup` kept on each layer |
| `ui/tester_more.go` (`NewTesterWith`) | #47 | Upstream's #3036 (`Preferences.ReduceMotion` holds when `TesterOptions.ReduceMotion` is false) on #47's path: `o.ReduceMotion` only turns reduced motion on, through `setPreferences`, then the Tester follows the app-wide mode |
| `ui/virtual.go` (`full`) | `752fc6cf` | Upstream's: `9b445241` (#3160) is the same fix. The patch is moot |
| `internal/uimigrate/uiapi.go` | #4, #19, #25, #47 | Regenerated (`go test ./internal/uimigrate -update`): beta.8's names plus the fork's |

Moot in beta.8: `752fc6cf` (upstream `9b445241`) and `99728a2f`
(upstream `029d0003`/`a110e00b`). No numbered patch became moot.

Rechecked without a conflict:

- `c356e52b` and `d1a8f57c` (a page keeps the keyboard only while its
  web view shows). Upstream's focus changes (#3119 `d4a58e36`, #3154
  `f1a158f0`, #3034 `268128f8`) restore the focus through `setFocus`
  inside `dynamic.run` and `FocusBind`. Our hook is in `Element.Focus`,
  which `AutoFocus` calls. Neither path touches the other.
- The regenerated mobile wire and `internal/bridge/bridge.js` are
  unchanged.
- Release sizes (`-trimpath -tags mygo_noinspector -s -w`, darwin/arm64):
  counter-native 9,471,650 to 9,572,354 B, and hello 9,953,282 to
  9,970,146 B. Upstream alone grows by the same amount (section contents
  +112.0 KB and +12.6 KB, against upstream's +111.9 KB and +12.6 KB).
  hello's file grows 16 KB because `__TEXT` crosses a 16 KB page.
| `38ba3be0` | A memo used after the component that made it went is reported in development and Tester: a `Get` or `Peek` of it (`reactive.DisposedRead`, with where it was read and where the memo was made), and a memo or effect still depending on it once the teardown that disposed it ended (`reactive.DisposedDepended`), which no read shows when the reader read it last before it went (Hive's transcripts after a pane remount). A teardown that takes the memo and all its readers, cleanups, and readers going too (an Exit) report nothing; `Tester.DisposedMemos` lists each once, the inspector's Issues too. No cost without the hooks (release sizes unchanged). `docs/ui/views.md` no longer says signals last as long as their component, and shows how to share a derived value (`TestDisposedMemo*`) — upstreamable, branch `upstream/disposed-memo-diag` |
| `dd99fd6f3`, `77aa8006c`, `19358e771`, `1fc005080`, `9787d71e1`, `871428657` | Review fixes for the disposed-memo diagnostic: wait for Watch apply, error handlers and window-layer teardown; distinguish independent roots from exiting rows and recheck revived dependencies; compile the checks out with `mygo_noinspector`; test the actual inspector hooks headlessly. Upstream branch: `upstream-disposed-memo-diag`. |
| `85ee3a749` | Keep disposed-memo diagnostic methods out of release type metadata as well as executable code. |
| `4aa4bf6b` | What `Dynamic` and `DynamicOn` make anew is counted in development and Tester, by the place the app called them, frame by frame: `Tester.Remakes` returns a `Remake` for each boundary that ran (`At`, `Cause`: `RemakeMount`, `RemakeRead`, `RemakeKey` or `RemakeSameKey`; `Runs`; nodes `Made`, with the rows a list under it mounts as the frame lays it out, `Retired` at once and `Exiting`; `Inside` for a run made by another's of the same frame, whose `Made` counts its nodes). A `DynamicOn` key that changed while printing the same (`%#v`, on a place's 1st, 2nd, 4th, 8th... change) is `RemakeSameKey`, a hint of a key equal by identity alone (a memo returning a copy). The inspector's Issues list such a place, and one making more than 100 nodes anew time after time (each within 8 frames of the last), logging each once; its own panel's boundaries are left out. Behind `inspectorBuilt`, the log on the Tester's host or the inspector: release sizes unchanged (`TestRemakes*`, `TestInspectorIssuesRemakes`) — upstream PR egoist/mygo#3399 (branch `upstream-dynamic-remakes` on iamnbutler/mygo). The upstream version differs: the inspector lists a place whose replacements go over the budget three or more times in a row, each within 250 ms of the last by the frames' clock, not within 8 frames (frames are drawn as something changes, so 8 could span seconds; `ui/mobile`'s TimePicker test tripped it), and the log finds places from the 4 nearest program counters, cached, and nests runs in linear time (a Tester of 3000 `DynamicOn` rows mounted 768% slower, now 11%). Take it on the next upstream merge. Our pointer-key fix (`f52e991e7`) is on the PR as `b5928a1f0` |
| `6d286ee1d` | A zero `ui.Store` and a zero `ui.Signal` are ready to use, as a `sync.Mutex`: a model kept by pointer holds them as fields, and a struct literal (Hive's tests' `&App{}`) needs no lazy accessor. Reads of a zero value write nothing (no new race); its first `Update`, `Set` or `Field`, on the UI's goroutine, readies it. A zero `Signal` compares with `==` where its type allows, as `NewSignal`'s, else every `Set` wakes. Both carry a `noCopy`, so `go vet` reports a copy. counter-native +304 B (each `Signal[T].Set` checks for a zero Signal's first write), hello unchanged (`TestZeroStoreAndSignal`, `TestZeroStoreFirstUpdateUnchanged`, `TestZeroValuesReadWriteNothing`) — queued upstream, branch `upstream-store-zero-value` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)). The upstream version leaves a zero `Signal` as it is upstream (every `Set` wakes, as `NewSignalFunc(v, nil)`) and without `noCopy`, which grew every app (+368 B and +128 B), and gives `Store` a `[0]sync.Mutex` for vet. Taking it on an upstream merge changes this fork's zero Signals: an equal `Set` wakes |
| `22e02c7cd` | Stores and `ForStore` compare a type with an `Equal` method (`func (T) Equal(T) bool`, or on `*T`, as `time.Time`) with it, against a shallow copy of the value last told: a part or a row of a type holding funcs or slices (Hive's toasts with their buttons' funcs) no longer counts as changed on every `Update`, which ran every row's `Select`s. An `Update` changing one item runs that row's alone, and one changing only what `Equal` ignores runs none, while the row's store still gives the new item. Found with a type assertion, never `Type.Method`; `reactive.KindOf` is generic. Sizes unchanged (`TestStoreEqualMethodCutsOffRows`: 1 `Select` run where 10 ran, `TestForStoreOfListEqualMethod`, `TestStoreRootEqualMethod`) — queued upstream, branch `upstream-store-equal` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)). The upstream version precomputes `StoreKind.cmp` (+10.7% on `Rows3000UpdateOnly/store` without it, +2.5% with) |
| `00419b2c0` | `ui.Pick(src, fn)`: `ForStore` over the items of a store of a slice that `fn` picks by index, in its order (a filter, the newest few, a sort), with each row's store the item's own in `src`, writable: a filtered list's handlers no longer look their item up by key and write back through the store (Hive's toast feed). `fn` follows the signals it reads, as a `Watch`'s compute; an `Update` that keeps the picked keys in order diffs each row's item, else the rows are placed again, and a row's `Update` that takes its item out of the picked ones removes its row. Sizes unchanged (`TestForStorePickWritesTheStore`, `TestForStorePickOrders`) — queued upstream, branch `upstream-store-pick` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `4ca90d096` | Docs: following several values with one `WatchFunc` whose compute reads them and returns `struct{}`, with a nil equal, in place of a comparable struct named for nothing else (Hive's toast clocks). No new API: compute runs again only when what it read changed, signals and memos cutting off equal values, so apply runs as often as with the struct (`TestWatchSeveralReaders` counts applies over equal Sets, cut-off memos and Selects, and a batch) — queued upstream, branch `upstream-docs-watch-several` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `2786a4500` | `Tester.Now()`: the Tester's clock, which `Context.Now`, handlers and `After`'s timers read, so a test hands an app's logic that one and never `time.Now()` (Hive's toast clock went 56 years negative mixing them once a store write woke its `Watch`). `time.Now` is the system's, so no Tester can refuse it; `docs/ui/testing.md` says why the default start (January 1970) makes a mix loud and how code reading the time outside a view takes a clock the test sets to `tt.Now`. Sizes unchanged (`TestTesterNowIsTheViewsClock`) — queued upstream, branch `upstream-tester-now` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `129742eda` | `Tester.Texts` lists what text inputs and text areas hold, typed or set by the app, as one text each where they are in the tree (a password's as its bullets); a placeholder still is none. It said it returned "the texts the window shows" but walked text nodes alone, so `HasText` of what was typed was false and tests read a field through its accessible value. No existing test changed. Sizes unchanged (`TestTextsIncludeInputs`) — queued upstream, branch `upstream-tester-texts-inputs` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)). **On the next upstream merge:** upstream's `TestComboboxBaseChoiceContinues` (#3178, after beta.8) reads an option with `HasText("status:4xx")`, which the input now matches too; the upstream branch counts the texts that are it instead (once, the input's, as the options close), and the merge needs the same change |
| `5ec5e532f` | Docs, `views.md`: one accessor of the app's model reading with `Get` serves every caller, in place of a peeking and a following twin (Hive's `hcOf`/`hcFollow`): `Get` subscribes only a binding, memo, effect or `Watch`'s compute running, and a handler, a `Watch`'s apply or a test reads the value now, reported nowhere; only a component's body is reported, reading once. `reactive.Tracking` stays unexported: an accessor that peeked when nothing tracks would read once in a body without the report. Sizes unchanged (`TestOneGetAccessorServesEveryCaller`) — queued upstream, branch `upstream-docs-get-tracking` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `5b8393a2f` | Docs, `image.md`: a `ui.ImageSource` is comparable, `==` telling pictures by identity, so a store or signal holds one as it is and a `Select` of it, which `Image` takes as it is, wakes only when the picture is another (Hive's Annotate kept `*ui.Bitmap` with a helper turning a nil one into a nil source). Identity is the right comparison, never pixels or an `Equal`: `Bitmap.Update` repaints a picture in place without a value changing. Sizes unchanged (`TestImageSourceComparesByIdentity`) — queued upstream, branch `upstream-docs-image-source-identity` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `61eccedc6` | A signal a `Placer`'s `Place` sets lays out what reads it in the same frame, inside the element too: `Place` ran in a handler whose bindings ran as it returned, while the engine still counted the element as placing (`e.windowing`), so a binding under it marked dirty was never placed again (Hive: a box bound to the room's size stayed 0 wide, then a resize behind). The element counts as placing during `Place` only, and what the bindings change has it place again in another round of the frame's layout. `docs/ui/custom-widgets.md` says so. Sizes unchanged (`TestPlaceSetsASignalInTheSameFrame`: right on the first frame and a resize, 2 places and 1 frame each, 0 nodes made) — upstream PR egoist/mygo#3390 (branch `upstream-place-signal` on iamnbutler/mygo) |
| `bf4a11ee7` | `Relayout` measures a `Placer`'s element again when its `ContentSize`'s width changed, not only its height: an element as wide as its content (a scroll view's child) kept its old width and its scroll view the old range after `Relayout`, so Hive set the `Placer` again on each resize. Only an element measured by its content since it last laid out, whose width or height is not its own, lays out again; one whose size did not change still places alone. `Relayout`'s and `Placer`'s docs and `docs/ui/custom-widgets.md` say so. counter-native +16 B, hello unchanged (`TestRelayoutMeasuresAPlacerAgain`: wider, higher, smaller each in 1 frame and 2 places, the same size in 1 place and 2 nodes arranged; `TestRelayoutOfAFixedWidthPlacesOnly`: 0 nodes measured) — queued for upstream (`upstream-placer-relayout-width` on iamnbutler/mygo, docs/proposals/upstream-queue.md) |
| `aa28896db` | Percentages of a scroll container's children are of its content box, as CSS's of their containing block (CSS 2 §10.1, §10.2, §10.5): `flex` and `layoutStack` resolved them against the room the children lay out in, unbounded along the scrolling directions, so `s.MinWidth(s.Percent(100))` and `s.MinHeight(s.Percent(100))` on a scroll view's child were 0 (Hive measured the room with a second Placer). The room stays unbounded: a child that grows is as large as its content, and a `Basis` percentage along it is still none. The fast path of a column scrolling down hands a child with a percentage height or bound to `flex`. `docs/ui/scroll.md` shows a picture centered while smaller and scrolling once larger. Sizes unchanged (`TestPercentOfAScrollViewsChild`: 3 changes in 3 frames, 0 nodes made; `TestGrowInAScrollViewKeepsItsContentSize`, `TestPercentOfAScrollingStacksChild`, `TestAZoomedPictureCentersThenScrolls`) — upstream PR egoist/mygo#3391 (branch `upstream-scroll-percent-bounds` on iamnbutler/mygo) |
| `a646a74da` | A `Placer` that places a scroll container's child from outside the container (Hive's room placing the scroll view and then its content) left it unable to scroll: the container knows how far it scrolls by laying out what it holds itself, and lays the child out again as its style says. A use to document, not a bug: `Element.Place` and `docs/ui/custom-widgets.md` say a Placer places its element's children, or elements inside plain boxes it placed (as `ui/editor` does), never a scroll container's child; give that child a Placer of its own. The guide shows a picture fitted to its room or zoomed with one Placer on the scroll view's child (with `aa28896db`, `bf4a11ee7`, `61eccedc6`). The inspector's builds log such a `Place` once for each place; release builds leave the check out. Sizes unchanged (`TestAScrollViewsChildIsPlacedFromInside`, `TestAPictureFitsItsRoomWithOnePlacer`: first frame, a zoom, a fit and two resizes in 4 frames, the scale said in the same frame, 0 nodes made) — queued for upstream (`upstream-place-scroll-child` on iamnbutler/mygo, docs/proposals/upstream-queue.md) |
| `e0b10edaf` | `MinHeight` and `MaxHeight` (in DIPs) bound the width a column stretches an element with an `AspectRatio` to, through the ratio, as CSS transfers min and max sizes to an automatic size (css-sizing-4 §4.4; WPT `block-aspect-ratio-020`): a 16:9 frame with `MaxHeight(640)` in a 1600 wide column is 1137.8×640, not 1600×640. The transferred least is capped by `MaxWidth`, the most floored by `MinWidth`; a definite `Width` is untouched (Hive's `Width(Percent(100))` with `MaxHeight` keeps the full width in CSS too). In a row an element stays as wide as its content or the row makes it, as before 1.0 (`TestAspectRatioOfABoundedHeight`). An `Image` or `Video` at its picture's size that its style bounds keeps the picture's shape, as CSS 2 §10.4's replaced elements (`cstyle.naturalRatio`): `s.MaxWidth(s.Percent(100)), s.MaxHeight(640)` fits a picture to a card. Four `TestLayoutFuzz` cases had pre-1.0's boxes off their ratio and now keep CSS's, listed in `fzCSS`. counter-native +16 B (the stretch clamp and the compose check), hello unchanged (`TestAspectRatioTransfersHeightBounds`, `TestBoundedImageKeepsItsShape`, `TestAPictureFitsACardByItsBounds`: 0 nodes made, `TestAFrameAsWideAsItsColumn`) — queued for upstream (`upstream-aspect-height-bounds` on iamnbutler/mygo, docs/proposals/upstream-queue.md) |
| `4bf7f88ea` | Follow-up of `aa28896db`: a child's own `Width` and `Height` in percentages (`s.Fill` too) along the directions a scroll container scrolls stay its content's, as before 1.0. Resolving them against the content box made a `Height(Fill)` child of a scroll view the view's height, its content overflowing it, and the view, whose range counts its children's boxes and not what overflows them, stopped scrolling (`MaxY` 0, was 300). `MinWidth`/`MaxWidth`/`MinHeight`/`MaxHeight` percentages still resolve against the content box, so `MinWidth`/`MinHeight` of 100% still make a child at least the view's size. The scroll and layout guides say so. Sizes unchanged (`TestFillInAScrollView`) — folded into upstream PR egoist/mygo#3391 |
| `94fb7d22e` | `Element.OnWidth(fn)` and `Element.OnSize(fn)`: an element's content box as the layout gives it, told before its children lay out, on its first layout and whenever it changes, so a signal `fn` sets lays out what reads it in the same frame. Before, an app learnt it from `Element.Size`, a frame late, or from a hand-built `Placer` placing one child (Hive's `widthRoom`, `sizeRoom` and `webAreaPlacer`); only `List` had `OnWidth`. As CSS's container queries, what the element holds gives it no width (`OnWidth`, `container-type: inline-size`; its height is still its content's) or no size (`OnSize`), so nothing `fn` changes changes what it hears: no layout cycle. The hook is the element's widget (`sizeHook`: `measureContent` gives the containment, `arrange` tells the size through `sizeTeller`); a `Selectable` box keeps its scope, another widget's element panics. `docs/ui/layout.md`'s "Laying out by the room given" says what needs no size (`RepeatAutoFill`, a row's shares, `Ellipsis`, bounded pictures), what `OnWidth`/`OnSize` are for, and what stays a `Placer`. counter-native +48 B (the check in `arrange`), hello unchanged (`TestOnWidthMakesColumnsForTheWidthInTheSameFrame`: columns and height right on the first frame and 3 resizes, 1 frame and 1 call each, 0 calls and 0 nodes for a height-only resize; `TestOnSizePlacesByItsSizeInTheSameFrame`, `TestOnWidthTakesNoWidthFromItsContent`, `TestOnWidthNestedAndHidden`, `TestOnWidthStyleBindingMakesNothing`, `TestOnWidthOfAWidgetPanics`, and `TestRepeatAutoFillCountsColumnsWithoutAWidth`, `TestPanesShareARowWithoutAWidth` for what needs none; told a frame late, 4 of them fail) — queued for upstream (`upstream-element-onwidth` on iamnbutler/mygo, docs/proposals/upstream-queue.md) |
| `10910c2d4` | `Element.Draw` and `DrawOver` follow the signals, memos and store `Select`s they read with `Get`: a change paints the element again, alone, with no binding run and nothing measured or laid out, as `p.Hovered()` does (Hive's undo pill countdown, check boxes and chips, and the nine `repaintOnTheme` drawings kept a `Peek` in the drawing and an `Effect` calling `Repaint` in step). The app's drawings run in a `reactive.Tracker` of their own (new, internal: told once of a change, never reruns anything), made as each first paints, kept in the node's ext record and disposed as the node retires, so registering a drawing still allocates nothing; a window closing disposes its drawings' trackers (its nodes are freed without retiring). `Peek` doesn't follow; a read not ready gives its value as it stands (`throwStatus` checks `painting`); a write is reported, as in a memo; widgets' own drawings aren't followed. The guides stop teaching `Peek` plus an `Effect` calling `Repaint`. counter-native +192 B, hello unchanged (`TestDrawFollowsWhatItReads`: a change paints the element and its 2 ancestors, 0 bindings, 0 measured, an equal Set and a Peek'd value 0 draws; `TestDrawOverAndSelectsFollow`, `TestDrawGoesWithItsElement`, `TestDrawAfterTheWindowClosed`, `TestTracker`) — queued upstream, branch `upstream-draw-follows` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `b997cce29` | `Element.Role` takes a `RoleValue`: a role, or a function, signal, memo or `Async` giving one, which it follows, as `Image` and `Themed` do (Hive's thinking row becomes a button once it has text to open, read and keyed as one, with no `DynamicOn` remaking it). ui's own widgets set roles through an unexported `setRole`, so apps whose roles are their widgets' link none of the following (calling the generic `Role` from them cost counter-native 17.6 KB); `ListElement.Role` is unchanged. Docs: `accessibility.md` shows the reader form; `windows.md` says `DragWindow` is what an element is, as `Focusable`, with a `Show`'d handle under a header for a window that moves from it at times (Hive's sidebar header, already so); `text-input.md` says a placeholder takes a reader, so a kit passing one on should too. Sizes unchanged (`TestRoleFollowsAReader`: 0 nodes made, 1 binding, Space acting as the new role; `TestRoleValueBindsNothing`, `TestDragWindowHandleWhileShown`) — queued upstream, branch `upstream-role-reader` on iamnbutler/mygo (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `1600378e4` | Docs, `data.md` and `views.md`: `ForStore` takes what `For` takes, and over a list a memo or function derives it keeps its rows, with read-only stores of their items, waking a row's `Select`s when its item changes under its key where `For` makes the row anew (Hive kept rows of memos' lists in `For`, thinking `ForStore` needed a store); and `Pick`'s count is a memo of indices that the pick returns, read for the rows and the count, picked once per change (Hive's toast feed picked twice to know it was empty). No API (`TestForStoreOverAMemoKeepsRows`: 0 rows made and 1 Select per ForStore where For makes 1; `TestPickCountFromAMemoOfIndices`: 1 pick per Update or limit change) — queued upstream, branch `upstream-derived-rows` on iamnbutler/mygo, the `Pick` count after #3413 (see [the upstream queue](docs/proposals/upstream-queue.md)) |
| `92825f158` | A `Tester`'s reports are its own: what the graph reports (`Untracked`, `OwnedWrites`, `StaticEffects`, `StoreWrites`, `DisposedMemos`) goes to the Tester whose window owns what ran (walking the reactive owners to a Tester's root, held weakly; `reactive.Scope`, `Owner.Up`, `Node.Owner`), else the one whose handler or frame runs, else the last made, not to package lists each Tester read from its start. A Tester an earlier parallel test left open, following an app's signal, ran again as a later test wrote it and its reports failed the later test (Hive's `TestCmdBOnEveryPage` in a full run). The inspector of a Tester's window reads that Tester's. Release sizes unchanged (`TestTesterReportsAreItsOwn`, `TestTesterReportsOutliveTheNext`) — upstreamable, branch `upstream-tester-report-scope` |
| `f52e991e7` | Fixes `4aa4bf6b`: a `DynamicOn` keyed by a bare pointer to one of several things that look alike (Hive's pane header keyed by its `*model.Node`) was told `RemakeSameKey`, as `%#v` prints a pointer's contents, while the same pointer in a struct printed its address and was not. A pointer key is told as a copy only as a memo's copy behaves: a pointer the boundary never had (of its last 8), printing as the one before, three changes in a row; moving once, or back and forth among a few, is `RemakeKey`. Release sizes unchanged (`TestRemakesLookalikePointerKeys`; `TestInspectorIssuesRemakes` settles three times) — pushed to egoist/mygo#3399 as `b5928a1f0` |
| `c5482ed45` | `Tester.Do(fn)` runs `fn` as a handler of the window (its `Context` current, writes not owned) and frames; `TextsIn(label)`, `HasTextIn(label, s)` and `TextsInRect(r)` read the texts of one element or region; `ClickByRole(role, name)` clicks only an element of that role and name, never a row or text showing the same words (`AccessByRole` already matched the role alone). Release sizes unchanged (`TestTesterDo`, `TestTesterTextsIn`, `TestTesterClickByRole`) — upstreamable, branch `upstream-tester-helpers` |
| `f7a6e0077` | `Element.OnResize(fn)`: the size of an element's box as the layout leaves it, its content's where nothing around it sets it, told after each round of the frame's layout and before the frame draws, on its first layout and whenever it changes, as CSS's `ResizeObserver`: a signal `fn` sets lays out what reads it in the frame's next round. For what follows from what a box holds, which `OnWidth`/`OnSize` (the room around it, told before its content lays out) can't say: a Show more under text taller than its fold, a fold cut between blocks measured one by one, margins kept around a stack for cards drawn turned past it (Hive's `details`, `conv_from` and `deck_stack`, which read `Element.Size` a frame late). The element lays out as it would without it, so there is no cycle while `fn` changes only what is around it; a size that never settles is told on in later frames, a few times a frame at most. `arrange` queues the hooked elements and the layout loop tells those resized after each round, through two engine functions the first `OnResize` sets (`arranged`, `tellSizes`), so apps without it don't link it; the hook lives in `nodeExt` and goes with the node. `docs/ui/layout.md` has "Sizing by what a box holds", and its table says how tabs fit what a row of `NoShrink` chips leaves them with `OnWidth` alone (Hive's `extplaces`). counter-native +112 B, hello unchanged (`TestOnResizeFoldsTallContentInTheSameFrame`: the fold and Show more right on the first frame and in the frame of 2 changes, 1 frame and 1 call each, 0 calls opening it; `TestOnResizeSetsMarginsFromTheBoxsSize`, `TestOnResizeMeasuresBlocksForAFold`, `TestOnResizeNested`, `TestOnResizeOfItselfEndsTheFrame`, `TestOnResizeRemovedAndHidden`; with `Size` and `Watch` in its place the fold's first frame is 100 high, not 60) — queued for upstream (`upstream-element-onresize` on iamnbutler/mygo, docs/proposals/upstream-queue.md) |
| `ad466736c` | A field’s `Equal` cuts off its readers while its parent, overlapping fields and row keys still check the write. Covers both direct and nested updates. Follow-up for #3410. |
| `3e0e22bc1` | `Pick` refreshes conditional dependencies in the tracked watch even when keys stay in order. It keeps the rows and skips redundant diffs after row writes. Follow-up for #3413. |
| `2dde7ffba` | Windows marks separate horizontal and vertical wheel messages so the gesture lock cannot discard one axis. Both message orders are covered in Tester. |
| `bbc61370d` | Markdown Find consumes ordered highlights and UTF-8 prefixes once. The dense highlight benchmark covers 1,000 and 8,000 matches. |
| `4c83d8ce0` | Group small flags in `nodeExt` to recover the smaller allocation class. A million-item list jump saves about 5.5 KiB on darwin/arm64. |
| `4ac92b989` | Metal publishes its pipeline handoff from `Prewarm` so the linker can drop it in applications that never prewarm. |
| `3d2c3e4cd` | macOS reports AXValue as writable only for text fields and combo boxes with ActionSetValue. TestAccessValueSettable checks the AppKit callback on five elements. Release sizes unchanged. |
| `97e29f0ed` | Linux hidden title bars retain the #730 auto-hide default. Calling `SetAutoHideMenuBar(false)` keeps the GTK menu above the content and native controls across menu changes and full screen. Rebuilds use current window menu items. `TestHiddenTitleMenuLinux` and `TestHiddenInsetLateMenuLinux` cover GTK layout, input and restoration. Linux arm64 release sizes unchanged. |
| `19130471b` | CLI tests retry Windows EBUSY during temporary directory removal and report both errors when the check and cleanup fail together. |
| `1d2f1cc22` | Variable-height lists keep the wheel offset on the keyed row across item updates until layout measures each crossing. `TestListWheelInsideChangedRows` checks fractional offsets, gaps and crossings in both directions with and without an intervening layout. Desktop arm64 release sizes unchanged. |
| `9577e31a4` | Linux lets unhandled native menu role shortcuts reach GTK's bubble controller. F11 and Ctrl+Q work with native focus while content keeps the keys it handles. `TestHiddenTitleRoleShortcutsLinux` covers F11 restoration and the handled, disabled and enabled cases of Ctrl+W. Linux arm64 release sizes unchanged. |
| `9767a6a3b` | Linux preserves early X11 frame corrections across GTK’s first layout. TestFullScreenMenuBar checks actual page allocations before, during and after full screen. Linux arm64 release sizes unchanged. |
| `15bbe5ba5` | Retained painting distinguishes nodes that painted their children directly in the last scene (`paintWithKids`) from nodes that returned early (`ClipInset` 100%, `Collapse`, zero opacity, `Invisible`) or painted into an offscreen layer (`paintSelfOnly`), keeping self-reuse while preventing clean children from copying stale scene ranges on reveal (`Painter.copy` panic or silent sibling-op copy), and counts outer-clip culls in `clipSelf`. `TestClipInsetRestoreAfterEmpty`, `TestClipInsetBitmapSplitAfterZero`, and `TestEarlyReturnRestoreAfterEmpty` cover the regressions and verify preserved child reuse. Release sizes unchanged (`examples/counter-native` and `examples/hello` +0 B) — upstreamable. |
| `85e31f28b` | Each main-loop dispatch runs at most the number of callbacks waiting on entry, capped at 64. This lets native events through during both self-posting chains and prequeued bursts. Signalling before each callback with work behind it keeps nested loops running. The loop tests cover FIFO order, coalesced signals, nested waits and shutdown. Desktop arm64 release sizes unchanged. |
| `590476d49` | macOS: a press reaches a web view while autocorrection's indicator shows. AppKit spent a window's next press on the bubble WebKit shows under a word it would correct, so the page under the pointer never got it; in another web view the press still made it first responder with nothing focused, and typing went nowhere (Hive #578). A local monitor of presses, made with the first web view, dismisses the indicator of the web view holding the keyboard first (`dismissCorrectionIndicatorForView:`, accepting the correction as clicking away from an NSTextView does); a press on the bubble itself stays the bubble's. counter-native +16 B, hello unchanged (`TestPressTakesDownTheCorrectionOfAWebView`, which fails without the monitor) — upstreamable. |
| `68ca170af` | macOS automation keeps wheels at the click point in embedded WKWebViews. AppKit leaves the synthetic wheel windowless, so direct dispatch needs the local point with only the Quartz Y flip. `TestAutomationWebWheel` checks DOM delivery, coordinates, delta and scrolling at three heights and a second window origin. Release sizes unchanged. |
| `4e394b78d` | `TestContentWindowWebViewEditMenu` waits for a nonzero viewport and a focused editor before Select All. On macOS the DOM can be ready while the web view is still waiting for placement to take the keyboard. Test only. |
| `79d9574fc` | Terminal redraws belong to one mount. A reader holding an old draw cannot post after detach, and a pending or late post cannot block or consume the new view’s refresh. Remounts keep the row caches, protect repaint targets from late cleanup and carry over the synchronized output timeout. In-memory tests check pixels in both cleanup orders, coalescing, timers and concurrent output under the race detector. |
| `053ff02e6` | Virtual lists verify the anchor key at the same distance from the end before searching nearby. Large prepends and prefix removals preserve the visible item and fractional offset, including across early measurement and wheel updates. `TestListLargePrepend` checks window coordinates and `TestListPrependLookup` bounds key reads on a million rows. Desktop arm64 release sizes unchanged. |
| `30b277257` | Measured virtual rows account for content built by `Element.OnWidth` before the list uses their height for scrolling or placement. `TestOnWidthInMeasuredListRow` checks first-frame heights and following-row positions across resizes and remounts. `TestOnWidthListAnchor` checks overscan, end alignment, fractional scrolling and fixed heights. macOS arm64 release sizes unchanged. |
| `c9ab53254` | A focused code editor that a Dynamic takes away inside a box with an `Exit` no longer crashes: the Dynamic disposes the old content (the editor's cleanup drops its `Context`) before departing its nodes, and `engine.gone` then moves the focus out, calling the detached editor's `onFocus(false)`, which posted through a nil `Context`. Detached, it closes its completion list at once instead (Hive's `TestRingKeys`, ⌃⇧↑). `TestFocusedViewLeavesWithAnExit` — upstreamable |
| `4a4af84af` | `Plugin.Service` is a `*Service`, made with `NewService(value)`, so an app links reflective binding only when one of its plugins has a service. `Use` called `bind` for any plugin, and listing methods with reflect makes the linker keep every exported method of the program: Hive, whose only plugin is the updater, goes from 75.6 to 67.5 MB. `TestPluginSize` looks for a method nothing calls. The official plugins with a service (fetch, sqlite, watch, websocket) follow; a plugin of one's own wraps its value. `counter-native` and `hello` are the same to the byte. |
| `f12a98667` | `Store`, `Signal`, `Memo`, `Async` and the watch and binding types have no methods but their public ones. Go compiles every method of a generic type, called or not, into each package that sees the type in a struct, once per type argument, so an app of many packages around one struct of state compiled all of it in each. A store's work is in `storeCore`, which knows no T and reads, compares and copies the value by its address; what runs a memo, watch or binding is a type only its constructor names. The API is the same, and so is what's compared, but a zero `Store` of a type with an `Equal` method calls it by reflection. Hive's packages go from 499 to 389 MB in the build cache (with the row below), its app from 75.7 to 74.0. Store reads are a little faster, an update of a small flat store nothing reads 3 ns slower. `TestGenericTypesHaveOnlyPublicMethods` keeps it so. — upstreamable |
| `f307d41c7` | A `listeners` (a Window's and the App's events) has no methods and holds a plain list, so a package that mentions a Window no longer compiles five functions for each kind of listener. 6 MB over Hive's packages. — upstreamable |
| `4d26ca885` | On macOS, Hide → Show → Hide shares one full-screen exit. `Window.OnFullScreenExitFailed` runs before a deferred hide orders the window out. Showing or closing the window cancels that hide. Windowless delegate tests check the native messages and listener ordering. Darwin arm64 release builds grew 32 bytes for counter-native and 16 for hello. Both link the delegate and window handler, and hello also keeps the public listener method through reflective binding. |
| `9f23833eb` | `List.Lead(n)` keeps the first surviving visible item below a heading in place when a prepend moves it down. It uses the previous layout and a bounded search shared across visible keys. Tests cover short lists, changing headings, missing keys, wheel and glide motion, end following and key reads. Darwin arm64 release sizes unchanged. |
