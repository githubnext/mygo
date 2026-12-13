---
id: 01M9PMNAC4SWFGF9WK2TY1A9K4
anchor: func drain
created: 2026-12-13T02:45:39Z
norm: '1'
sig: 1f79dfa3c9717f58
body_hash: 386e1697c66097ea
raw_hash: 948c717b9a0242cc
lines: 41-60
---

The shared FIFO must stay visible to nested Step calls. Signal before invoking a callback with work behind it, even on the last slot of a bounded dispatch. When the queue empties, the next post supplies its own signal.
