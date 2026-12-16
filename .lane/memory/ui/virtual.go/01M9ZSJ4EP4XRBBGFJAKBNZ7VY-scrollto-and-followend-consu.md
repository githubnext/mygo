---
id: 01M9ZSJ4EP4XRBBGFJAKBNZ7VY
anchor: func size
created: 2026-12-16T16:04:27Z
norm: '1'
sig: 056d4828f351fac5
body_hash: 3da99627ddd0763d
raw_hash: 567a8d91b5caff40
lines: 747-779
---

ScrollTo and FollowEnd consume row heights before put. Waiting until put or another window pass to account for OnWidth can choose the wrong anchor and mount every initially empty row.
