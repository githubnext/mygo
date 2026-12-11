# Layout

Elements lay out their children with flexbox in device-independent pixels
(DIPs). Layout properties are style attributes of package `style` (imported as
`s`):

```go
ui.Row().Style(s.Gap(8), s.Padding(12)).Children(func() {
	ui.Icon(folder)
	ui.Text("Documents").Style(s.Grow(1))
	ui.Text("12 items").Style(s.TextColor(s.Palette.TextMuted))
})
```

## Containers

- `ui.Column()` stacks its children from top to bottom and stretches them
  across its width (`s.Direction(s.Vertical)`, `s.Align(s.Stretch)`).
  `ui.Box()` is a column too.
- `ui.Row()` lays its children out side by side and centers them
  vertically (`s.Direction(s.Horizontal)`, `s.Align(s.Center)`).
- `ui.Spacer()` takes the free space along its parent's direction
  (`s.Grow(1)`), pushing siblings apart.
- `ui.Divider()` draws a 1 DIP line across its parent's direction.
- `ui.ScrollView()` scrolls its children vertically (`s.Overflow(s.Scroll)`):
  as high as they are, scrolling where its parent has less room; give it
  `s.Grow(1)` to fill the room its parent leaves. For long collections, [`List`](list.md), [`Table`](table.md),
  [`Tree`](tree.md) and [`GridView`](grid-view.md) mount only the rows in
  view.

Any element can set `s.Direction(s.Horizontal)` or
`s.Direction(s.Vertical)` in its style. `s.Reverse(true)` lays the children out the other way, a
row from its end and a column from its bottom, as CSS's `row-reverse` and
`column-reverse`: `Justify`'s `s.Start` is then the end or the bottom.

## Sizes

The size attributes (`s.Width`, `s.Height`, `s.MinWidth`, `s.MaxWidth`,
`s.MinHeight`, `s.MaxHeight`) take a `s.Length`:

- A positive number is DIPs: `s.Width(240)`.
- `s.Width(0)` sets 0 DIPs, as `s.Px(0)` does.
- `s.Percent(p)` takes a percentage of the parent's content box (when
  bounded). In a scroll container, a `MinWidth`, `MaxWidth`,
  `MinHeight` or `MaxHeight` percentage is of the part that shows, as
  CSS's: `s.MinHeight(s.Percent(100))` makes a child at least as high as
  the view (see [Scroll view](scroll.md)). Its own `Width` and `Height`
  along the directions it scrolls stay its content's.
- `s.Fill` takes 100% of the parent's content box.
- `s.Auto` sizes to the element's content (the default).

```go
var card = s.Of(
	s.Width(s.Fill),
	s.MaxWidth(540),
	s.MinWidth(0),
)
```

- `Grow` (`float32`) gives the element a share of remaining space along
  its parent's direction, starting from none of its own, like CSS's
  `flex: 1`.
- `Basis` is the size the element starts from along its parent's
  direction before it grows or shrinks, like CSS's `flex-basis`:
  `s.Basis(120)`, or `s.Basis(s.Percent(50))` of the parent.
- `Shrink` (`float32`, 1 unless set) is the element's share of what the
  children give up where space is tight, in proportion to its size, like
  CSS's `flex-shrink`. `s.NoShrink(true)`, as `s.Shrink(0)`, keeps the
  element from shrinking below its size.
