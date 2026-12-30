---
name: defineProtocol
group: Protocol Access
task: Report output
description: Sets one property of a printout, and switches off the printout set up in CALYPSO.
calls:
  - defineProtocol(parameter, value, ...)
arguments:
  - name: parameter
    type: String
    text: The property to set, such as `"#name"` or `"#medium"`.
  - name: value
    type: unknown
    text: The value of the property, such as `"printer"`. `"#medium"` can take several values, with commas between them.
labels: [Documented]
manual: pp. 1-129–1-131
---

## Notes

- The printout it switches off is the one under **Resources > Define printout**.
- Write one line for each property. The `"#name"` line starts an output, and the lines after it belong to that output until the next `"#name"`.
- If an output leaves a property out, the last value you set for it applies. If you never set it, the value under **Resources > Define printout** applies.
- `"#type"` is `"compactProtocol"` (compact printout), `"presentationProtocol"` (custom printout) or `"workingProtocol"` (default printout).
- `"#medium"` is `"screen"`, `"printer"`, `"pdf"` or `"ps"` (PostScript).
- `"#format"` is the name of a format. For a compact printout, it is a format for the printout header.
- `"#elements"` is `"allCF"` (all characteristics), `"allCFLimit"` (characteristics from the warning limit) or `"allCFOutTol"` (characteristics out of tolerance). A compact printout can also take `"allME"` (all features and characteristics) or `"allMENom"` (only features with characteristics).
- `"#order"` is `"alphabetic"`, `"elementType"` (by type), `"rangeOfTolAndDev"` (by how far the tolerance is exceeded) or `"likeRun"` (in the order of the run). A custom printout can also take `"likeList"` (in the order of the list).
- For a default printout, the manual lists no values for `"#format"`, `"#elements"` and `"#order"`.
- `"#warningLimitCF"` is a percentage.
- **Documented:** You can put the calls into an external PCM file, and use it for several measurement plans.
