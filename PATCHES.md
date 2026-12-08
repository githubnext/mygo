# MyGo 1.0 trial: fork patches

This branch (`mygo-v1-trial` and the lanes on it) carries Hive's fork
patches on MyGo 1.0. The patches ported as they were, and their triage,
are in [docs/proposals/mygo-1.0-trial.md](docs/proposals/mygo-1.0-trial.md)
(section 1). This file records the patches redesigned for 1.0, by their
0.x number in `main`'s `PATCHES.md`.

## Redesigned for 1.0

| # | Commit | 0.x commit | Summary |
|---|---|---|---|
| 6 | `ccf0c156`, `4422aa11` | `a9a2fe6a` | Markdown: find in a view's text (`Options.Find`, `Matches`, `TextMatches`, `ViewElement.Matches`) |
| 47 | `e7400e09`, `f7bd22c5`, `119aa7e7` | `2b08155b` | App-wide reduced motion through the existing window list |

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
