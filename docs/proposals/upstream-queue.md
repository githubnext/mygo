# Upstream PR queue

Branches of ours waiting to be opened as pull requests against egoist/mygo, and the ones opened, with what each waits on. Each is opened from iamnbutler/mygo with "Allow edits by maintainers" on (maintainers can't push to PRs from org-owned forks), one fix and one commit on upstream/main, its doc changes mirrored in `docs-zh` (the maintainer translates any we leave out). Our main carries them all as fork patches (see PATCHES.md).

When a PR is opened, move its entry to "Opened" with its number. Remove it once it merges.

## Queued

- [`upstream-reentrant-frame`](https://github.com/iamnbutler/mygo/tree/upstream-reentrant-frame) (on upstream/main `1db6a653f`, commit `c03679c57`): **ui: defer reentrant frames until the current update finishes.**

  > An initial `Watch` in a `Dynamic` replacement can call an API that waits by pumping `Backend.Step`. A tick dispatched during that wait presented while the build was still in progress. Display ticks and queued GPU work now wait until the outer build, layout or frame unwinds, even across windows. Consumed ticks are re-armed; Tester and inspector Issues report attempts. `CompileContentRules` rejects synchronous calls during a UI update and remains callable from goroutines and ordinary event handlers.

  Stands alone; the upstream branch uses upstream's capture and automation paths and does not include the drawable-miss retry. The fork's macOS release sizes are counter-native +32 B and hello unchanged. No PR opened.

- `upstream-element-onwidth` (on upstream/main `86d415b8e`, 2026-12-11): **ui: add Element.OnWidth and OnSize.**

  > An app whose content depends on the room it's given (how many columns a masonry has, one pane or two, which tabs fit, panes at the rectangles a split tree works out) can learn that room from `Element.Size`, a frame late, or from a hand-built `Placer` that places one child and takes no height from it unless it measures it itself. Only `List` has `OnWidth`.
  >
  > `Element.OnWidth(fn)` and `Element.OnSize(fn)` tell `fn` the element's content box as the layout gives it, on its first layout and whenever it changes, before its children are laid out. A signal `fn` sets lays out what reads it in the same frame. As with CSS container queries, what the element holds gives it no width (`OnWidth`, `container-type: inline-size`; its height is still its content's) or no size (`OnSize`), so nothing `fn` changes can change what it hears, and there is no layout cycle. The hook is the element's widget: `measureContent` gives the containment, and `arrange` tells the size through an interface, so apps that don't use it don't link it. A `Selectable` box keeps its selection; another widget's element panics.
  >
  > `docs/ui/layout.md` (and `docs-zh`) gets a section on laying out by the room given: what needs no size (`RepeatAutoFill`, a row's shares, `Ellipsis`, bounded pictures), what `OnWidth` and `OnSize` are for, and what stays a `Placer`.
  >
  > Tests check geometry on the first frame and after resizes, one frame and one call each, and nothing made for a height-only resize. A version told a frame late fails four of them. Release sizes: counter-native +48 B, hello unchanged.

  Stands alone: it touches `arrange` (`ui/layout.go`) and `contentHeight` (`ui/layout_flex.go`), not the Placer code of #3390 and #3407.

- `upstream-element-onresize` (on upstream/main `a9f09ede4`, 2026-12-11): **ui: add Element.OnResize.**

  > What depends on the size an element's content gives it (a Show more under text taller than its fold, a fold cut between blocks measured one by one, room kept around a stack for cards drawn turned past it) can learn it only from `Element.Size`, which changes after the frame that resized the element: the first frame, and the frame of each change, draws the layout made without it, and the next one jumps.
  >
  > `Element.OnResize(fn)` tells `fn` the size of the element's box as a round of the frame's layout leaves it, on its first layout and whenever it changes, before the frame draws, as CSS's `ResizeObserver`. A signal `fn` sets lays out what reads it in the frame's next round. The element lays out as it would without it, so there is no cycle while `fn` changes only what is around it (its margins, its siblings, the style of a box it is in); a change that resizes it again is heard in the round after, and a size that never settles is told on in later frames, a few times a frame at most. `arrange` queues the elements with a hook and the layout loop tells those resized after each round, through two functions of the engine the first `OnResize` sets, so apps without it don't link it.
  >
  > `docs/ui/layout.md` (and `docs-zh`) gets a section on sizing by what a box holds.
  >
  > Tests check geometry on the first frame and in the frame of each change (a fold with Show more, margins from a stack's size, blocks cut at a fold, nested hooks), one frame and one call each, nothing told when only what's around the element changes, a hook resizing itself ending the frame, and nothing told hidden or removed. With `Size` and `Watch` in its place, the fold's first frame lays the box out 100 high instead of 60. Release sizes: counter-native +112 B, hello unchanged.

  Stands alone: it touches `arrange` and the rounds of `layout` (`ui/layout.go`). Once `upstream-element-onwidth` merges, its docs section belongs under "Laying out by the room given" (as on our main), with the table's two rows for `OnResize` and for tabs beside `NoShrink` chips.

- `upstream-draw-follows` (on upstream/main `117fa57b7`, 2026-12-11): **ui: repaint a Draw when the signals it reads change.**

  > A `Draw` that read a signal had to be repainted by hand: `Peek` in the drawing, and an `Effect` reading the same signals to call `Repaint`, two lists of reads to keep in step, which the guides taught. A `Get` in `Draw` subscribed nothing and reported nothing.
  >
  > The app's drawings (`Element.Draw`, `DrawOver`) now run in a `reactive.Tracker` of their own, made as each first paints: a change to what the last painting read marks the element `dirtyRedraw`, which paints it again alone, with no binding run and nothing measured or laid out, as a drawing reading `p.Hovered()` does. `Peek` still reads without following. A read of a value not ready gives it as it stands rather than stopping the drawing, and the element paints again as it lands. A write there is reported, as in a memo. The tracker lives in the node's ext record and goes as the node retires, so registering a drawing still allocates nothing (`TestPlainCallbackRegistrationAllocs`). Widgets' own drawings (a text edit's, a web view's hole) are not followed. As Compose does with state read in its draw phase.
  >
  > The guides (drawing, custom widgets, chart, slider, motion, text input, migration) no longer teach `Peek` plus an `Effect` calling `Repaint`; `Repaint` stays for data no signal holds.
  >
  > Tests count draws, bindings, nodes measured, arranged and painted: a change paints the element and its two ancestors, 0 bindings, 0 measured; an equal `Set` and a `Peek`'d value paint nothing (`TestDrawFollowsWhatItReads`, `TestDrawOverAndSelectsFollow`, `TestDrawGoesWithItsElement`, `TestTracker`). Without the change the draw count stays at 1. Release sizes: counter-native +192 B (the paint path's check and the tracker), hello unchanged.

  Two commits, to squash as it opens: the second disposes a window's trackers as it closes (`TestDrawAfterTheWindowClosed`). Checked on upstream: `go test` of the root package, `ui` and `internal/reactive`. Stands alone.

- `upstream-role-reader` (on upstream/main `117fa57b7`, 2026-12-11): **ui: let Role follow a function, signal or memo.**

  > `Role` took a plain `AccessRole`, so an element whose role changes (a row that comes to open something, and is then read as a button and takes Space as one) had to be made anew with `DynamicOn`, children and all. It takes a `RoleValue` now, as `Image`, `Themed` and the bool and string properties do: a role, or a function, signal, memo or `Async` giving one, which it follows, marking the accessibility tree dirty as it changes.
  >
  > ui's own widgets set their roles through an unexported `setRole`, so apps whose roles are their widgets' link none of the following: counter-native and hello are unchanged (calling the generic `Role` from every widget cost counter-native 17.6 KB). Most of the diff is that rename.
  >
  > `docs/ui/accessibility.md` shows the reader form; `windows.md` says `DragWindow` is what an element is, as `Focusable`, and shows a handle a `Show` puts under a header for a window that moves from it only at times; `text-input.md` says a placeholder takes a reader too.
  >
  > Tests: `TestRoleFollowsAReader` (read as a button and taking Space as one after a signal changes, 0 nodes made, 1 binding run), `TestRoleValueBindsNothing`, `TestDragWindowHandleWhileShown` (the documented handle: 1 node made as it shows, the window moved from the empty room and not the button).

  Checked on upstream: `go test` of the root package, `ui` and `internal/uimigrate`. Regenerate `internal/uimigrate/uiapi.go` with `go test ./internal/uimigrate -update` if it conflicts.

- `upstream-derived-rows` (on upstream/main `117fa57b7`, 2026-12-11): **docs: keyed rows of derived lists.**

  > `ForStore` takes what `For` takes, a memo or a function of a slice too, and keeps its rows over one, giving them read-only stores of their items: an item that changes under its key wakes its row's `Select`s, where `For` makes the row anew. Only `ForStore`'s doc comment said so, so apps with rows of a memo's list kept them in `For`. `docs/ui/data.md` says so, with an example, and `views.md` points there. No API changes; `TestForStoreOverAMemoKeepsRows` counts rows made and `Select`s run against `For` over the same memo.

  Checked on upstream: `TestForStoreOverAMemoKeepsRows`. Our main's version also documents counting what a `Pick` picks (a memo of indices the pick returns), which waits on #3413: add that section and `TestPickCountFromAMemoOfIndices` to #3413, or open it after.

- `upstream-tester-report-scope` (on upstream/main `86d415b8e`, 2026-12-11): **ui: keep each Tester's diagnostics its own.**

  > What the graph reports while Testers run (`Untracked`, `OwnedWrites`, `StaticEffects`, `StoreWrites`, `DisposedMemos`) went to package-level lists, of which each Tester read those after its own start. A Tester an earlier test left open, whose view follows a signal the app keeps, runs again as a later parallel test (in turn, `TakeTurn`) writes it, and its reports landed in the later test's Tester: tests that pass alone fail in a full run.
  >
  > Each report now goes to the Tester whose window owns what ran (the reactive owners walked up to a Tester's root, held weakly), else the Tester whose handler or frame runs, else the last one made, as for a write in the test's own code. `internal/reactive` gains `Scope`, `Owner.Up` and `Node.Owner`; the inspector of a Tester's window reads that Tester's reports.
  >
  > `TestTesterReportsAreItsOwn` runs two parallel tests in turn and fails without the change: the second Tester listed the first's read in a body, writes, static Watch and stray store write. Release sizes unchanged.

  Touches the disposed-memo reports of #3380 (merged) and stands alone. Checked on upstream: build, `go vet` and `go test` of `ui` and `internal/reactive`, `mygo_noinspector` vet of `ui`.

- `upstream-tester-helpers` (on upstream/main `86d415b8e`, 2026-12-11): **ui: add Tester.Do, TextsIn and ClickByRole.**

  > Tests can now run a change as a window's handler (`Do`, in place of capturing `ui.Current()` in the view and posting to it), read the texts of one element or region (`TextsIn`, `HasTextIn`, `TextsInRect`), and click by accessible role and name (`ClickByRole`) rather than the first element showing the same words, as a clickable row before a button. `Click`'s choice of element is shared with `ClickByRole`, and `Texts` is unchanged.
  >
  > Tests count clicks and writes: `TestTesterDo`, `TestTesterTextsIn`, `TestTesterClickByRole`. Release sizes unchanged.

  Upstream lacks the fork's LabelledBy click logic, so the branch clicks at an element's middle there; its `Texts` leaves inputs out until #3411. Checked on upstream: build, `go vet ./ui`, `go test ./ui`.

- `upstream-subpixel-glyph-damage` (on upstream/main `b2426a72c`, 2026-12-11; merges clean onto `23843e7bc`): **scene: damage subpixel glyphs where their atlas changed.**

  > Subpixel glyphs (ClearType, LCD antialiasing) are drawn from the color atlas, as colored ones are, but the `Differ` looked for atlas changes under a glyph in the mask atlas unless it was `Colored` (`sameGlyphs`, `glyphsUntouched`). A subpixel glyph whose pixels changed in place in the color atlas was not damaged, so a partial frame kept its old pixels. Both now take the color atlas's changes for colored and subpixel glyphs, as the renderers and `scene.Own` already choose the atlas.
  >
  > `TestDamageOfSubpixelGlyphWhereItsAtlasChanged` fails without the change in both comparison modes (op for op, and by kept runs). Release sizes unchanged.

  Checked on upstream: `go vet` (macOS, Linux, Windows, wasm) and `go test ./internal/scene`; counter-native and hello byte-identical.

- `upstream-present-atlas-moved` (on upstream/main `b2426a72c`, 2026-12-11; merges clean onto `23843e7bc`): **ui: repaint a held frame after the atlases moved.**

  > A frame built outside one the surface asked for (a capture, an automation Settle, a window fitting its content) is shown by the next frame the surface asks for, which presented it as built. When another window made room in the glyph atlases they share in between (`System.MakeRoom`), or drew in them, its glyphs pointed where others are now: text showed with wrong or missing glyphs. Captures already paint such a window again (#1920, #750); the frame the surface asks for now does too, under the same condition, before showing it.
  >
  > `TestFrameShownAfterAtlasMoved` (a capture builds the frame, another window fills the atlases, the next frame shows it) fails without the change. Release sizes unchanged.

  Our fork's version checks `atlasesMoved` alone (beta.8 has no `atlasesWritten`) and its test draws the label in a `Draw` (our `Draw` follows signals). Checked on upstream: `go vet` (macOS, Linux, Windows, wasm) and `go test ./ui`; counter-native and hello byte-identical.

- `upstream-tester-texts-room` (on upstream/main `2101afddc`, 2026-12-12): **ui: keep the text systems Testers are told to keep.**

  > `TestTestersReuseTextSystems` keeps every text system an ended Tester leaves (`keepIdleTesterTexts(t, 1<<20)`) and waits for the one its unreachable Tester leaves. But `leaveTesterText` drops any once `testerTextsRoom` (256) wait: when hundreds of earlier Testers end in the collection the test forces, theirs fill the room first, its own is dropped and collected, and the test waits its minute in vain. It failed so on a macOS runner; locally, under `-count=3`, the pool read 256 idle and the system gone. The room is now at least what the Testers are told to keep; by default (`GOMAXPROCS`) nothing changes.
  >
  > `TestTestersKeepTheTextSystemsTheyAreToldTo` fills the room as a Tester ends and fails at once without the change. Release sizes unchanged (Testers only).

  Checked on upstream: `go vet ./ui`, the Tester text-system tests.

## Opened

All on upstream/main `391364077` (Release 1.0.0-beta.11) when opened, on 2026-12-11. Their checks: build and vet on darwin, linux and windows, `mygo_noinspector`, wasm and iOS vet, `go test ./...`, the noinspector and race tests of `ui` and `internal/reactive`, and release sizes against upstream main (counter-native 9,643,682 B, hello 9,970,610 B). No GUI tests were run, and there was no NDK for Android vet. `cmd/mygo`'s `TestListBuildInputs` fails on upstream main too in a checkout under `/tmp` (a symlink), so it fails on every branch there. The benchmarks in the bodies were measured at `ed4c39b81`.

The branches were rebased under new names, without the `upstream-` prefix (`iamnbutler/mygo:placer-relayout-width` and so on). The old `upstream-*` branches of these 11 are stale.

### Layout

- egoist/mygo#3390 `upstream-place-signal`: ui: lay out a signal set in Place in the same frame. Approved; merging once CI is green.
- egoist/mygo#3391 `upstream-scroll-percent-bounds`: ui: resolve percent bounds against a ScrollView's viewport. Approved; merging once CI is green.
- egoist/mygo#3407 `placer-relayout-width`: ui: re-measure a Placer's width on Relayout. Depends on #3390: the same lines of `placer.layout` (`ui/custom.go`) and the same Placer bullets of `docs/ui/custom-widgets.md`. Rebase it once #3390 merges, keeping both: `e.windowing` set inside the `e.handle` call, then the width and height comparison.
- egoist/mygo#3408 `aspect-height-bounds`: ui: apply height bounds to AspectRatio's and Image's width. Depends on #3391: both edit `flex` in `ui/layout_flex.go`. Rebase it once #3391 merges, using its percentage basis `pw` as the `cb` of `ratioClampW` and `ratioWidthBounds`, and regenerate `internal/styleattr/units*.go` with `go test ./ui -run TestStyleUnits -update`.
- egoist/mygo#3409 `place-scroll-child`: ui: document and log Place of a ScrollView's child. Stands alone; may need a rebase on `ui/custom.go` and `docs/ui/custom-widgets.md` after the Placer PRs.

### Store and API

- egoist/mygo#3380: ui: report memos used after their owner is disposed. Approved, queued to squash-merge; egoist will follow up with a `root bool` field on `Owner` for `NewRoot` owners in place of `parent == self`.
- egoist/mygo#3399 `upstream-dynamic-remakes`: ui: count Dynamic remakes in Tester and the inspector. A second commit (`b5928a1f0`, 2026-12-11) stops a bare pointer key to one of two lookalikes reading as `RemakeSameKey`, with a comment saying so. No review yet; conflicts with upstream main since beta.11 and needs a rebase (`internal/uimigrate/uiapi.go`: regenerate it with `go test ./internal/uimigrate -update`).
- egoist/mygo#3410 `store-equal`: ui: compare store values with their Equal method.
- egoist/mygo#3411 `tester-texts-inputs`: ui: list text input contents in Tester.Texts. Carries the adjustment of upstream's `TestComboboxBaseChoiceContinues`.
- egoist/mygo#3412 `store-zero-value`: ui: make the zero Store ready to use. Overlaps #3410 in `Store`'s doc comment (`internal/reactive/store.go`): the second to merge keeps the Equal sentence, then the zero-Store paragraph.
- egoist/mygo#3413 `store-pick`: ui: add Pick for writable rows of a filtered store. Overlaps #3412: both add a section to `docs/ui/data.md` and `docs-zh/ui/data.md` at the same place (zero values first). Regenerate `internal/uimigrate/uiapi.go` with `go test ./internal/uimigrate -update` rather than merging it by hand.
- egoist/mygo#3414 `tester-now`: ui: add Tester.Now. Overlaps #3411 in `docs-zh/ui/testing.md`.
- egoist/mygo#3415 `docs-get-tracking`: docs: say where Get tracks and where it only reads.
- egoist/mygo#3416 `docs-watch-several`: docs: follow several values with one WatchFunc. Edits `docs/ui/data.md`; may need a rebase after #3412 and #3413.
- egoist/mygo#3417 `docs-image-source-identity`: docs: say that ImageSource compares by identity.
