---
name: readPCMFile
group: File Handling
task: Run or load PCM files
description: "Reads in a PCM file, whose parameters replace current ones of the same name."
calls:
  - readPCMFile(fileName, ...)
arguments:
  - name: fileName
labels: [Documented]
manual: p. 1-74
old_notes: "Several values are joined into one file name. The manual’s examples (p. 1-74) have blanks inside the quoted names, and the second and third have no backslash after `c:`."
old_citation: "“PCM functions: File commands” (p. 1-74)"
---

## Behavior

`readPCMFile("workpiece.para")` loads temporary parameter definitions from assignment lines such as `offset = 12`. In an ordinary measurement plan, a loaded definition takes precedence over a stored parameter of the same name. The loader reads assignments line by line. It skips standalone calls without an `=` and can load an assignment inside an `if` block even when the condition is false. Use `runPCMFile(...)` for statements that must execute in order (not verified on an installed 2021 build).

The loader stores the right-hand side as text and evaluates it when the parameter is read. It splits at `=` even inside quotes, so `label="A=B"` does not import intact. A script assignment can evaluate the entire quoted string on its right-hand side (not verified on an installed 2021 build).

The CALYPSO 2021 PCM manual discusses putting conditions and loops in “parameter files” (“Programming conditions and loops with PCM,” p. 1-13) without naming the entry point. Whether `readPCMFile(...)` ignores a condition and loads its enclosed assignment is unverified (not verified on an installed 2021 build).

The CALYPSO 2021 PCM manual says the next CNC run uses the original start settings (“PCM functions: File commands,” `readPCMFile`, p. 1-74). Whether an imported override carries over to the next CNC run of the same loaded plan when started through the ordinary dialog with **Clear existing results** off — so the plan input hook can still read the imported value — is unverified (not verified on an installed 2021 build). See also [which parameters a script or formula can see](../measurement-plan-context.md#which-parameters-a-script-or-formula-can-see).
