---
id: 01M9T3YNR04BSPW5H2HA2K6TWZ
anchor: func TestContentWindowWebViewEditMenu
created: 2026-12-14T11:10:37Z
norm: '1'
---

A WKWebView can report a complete document and the correct activeElement at 0×0 while focusOnShow is pending. Check placement and document focus before dispatching edit roles. In a hidden test host document.hasFocus() stays false even with the web view as first responder, so use TestWebViewHasKeyboard for isolated probes.
