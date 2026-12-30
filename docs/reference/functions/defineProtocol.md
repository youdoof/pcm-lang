---
name: defineProtocol
group: Protocol Access
task: Report output
description: Sets one output property of a printout, and replaces the printout set up in CALYPSO.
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

- Calling it switches off the printout set up under **Resources > Define printout**.
- Write one line for each property. The `"#name"` line starts an output, and the lines after it belong to that output until the next `"#name"`.
- If an output leaves a property out, the last value you set for it applies. If you never set it, the value under **Resources > Define printout** applies.
- `"#type"` is `"compactProtocol"` (compact printout), `"presentationProtocol"` (custom printout) or `"workingProtocol"` (default printout).
- `"#medium"` takes `"screen"`, `"printer"`, `"pdf"` or `"ps"`, for every type.
- For a compact printout, `"#format"` is the name of a format for the printout header, `"#elements"` is `"allME"`, `"allMENom"`, `"allCF"`, `"allCFLimit"` or `"allCFOutTol"`, and `"#order"` is `"alphabetic"`, `"elementType"`, `"rangeOfTolAndDev"` or `"likeRun"`.
- For a custom printout, `"#format"` is the name of a format, `"#elements"` is `"allCF"`, `"allCFLimit"` or `"allCFOutTol"`, and `"#order"` is `"likeList"`, `"alphabetic"`, `"elementType"`, `"rangeOfTolAndDev"` or `"likeRun"`.
- The manual lists no `"#format"`, `"#elements"` or `"#order"` values for a default printout.
- `"#elements"`: `allME` is all features and characteristics, `allMENom` only features with characteristics, `allCF` all characteristics, `allCFLimit` those from the warning limit, `allCFOutTol` those out of tolerance.
- `"#order"`: `likeList` is the order of the list, `likeRun` the order of the run, `rangeOfTolAndDev` the order of how far the tolerance is exceeded.
- `"#warningLimitCF"` takes a percentage.
- **Documented:** The manual says the function also suits an external PCM file, to make the printout simpler for several measurement plans.
