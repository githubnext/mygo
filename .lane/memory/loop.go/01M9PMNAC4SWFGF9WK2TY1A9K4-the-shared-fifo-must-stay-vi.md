---
id: 01M9PMNAC4SWFGF9WK2TY1A9K4
anchor: func drain
created: 2026-12-13T02:45:39Z
norm: '1'
---

The shared FIFO must stay visible to nested Step calls. Signal before invoking a callback with work behind it, even on the last slot of a bounded dispatch. When the queue empties, the next post supplies its own signal.
