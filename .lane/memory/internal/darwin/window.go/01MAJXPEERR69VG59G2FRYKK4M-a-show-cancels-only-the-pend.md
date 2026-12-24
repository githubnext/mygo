---
id: 01MAJXPEERR69VG59G2FRYKK4M
anchor: func exitForHide
created: 2026-12-24T02:22:17Z
norm: '1'
sig: d15169e65f9a15a3
body_hash: 818e9586af4a4beb
raw_hash: 9e1951bd55817f87
lines: 1481-1487
---

A show cancels only the pending hide. Keep the native exit in flight even if the full-screen style has already cleared, and through the failure listeners so reentrant Show then Hide does not toggle again.
