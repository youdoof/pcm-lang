---
name: runPCMFile
group: File Handling
task: Run or load PCM files
description: "Runs the PCM commands in a text file and returns 0 on success or 9999 on an error."
calls:
  - runPCMFile(fileName)
arguments:
  - name: fileName
labels: [Documented, Observed in CALYPSO]
manual: p. 1-75
old_notes: "Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** the manual first says that a missing file stops the CNC run, then that the result is 9999 when the file does not exist (p. 1-76)."
old_citation: "“PCM functions: File commands” (p. 1-75)"
---

## Behavior

**Documented:** `runPCMFile("setup.txt")` reads a text file containing normal PCM syntax and executes it where the call occurs. Use it for script actions such as running a conditional block or calling a function. The 2021 PCM manual describes the PCM Technology option as a prerequisite and says a bare filename refers to the current measurement plan directory. See `runPCMFile` (pp. 1-75–1-76).

With PCM functions available, an explicit call can execute a plain-text file if it contains a script; the manual's `runPCMFile` entry documents executing a text file (pp. 1-75–1-76). That the file can carry a `.para` suffix, that the call uses the calling context and needs no name reserved for automatic pickup, and that the numeric return is a call status separate from the statements' effects, are unverified (not verified on an installed 2021 build).

**Documented:** the manual documents `0` as a successful `runPCMFile` return and `9999` as an error (pp. 1-75–1-76). In the [missing-`endif` example](../../../examples/if-missing-endif.md), `runPCMFile(...)` on the readable plain-text file with PCM functions available is expected to return `0` on completion even though the block is skipped, and editor **Compute** on the whole script displays no numeric result (not verified on an installed 2021 build). The companion gives the diagnostics for each entry point.

The CALYPSO 2021 PCM manual's `runPCMFile` entry (pp. 1-75–1-76) describes `0` as success, `9999` as error, and a missing file as stopping the CNC run. The exact diagnostics and their presentation are unverified (not verified on an installed 2021 build).
