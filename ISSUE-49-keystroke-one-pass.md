# ISSUE 49: every typed character builds the whole window twice

## Problem

A character typed into a text input built the view twice in one frame, even a bare `TextAreaBase` with nothing
else on screen (`MYGO_FRAME_STATS=all` printed `build … (2 passes)`). The edit only reached the bound `*string`
as the input built (`applyString` → `st.markChanged()`), and `finalizeInputs` set `rt.consumed` whenever a
binding changed, so `runFrame` built the whole view again for what was built before the input with the old text.
That second pass is real work in an app like Hive, whose composer builds suggestions for `/` and `@` from the
draft above the text area, which must show in the frame that shows the character.

A key's release asked for nothing, yet set `engine.input` and `buildNext`: a real window then built a frame
before the next key (`windowHost.SurfaceEvent`, patch #17), and `ui.Tester` built one after every release.

## Change

- `engine.applyTypedText` (before the first pass): the text typed into the focused input since the last frame
  is written to the value it bound in that frame, when the app hasn't changed that value since and no key or
  command is still queued. The whole first pass reads the new text, above the input too. `applyString` reports
  the change (`Changed`, `OnChange`) and marks it `state.changedEarly`, which `finalizeInputs` doesn't count
  as a reason for another pass. `Changed` and `OnChange` still ask for one, for what they did with the edit.
- A fresh local binding (`v := app.x; TextInput(&v)`) is the app's value as before and takes the edit as the
  input builds, in two passes as before. Keys and commands (Backspace, Enter) apply as the input builds.
- The cost: code that compares a bound value with a copy taken *before* the input's constructor no longer sees
  typed text change. The inspector's find bar did; it now compares with the query it last matched
  (`inspector.found`). `docs/architecture.md` says so.
- A key's release builds a frame only when something watches it (`ObserveInput`, `HandleInput`,
  `Context.KeyDown`, modifiers, Space on a button), and leaves `engine.input` unset otherwise. `ui.Tester`
  builds no frame for a release nothing asked a frame for, as a window.
- A menu item's tooltip reached by keys showed only from the frame after the one that highlighted it, which
  the release's frame used to provide. `engine.commit` asks for that frame once when the focus's tip target
  changed (`tooltips.asked`).

## Test

- `ui/keystroke_builds_test.go`: a bare `TextAreaBase` builds `[1 1 0]` times for a key's down, text and up
  (was `[1 2 1]`); a view reading the draft above the text area shows `/` in the same frame and pass; `Changed`
  and `OnChange` see each edit once and still rebuild; a fresh local binding still takes typed text; a key's
  release builds when an element observes it or the view reads the keys held.
- `TestInspectorTree` (find), `TestMenuItemTooltipByKeys`, `TestMenuUnavailableItemKeys` cover the two
  follow-on fixes.