- In a row too narrow for its children, the children shrink, but none
  below the `Width` it sets or its widest word, as CSS's `min-width:
  auto`: a button's label stays whole, a text wraps between its words, and
  a word wider than the room overflows rather than break. `MinWidth` sets
  that floor instead, and `s.MinWidth(0)` lets the element shrink to
  nothing. A text that does not wrap (`NoWrap`) keeps its whole width; a
  text `SingleLine` keeps on one line shrinks to nothing, cut with an
  ellipsis, and one `MaxLines` cuts keeps its widest word, as one that
  wraps.
- In a column too short for its children, they shrink, but none below the
  height of its content, unless it grows, scrolls, clips or sets
  `MinHeight`.

Borders and padding are included within an element's `Width` and `Height`
(`box-sizing: border-box`).

`AspectRatio` makes the height the width divided by it, as CSS's
`aspect-ratio`, and, where the parent sizes the element's width to its
content, as a column does, the width a `Height` it sets times it:

```go
ui.Image(poster).Style(s.Width(s.Fill), s.AspectRatio(16.0/9))
```

Across a column that stretches it, its `MinHeight` and `MaxHeight` (in
DIPs) bound its width through the ratio too, as CSS transfers them
(css-sizing-4 §4.4): it is as wide as the column, but no wider than its
`MaxHeight` lets it be at its shape. A `Width` it sets is its own, which
they do not change: `s.Width(s.Fill)` with a `MaxHeight` keeps the full
width and cuts the height, off the ratio, as CSS does. In a row an
element is as wide as the row makes it and its ratio gives its height,
as before 1.0. A 16:9 frame as wide as its column, 640 high at most:

```go
ui.Box().Style(s.MaxHeight(640), s.AspectRatio(16.0/9), s.Background(s.Palette.Surface))
```

An [Image](image.md) or a `ui.Video` at its picture's size keeps the
picture's shape within such bounds by itself, without `AspectRatio`:
`s.MaxWidth(s.Percent(100)), s.MaxHeight(640)`.

## Spacing

- `Padding` (`s.Edges`) sets the room inside the element's border around
  its children, built with `s.Pad`: one value for all four sides
  (`s.Pad(12)`), two for vertical and horizontal (`s.Pad(8, 16)`), or four
  for top, right, bottom and left (`s.Pad(8, 12, 8, 16)`). `s.Pad(0)`
  clears padding explicitly.
- `Gap` (`float32`) sets the space between children along the container's
  direction, between the lines of a wrapping container, and between the
  columns and rows of a [grid](grid.md). `GapX` and `GapY` set the room
  horizontally and vertically over it: a row's `GapX` is between its
  children, its `GapY` between its lines.
- `Margin` (`s.Edges`, built with `s.Pad` too) is the room outside the
  element's border, which its parent keeps around it, adding to the gap.
  A side of `s.AutoMargin` takes the room left on it, as CSS's
  `margin: auto`: a left margin of `s.AutoMargin` pushes the element and
  those after it to the end of a row.

```go
ui.Row().Style(s.Gap(8)).Children(func() {
	ui.Text("Inbox")
	ui.Button("Compose").Style(s.Margin(0, 0, 0, s.AutoMargin))
})
```

`Element.Dividers` draws a line between each two children of a row or a
column, in the middle of the gap between them (give it a `Gap` at least
as wide), as CSS's `column-rule`; a row that wraps draws them between the
children of each line, and a [List](list.md) below each row but the last:

```go
ui.Row().Style(s.Gap(13)).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
```

## Wrapping

`s.Wrap(true)` breaks the children onto more lines where they do not fit
along the direction, as tags and chips do. Each line is as high as its
highest child, children grow (`Grow`) into the room left on their own
line, and `AlignContent` places the lines across the direction: `s.Start`
(the default), `s.Center`, `s.End`, `s.Stretch` (the lines share the room
left) or the spaces. A [token field](token-field.md)'s chips wrap so.
`s.WrapReverse(true)` stacks the lines the other way: up in a row, toward
the start in a column.

```go
var tags = s.Of(s.Direction(s.Horizontal), s.Wrap(true), s.GapX(6), s.GapY(4))

