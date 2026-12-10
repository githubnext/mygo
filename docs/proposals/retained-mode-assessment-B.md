# Retained MyGo after the Hive port

**Recommendation to Nate:** Keep 1.0, but stop using subtree replacement to update
ordinary state. Keep the conversation mounted when focus changes, move the deck
off the app-wide tick, and make MyGo diagnose a memo that has outlived its
owner. These really are retained-mode correctness problems. Hive exposes them
more often than it needs to, but the framework currently makes some of them
too easy to write and too hard to see.

**Evidence:** Hive at `134ff49e` (read-only), the four commits in the brief,
MyGo fork at `2038ef84`, upstream's beta.8
[retained UI RFC](https://github.com/egoist/mygo/blob/v1.0.0-beta.8/docs/rfc/retained-ui.md),
and the journal *Porting a MyGo 0.x app to 1.0: pitfalls*. `internal/app/…`
references below are Hive; `ui/…` and `internal/reactive/…` are MyGo. **Verified**
means checked in source, history or the stated headless probe, not observed in a
live desktop session. **Inference** is a plausible failure or design consequence
not demonstrated in Hive. No GUI tests or new timings were run.

## 1. Hive's usage smells

These are lexical counts in non-test Go under `internal/app` at the pinned
checkout, with the named examples inspected. Call sites are not live subscriber
counts; aliases, multiline shapes and indirect calls can escape narrow searches.

| Pattern and rough scale | Evidence and what to do instead |
| --- | --- |
| **One app-wide revision:** 350 `pick`, 53 `pickFunc`, 38 direct `a.version().Get()` and about 600 `a.settle()` sites. | **Verified:** every `settle` bumps the revision; `pick` is explicitly intended for cheap lookups (`port_signals.go:27–58`). The equality cutoff saves downstream work, not the compute of an observed selector checking that cutoff. Keep the bridge for cheap, cold reads. Give high-frequency domains their own revision or typed signals at mutation boundaries, batched with the rest of the update (`app.go:327–347`). Hive already has per-thread `seq` vs. `shape` and skips threads with no consumer state (`threadsig.go:18–22,47–87`); copy that pattern for workspace topology, cards, and image-load state rather than making every Go field a signal. |
| **Always-unequal `pickFunc`:** one explicit site found, the deck root. | **Verified:** `deck.go:61–98` scans threads and builds the deck projection; `deckflight.go:45–103` walks, groups and sorts it. `return false` means every recompute publishes, not that the whole deck remounts: the heading, stack, flight and capacity have their own equality cuts (`deckflight.go:132–154,317,464`; `deck_stack.go:77–81,107–113`). Move cards/order, queue, machines and time-based expiry to named sources; use small immutable section projections, stable card IDs and leaf bindings. If a section intentionally remounts on card navigation, key that navigation, not every face value. Don't replace `false` blindly with deep equality over mutable model pointers: an old and new projection can alias the same already-mutated object. |
| **Fresh identity as change:** one confirmed clone-induced incident, already fixed; roughly 100 `.Clone`/`slices.Clone`/`maps.Clone` hits are a broad audit pool, not 100 bad memos. | **Verified:** `cb1b5c397` removed a fresh zoomed leaf on every revision. `space.Same` compares `Leaf` values including the pointer, and the downstream `headKey` includes the pointer too (`space/layout.go:202–218`; `space_panes.go:134–151,417–436`). The brief reports 174 nodes per settle; the checked-in regression asserts **zero** nodes after the fix (`space_zoom_test.go:39–55`), and I did not independently measure the 174. Keep identity stable, or compare detached value projections with explicit equality; confine `DynamicOn` keys to structural identity. Cloning a slice to avoid aliasing can be right: the asks selectors clone then compare contents (`conversation.go:237–243`; `subagent_view.go:223`). |
| **Rebuild on focus:** two confirmed conversation paths; 31 `ui.Dynamic` and 300 `ui.DynamicOn` sites total, not 331 defects. | **Verified:** the thread-pane focus predicate remounts the conversation (`space_panes.go:529–537`); the side chat increments a generation to remount and take focus (`leadaside.go:363–375`). That boolean flows to the composer; Hive already knows how to focus a mounted element (`conversation.go:235–267`; `composer.go:163–172`). Keep the transcript and composer mounted by their actual identity. On a focus request, focus the live composer from a handler/watch (guard against modal/find ownership, use mount-time autofocus only when truly mounting); use bindings for focus-dependent appearance or input eligibility. Do not assume the runtime's attempt to restore focus by path restores scroll anchors, selection or view-local state. |
| **A view-owned computation or handle stored on shared state:** one confirmed escaped memo, fixed; four syntactic `*ui.Memo` field declarations across two files remain as audit targets, not four escapes. | **Verified:** `2a6e979c5` moved the items memo from `newConvSig` to `listItems`, built in each consuming view (`conv_list.go:49–50,151–162`). The shared transcript map deliberately outlives any individual view (`conv_sig.go:320–355`). Keep signals/data there and computations in the view. **Inference:** `cs.listEl` and the single `cs.listW` still carry view-local state on that shared object (`conv_sig.go:153–158`; `conv_list.go:32–43,73–102`); two mounts of different widths can share the wrong fallback width, and a single list handle can represent only one mount. No assertion here that either is an observed bug. Keep geometry and selection/scroll handles per mount and route model commands to an explicitly chosen view. |
| **Computation with side effects / manual notification:** at least two confirmed deck derivations with side effects; the ~600 settles are mutation-audit candidates, not missing-notification counts. | **Verified:** `deckNow` calls ordering/timer machinery (`deck.go:74–81`; `activelist.go:225–248,297–319`); `stackOf` mutates the cursor inside a selector (`deck_stack.go:83–108`; `deck.go:43–55`). A lazy memo is not an event handler: it runs when observed and stale, and equality applies *after* it computes (`internal/reactive/signal.go:78–80,107–121`). Publish cursor normalization, reorder and expiry from explicit update/handler paths; derive faces without writes, scheduling or polling. The journal records a posted async result that changed plain fields without notification; `a.update`/`a.post` are the existing seams, whereas `quietly` deliberately skips settling (`app.go:327–357`; `port_signals.go:43–45`). No defensible static count of missed writes. |

**What the three fixes actually tell us.** `cb1b5c397` fixes incidental structural
identity. `2a6e979c5` fixes a real lifetime mismatch: `Dynamic` builds the
replacement before disposing what showed (`ui/flow.go:234–243,261–295`).
The replacement therefore grabs the still-shared `convSig` and initially gets
valid rows; then disposal kills its old items memo. Row data can keep changing
and other readers can keep updating while list membership is stuck.
`da22cf0e` fixes a distinct geometry mismatch from that same focus remount:
the reply inset depends on the list's *last published* width, not the width at
which the layout will measure the row. It seeds the new list from the previous
width; it does not remove the remount. Hive now has count, remount/update and
per-frame geometry regressions (`space_zoom_test.go:13–56`,
`conv_remount_test.go:19+`, `conv_sig_test.go:560+`).

**Deck and viewer remain unproven.** The deck's selector fan-out is established,
and its animated face is under a tracked `Dynamic` (`deck_stack.go:216–251`).
A propagated change to the face or another build-time read can restart its
transitions; the revision bump alone does not prove that happened. The image
viewer has a separate comparable viewer key and a page key with image/GIF
identity, loading and error state (`pictures.go:279–286,327–360,376–405`);
the compare branch keys on two image sources and derives fit from `room.Size()`
(`pictures.go:491–534`). Asset lookup also does a filesystem check at selection
time (`pictures.go:218–240`). **Inference:** resource identity churn, a fresh
size-dependent fit, and parent remount are distinct hypotheses. Trace which key
changed, owner mounts/cleanups, source/load state and first-frame geometry for
the same no-op settle, card turn and image refresh. Don't call the deck's
comparator the viewer's root cause without that evidence.

## 2. Genuine MyGo footguns and hardening

**Current contract, not the original sketch.** `NewMemo` uses `==` and
`NewMemoFunc` uses the caller's equality (nil means always changed); unlike a
signal, a memo is adopted by the current owner (`internal/reactive/signal.go:13–44,78–121`;
`owner.go:502–542`). `Dynamic` follows direct build-time reads, even incidental
ones; `DynamicOn` follows its key, not its body. Both replace nodes and owners
after a successful build, despite the RFC's earlier line about matching
children by key (`docs/rfc/retained-ui.md:163–169,221–234`;
`ui/flow.go:122–170,261–295`). `Show` replaces a branch on a boolean flip;
use a visibility binding if the same stateful content should survive
(`ui/flow.go:71–103`; `ui/engine.go:1630+`). `For` moves unchanged keyed
rows but remakes a row when its item changes under the same key. `ForStore`
retains by key and binds an item's changing fields; a virtual `List` keeps
only the rows it needs. Neither key saves a row when its *container* is
replaced (`ui/flow.go:349–370,453–462`; `ui/forstore.go:16–35`;
`ui/list.go:176–200`). `Element.Key` is not a general reconciliation hook
(`docs/ui/inspector.md:180–181`; `ui/flow.go:280–295`).

**Verified headlessly:** three standalone tests in a scratch directory, against
the unmodified fork, via `GOWORK=off go test -p 2 -count=1 -v
<scratch>/retained_test.go`. All three passed; these probes assert current
behavior and controls, not proposed fixes. No sleeps, real windows or timings.

| Probe | Result |
| --- | --- |
| `TestDynamicWork`: observed memo over a revision; return the same pointer or an equal-valued fresh pointer; `DynamicOn` builds 12 labels with the same 12 unique element keys across runs. Bump revision once. | Two memo computes total in both cases. Stable pointer: **0** new nodes, **0** cleanups. Fresh pointer: **12** new nodes (`Tester.Stats().Made`), **12** cleanups, unchanged label text. Keys did not reconcile the children. |
| `TestSharedMemo`: store the first branch's memo in an outer variable, bind its value to text, flip the branch once, then change the source from 1 to 2; repeat with a per-branch memo. | Shared memo computed **once**, text stayed **1**. Per-branch memo computed **three** times, text became **2**. No panic or missing-source warning. |
| `TestFirstListFrame`: a 400-DIP list with one label, padding `10 + width/4`, once at initial mount and once after `DynamicOn` remount. Inspect the scene after each frame, including the frame the `Tester` constructor draws. | `Size()` gave x = **10, 110, 10, 110**. Feeding a view-local width signal from `List.OnWidth` gave **110, 110, 110, 110** in the same fixture. This proves the alternative for a simple list, not its integration with Hive's wrapped Markdown, width changes or follow-end. |

| Hardening | Proposed change, limits and upstream fit |
| --- | --- |
| **Disposed memo: warn in dev; optionally fail in tests.** | A read can return a familiar cached value: `refresh` exits on disposed, `Get`/`Peek` return the cached value on the ordinary path, and disposal unlinks upstream dependencies without waking the old readers (`internal/reactive/reactive.go:497–504`; `signal.go:216–229,258–261`; `owner.go:519–542`). Add a deduplicated issue with creation and read sites (tracked `Get`, explicit `Peek` distinguished). **A read check alone misses Hive's exact sequence:** its last read can be before disposal, and no change schedules the reader again. Also report a disposed memo with a still-live dependent **after** owner teardown/the batch, so normal complete subtree removal does not warn. Start as a warning, with an opt-in `Tester` assertion; a blanket dev panic could break cleanup or change error-boundary behavior. Dev-only stack capture, deduplication and checking subscriber edges cost memory and work; keep off the production path. **First upstream PR**: narrow diagnostic plus tests for live dependent, no warning on joint disposal, and stale read. |
| **Do not default to reference-counted memos.** | Graph refcounts can keep a memo with active observers, but can't observe Go references, `Peek`, or future subscribers. Keeping a memo alive can also keep view-local closures and objects after cleanup; its sources or nested owners may already be dead. A zero-count gap between two mounts does not necessarily mean the app is finished with it. Prefer model signals, per-view memos, or explicit owner/promotion with explicit disposal *if* multiple apps show real need and can prohibit captures from short-lived views. Ownership and scheduler semantics would then need tests for transfer, failure boundaries, teardown and no leaks. **Do not upstream automatic refcounting;** any Hive-specific lifetime helper belongs in Hive, not the fork. |
| **First-frame geometry: measure with constraints, not yesterday's box.** | The list **already measures before it paints** at `rowWidth()`; the stale value is the separate `Element.Size()` signal published after `present` (`ui/virtual.go:775–813,978–1005`; `ui/elsize.go:20–23,39–55,59–84`; `ui/engine.go:1026,1067–1081`). For Hive, keep the list mounted and try the existing `List.OnWidth` hook, which supplies viewport content width before it makes visible rows (`ui/list.go:705–718`); account for padding/gutters, verify narrow and wide panes, resizing, concurrent mounts, first paint and anchor preservation. Layout-native constraints are preferable where expressible. **Upstreamable now:** docs/example and a headless regression for the intended width hook. **Possible later API:** an opt-in layout-time row constraint/helper for width → child geometry if the hook proves inadequate. Do not move generic `Size` notifications before paint by default: size-driven writes can change layout, mounts, focus or anchor again. A generic prepaint variant needs a bounded extra layout/flush, cycle detection/diagnostics and a defined fallback; it can reshape twice on the expensive path. |
| **Replacement work: attribute it to the boundary.** | `Stats` and Inspector Performance already show aggregate work; Issues already reports untracked reads and static effects (`ui/engine.go:713–735`; `ui/tester.go:417–420`; `ui/inspector.go:519–542`; `docs/ui/inspector.md:160–181`). Add opt-in records at `dynamic.run` for **successful replacements vs. mounts**, call site, distinct replaced roots, descendants made/retired, and change cause. Accumulate across an input/reactive flush and the following frame, including layout-mounted list rows (record the boundary when allocating or track attribution to it; a `Made` delta around the body alone misses these). Separate deferred exits from teardown and avoid double-counting nested boundaries. Rate-limit large or repeated changes rather than flagging a legitimate big page switch: e.g. a configurable 100-node budget crossed on consecutive updates, with the exact size and frequency visible. Treat pointer-key changes as a hint on an already-hot boundary, not a warning that two objects are equal: pointer identity may be intentional and custom equality is opaque. No `DeepEqual` or value dumps on hot paths. **Upstreamable after the diagnostic**, with disabled overhead negligible and exact-counter tests. |
| **Show remounts, not just repaint.** | Build on the inspector's existing tree selection, frame history and overlay hook (`ui/inspector.go:507–548`; `docs/ui/inspector.md:160–167`). An opt-in “Flash replacements” mode outlines the surviving boundary or its replacement bounds and labels it `+made / −retired`, sourced by call site; show a short history even if the old node is gone. Don't flash every paint as if it were a teardown. Costs include bookkeeping, source resolution, overlay painting and testing nested/removed boundaries; keep it out of `mygo_noinspector` and exclude its own work. **Upstreamable separately once attribution exists**. Hive's settle reasons and scene-specific thresholds stay app-local. |

One low-cost addition: teach the migration guide to pair `For` vs. `ForStore`
with “same key, changed item,” the two meanings of a row key and an element's
automation key, and “build once” vs. “watch/apply.” The journal's lost
automation keys and frame-count assumptions are migration traps, not evidence
that all composition must be re-run. Upstream submissions should start on
`upstream/main`, check for existing fixes, and go **one PR at a time** (fork
`AGENTS.md`, “Fork & Upstreaming”). No permanent fork of ownership, a new
diff reconciler, or a second engine is warranted by these findings. If an
urgent diagnostic needs to ship before upstream review, keep it narrow and
temporary in the fork.

## 3. The honest trade-off

**What 0.x made impossible in this update path:** once a fresh view ran after
an update, it could not miss that updated Go field because a selector forgot
to subscribe, cut off a real change, or belonged to an unmounted owner. Plain
`if`/`for` recalculated structure; the view did not have to distinguish a
focus move from a remount in order to keep a memo alive. This did not make
all UI fresh without a requested build, or remove keys, state lifetimes and
layout ordering. The old view docs explicitly distinguish build-scoped
elements from persistent handles and show keyed identity, and the 0.x
benchmark notes a paint-only fast path (`ebea6a01:docs/ui/views.md:3–20,81–97`;
`ebea6a01:ui/framecost_bench_test.go:41–83`). The specific mount-size issue is
not intrinsic to all retained systems; it is a layout dependency expressed
through a last-frame observation in this one.

**What 1.0 asks us to get right:** publication, dependency capture, equality,
structural identity, owner lifetime and the layout/paint boundary. The runtime
can catch a signal read in an untracked body, but not arbitrary reads/writes
of plain Go fields or a comparator that encodes the wrong semantics
(`internal/reactive/reactive.go:275–286`; `docs/rfc/retained-ui.md:138–158`).
So Nate's concern isn't just React association: the old model let a view
stay a function of present state, and the new one makes parts of that
function long-lived. In return, it does not have to rebuild or even paint
unchanged content. That's only a win if we keep boundaries stable and can
see when we didn't.

**Measured trade, not a fresh beta.8 benchmark.** The previous
[trial](mygo-1.0-trial.md#3-performance) (`:382–459`) used headless
Linux/x86-64 `ui.Tester`, with a six-run median for the synthetic fixtures.
At 24k non-virtual nodes:

| Operation | 0.x | Trial 1.0 |
| --- | ---: | ---: |
| Request with nothing changed | 20.3 ms | 4.4 µs, no frame |
| One visible label changes | 21.5 ms | 14.0 µs, one binding |
| One key above the rows | 40.8 ms, 2.5 builds on average | 7.6 µs, one binding |
| Append to growing plain column | 21.1 ms | 4.40 ms, ~42.9k nodes measured |

In Hive's actual **transcript trial fixture** (2,000 events, three-run
median, plain beta.4; trial `:434–455`), typing went **4–5 ms → 9.9 µs**,
scroll **11.4 ms → 80 µs**, streaming delta **6.31 ms → 0.88 ms**. With
the row-measure fix the rerun got **0.49–0.81 ms/delta** at 2,000 events;
its old ~0.45 ms **per build** is not the same as cost per event. Initial
build went the other way: **2.57 → 3.94 ms**, **16.3k → 38.5k allocations**.
The synthetic virtual streaming case was essentially tied (~0.4 ms) because
both shaped the growing paragraph. These are engine or harness costs, not
shipping Hive's end-to-end latency or a guarantee for every edit. The trial
also cites a separate Mac/Metal dashboard benchmark, not a Hive run
(`:457–459`). The strongest evidence is eliminating repeated whole-view work
on input and scrolling, not that every operation gets orders of magnitude
faster.

| Hybrid | How much would it buy? |
| --- | --- |
| **Bounded immediate-mode islands inside 1.0.** | **Best near-term bet.** A small ordinary-Go `DynamicOn` keyed by a local semantic revision is already possible for cheap, mostly stateless content. It still replaces its children; don't put the composer, transcript or image state there. Paint-only content can use `Element.Draw`/`Repaint`, but a canvas does not give you native controls, row focus or accessibility for free (`ui/flow.go:142–170`; `ui/engine.go:1874–1900`; `ui/custom.go:11–24`). Retain the expensive shell/lists and bound island size. Keeping most of the measured gains this way is plausible, not benchmarked. |
| **Rerun a `Dynamic` body and diff the result.** | Can preserve nodes/state and reduce churn *if* backed by a staged, declarative descriptor with stable keys and explicit update/cleanup semantics. Current builders allocate nodes, handlers, owners and bindings during execution; rerunning them and grafting by key doesn't tell us which closure or resource to keep, or how to undo an effect (`ui/flow.go:221–295`; RFC `:125–158,223–234`). Build/diff remains proportional to the rerun region and still has identity rules. Consider a narrow declarative island experiment only if real usage proves the simple boundary insufficient; never silently change `Dynamic` to reconcile. |
| **Coarse invalidation by default, fine-grained opt-in.** | A **domain-local** revision with equality at the leaves is a useful migration default, and still simpler than a signal per field. A **global** tick as the steady state is what Hive already tried: it cannot redraw state it neither tracks nor reruns, and hot observers still do broad selector work (`port_signals.go:27–58`; `deck.go:61–98`). Global rerun-and-diff makes more plain-field reads fresh at the expense of doing broad work again. Keep coarse local publishing, not coarse global rebuild. |
| **0.x plus partial re-rendering.** | The trial discusses, but does not benchmark, that plan (`mygo-1.0-trial.md:19–32`). Damaging only changed pixels isn't the missing part: partial renderer redraw already existed (RFC `:47–59`). To remove most of the measured build/layout cost, 0.x would have to skip unrelated builders and layout while keeping parent geometry, input and identity coherent. Explicit dirty regions/local state can make this easier than per-property tracking, but then a missed dependency crossing a region can go stale again. Owning that engine and porting fixes forward is a separate program, not a rollback with a known performance result. |

**Decision:** Retain 1.0 and make a small set of invariants enforceable:
an unrelated settle makes zero new conversation/header/overlay nodes; focus
doesn't reconstruct the transcript or composer; a real list update still
arrives after remount; first painted geometry is right without waiting for
settle. Use `Tester` counts and first-frame assertions for these, and isolate
deck/viewer causes before changing equality rules. Revisit the choice if
representative Hive workflows still require ongoing lifetime/identity fixes
after these changes, or a bounded-island prototype can meet the same work
budgets with materially fewer ways to go stale. Measure both resident/initial
cost and steady-state work on that prototype before deciding.

Going back is costly even if the original revert applies. The brief's
“~200 files” conveys the scale, but isn't the count on the specified squash:
`git show --stat 4a21b9ff4` reports **912 paths** total; **893** under
`internal/app`, including the broad state/test split, and **387** app paths
after excluding `*_state.go` and `*_test.go`. Those are scope markers, not
counts of changes that must be rewritten by hand. A revert to the original
snapshot is not the same as porting today's app back: it would have to preserve
subsequent features and re-adapt tests, focus, automation names and APIs
(trial `:499–507`; journal). That is a real cost, not a reason to disregard
future correctness data; the measured interaction gains and the small,
demonstrable fixes are the reason not to pay it now.
