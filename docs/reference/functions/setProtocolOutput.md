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
    text: "`\"compactProtocol\"`, `\"presentationProtocol\"` or `\"workingProtocol\"`."
  - name: output
    type: String
    text: "`\"list\"` or `\"print\"`."
labels: [Documented]
manual: p. 1-124
---
