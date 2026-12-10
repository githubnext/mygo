---
id: 01M9GWXZSC9ZZ5ZV83YD3F3BFC
anchor: dynamic.run
created: 2026-12-10T21:14:45Z
norm: '1'
---

Remake counting (ui/remakes.go) must cost release builds nothing: every call is behind the inspectorBuilt constant, and the log is held by the Tester's host or the inspector, never an engine field or an interface whose methods name *dynamic: the engine's type descriptor is linked (engine is UsedInIface), so any field type it names drags its descriptors, eq funcs and String methods into counter-native (measured +656 B, then +16 B, then 0).
