---
id: 01M9H2FA1S8C6W4096GRNAN1YW
anchor: func (el Element) Place
created: 2026-12-10T22:51:35Z
norm: '1'
---

Placing deeper than the Placer's children is legitimate (ui/editor places lines inside boxes it placed); only a scroll container's child placed from outside breaks (no scroll range). The inspector diagnostic checks just that.
