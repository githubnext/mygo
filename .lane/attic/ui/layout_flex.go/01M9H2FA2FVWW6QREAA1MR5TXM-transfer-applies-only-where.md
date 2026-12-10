---
id: 01M9H2FA2FVWW6QREAA1MR5TXM
anchor: func (s *cstyle) ratioClampW
created: 2026-12-10T22:51:35Z
norm: '1'
---

Transfer applies only where a column stretches the element, and to Images at their picture's size (naturalRatio). Applying it in clampW for every aspect box broke 16 pre-1.0 fuzz cases in rows; rows keep sizing aspect items by content.