ui.Row().Style(tags).Children(func() {
	ui.For(app.tags, func(t string) string { return t }, func(t string) {
		ui.Badge(t)
	})
})
```

## Alignment

One alignment type, `s.Align`, serves `Align`, `Justify` and `AlignSelf`:

- **`Justify`** places children along the container's direction:
  `s.Start` (default), `s.Center`, `s.End`, `s.SpaceBetween`,
  `s.SpaceAround` and `s.SpaceEvenly`.
- **`Align`** places children across the container's direction:
  `s.Stretch` (default for columns), `s.Start`, `s.Center` (default for
  rows) and `s.End`.
- **`AlignSelf`** overrides the parent's `Align` for a single child.
- **`s.Baseline`**, as a row's or a grid's `Align` or a child's `AlignSelf`, lines up
  the first lines of text of the children, as CSS's `baseline`: a label
  beside a larger number, or text beside a field. A child without text
  lines up its first child's baseline, or its bottom.

```go
ui.Column().Style(
	s.Width(s.Fill),
	s.Height(s.Fill),
	s.Align(s.Center),
	s.Justify(s.Center),
	s.Gap(12),
).Children(func() {
	ui.Text("Welcome")
	ui.PrimaryButton("Continue").OnClick(next)
})
```

## Positioning

`s.Position(s.Absolute)` takes an element out of its parent's flow and
places it by `Top`, `Right`, `Bottom` and `Left` (`s.Length`, measured
from the parent's edges):

```go
ui.Box().Style(s.Width(44), s.Height(44), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
	ui.Icon(bell).Style(s.FontSize(24))
	ui.Badge("3").Style(s.Position(s.Absolute), s.Top(0), s.Right(0))
})
```

An inset below 0 places it past the parent's edge, as a badge hanging
over a corner: `s.Top(-6), s.Right(-6)`; `s.Offset(-6)` is such an
`s.Length`.

`Start` and `End` place it from the left and the right, swapped right to
left, over `Left` and `Right`. Placed from both sides, automatic margins
(`s.AutoMargin`) take the room left between them: on both sides they
center it, as CSS's.

On an element in the flow, `Top` and the others move it from where the
layout put it, without moving its siblings, as CSS's relative positioning
does: a badge raised a little above its text.

`Attach` takes the element out of the flow too and puts a point of it on
a point of its parent's padding box, which `Top`, `Right`, `Bottom` and
`Left` then move it from: `s.Attach(at, self)` with anchors such as
`s.AnchorTopRight` and `s.AnchorCenter`, or `s.AnchorTopEnd` and
`s.AnchorStart`, which follow the direction.

```go
// A badge centered on the top right corner of its parent.
ui.Badge("3").Style(s.Attach(s.AnchorTopRight, s.AnchorCenter))
```

`s.Position(s.Sticky)` leaves the element in the flow and holds it inside
the scroll containers around it while its parent shows, as CSS's
`position: sticky`: `Top`, `Right`, `Bottom` and `Left` (or `Start` and
`End`) say how far in from their edges it stays. A section's header stays
at the top of a list while its rows scroll under it, and the next header
pushes it away. A sticky element paints above the content that scrolls.

```go
ui.ScrollView().Style(s.Grow(1)).Children(func() {
	for _, day := range days {
		ui.Column().Children(func() {
			ui.Text(day.Title).Style(s.Position(s.Sticky), s.Top(0), s.Background(s.Palette.Background))
			for _, ev := range day.Events {
				eventRow(ev)
			}
		})
	}
})
```

Siblings paint in the order they were made, and later ones take the
pointer first where they overlap. `ZIndex` orders an element among its
siblings, as CSS's `z-index`: a higher value paints above them and takes
the pointer first, a negative one paints under them, still above the
parent's background. The layout, Tab and assistive technology follow the
tree.

```go
// Stacked avatars, the first on top.
for i, u := range users {
	ui.Image(u.Avatar).Style(s.ZIndex(int16(len(users)-i)), s.Margin(0, 0, 0, -8))
}
```

## Overflow and visibility

- **`Overflow`** controls children that extend past the box: `s.Visible`
  (default), `s.Clip` (clips to the box's rounded corners), `s.ClipX` and
  `s.ClipY` (clip at the left and right edges only, or the top and bottom
  only), `s.Scroll` (vertical scrolling), `s.ScrollX` (horizontal
  scrolling) and `s.ScrollBoth`. In a row, what clips sideways or scrolls
  shrinks below the width of its content.
- **`s.Invisible(true)`** hides the element and its children, which keep
  their room but paint nothing and take neither the pointer, the focus nor
  assistive technology, as CSS's `visibility: hidden`.
- **`Element.Hidden(v)`** hides an element and its children while `v`
  (a `bool`, signal, memo or function) is true: it takes no room, paints
  nothing, takes no input, and is hidden from assistive technology, while
  preserving its state, scroll position and signals for when it shows
  again. By contrast, `ui.Show` mounts and disposes its branch's elements
  each time the condition flips.

```go
ui.Column().Hidden(func() bool { return !showDetails.Get() }).Children(func() {
	ui.TextArea(notes)
})
```

To inspect layout boxes, padding and gaps live, open the
[inspector](inspector.md#showing-layouts) and toggle a container's layout
overlay, or call `Debug()` on an element to outline it and every
element inside it, with their padding and margins. To animate size or
position changes, see [Motion](motion.md).

## Grids

`Columns` and `Rows` lay the children out in a grid, as CSS grid does,
with tracks of DIPs, shares of the room and content: see [Grid](grid.md).

```go
var cards = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(12))
```

## Laying out by the room given

Most layouts that look as if they need an element's size don't: say
what you want and the layout works it out in the same frame. Read a size
only for what layout can't say, and then read it as the layout gives it,
never from the frame before (`Element.Size`, which changes after the
frame that resized the element, a frame late).

| What you want | How |
|---|---|
| As many columns as fit, each at least so wide | `s.Columns(s.RepeatAutoFill(s.Fr(1).Min(260)))`, with `MaxWidth` on the grid to cap how many |
| One pane wide and another taking the rest, each with a least width | a row: `s.Width(s.Percent(46)), s.MinWidth(320)` beside `s.Grow(1), s.MinWidth(340)` (the first shrinks before the second goes under its least) |
| Text cut to the room | `s.MaxLines(n), s.Ellipsis("…")`, with `s.MinWidth(0)` on what shrinks |
| A picture fitted to a card, or a frame of a ratio | `s.MaxWidth(s.Percent(100)), s.MaxHeight(640)` on the `Image`; `s.AspectRatio` with `MaxHeight` in a column |
| Centred while smaller, scrolling once larger | the scroll view's child `s.MinWidth(s.Percent(100)), s.MinHeight(s.Percent(100))`, centring (see [Scroll view](scroll.md)) |
| Content made for the width: a masonry's columns, one pane or two, which tabs fit, a grid's track count past what `RepeatAutoFill` says | `Element.OnWidth` |
| Things placed by the whole size: panes at the rectangles a split tree works out, a page's zoom fitted to its area | `Element.OnSize` |
| Children measured and placed one by one, made as they scroll into view, or a picture fitted and centred in a scroll view | a [`Placer`](custom-widgets.md) |
| What fits beside things that keep their width: tabs fitted to what a row of status chips leaves them | the chips `s.NoShrink(true)`, the strip `s.Grow(1), s.MinWidth(0)` with `Element.OnWidth`: no chip is measured |
| What follows from what a box holds: Show more under text taller than its fold, a fold cut between blocks, room kept above and below for cards drawn turned past a box | `Element.OnResize` |

`OnWidth(fn)` tells `fn` the width of the element's content box as it
first lays out and whenever that changes, before what is inside it is
laid out. A signal `fn` sets lays out what reads it in that same frame:
on the first frame and in the frame of a resize, the content is made for
the width, and the element is as high as that content.

```go
// A masonry: posts in as many columns as fit, each post in the shortest.
w := ui.NewSignal[float32](0)
ui.Box().Style(s.Width(s.Fill), s.Padding(5)).OnWidth(w.Set).Children(func() {
	cols := ui.NewMemo(func() int { return min(3, max(1, int((w.Get()+gap)/(cardMin+gap)))) })
	ui.DynamicOn(cols.Get, func(n int) {
		ui.Row().Style(s.Gap(gap), s.Align(s.Start)).Children(func() {
			for _, col := range shortestFirst(posts, n) {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(gap)).Children(func() {
					for _, p := range col {
						plate(p)
					}
				})
			}
		})
	})
})

