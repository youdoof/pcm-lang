---
name: setProtocolOutput
group: Protocol Access
task: Report output
description: Sets whether a type of printout is listed or printed, and overrides the CNC start settings.
calls:
  - setProtocolOutput(printoutType, output)
arguments:
  - name: printoutType
    type: String
    text: "The type of printout: `\"compactProtocol\"`, `\"presentationProtocol\"` or `\"workingProtocol\"`."
  - name: output
    type: String
    text: "What to do with it: `\"list\"` or `\"print\"`."
labels: [Documented]
manual: p. 1-124
---

## Notes

- **Documented:** `"compactProtocol"` is the compact printout, `"presentationProtocol"` the custom printout and `"workingProtocol"` the default printout (p. 1-130).
