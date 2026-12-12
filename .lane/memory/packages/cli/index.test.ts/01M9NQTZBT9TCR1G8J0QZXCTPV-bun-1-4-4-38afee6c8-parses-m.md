---
id: 01M9NQTZBT9TCR1G8J0QZXCTPV
anchor: function removeTempDir
created: 2026-12-12T18:21:55Z
norm: '1'
sig: e654a01b382ca5c7
body_hash: bcc62330fa53b09a
raw_hash: 0309ed95b6382e69
lines: 42-51
---

Bun 1.4.4 (38afee6c8) parses maxRetries and retryDelay but recursive rm calls zig_delete_tree once in src/runtime/node/node_fs.rs. Verify the pinned Bun actually retries EBUSY before relying on those options.