// One pane or two: the conversation shows its documents beside it only
// when there's room for both.
narrow := ui.NewMemo(func() bool { return w.Get() < 760 })
ui.Box().Style(s.Grow(1), s.MinWidth(0)).OnWidth(w.Set).Children(func() {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		chat.Hidden(func() bool { return narrow.Get() && showDocs.Get() })
		docs.Hidden(func() bool { return narrow.Get() && !showDocs.Get() })
	})
})
```

What only a style needs, as a grid's column count, is cheaper as a style
binding than a `Dynamic`: `s.Columns(func() s.TrackList { ... w.Get() ... })`
makes nothing anew as the width changes. Make nothing that depends on the
width before it is known (`w.Get() == 0`), or the first frame makes it twice.

`OnSize(fn)` does the same with the content box's width and height:

```go
// Panes at the rectangles their split tree works out for the space.
size := ui.NewSignal(ui.Size{})
lay := ui.NewMemo(func() Layout { return layoutTree(tree, size.Get()) })
ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).OnSize(size.Set).Children(func() {
	ui.For(panes, paneKey, func(p Pane) {
		paneView(p).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
			r := lay.Get().Rect(p.ID)
			return s.Of(s.Left(r.X), s.Top(r.Y), s.Width(r.W), s.Height(r.H))
		}))
	})
})
```

They never make a layout cycle because, as CSS's container queries, what
the element holds gives it no width (`OnWidth`, CSS's `container-type:
inline-size`) or no size at all (`OnSize`, `size`): the size `fn` hears
comes from around the element, and nothing `fn` changes inside it can
change it. So give the element its size from its parent: `s.Grow(1)` in
a row, a column's stretch, `s.Width(s.Fill)` or a percentage, and for
`OnSize` its height too. An element with neither is as small as its
padding, as in CSS. `fn` must not change what the layout around the
element gives it either. They are for plain boxes (`Box`, `Row`, `Column`,
a grid); `List` has an `OnWidth` of its own, and a widget's element
(a text input, a toolbar) panics. Where you need the element's place in
the window as well, as for hit-testing a drag, read `LayoutBounds` in
the handler that needs it.

### Sizing by what a box holds

`OnWidth` and `OnSize` tell the room around an element, before its
content lays out. Some layouts need the opposite: how big the content
made the element, to change what is around it. `OnResize(fn)` tells `fn`
the size of the element's box as the layout leaves it, its content's
where nothing around it sets it, as it first lays out and whenever that
changes. It is CSS's `ResizeObserver`, told before the frame draws: a
signal `fn` sets lays out what reads it in the frame's next round of
layout, so the first frame, and the frame of each change, is right.
`Element.Size` tells the same size a frame late, after the frame drew
the layout made without it.

```go
// Show more under a summary taller than its fold, cut to the fold
// until it's opened.
h := ui.NewSignal[float32](0)
long := ui.NewMemo(func() bool { return h.Get() > fold })
shut := func() bool { return long.Get() && !open.Get() }
ui.Column().Style(s.When(shut, s.MaxHeight(fold), s.Overflow(s.Clip))).Children(func() {
	ui.Column().Style(s.NoShrink(true)).OnResize(func(sz ui.Size) { h.Set(sz.Height) }).Children(func() {
		markdown.View(text, opts)
	})
})
ui.Show(long.Get, showMore)

