# Upstream PR queue

Branches of ours waiting to be opened as pull requests against egoist/mygo, in the order to open them, with their titles and bodies. They are kept to a few PRs open at a time. Each branch is on iamnbutler/mygo (open PRs from there, with "Allow edits by maintainers" on: maintainers can't push to PRs from org-owned forks), one fix and one commit on upstream/main. Each was checked on its own against upstream/main `ed4c39b81`: build and vet on darwin, linux and windows, `mygo_noinspector`, wasm and iOS vet, `go test ./...`, the noinspector `ui` tests, release sizes, and the ui frame and layout benchmarks. No GUI tests were run, and there was no NDK for Android vet. Before opening one, rebase it onto upstream/main, run the checks again, and update the body's numbers.

When a PR is opened, move its entry to "Opened" with its number. Remove it once it merges.

## Layout

Open: egoist/mygo#3390 (`upstream-place-signal`, "ui: lay out a signal set in Place in the same frame") and egoist/mygo#3391 (`upstream-scroll-percent-bounds`, "ui: resolve percent bounds against a ScrollView's viewport"). Our main carries all five as fork patches (see PATCHES.md).

### 1. `upstream-placer-relayout-width`

- Branch: `iamnbutler/mygo:upstream-placer-relayout-width` at `19041d58f`
- Title: ui: re-measure a Placer's width on Relayout
- Open: Once #3390 merges. It touches the same lines of `placer.layout` (`ui/custom.go`) and the same Placer bullets of `docs/ui/custom-widgets.md`, so rebase it onto upstream/main first and keep both changes: `e.windowing` set inside the `e.handle` call, then the width and height comparison. Its test stands alone.

Body:

````markdown
`Relayout` on an element with a `Placer` doesn't measure it again when only its content's width changed.

```go
var el ui.Element
ui.ScrollView().Style(s.Grow(1), s.Overflow(s.ScrollBoth)).Children(func() {
	el = ui.Box()
	el.Placer(p) // p.ContentSize() returns 100×50
})
// later: p's ContentSize now returns 900×50
el.Relayout()
```

The element stays 100 wide and the scroll view can't scroll. A taller content is picked up; a wider one isn't. Apps work around it by setting the `Placer` again.

**Cause.** After `Place`, `placer.layout` reads `ContentSize` again and lays the element out anew only when the height changed.

**Fix.** It compares the width too, for an element whose width was measured by its content since it last laid out and isn't set by its own `Width`. Either change lays the element out anew in the same frame. A `Relayout` that changes no size still only places. `Relayout`'s and `Placer`'s docs and `docs/ui/custom-widgets.md` say so.

**Tests.**
- `TestRelayoutMeasuresAPlacerAgain`: wider only, higher only, and smaller, each with the size, the placed child and the scroll range right in 1 frame and 2 places; the same size takes 1 place and arranges 2 nodes. Fails without the fix.
- `TestRelayoutOfAFixedWidthPlacesOnly`: measures 0 nodes.

**Checks** (against `upstream/main` at `ed4c39b81`, darwin/arm64):
- `go build` and `go vet` for darwin, linux and windows; `go vet -tags mygo_noinspector ./...`; wasm vet; iOS vet. Android vet didn't run: there's no NDK on this machine.
- `go test ./...` and `go test -tags mygo_noinspector ./ui/...` pass.
- Release sizes (`-trimpath -tags mygo_noinspector -s -w`): `counter-native` +16 B (9,626,434 → 9,626,450), `hello` unchanged.
- Frame and layout benchmarks, medians of 6 runs interleaved with upstream main on a busy machine, within noise.

| benchmark | main ns/op | branch ns/op |
|---|---:|---:|
| Rows3000Change | 163,088 | 162,490 |
| Rows3000Mount | 7,094,555 | 7,327,107 |
| List3000Mount | 200,753 | 205,630 |
| StressFrame/dashboard | 56,584 | 58,265 |
| LayoutDeepFlexFull | 51,862 | 50,946 |
| LayoutWideColumnResize | 144,182 | 146,471 |

- No GUI tests were run.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 2. `upstream-aspect-height-bounds`

- Branch: `iamnbutler/mygo:upstream-aspect-height-bounds` at `8c5472525`
- Title: ui: apply height bounds to AspectRatio's and Image's width
- Open: After the Relayout PR is open or merged. Stands alone. If #3391 merged first, rebase it: both edit `flex` in `ui/layout_flex.go`. Use the percentage basis `pw` that #3391 adds as the `cb` of `ratioClampW` and `ratioWidthBounds`. Regenerate `internal/styleattr/units*.go` with `go test ./ui -run TestStyleUnits -update`.

Body:

````markdown
`MaxHeight` doesn't narrow a box that keeps an `AspectRatio`, and an `Image` bounded by `MaxWidth`/`MaxHeight` loses its picture's shape.

```go
ui.Column().Style(s.Width(1600)).Children(func() {
	ui.Box().Style(s.MaxHeight(640), s.AspectRatio(16.0/9))                 // 1600×640, want 1137.8×640
	ui.Image(photo800x400).Style(s.MaxWidth(s.Percent(100)), s.MaxHeight(100)) // 800×100, want 200×100
})
```

**Fix.**
- **A box with a ratio.** CSS transfers min and max sizes through a preferred aspect ratio to an automatic size ([css-sizing-4 §4.4](https://drafts.csswg.org/css-sizing-4/#aspect-ratio-size-transfers); WPT `css-sizing/aspect-ratio/block-aspect-ratio-020`). The width a column stretches such an element to is now bounded by `MinHeight`×ratio and `MaxHeight`×ratio, in DIPs. The transferred least is capped by `MaxWidth` and the most floored by `MinWidth`, as §4.4 says. A definite `Width` is left alone, as in CSS. In a row, an element stays as wide as its content or the row makes it, as before 1.0 (`TestAspectRatioOfABoundedHeight`).
- **An Image.** An `Image` (or `Video`) shown at its picture's size, whose style only bounds it (no `Width`, `Height` or `AspectRatio`), keeps the picture's shape within the bounds, as CSS's replaced elements do ([CSS 2 §10.4](https://www.w3.org/TR/CSS2/visudet.html#min-max-widths)). `composeStyle` gives it the picture's ratio and an automatic width. The new field is `cstyle.naturalRatio`, at the end of `cstyle` so no offset moves; the unit files are regenerated.

**`TestLayoutFuzz`.** Four recorded pre-1.0 cases had boxes off their ratio (a 0.5 box with `MaxHeight(0)` stretched to 500×0). They now keep CSS's boxes. `fzCSS` lists each with the reason, and the recording's README says to restore them after recording again.

**Tests.** Each fails without the fix.
- `TestAspectRatioTransfersHeightBounds`: 9 cases.
- `TestBoundedImageKeepsItsShape`: 9 cases.
- `TestAPictureFitsACardByItsBounds`: first frame, two resizes and a new picture, 0 nodes made.
- `TestAFrameAsWideAsItsColumn`.

**Checks** (against `upstream/main` at `ed4c39b81`, darwin/arm64):
- `go build` and `go vet` for darwin, linux and windows; `go vet -tags mygo_noinspector ./...`; wasm vet; iOS vet. Android vet didn't run: there's no NDK on this machine.
- `go test ./...` and `go test -tags mygo_noinspector ./ui/...` pass.
- Release sizes (`-trimpath -tags mygo_noinspector -s -w`): `counter-native` +16 B (9,626,434 → 9,626,450), `hello` unchanged.
- Frame and layout benchmarks, medians of 6 runs interleaved with upstream main on a busy machine, within noise.

| benchmark | main ns/op | branch ns/op |
|---|---:|---:|
| Rows3000Change | 163,088 | 162,536 |
| Rows3000Mount | 7,094,555 | 7,357,384 |
| List3000Mount | 200,753 | 186,659 |
| StressFrame/dashboard | 56,584 | 55,150 |
| LayoutDeepFlexFull | 51,862 | 50,974 |
| LayoutWideColumnResize | 144,182 | 145,369 |

- No GUI tests were run.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 3. `upstream-place-scroll-child`

- Branch: `iamnbutler/mygo:upstream-place-scroll-child` at `f2c66c484`
- Title: ui: document and log Place of a ScrollView's child
- Open: Last. Docs and an inspector-only diagnostic. Stands alone. It may need a rebase on `ui/custom.go` and `docs/ui/custom-widgets.md` after the two Placer PRs.

Body:

````markdown
A `Placer` that places a scroll view and then the scroll view's child leaves the view unable to scroll.

```go
room.Placer(placeFunc(func(w, h float32) {
	scroll.Place(0, 0, w, h)
	content.Place(0, 0, 2*w, 2*h) // the scroll view's child
}))
```

`content` gets the right box, but the scroll view's `MaxX`/`MaxY` stay 0. Its own layout also puts the child back as its style says.

This is a misuse rather than a bug. A scroll view learns how far it scrolls by laying out what it holds, so it can't account for a child placed from outside it. Placing elements deeper than a Placer's children is otherwise fine: `ui/editor` places its lines inside a box it placed.

**Change.**
- `Element.Place`'s doc and `docs/ui/custom-widgets.md` say a Placer may place its element's children, or elements inside plain boxes it placed, but never a scroll container's child. They say what to do instead: place the scroll view, and give its child a `Placer` of its own.
- Inspector builds log such a `Place` once per call site, through `untrackedAt`, like the other diagnostics. `mygo_noinspector` builds leave the check out.

**Test.** `TestAScrollViewsChildIsPlacedFromInside` checks three cases:
- the stray `Place` is logged once over two frames;
- a scroll view's child with its own Placer logs nothing and scrolls;
- a Placer placing inside a plain box it placed, as the editor does, logs nothing.

**Checks** (against `upstream/main` at `ed4c39b81`, darwin/arm64):
- `go build` and `go vet` for darwin, linux and windows; `go vet -tags mygo_noinspector ./...`; wasm vet; iOS vet. Android vet didn't run: there's no NDK on this machine.
- `go test ./...` and `go test -tags mygo_noinspector ./ui/...` pass.
- Release sizes (`-trimpath -tags mygo_noinspector -s -w`): `counter-native` and `hello` unchanged (the check is left out of `mygo_noinspector` builds).
- Frame and layout benchmarks, medians of 6 runs interleaved with upstream main on a busy machine, within noise.

| benchmark | main ns/op | branch ns/op |
|---|---:|---:|
| Rows3000Change | 163,088 | 162,655 |
| Rows3000Mount | 7,094,555 | 7,179,930 |
| List3000Mount | 200,753 | 186,211 |
| StressFrame/dashboard | 56,584 | 55,272 |
| LayoutDeepFlexFull | 51,862 | 50,322 |
| LayoutWideColumnResize | 144,182 | 145,230 |

- False positives: `go test -v ./ui/... ./plugins/...` logged no stray `Place` beyond the new test, which captures its own log. `ui/editor` places deeper elements and stays silent.
- No GUI tests were run.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

## Store and API

Open: egoist/mygo#3399 (`upstream-dynamic-remakes`, "ui: count Dynamic remakes in Tester and the inspector"). Our main carries all nine as fork patches (see PATCHES.md); the upstream versions of #3399, the zero value and Equal differ from ours, as PATCHES.md says.

Each branch below is one commit on upstream/main `e9fbd1090`. Each passed, on its own at `ed4c39b81`, the full checks (build and vet on darwin, linux and windows, `mygo_noinspector`, wasm and iOS vet, `go test ./...`, the noinspector tests of `ui` and `internal/reactive`, race tests of both) and, at `e9fbd1090`, builds for every desktop OS, vet, the tests of `ui/...`, `internal/reactive`, `plugins/...` and `examples/...`, race tests, and release sizes equal to main's (counter-native 9,642,994 B, hello 9,970,594 B). The benchmarks in the bodies were measured at `ed4c39b81`. Before opening one, rebase it, run the full checks again, and update the body's base, sizes and numbers. No GUI tests were run; there was no NDK for Android vet.

### 1. `upstream-store-equal`

- Branch: `iamnbutler/mygo:upstream-store-equal` at `2d778b66b`
- Title: ui: compare store values with their Equal method
- Open: First. Stands alone. If the zero-value PR merged first, rebase: both edit `Store`'s doc comment in `internal/reactive/store.go` (keep the Equal sentence, then the zero-Store paragraph).

Body:

````markdown
## Summary

A part of a store, or a row of `ForStore`, whose type holds a func, slice or map counts as changed on every `Update` that reaches it, so every row's `Select`s run. A list of toasts with an action func in each reruns all rows when one changes.

**API:** a type with `func (T) Equal(T) bool` (or on `*T`), as `time.Time` has, is now compared with that method, against a shallow copy of the value last told. An `Update` that changes one toast runs only that row's bindings. One that changes only a func runs none, while the row's store still gives the item with its new funcs. The method is found with a type assertion, never `Type.Method`.

Note: a type whose `Equal` ignores some fields now wakes nothing on a change to only those. For example, `time.Time.Equal` ignores the location, so a store of `time.Time` no longer wakes on a location-only change.

**Cost:** release sizes are unchanged. Each `StoreKind` now finds how its values compare once (`cmp`), so a row's diff tests one mode. After that, `Rows3000UpdateOnly/store` is +2.5% in a focused 8-run A/B (p=0.02; +10.7% before precomputing the mode), and the frame and reactive benchmarks show no significant change (geomean +0.25% and +0.36%).

**Tests:** `TestStoreEqualMethodCutsOffRows`, `TestForStoreOfListEqualMethod` and `TestStoreRootEqualMethod`. `internal/reactive`'s `KindOf` now takes the type as a type parameter.

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks (`ui`'s `Rows*`, `List*` and `StressFrame`, and `internal/reactive`'s; `benchstat` over 6 runs interleaved with main, measured at `ed4c39b81`, the previous base): see Cost.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 2. `upstream-tester-texts-inputs`

- Branch: `iamnbutler/mygo:upstream-tester-texts-inputs` at `a7ca39a17`
- Title: ui: list text input contents in Tester.Texts
- Open: Stands alone.

Body:

````markdown
## Summary

`Tester.Texts` says it returns the texts the window shows, but it walked text nodes only. What a text input or text area held, typed or set by the app, was missing, so `HasText` of typed text was false and tests checked fields through their accessible value instead.

**API:** each input's text is now one of `Texts()`, at its place in the tree, with a password shown as its bullets. A placeholder still isn't one. `TestComboboxBaseChoiceContinues` read an option with `HasText`; now that the input holds the chosen value too, it counts the texts equal to it.

**Cost:** none to apps (`textEdit.shown` is called only by the Tester).

**Tests:** `TestTextsIncludeInputs` (text set by the app, typed text, a password, and placeholders).

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks not run: the change adds no code that apps run.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 3. `upstream-store-zero-value`

- Branch: `iamnbutler/mygo:upstream-store-zero-value` at `b1e33faca`
- Title: ui: make the zero Store ready to use
- Open: After the Equal PR (see above for the `store.go` doc comment). Stands alone otherwise.

Body:

````markdown
## Summary

A model kept by pointer often holds its stores and signals as fields. A test that builds it as a struct literal (`&App{}`) then needs a constructor, or an accessor that makes them on first use, because a zero `Store` panics on its first `Update`: it has no kind yet.

- A zero `Store` is now ready to use, as a `sync.Mutex` is. Its first `Update`, `Field` or `ForStore` readies it on the UI's goroutine; reads write nothing to it, so reading before the first write races with nothing.
- `Store` gets a zero-size `_ [0]sync.Mutex`, so `go vet` reports a copy of one (readers link to its address).
- A zero `Signal` already worked, waking its readers on every `Set` as `NewSignalFunc(v, nil)` does; the docs now say so. I left `==` and the copy check off `Signal` because they cost every app: comparing in `Set` added 368 B to counter-native, and the field added 128 B of type data. `NewSignal` remains the way to get `==`.

**Cost:** release sizes are unchanged. Apps that use stores pay one nil check per `Update` and `Field`. The frame and reactive benchmarks show no change (geomean +0.3% and +0.5%, nothing significant).

**Tests:** `TestZeroValuesReadWriteNothing` and `TestSignalFuncNilEqualWakes` (reactive); `TestZeroStoreAndSignal` and `TestZeroStoreFirstUpdateUnchanged` (ui).

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks (`ui`'s `Rows*`, `List*` and `StressFrame`, and `internal/reactive`'s; `benchstat` over 6 runs interleaved with main, measured at `ed4c39b81`, the previous base): see Cost.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 4. `upstream-store-pick`

- Branch: `iamnbutler/mygo:upstream-store-pick` at `a1b39109f`
- Title: ui: add Pick for writable rows of a filtered store
- Open: After the zero-value PR: both add a section to `docs/ui/data.md` at the same place (keep both, zero values first). It also edits `internal/uimigrate/uiapi.go`, as #3399 does: regenerate it with `go test ./internal/uimigrate -update` rather than merging by hand.

Body:

````markdown
## Summary

`ForStore` over a function of a store's slice (a filter, the newest few, a sort) gives each row a read-only copy of its item. A row's handler then has to find its item by key and write it back through the store.

- New: `ui.Pick(src *Store[[]T], pick func(items []T) []int) *Picked[T]`. `pick` returns the indices of the items to show, in order.
- `ForStore` over a `Picked` keeps a row per picked item, and each row's store is the item's own in `src`, so a row's `Update` writes the store directly.
- `pick` follows the signals it reads, as a `Watch`'s compute does. When an `Update` leaves the picked keys in their order, each row diffs its item; otherwise the rows are placed again. A row's `Update` that takes its item out of the picked ones removes the row.
- Out-of-range indices are skipped; of duplicate keys, the first picked wins.

**Cost:** release sizes are unchanged. `ForStore` over a store or a list pays one nil check per update. A row's `Update` over a `Pick` runs `pick` over the whole slice, so it is O(items) rather than O(1); the docs say so. The frame and reactive benchmarks show no change (geomean +1.0% and 0.0%; `Rows3000Hover` +2.9%, p=0.015, which this doesn't touch).

**Tests:** `TestForStorePickWritesTheStore` and `TestForStorePickOrders`.

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks (`ui`'s `Rows*`, `List*` and `StressFrame`, and `internal/reactive`'s; `benchstat` over 6 runs interleaved with main, measured at `ed4c39b81`, the previous base): see Cost.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 5. `upstream-tester-now`

- Branch: `iamnbutler/mygo:upstream-tester-now` at `c431b52a8`
- Title: ui: add Tester.Now
- Open: Stands alone. #3399 edits `ui/tester.go` and `docs/ui/testing.md` nearby; a rebase may be needed.

Body:

````markdown
## Summary

A test that hands an app's logic `time.Now()` while the view hands it `c.Now()` mixes two clocks decades apart: a Tester's clock starts at `time.Unix(1_000_000, 0)`, so a duration kept between the two goes about 56 years negative. Nothing exposed the Tester's clock to the test.

**API:** `Tester.Now() time.Time` returns the clock that `Context.Now`, handlers and `After`'s timers read, and that only the Tester's steps move. `docs/ui/testing.md` explains why the default start makes such a mix loud, and how code that reads the time outside a view can take a clock the test sets to `tt.Now`.

**Cost:** none to apps (a test-only method).

**Tests:** `TestTesterNowIsTheViewsClock`.

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks not run: the change adds no code that apps run.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 6. `upstream-docs-get-tracking`

- Branch: `iamnbutler/mygo:upstream-docs-get-tracking` at `d5db8b200`
- Title: docs: say where Get tracks and where it only reads
- Open: Stands alone (docs and a test).

Body:

````markdown
## Summary

An app writes a store accessor twice, one that peeks for handlers and logic and one that follows for memos, as though `Get` tracked everywhere. In fact `Get` subscribes only a running binding, memo, effect or `Watch` compute. In a handler, a `Watch`'s apply or a test it just reads the current value, and nothing reports it. Only a component's body is reported, because it reads once. `docs/ui/views.md` now says so, and why whether a read tracks isn't exported: an accessor that peeked when called from a body would hide exactly the mistake the report exists for.

**API:** none; docs and a test.

**Cost:** none (no code outside the test).

**Tests:** `TestOneGetAccessorServesEveryCaller` checks a memo, a binding, a handler, an apply, a test and a body calling one accessor.

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks not run: the change adds no code that apps run.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 7. `upstream-docs-watch-several`

- Branch: `iamnbutler/mygo:upstream-docs-watch-several` at `6dc7b6fd9`
- Title: docs: follow several values with one WatchFunc
- Open: Stands alone (docs and a test); edits `docs/ui/data.md`, so rebase after the Pick and zero-value PRs.

Body:

````markdown
## Summary

Following several values at once (a signal, a memo and a store's `Select`) looks like it needs a comparable struct of their values, named for nothing else. A `WatchFunc` whose compute reads them all and returns `struct{}`, with a nil equal, applies exactly as often: compute runs again only when something it read changed, and signals and memos cut off equal values. `docs/ui/data.md` now shows this.

**API:** none; docs and a test.

**Cost:** none (no code outside the test).

**Tests:** `TestWatchSeveralReaders` counts applies across equal `Set`s, cut-off memos, `Select`s and a batch.

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks not run: the change adds no code that apps run.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````

### 8. `upstream-docs-image-source-identity`

- Branch: `iamnbutler/mygo:upstream-docs-image-source-identity` at `f99dc1ef1`
- Title: docs: say that ImageSource compares by identity
- Open: Last. Stands alone (docs and a test).

Body:

````markdown
## Summary

Apps keep a `*Bitmap` in a store to compare it, with a helper that turns a nil one into a nil `ImageSource`, as though the interface couldn't be compared. An `ImageSource` is comparable: `==` tells pictures apart by identity. That's the right comparison, because `Bitmap.Update` repaints a picture's pixels in place without any value changing. `docs/ui/image.md` now shows a store's `ImageSource` field followed by a `Select` that `Image` takes as it is.

**API:** none; docs and a test.

**Cost:** none (no code outside the test).

**Tests:** `TestImageSourceComparesByIdentity` counts what a change elsewhere in the store, the same picture set again, and no picture (nil) wake.

## Testing

On a branch of `main` at `e9fbd1090`:

- `go build ./...` and `go vet ./...` for darwin, linux and windows, `go vet -tags mygo_noinspector ./...`, the wasm vet and the iOS vet from AGENTS.md: pass.
- `go test ./...`, `go test -tags mygo_noinspector ./internal/reactive ./ui` and `go test -race ./ui ./internal/reactive`: pass. GUI tests (`internal/e2e`) not run.
- Release size (`-trimpath -tags mygo_noinspector -ldflags "-s -w -X …production=1"`, `-buildvcs=false`): counter-native 9,642,994 B and hello 9,970,594 B, the same as main.
- Benchmarks not run: the change adds no code that apps run.

Tested on:
- [x] macOS (arm64; Linux, Windows, wasm and iOS cross-built and vetted only)
- [ ] Windows
- [ ] Linux
- [ ] Web
- [ ] Other: (specify here)

## AI disclosure

- Tool and model: Claude Code with Claude Opus 5.5 (claude-opus-5-5)
- Used for: the code, the tests, the measurements and this description.
- [ ] A human read every line of this change and can explain it.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
````
