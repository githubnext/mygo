---
id: 01M9H2FA0VXHTB3F6H109V1MPD
anchor: func (pl *placer) layout
created: 2026-12-10T22:51:35Z
norm: '1'
---

e.windowing must cover only the Place call, not e.handle's flush: bindings flushed after Place under the placing element would otherwise be marked dirty and never placed again (mark skips dirtyWindow on p == e.windowing). TestPlaceSetsASignalInTheSameFrame.
