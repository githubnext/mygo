# ISSUE 47: an app's own Reduce motion setting can't reach MyGo's animations

## Problem

`Preferences.ReduceMotion` comes only from the desktop (macOS's Reduce Motion, and so on) or from
`MYGO_REDUCE_MOTION=1` at start. Every animation MyGo runs follows it: `Animate`, element transitions, scrolling,
lists' moves, drag settles. An app that offers its own setting ("System", "Reduce motion", "Full", as Hive's
Settings ▸ Accessibility does) can't reach any of them: "Reduce motion" with the desktop's off still animates, and
"Full" with the desktop's on still holds still.

## Change

`ui.SetReduceMotion(ui.ReduceMotionMode)`, with `ReduceMotionSystem` (the default: follow the desktop),
`ReduceMotionOn` and `ReduceMotionOff`. `engine.preferences()` now lays the app's choice over the desktop's
settings (still read once until they change, in `desktopPreferences`), so `Context.Preferences`,
`Painter.Preferences` and every animation that reads `ReduceMotion` follow it from the next frame.
`MYGO_REDUCE_MOTION=1` still wins, so end-to-end runs stay still whatever the app's setting.

The mode is a package-level atomic: the setting is the app's, for every window, and safe from any goroutine.

## Test

`ui/preferences_test.go`: `TestSetReduceMotionOverridesTheDesktop` drives a Tester through On (Animate jumps),
Off under the desktop's Reduce Motion (Animate moves, ReduceMotion false), and System (back to the desktop's).
