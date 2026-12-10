# Retained mode in Hive: what's our smell, what's MyGo's footgun, and is it worth it (assessment A)

**Status:** research only. Nothing here changes product code or lands.
Written 2026-12-10 on lane `retained-assessment-a` of `githubnext/mygo`
(main `2038ef84`, 1.0-beta.8 plus our patches), against Hive (`~/code/anvil`)
at `134ff49e5`.

**How to read the evidence.** **[verified]** means I read the code at the
cited line or ran a test that shows it. **[inferred]** means I reasoned from
the code and did not reproduce it. Hive paths are under
`~/code/anvil/internal/app/` unless they say otherwise. Counts are greps over
Hive's non-test Go files (740 files, 130k lines), so they are approximate.

**The repros.** `retained-mode-assessment-A/footguns_test.go.txt` holds seven
`ui.Tester` tests in package `ui_test`, using only the public API. They count
work and never time it. Their output is in `footguns-output.txt`. To run
them, copy the file to `ui/zz_assessment_test.go` and run
`go test ./ui -run TestAssess -v`.

## Summary

- **The four bugs come from three patterns, and all three are Hive's own
  translation of 0.x idioms.** In 0.x a view rebuilt from values every
  frame, and keys kept its nodes. The port mapped "rebuild from values" to
  `ui.DynamicOn` *remounts* keyed by those values, and "everything is fresh
  every frame" to one global `a.version()` signal behind about 390 memos. A
  remount in 1.0 costs little time (roughly 1 µs an element, **[inferred]**
  from `docs/ui/performance.md:60`: 3,000 rows mount in 9.3 ms) but throws
  away state: memos owned by the old view, measured sizes, Enter
  animations, scroll. Every bug on the list is state lost in a remount, or
  a remount caused by a wrong equality.
- **MyGo 1.0 has real footguns that make those mistakes silent.** A
  disposed memo goes on returning its last value with no report. A
  measured `Size()` is a frame late by design. A `Dynamic` that remakes 174
  nodes on every settle is invisible: nothing counts it, warns about it, or
  highlights it. All three can be made loud cheaply, and two of them can be
  made harmless.
- **Retained mode does cost correctness that immediate mode gave for free.**
  Since the port I count 8 Hive bugs in two days that 0.x could not have
  had (section 3). Going back would cost far more. The port changed 893
  files in `internal/app`, not ~200, and 114 Hive commits have touched
  `internal/app` since. Going back would also bring back 0.x's frame costs
  (a scroll step from 80 µs to 11.4 ms) and leave us alone on a frozen
  engine.
- **Recommendation: stay on 1.0, and make the hybrid Hive already built
  safe.** Hive is not using the fine-grained model the RFC describes. It
  uses coarse invalidation with value cut-offs, which is a sensible hybrid.
  What it lacks is (a) loud diagnostics for dead memos and costly remakes,
  (b) remakes that keep node state (size, Enter progress), and (c) equality
  by content by default. (a) and (b) belong in MyGo and can go upstream one
  PR at a time. (c) is a small Hive helper. Then convert Hive's three hot
  patterns: focus remounts, signature strings with clocks in them, and
  layout that feeds back from a measured size.

---

## 1. Hive's usage smells

### Totals

