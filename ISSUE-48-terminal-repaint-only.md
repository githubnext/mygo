# ISSUE 48: every chunk of terminal output builds the whole window

## Problem

`plugins/terminal` asks for a frame after each chunk a program prints (`Terminal.write` → `redraw`), through
`ui.Services.Invalidate`. In a `Window`'s Content that is `Window.Invalidate` → `contentChanged` → a frame
built anew: the app's whole view function runs, is laid out and painted, once per chunk, though only the
terminal's screen changed and the terminal paints that screen from the emulator in its Draw callback. A
streaming program (an agent's TUI, a build log) kept a window like Hive's building at the display's rate.

## Change

- `ui.Services.Repaint()`: asks, from any goroutine, for a frame that only paints again (the frame
  `Painter.AnimationFrame` and `Painter.After` already use, `engine.repaintFrame`), coalesced (`repaintPosted`)
  and run on the main thread (`engine.repaintAsked`). It builds the view anew instead when a build was asked for
  or an event came since the last one, and on a frame in progress. A frame built anew clears it.
- `ui.Painter.Repaintable()`: a Draw callback whose content changes outside the view asks to be among the
  parts such a frame paints alone (`paintPart`), asking for no frame itself. In a layer or a canvas it has those
  frames paint the window whole, still unbuilt.
- The terminal's paint calls `Repaintable`, and `write` asks for `Repaint` rather than `Invalidate`, except while a
  search runs (it follows output as the view builds) or when a synchronized update starts or ends (its end is
  timed as the view builds). The paint asks for a build when the screen changed what the last build read
  (`builtState`): a cursor starting to blink (its timer) or the pointer the program asks for (OSC 22, mouse
  tracking). Once output stops for `settleAfter` (50 ms), one build catches up what the build reads at rest: the
  cursor's cell for input methods and the link under the pointer.
- `Tester.Advance` runs what `Repaint` posted, as a window's main thread does.

## Test

- `ui/repaint_test.go`: `TestServicesRepaint` (Repaint from a goroutine paints the repaintable drawing again with
  what it reads now, runs no other drawing, builds nothing; an event or a build asked for still builds).
- `plugins/terminal/repaint_test.go`: 40 chunks of output build the window 0 times and paint the same pixels a
  built frame does; output settles in one build; a pointer shape, a cursor starting to blink and output during
  a search build.
