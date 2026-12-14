---
id: 01M9TAHJD63X0807BF8NVZQGGA
anchor: type viewMount
created: 2026-12-14T13:05:48Z
norm: '1'
---

A reader can retain the old mount across cleanup, and a closing window may discard an accepted Post. Pair Post with detach and keep pending work local to the mount. Only its own queued callback may release it, never a timer or another window.