// Room kept above and below a stack for the cards under its face, drawn
// turned and dropped past its box: margins from its own size.
size := ui.NewSignal(ui.Size{})
stack := ui.Box().OnResize(size.Set).Style(s.Margin(func() s.Edges {
	top, bottom := overhang(size.Get())
	return s.Pad(top, 0, bottom, 0)
}))
```

The element lays out as it would without `OnResize`, and `fn` hears the
result, so there is no cycle as long as `fn` changes only what is around
the element: its own margins, its siblings, the style of a box it is in.
It must not change what gives the element its size, its content or the
room it is given. A box around it that clips it or caps its height
leaves its size alone where it does not shrink (`s.NoShrink(true)`), as
above; a vertical margin in a column leaves its width alone. A change
that resizes the element again is heard in the next round, and a
frame's rounds are few: a size that never settles goes on into the
frames after, each telling `fn` a few times at most. Several elements
may each have one, nested too: an inner one's `fn` resizing the outer
is heard by the outer in the same frame. A hidden element hears
nothing until it shows again. Before the first layout the size is
unknown, so start what reads it from zero (no guess from the text's
length): the first frame lays out with the size already told.

## Right to left

`Padding`, `Margin` and `Borders` made with `.Logical()`, as
`s.Pad(0, 16, 0, 0).Logical()`, have their right as the end and their left
as the start: right to left, they swap. `Start` and `End` do the same for
positions, and the anchors ending in `Start` and `End` for `Attach`. See
[Right to left](right-to-left.md).
