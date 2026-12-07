# Hive MyGo Fork Patches

This repository (`github.com/githubnext/mygo`) is Hive's fork of [`github.com/egoist/mygo`](https://github.com/egoist/mygo).

- **Upstream base:** `e577a4d76f94326295a74b8d543c10faebe784f0` (`fix(website): keep workers.dev preview URLs on with custom domains`, `v0.11.1` + 36 commits; rebased from `cbcc8976fabb`, +205 upstream commits)
- **`upstream` branch:** tracks `github.com/egoist/mygo` `main` at `e577a4d76f94326295a74b8d543c10faebe784f0`
- **`main` branch:** `upstream` + 47 active Hive patches (plus test/API-table upkeep commit)

## Dropped / Superseded Patches

| Patch | Title | Reason Dropped |
|---|---|---|
| `#3` | `sfsymbols-mask.patch` | Superseded upstream prior to fork extraction. |
| `#32` | `zindex-once` ("Register ZIndex paint hooks with sync.Once") | Fixed upstream in [`ed285c3f`](https://github.com/egoist/mygo/commit/ed285c3f) (PR `#2436`, "ui: keep parallel Testers' ZIndex from racing on the package's z-ordering"). |

## Active Patches

| # | Commit | Summary |
|---|---|---|
| 1 | `1114a2e4` | macOS: stay in the background when launched there |
| 2 | `64ea5f73` | macOS: nothing the app does by itself brings it forward |
| 4 | `cf3ed83c` | macOS: prewarm GPU pipelines as the program starts (`ui.PrewarmGPU`) |
| 5 | `971503f7` | Secrets that never show UI (`Secrets.NoUI`) |
| 6 | `a9a2fe6a` | Markdown: find in a view's text (`Options.Find`, `Matches`, `TextMatches`) |
| 7 | `1a80b990` | Drops from other apps: `Terminal.DropFiles` and `Tester.DragDataOver`/`DropData` |
| 8 | `29be65d6` | Markdown: a code block's copy button is an icon |
| 9 | `a08c371d` + `61eed3e0` | Diffs: find highlights in both texts and collapsed lines (`OldBackgrounds`, `NewBackgrounds`, `CollapsedLines`) |
| 10 | `b228ce56` | Editors with `FitContent` out of view build no blocks |
| 11 | `a0bf66a8` | Incremental rewrap for edits in long soft-wrapped lines |
| 12 | `629fd37e` | Lock touchpad scroll gestures to their starting axis |
| 13 | `9cafb840` | `Tester` rasterizes frames lazily when pixels are read |
| 14 | `6987469b` | Automation settle does not wait on endless loops |
| 15 | `7b1c5fbc` | `MYGO_REDUCE_MOTION=1` enables `ReduceMotion` without changing OS settings |
| 16 | `e2c30555` | Run `mygo-automation` commands in-process via `plugins/automation/cli` |
| 17 | `2ace9da6` | Build pending frame before handling key/text input |
| 18 | `b3a180fd` | Commit pending text edits before a window closes |
| 19 | `37feba71` | Add `Window.CaptureSettled` and `Context.Capturing` |
| 20 | `37381567` | End file drag when a data target handles the drag |
| 21 | `696b3dbc` | Add `Window.ShowWindowButtons(minimize, zoom)` |
| 22 | `e011b9a9` | Automation settle ignores deferred frames in covered windows |
| 23 | `c6572410` | Preserve `MYGO_RELAUNCH_ENV` variables across macOS relaunches |
| 24 | `0e7d581f` | Keep `AttachTo` elements clear of window title bar controls |
| 25 | `13ccbbc3` | Report open popups via `Context.PopupShown` and `Window.PopupMenuOpen` |
| 26 | `c8389d65` | Render `ui.MenuItem.Trailing` in macOS native menus |
| 27 | `1328515b` | Insert newline on `Alt+Enter` in multi-line text areas |
| 28 | `98f0cbef` | Add `close-window` and `reopen` commands to automation |
| 29 | `5f819666` | Do not autolink email-like file path segments in Markdown |
| 30 | `3ff65125` | Wrap wide Markdown table columns to fit the view width |
| 31 | `87b4aac3` | Route automation input to embedded `WKWebView` on macOS |
| 33 | `f44bb0bc` | Expose `QuitEvent.Relaunch` on quit listeners |
| 34 | `74678562` | Add `PageOptions.Untrusted` to disable file URL cross-access |
| 35 | `43d387bf` | Verify extracted update bundle version is newer than running app |
| 36 | `16efcc60` | Route automation keys through AppKit under `MYGO_AUTOMATION_NATIVE_KEYS=1` |
| 37 | `68470bc5` | Expose `IsBackground()` for apps launched in the background |
| 38 | `c6c04f5a` | Add `-compile-only` and `-binary` flags to `mygo build` |
| 39 | `72a746a9` | Yield `Cmd+Z`/`Shift+Cmd+Z` when text field has empty undo history |
| 40 | `646a72bb` | Draw covered windows under `MYGO_DRAW_COVERED=1` |
| 41 | `fef78d21` | Load Metal symbols before pushing autorelease pool in `Prewarm` |
| 42 | `dadfc7bb` | Add `Element.ScrollFreely` to opt handlers out of scroll axis lock |
| 43 | `e1135e3a` | Prevent rapid tooltip flashing across adjacent element edges |
| 44 | `fe851475` | Add `WebView.Unfocus` to return keyboard focus to window content |
| 45 | `29d88b63` | Use timer path instead of display link under `MYGO_DRAW_COVERED=1` |
| 46 | `19dfb52f` | Eliminate per-frame allocations in `GlyphRun`, `inlineText`, `coreLink`, and Markdown views |
| 47 | `2b08155b` | `ui.SetReduceMotion`: an app's own Reduce motion setting over the desktop's ([ISSUE-47](ISSUE-47-reduce-motion-override.md)) |
| 48 | `3cb10388` | Terminal output repaints the terminal without building the window (`Services.Repaint`, `Painter.Repaintable`) ([ISSUE-48](ISSUE-48-terminal-repaint-only.md)) |
| 49 | `30bbef00` | A typed character builds the view once (typed text reaches its binding before the view builds), and a key's release builds no frame nothing asked for ([ISSUE-49](ISSUE-49-keystroke-one-pass.md)) |

Upkeep commit:
- `ee87a456`: Update upstream tests (`ui/layoutcache_test.go`, `ui/tooltip_test.go`) and `internal/uimigrate/uiapi.go` for Hive patches.
