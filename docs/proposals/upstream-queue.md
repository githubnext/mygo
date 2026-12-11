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
