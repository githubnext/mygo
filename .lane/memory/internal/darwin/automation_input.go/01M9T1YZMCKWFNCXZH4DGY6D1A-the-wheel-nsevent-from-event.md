---
id: 01M9T1YZMCKWFNCXZH4DGY6D1A
anchor: func automationScroll
created: 2026-12-14T10:35:50Z
norm: '1'
---

The wheel NSEvent from eventWithCGEvent: has nil window and number 0 even with CG fields 91 and 92. WKWebView consumes locationInWindow as local on direct scrollWheel: delivery. Adding the host origin shifts the DOM event or loses it while scrollY can still advance.
