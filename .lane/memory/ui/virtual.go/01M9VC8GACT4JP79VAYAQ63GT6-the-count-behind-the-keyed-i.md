---
id: 01M9VC8GACT4JP79VAYAQ63GT6
anchor: func sync
created: 2026-12-14T22:55:02Z
norm: '1'
---

The count behind the keyed index must advance at sync, including a wheel sync before layout. Multiple count changes may coalesce, and total can already have written the new count to hs.n during measurement.
