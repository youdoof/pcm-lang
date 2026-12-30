---
name: getWD
group: File Handling
task: Find folders and files
description: "Current directory."
calls:
  - getWD()
labels: [Documented, Observed in CALYPSO]
manual: p. 1-73
old_citation: "“PCM functions: File commands” (p. 1-73)"
---

## Behavior

**Documented:** `getWD()` returns the current directory. See the CALYPSO 2021 PCM manual, “PCM functions: File commands” (`getWD`, p. 1-73).

**Observed in CALYPSO:** `getWD()` returned the install’s working directory as a full path (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The working-directory path recorded by these runs is the build-attribution fact noted once in the [README of the evidence files](../../evidence/README.md#the-build-of-2026-12-08).