| Pattern | Count in Hive | Bugs it caused or can cause |
|---|---|---|
| `pick(a, …)` memos on the global version | 338 | missed or extra wakes; cost ∝ mounted picks per settle |
| `pickFunc(a, …, eq)` | 53 (1 with `return false`, 5 with `reflect.DeepEqual`; 19 `DeepEqual` calls overall) | equality bugs (#1, #4) |
| direct `a.version()` reads in bindings or keys | 60 | as above |
| `a.settle()` call sites | 594 | a missed settle means stale UI (f31cf231a, journal) |
| `ui.DynamicOn` | 303: 55 keyed on a whole view's `face`/`page`/`view` struct, 64 on a `bool`, 51 on a pointer, 22 on a `string` | each key change is a remount (#1–#4) |
| `ui.Dynamic` (tracks everything it reads) | 31 | remount on any read |
| hand-built signature strings as keys (`flightSig`, `threadSig`, …) | 6 builders, 2 `sectionKey` sites; 21 `since(…)` calls in views | remount every time a clock ticks (#4) |
| layout fed back from `.Size().Get()` | 13 | one-frame jump on mount (#3) |
| memos kept on objects that outlive a view | 1, fixed in 2a6e979c5 (the 5 other `*ui.Memo` fields are per-view: `panetabs.go:86-92`, `pictures.go:64`) | dead memo (#2) |
| `ui.Untrack(d)` snapshots inside a `DynamicOn` | 11 | stale whenever the key misses something the body shows |
| `ui.NewStore` | **0** | — |

### 1.1 One coarse version for the whole app

**[verified]** `port_signals.go:28-58`: `a.rev` is a single
`ui.Signal[uint64]`. `settle()` bumps it (`:37-41`), and `pick` and
`pickFunc` make memos that `Get` it and then read the plain Go model. With
338 + 53 picks and 60 direct reads, every settle recomputes every *mounted*
pick. Streaming events and every handler settle.

This is not wrong in itself. It is a hybrid: invalidation as coarse as
immediate mode at the data layer, with value cut-offs so that only changed
results wake bindings. It also explains why Hive is fast on 1.0: per-frame
work is gone, and per-settle work is O(mounted picks), each cheap. But it
moves *all* correctness into two places:

1. **Every write has to settle.** MyGo cannot see a plain Go field change.
   Plain `onMain` callbacks that didn't settle broke things twice:
   f31cf231a ("Settle thread/app signals in remote_threads_live … so
   transcripts update immediately on MyGo 1.0") and the journal's
   "a git read off the main thread set its fields in `onMain` and nothing
   redrew".
2. **Every pick's equality has to be exactly right.** Too strict and you
   get remounts (1.2). Too loose and you get stale UI.

**Idiomatic 1.0:** state in signals or a `ui.Store`, where a write *is* the
notification and a `Store.Update` diffs only the parts views read
(`docs/rfc/retained-ui.md`, "Stores"). Hive has no stores. Moving `a.pl`
and `a.ws` into one is a large job and not where I'd start. The cheap step
is to **split the version** by domain (threads, workspace, deck, media), so
that a picture landing doesn't recompute the transcript's picks. Hive
already has 16 other `newVer()` versions to follow as precedent.

### 1.2 Equality that fails on identity: `Clone` in a memo, `return false`, pointer keys

- **Bug #1 [verified]** (cb1b5c397, `space_panes.go:137-150`): the layout
  memo returned `l.Clone()` for a zoomed pane, which is a new pointer on
  every bump. `space.Same` compared by pointer, so the header's key changed
  every settle and its `DynamicOn` remade it. Test 2 reproduces the shape:
  ten bumps that change nothing **make 810 nodes and measure 1,610** with
  the clone, and **0 and 0** with the stable node.
- **The deck [verified code, inferred effect]** (`deck.go:91`):
  `pickFunc(a, a.deckNow, func(deckData, deckData) bool { return false })`
  wakes every reader on every settle, on purpose: "Every section compares
  what it shows itself (its signature)". So the deck's correctness rests
  on the signatures, which is 1.3.
- **51 `DynamicOn`s are keyed by a pointer.** A memo that builds its
  result as `f := …; return &f` (`board_view_grid.go:84`,
  `settings_extensions.go:131`) is safe only while its `eq` compares
  contents. If anyone drops the `eq`, or a key reads the pointer directly,
  you get bug #1 again.

**Idiomatic 1.0:** a memo returns values, or the model's own stable
references. Equality compares content. A `DynamicOn` key is the *smallest
comparable value that decides the structure* (a page enum, a pane kind, a
list of ids), never "everything the view shows". Section 2.4 proposes a
structural `ui.Same[T]` so that content equality is the default rather
than something written by hand each time.

### 1.3 Signature strings with clocks in them (the deck, likely bug #4)

**[verified]** `deckflight.go:281-310` and `:316-361`. `flightSection` is
`ui.DynamicOn(func() sectionKey { return sectionKey{a.flightSig(d(), cols()), pal.Get()} }, …)`.
`flightSig` serializes everything the section shows, and `threadSig`
includes `since(th.LastActive())`, `since(th.Created)` and `th.Status()`.
So the whole "In flight" section, every tile and row, is **remade whenever
any thread's age string ticks over or any status flips**. That happens
constantly while agents work. Each row has `rowMotion` (`activelist.go:345`,
the `threadMotion` Enter), so a remake replays the rows' entrance.

Test 3 reproduces it. While the signature doesn't change, a bump does no
view work (0 effects, 0 nodes made). One bump after the "minute" in the
signature changes **makes 6 nodes, and the first row sits at y=−3.9
instead of y=4.0** because its Enter is playing again. That is a flicker.

This is immediate mode rebuilt by hand: diff a serialization of the view,
then rebuild the whole section if anything differs. It is worse than 0.x,
because 0.x kept nodes by key across a rebuild and this tears them down.

**Idiomatic 1.0:** `ui.For` / `ui.List` keyed by thread id for the rows, so
a row is made once and kept. Changing text (`since(…)`, status) goes in
*bindings* under one shared minute-clock signal
(`ui.Text(func() string { minute.Get(); return since(t) })`). The section's
`DynamicOn` key, if it needs one at all, covers only structure (which
projects have tiles, and `cols`).

### 1.4 Remounting a whole subtree to hand it a new `bool` (bugs #2, #3)

**[verified]** `space_panes.go:532-536`:

```go
focus := pick(a, func() bool { return active() && a.inWorkspace() && !a.findHolds(pn) })
ui.DynamicOn(focus.Get, func(f bool) { a.conversation(lt, f, false) })
```

The `bool` goes down through `chatOf` and `dock` to
`threadComposer(lt, focus && …)` (`conversation.go:87,114,237,267`), where
it becomes `autoFocus` (`composer.go:237`). In 0.x this was a plain
argument recomputed every frame (`4a21b9ff4^:internal/app/space_panes.go:331`).
The port turned the argument into a remount, so opening search or the
switcher tears down and rebuilds the transcript, its list, its composer
and their memos. Bugs #2 and #3 are both side effects of that remount. The
remount is still there today: both fixes worked around it.

Test 5: two focus flips over a 60-message column with a composer **make
124 nodes** when the flip remounts. Done the 1.0 way (keep the subtree,
`ui.Watch(focus.Get, func(on, _ bool) { if on { input.Focus() } })`), they
**make 0**.

64 `DynamicOn`s are keyed by a `bool`. Some are honest structure ("shows
or not", which `ui.Show` says better), and some are this smell. Six are
keyed by `focus`/`active`/`f.Get` alone (`threaddefaults.go:348`,
`customize.go:375`, `changesview.go:69`, `agentready.go:79,173`, plus this
one).

**Idiomatic 1.0:** pass *readers* (`func() bool`, a `*ui.Memo[bool]`)
down, not values. Behavior that should happen *when* something changes (a
focus moving) goes in a `ui.Watch`. Structure that really appears and
disappears goes in `ui.Show`.

### 1.5 Layout fed back from a measured size (bug #3)

**[verified]** `conv_list.go:34-47` insets reply rows by
`(l.Size().Get().Width - 2*pad - readable)/2`. `Element.Size()` is
documented to change "after the frame that resized it" (`ui/elsize.go:20-31`).
A list that was just made reads 0 on its first frame. The fix (da22cf0e)
caches the last width on `convSig`.

**This was introduced by the port.** 0.x Hive centred replies by layout:
`ui.Column(c).MaxWidth(readable).WidthPercent(100)`
(`4a21b9ff4^:internal/app/conversation.go:132,184`). Test 4 shows the 1.0
feedback version painting the reply at **x=0 on the first frame after a
remount, then x=200**. Test 4b shows the layout version
(`Row(Justify(Center)) > Column(Width(Fill), MaxWidth(200))`) at **x=200 on
both frames**.

13 sites read `.Size().Get()`. Some legitimately respond to size (a chart's
ticks, `view_panes.go:277` hiding controls below 420 px), but they all
have the same first-frame lag.

**Idiomatic 1.0:** let layout do it (max-width, centring, `Grow`). Where
code really needs the width before rows are made, `ListElement.OnWidth`
(`ui/list.go:705-717`) tells it "as it first lays out … before it makes the
rows in view". Hive uses it 0 times.

### 1.6 Memos kept on shared objects (bug #2)

**[verified]** Covered in 2a6e979c5 and the journal. Signals are unowned
(`internal/reactive/signal.go:15-17`, no `adopt`). Memos are owned by
whatever component is running when they're made (`signal.go:103`,
`adopt`; `owner.go:505`). A `Dynamic` remount makes the new view *before*
it disposes the old one (`ui/flow.go:237` `NewRoot`, `:274`
`d.shown.Dispose()`), so a lazily made memo on a shared object passes from
the old view to the new one and then dies.

Test 1 reproduces it. After the flip and a write, the view still shows
`items 10`, not `items 20`, **and every diagnostic MyGo has (untracked
reads, owned writes, static effects) is empty**. Test 1b, with the memo
made per view, updates.

Hive has no other instance today. The pattern to keep: **shared objects
hold signals; views make memos.**

### 1.7 Side effects inside memos (likely the image overlay flicker)

**[inferred, not reproduced]** `pictures.go:354-361`: the viewer's `page`
memo is a `pick` whose function calls `picture(v.at)`. That reaches
`a.imageFor` (`mediafiles.go:33-47`), which *mutates* `f.loading = true`,
stamps `f.checked`, and starts an async read. `every(time.Second, …)`
(`pictures.go:363`) does the same each second. `viewerPage{…, loading}` is
the key of the `DynamicOn` at `pictures.go:376`. So while the viewer is
open, each poll can flip `loading` true and then false, and any settle in
between (from anything in the app) remakes the picture page, Enter
included.

**Idiomatic 1.0:** memos are pure. The poll is a timer or effect that
writes a signal (`img`, `err`), and the key leaves out `loading` once an
image is showing.

### 1.8 Values captured at mount, snapshots, and logic that counted frames

- **[verified]** 5deb774bf: a thinking row held the `*model.Entry` it was
  mounted with, and the model replaced it under the same id, so the row
  was stuck. In 1.0 a row's arguments are *mount-time* values. Anything
  that can be replaced must be read through a reader.
- **[verified]** 11 `DynamicOn` bodies read `ui.Untrack(d)`, "what the key
  was made of" (`deckflight.go:318,466`). That is correct only while the
  key covers every field the body shows.
- **[verified]** 19b6dbf5a and the journal: code that counted frames
  (`a.frames`, "a list not drawn last build is off screen") stopped working
  silently, because 1.0 has no per-frame build.

---

## 2. MyGo 1.0 footguns MyGo could harden

Each proposal below has its cost and whether it can go upstream. Our rule
is one upstream PR at a time. Section 2.6 gives the order.

### 2.1 A memo disposed with its owner reads stale, silently

**What happens [verified]:** `refresh` returns at once for a disposed node
(`internal/reactive/reactive.go:499-502`), so `Memo.Get` returns the last
value forever. `track` still links the reader to it
(`reactive.go:276-…`), and `mark` ignores it (`:465`), so nothing ever
wakes. Nothing reports it. MyGo already has hooks for this kind of
mistake (`reactive.UntrackedRead`, `WriteInOwnedScope`,
`StoreWrittenOutside`; `ui/tester.go:209-213`, `ui/inspector.go:203-213`),
but none for this one. The docs make it worse: `docs/ui/views.md:114` says
"Signals a component makes last as long as it does". In fact signals are
unowned and memos are owned, and that asymmetry is exactly the trap.

**Proposals:**

- **(a) Report a read of a disposed memo** (recommended first). In
  `Memo.Get`/`Peek`, when `n.flags&disposed != 0` and a hook
  `reactive.DisposedRead` is set, call it. Tester gets `DisposedReads()`
  and the inspector lists it under Issues, with the reader's `file:line`
  as `untrackedAt` gives. The one exception is a read from inside a
  disposal (an Exit animation's binding, a cleanup), which `rt.owned`/the
  disposing owner state can exclude. *Cost:* about 40 lines and a branch
  on a flag the fast path already loads, with no change in release
  builds. *Upstream:* yes, it is the same family as `UntrackedRead`. Hive
  would catch it in `projClean` (`internal/app/testhelpers_test.go:115-126`),
  which already fails tests on the other diagnostics.
- **(b) A documented owner-less memo for shared state.** Today the only
  way to get one is to make it outside any component. `ui` exports no
  `NewRoot` or detached owner (it is used only internally: `flow.go`,
  `virtual.go`, `layer.go`…). Something like `ui.Detached(func())`, or
  `ui.NewSharedMemo`, with the warning that it lives while its sources do.
  *Cost:* small. *Upstream:* plausible, but upstream may prefer "make
  memos in views" as the only answer. Fix the docs in the same PR
  regardless.
- **(c) Reference-counted lifetime (MobX's computed model).** An owner's
  disposal *detaches* a memo that still has subscribers instead of
  disposing it, and the memo disposes when its last subscriber unlinks.
  That removes the bug class instead of reporting it. *Cost:* a semantic
  change in the reactive core. `OnCleanup` timing inside memos changes,
  the unsubscribe path gains a check, and inner owners of a detached memo
  need a rule. *Upstream:* design discussion only. **Don't carry it as a
  fork patch**: forking the reactive core's semantics is how we'd end up
  alone again.
- **(d) Panic on a disposed read in dev:** no. Reads during exits and
  teardown are legitimate, and a report gives the same information
  without killing the app.

### 2.2 A measured size is one frame late, so a fresh mount paints wrong once

**What happens [verified]:** `Element.Size()` registers `checkSizes` as an
after-frame step (`ui/elsize.go:43`), which posts each change as a handler
(`:81`) for the *next* frame. A remounted list reads 0 on its first frame
(test 4).

**Proposals:**

- **(a) Settle watched sizes before paint.** In `engine.frame`, after
  `layout()`, run `checkSizes` synchronously. If any watched size changed,
  flush the bindings it woke and lay out again, at most once or twice,
  then paint. The engine already does this for two other cases: it lays
  out again after `beforeLayout` (AutoFocus, `ui/engine.go:1040-1047`) and
  after `rehover` (`:1064-1065`). Browsers do the same: ResizeObserver
  callbacks run after layout and *before paint*, with a depth limit.
  *Cost:* one extra incremental layout pass, only on frames where a
  watched size changed. It needs a loop guard and doc changes ("changes in
  the frame that resized it"). *Upstream:* yes, it is a general fix with a
  clear precedent.
- **(b) Seed a remade node with its predecessor's size.** See 2.3(b).

### 2.3 `Dynamic`/`DynamicOn` remakes are costly in state and invisible

**What happens [verified]:** `dynamic.run` (`ui/flow.go:222-309`) makes the
new subtree in a new root owner (`:237`), then disposes the old one
(`:274`). Nodes, owners, sizes and Enter state all start fresh. The one
thing it already carries over is **the focus**, by path
(`:229-233`, `:296-306`), because upstream hit exactly this with
"a disclosure expanding a pane". Remakes show up nowhere except the
`Stats.Made` total.

**Proposals:**

- **(a) Count remakes, and warn about suspicious ones** (recommended
  second). In dev builds and Tester only, record per `Dynamic` site (its
  `file:line`, as `inspector_editor_test.go:294` already records where
  elements are made): the runs, the nodes made per run, and the last key.
  Then:
  - Tester gets `Remakes() []Remake{At, Runs, Made}`, so Hive can budget
    them per test ("a settle with nothing new remakes nothing").
  - **Warn when a `DynamicOn` key changed but prints the same.**
    `sameDynamicKey` already prints keys with `%T:%v` for keys that `==`
    can't compare (`ui/flow.go:401-412`). In dev, when `==` says they
    differ, print both, and if the strings are equal, report it. That
    catches bug #1 (a pointer to equal contents prints as `&{…}`) and a
    whole class like it. The cost is two `Sprintf` calls on the remake
    path in dev only. A remake costs far more than that.
  - The inspector gets a **Remakes** list and a "flash remade subtrees"
    overlay, like React DevTools' "highlight updates".

  *Cost:* small to medium, all behind the inspector build tag
  (`mygo_noinspector`), so release apps link none of it.
  *Upstream:* yes.
- **(b) Carry node state across a remake, as the focus already is.**
  When the new subtree has a node at the same key path and of the same
  kind as the old one, it inherits the old node's last layout size (so
  `Size()` and the list's measured width are right on frame one), its
  Enter-completed state (so an Enter doesn't replay), and its scroll
  offset. This is the "morph" idea, applied to engine state only. It does
  not reconcile props or owners, so it stays inside the RFC's model. It
  would have hidden #3 and the visible half of #4. *Cost:* medium.
  `focusPath`/`pathOf`/`at` exist to build on, and it needs tests for
  keys that move. *Upstream:* propose it as an issue first. It changes
  what a remake means, so upstream should agree to it before we write
  code.

### 2.4 Equality is opt-in and hand-written

`NewMemoFunc`, `NewSignalFunc` and `WatchFunc` take an `equal`, and
nothing helps write a correct one. Hive has 5 `pickFunc`s compared with `reflect.DeepEqual`,
which are correct but allocate and walk everything, plus one
`return false` and several pointer compares. `ui.Store` already builds
**comparers from a type's layout** for flat types and pointers to flat
types (`docs/rfc/retained-ui.md`, "Stores").

**Proposal:** export that as `ui.Same[T]() func(a, b T) bool`, structural
for flat structs and pointers to them and `slices.Equal` for slices of
them, so that `ui.NewMemoFunc(fn, ui.Same[T]())` is the obvious default.
*Cost:* small to medium (reuse `store.go`'s comparer). *Upstream:* yes.
Hive can ship its own version of it today in `pickFunc` (see 3.4).

### 2.5 Smaller items

- **Docs:** `docs/ui/views.md:114` should say plainly that signals are
  unowned and memos, effects and watches are owned, and what that means
  for shared objects. `docs/ui/performance.md`'s table says `ui.Dynamic`
  "tears down and remakes everything … keep small". It should also say
  *what is lost*: memos made inside, sizes, Enter progress, scroll.
- **The porting guide** (`docs/rfc/porting.md`) could add "a 0.x argument
  is a reader, not a `DynamicOn` key", and "don't center by measuring".

### 2.6 What goes upstream, in what order

One PR open on `egoist/mygo` at a time, each fully tested:

1. **Disposed-memo reads reported** (2.1a), with the docs fix. Small, no
   behavior change, and it would have caught bug #2 in Hive's existing
   `projClean` tests.
2. **Remake counts, and a warning for keys that print the same** (2.3a).
   Dev-only. It would have caught bug #1 and the deck.
3. **Watched sizes settled before paint** (2.2a). A behavior change, with
   precedent.
4. **`ui.Same[T]`** (2.4).
5. **Engine state carried across a remake** (2.3b): an issue first, then a
   PR if upstream agrees.

**Fork-only:** while one of these waits for review, we can carry it in
`PATCHES.md` as usual. Nothing here needs to be fork-only for good. **Not
proposed to anyone:** reference-counted memo lifetimes (2.1c) as a fork
patch. Raise it upstream as a design question, or not at all.

---

## 3. The honest trade-off

### 3.1 What 1.0 bought, measured

From `docs/proposals/mygo-1.0-trial.md` §3 (workbox, headless Tester,
medians of 6, counts first):

| Frame | 0.x | 1.0 |
|---|---|---|
| Nothing changed, 4k / 12k / 24k elements | 1.09 / 8.75 / 20.3 ms (a full build) | 4.3–4.4 µs (no frame) |
| One label changed, 24k | 21.5 ms | 14.0 µs |
| A key typed above 24k elements | 40.8 ms (2.5 builds, 60k elements built) | 7.6 µs |
| A row appended to a plain column, 24k | 21.1 ms | 4.40 ms (the one case that grows) |

**Hive's own transcript** (trial §3, the Lead's port, 2,000 events):

| | 0.x | 1.0 |
|---|---|---|
| A keystroke | 4–5 ms, 2 builds | 9.9 µs |
| A scroll step | 11.4 ms, 40 builds | 80 µs |
| A streaming delta | 6.31 ms | 0.88 ms on beta.4, 0.49–0.81 ms on `752fc6cf` |
| The first build | 2.57 ms | 3.94 ms |

Upstream's Mac dashboard (M5, 33k elements): hover 60.7 → 2.5 ms, filter
74.2 → 7.9 ms, sort 91.4 → 10.5 ms.

On 0.x, Hive's frame time grows with the window. On 1.0 it grows with the
change. A Hive window with a big transcript, a deck and a sidebar is
exactly where 0.x passes the 8.3 ms budget of a 120 Hz frame.

### 3.2 What immediate mode made impossible to get wrong

- **Staleness.** Every frame read the model fresh. There was no settle to
  forget, no equality to get wrong, and no snapshot to go stale. 1.0 Hive
  has 594 settle sites and about 390 equality-gated memos.
- **Lifetimes.** Nothing derived outlived a frame, so nothing could be
  owned by the wrong thing. 1.0 has owners, and #2 is an ownership bug.
- **Identity across "rebuilds".** A 0.x rebuild *kept* nodes by key, with
  their size, scroll and animation state. A 1.0 `DynamicOn` *replaces*
  them. #1, #3 and #4 are all state lost in a replacement.
- **Frame-shaped logic.** Counting builds and reading hover fresh each
  frame worked, because frames were the model (19b6dbf5a, the journal).

0.x had its own traps, so this is not a clean sweep. Keys colliding or
moving carried state to the wrong element. A key built the view 2.5 times.
`Clicked()` was answered during a build. And the cost cliff above never
went away: the partial re-rendering plan would have been our own engine
work, chasing the same model 1.0 shipped.

### 3.3 What retained mode has cost Hive in correctness so far

In about two days since the port (4a21b9ff4, 8 Dec), I count eight bugs
that 0.x could not have had:

| Bug | Class |
|---|---|
| cb1b5c397 zoomed header flicker | equality (identity) → remake |
| 2a6e979c5 missing sent messages | ownership (dead memo) |
| da22cf0e one-frame text jump | remake → unmeasured mount |
| deck / image overlay flicker (open) | equality (`return false`, clocks in signatures, side-effecting memo) → remake |
| f31cf231a missing optimistic messages, FollowEnd | missed invalidation (no settle), ordering |
| 5deb774bf thinking row stuck | value captured at mount |
| 19b6dbf5a picture cache thrash | frame-counting logic |
| journal: a git read in `onMain` didn't redraw | missed invalidation |

Seven of the eight sit in **two** mechanisms: remakes (equality decides
when, and state is lost on each) and invalidation (who notifies). Both are
mechanical enough to grep for and to report at run time (sections 1 and
2). That is the difference from React's experience as Nate describes it.
React's re-render-and-diff makes stale closures and effect dependencies
*semantic* problems that tooling can only lint. Here, what MyGo knows
(this memo is disposed, this key printed the same) is enough to flag
nearly all of them where they happen.

What 1.0 does **not** fix: Hive's model is plain Go mutated in place.
Every model that MyGo can't see needs a "now tell everyone" (`settle`). A
`ui.Store` closes that gap, and Hive doesn't use one.

### 3.4 The hybrids, weighed

1. **Coarse invalidation by default, fine-grained as an opt-in.** Hive
   already has this (`a.rev` + `pick`), and it is the right shape for an
   app this size. It gets 1.0's frame costs (nothing runs per frame), and
   a settle costs O(mounted picks), each O(1) or a lookup. It is unsafe
   today for two reasons: equality is hand-written, and changes become
   remounts. Make it safe:
   - `pickFunc` defaults to structural equality (a reflect-built comparer,
     or `ui.Same` once it exists). Ban `return false` and pointer keys in
     review.
   - `DynamicOn` keys cover structure only. Changing content goes in
     bindings, and rows go in `For`/`List`.
   - Split `a.rev` by domain, so a settle wakes only its domain's picks.

   **I recommend this.** Its cost is Hive-side work plus MyGo diagnostics
   (2.1a, 2.3a), and nothing in MyGo's model changes.
2. **A `Dynamic` that re-runs cheaply and keeps what it can.** A full
   reconciling `Dynamic` (re-run the body and diff props by key, as
   rune/Elm do) is the "immediate-mode island". The RFC weighed it and
   rejected it as the general model: "state leaks between rows by
   position", Go can't skip unchanged children, and rune's own data says
   re-running "too much" dominates real apps, so they added memos and
   `Tracked` regions anyway (`docs/rfc/retained-ui.md:68-125`, `:229-233`).
   It would also bring back React's problem: memos made in a re-running
   body need hooks-by-order (the RFC's hot reload already adopts signals
   by order, `:181`), which is the rule-of-hooks class of bug. **The cheap
   80% is 2.3(b):** keep engine state across a remake, with no prop
   reconciliation and no hooks. That would make Hive's 303 `DynamicOn`s
   forgiving without changing the model.
3. **Immediate-mode islands as a new primitive**
   (`ui.Immediate(func(c *ImmCtx))`, rebuilt every change and diffed by
   key, inside a retained window). It is feasible, but it is a second
   engine path with its own tests, inspector and docs, and upstream is
   unlikely to want it. Revisit it only if 1 and 2 fail.
4. **Back to 0.x, plus our partial re-rendering plan.** The cost:
   - the port is 893 files in `internal/app` (70.9k insertions, 54.2k
     deletions in 4a21b9ff4), including 254 new `*_state.go` files;
   - 114 later Hive commits touch `internal/app`, and each would need
     re-porting backwards;
   - the fork's patches, ported and redesigned for 1.0, would be dropped
     for 0.x's 46 again;
   - upstream fixes stop for good;
   - the frame costs in 3.1 come back. Partial re-rendering would claw
     some back, by building dirty tracking, retained nodes and per-subtree
     rebuilds: the trial doc's own conclusion was that this is "the start
     of what upstream already shipped as 1.0", owned by us alone.

   It would also not remove the remake class entirely. A partial
   re-render *is* a remake of a subtree, so it needs keys that keep state,
   which is 2.3(b) under another name.

### 3.5 Recommendation

**Stay on 1.0.** Fix Hive's current bug classes at the source, and make
MyGo loud where it is silent:

1. **Hive, this week:**
   - Replace the focus remount at `space_panes.go:534` with a `Watch` that
     focuses the composer (test 5).
   - Centre replies by layout and drop `cs.listW` (test 4b).
   - Take the clocks and statuses out of `flightSig`/`threadSig`, and move
     the deck's rows to keyed `For` with bound ages.
   - Make the image viewer's page memo pure.
   - Give `pickFunc` content equality by default and remove the
     `return false`.
2. **MyGo, upstream, in order:**
   - disposed-memo reads reported (2.1a);
   - remake counts and the prints-the-same key warning (2.3a);
   - sizes settled before paint (2.2a);
   - `ui.Same` (2.4);
   - state carried across a remake (2.3b, as an issue first).
3. **Hive's tests:**
   - Add `DisposedReads()` and a remake budget to `projClean` once they
     exist, so the next bug of these classes fails a unit test instead of
     reaching Nate as a flicker.
   - Split `a.rev` by domain as the model files are touched.

**What would change my mind:** if, after 1–3, identity and remount bugs
still arrive more than about once a week, retained mode is costing more
than it saves for an app shaped like Hive. Then the island primitive
(3.4.3) is worth building, and that is a better next step than 0.x.

## Appendix: the repros

`retained-mode-assessment-A/footguns_test.go.txt`, with output in
`footguns-output.txt`:

| Test | Shows | Result |
|---|---|---|
| `TestAssessSharedMemoDiesWithItsView` | memo on a shared object, remount, write | shows `items 10`, not `items 20`; untracked, owned writes and static effects all empty |
| `TestAssessMemoPerViewSurvives` | the idiom | `items 20` |
| `TestAssessCloneInMemoRemakesOnEveryBump` | `Clone` in a memo keyed by pointer, 10 bumps that change nothing | 810 made, 1,610 measured, 10 frames; with the same node: 0, 0, 0 |
| `TestAssessNeverEqualMemoAndSignatureKeys` | `return false` memo feeding a signature key with a clock | 5 quiet bumps: 0 made; 1 bump after the clock ticks: 6 made, the row's Enter replays (y −3.9 vs 4.0) |
| `TestAssessRemountedListPaintsUnmeasured` | inset from `l.Size()`, remount | x = 200, then **0**, then 200 |
| `TestAssessLayoutCentringIsRightOnFirstFrame` | the idiom: max width, centred | x = 200, 200 |
| `TestAssessFocusFlipWithoutRemount` | two focus flips, remount vs `Watch`+`Focus` | 124 made vs 0 |
