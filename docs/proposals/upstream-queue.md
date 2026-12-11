# Upstream PR queue

Branches of ours waiting to be opened as pull requests against egoist/mygo, and the ones opened, with what each waits on. Each is opened from iamnbutler/mygo with "Allow edits by maintainers" on (maintainers can't push to PRs from org-owned forks), one fix and one commit on upstream/main, its doc changes mirrored in `docs-zh` (the maintainer translates any we leave out). Our main carries them all as fork patches (see PATCHES.md).

When a PR is opened, move its entry to "Opened" with its number. Remove it once it merges.

## Queued

None.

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
- egoist/mygo#3399 `upstream-dynamic-remakes`: ui: count Dynamic remakes in Tester and the inspector. No review yet; conflicts with upstream main since beta.11 and needs a rebase (`internal/uimigrate/uiapi.go`: regenerate it with `go test ./internal/uimigrate -update`).
- egoist/mygo#3410 `store-equal`: ui: compare store values with their Equal method.
- egoist/mygo#3411 `tester-texts-inputs`: ui: list text input contents in Tester.Texts. Carries the adjustment of upstream's `TestComboboxBaseChoiceContinues`.
- egoist/mygo#3412 `store-zero-value`: ui: make the zero Store ready to use. Overlaps #3410 in `Store`'s doc comment (`internal/reactive/store.go`): the second to merge keeps the Equal sentence, then the zero-Store paragraph.
- egoist/mygo#3413 `store-pick`: ui: add Pick for writable rows of a filtered store. Overlaps #3412: both add a section to `docs/ui/data.md` and `docs-zh/ui/data.md` at the same place (zero values first). Regenerate `internal/uimigrate/uiapi.go` with `go test ./internal/uimigrate -update` rather than merging it by hand.
- egoist/mygo#3414 `tester-now`: ui: add Tester.Now. Overlaps #3411 in `docs-zh/ui/testing.md`.
- egoist/mygo#3415 `docs-get-tracking`: docs: say where Get tracks and where it only reads.
- egoist/mygo#3416 `docs-watch-several`: docs: follow several values with one WatchFunc. Edits `docs/ui/data.md`; may need a rebase after #3412 and #3413.
- egoist/mygo#3417 `docs-image-source-identity`: docs: say that ImageSource compares by identity.
