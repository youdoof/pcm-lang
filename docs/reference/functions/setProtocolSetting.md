---
name: setProtocolSetting
group: Protocol Access
task: Report output
description: Sets the output format of the custom printout, or attaches a page to it.
calls:
  - setProtocolSetting(setting, value)
arguments:
  - name: setting
    type: String
    text: "What to set: `\"outputFormat\"` or `\"userDefinedPages\"`."
  - name: value
    type: String
    text: The name of the output format, or of the page to attach.
labels: [Documented]
manual: pp. 1-124–1-125
---

## Notes

- `"userDefinedPages"` works only if **User Defined Pages** is turned on in the **Printout-Output-Definition** dialog.
- **Documented:** The manual’s examples pass `"default"` as the output format and `"userProtocol1.gra"` as the page.
