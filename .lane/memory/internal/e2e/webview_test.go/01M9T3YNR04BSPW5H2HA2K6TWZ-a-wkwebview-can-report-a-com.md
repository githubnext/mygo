---
id: 01M9T3YNR04BSPW5H2HA2K6TWZ
anchor: func TestContentWindowWebViewEditMenu
created: 2026-12-14T11:10:37Z
norm: '1'
sig: ddb975ab98127c82
body_hash: 80d896bb99d38b78
raw_hash: 836c21f9d6e036d0
lines: 232-293
---

A WKWebView can report a complete document and the correct activeElement at 0×0 while focusOnShow is pending. Check placement and document focus before dispatching edit roles. In a hidden test host document.hasFocus() stays false even with the web view as first responder, so use TestWebViewHasKeyboard for isolated probes.
