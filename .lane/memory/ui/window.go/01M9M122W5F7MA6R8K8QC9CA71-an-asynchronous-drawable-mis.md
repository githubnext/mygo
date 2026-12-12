---
id: 01M9M122W5F7MA6R8K8QC9CA71
anchor: func retryPresent
created: 2026-12-12T02:24:37Z
norm: '1'
sig: 97da11b577ac32cb
body_hash: da7d93aa5b280a99
raw_hash: 18ec0b912b899d85
lines: 783-801
---

An asynchronous drawable miss can arrive after Render returned and the engine became idle. Set the deferred marker before asking the surface to frame, so that a clean UI resubmits windowHost.last; keep the retry paced even under MYGO_UNCAPPED.
