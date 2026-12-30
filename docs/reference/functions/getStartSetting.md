---
name: getStartSetting
group: Measurement Functions
task: Choose what runs, or stop
description: Gives you the value of one CNC start setting.
calls:
  - getStartSetting(setting)
arguments:
  - name: setting
    type: String
    text: The name of the setting, from the table in the notes.
returns:
  type: String or Boolean
  text: The value of that setting.
labels: [Documented]
manual: pp. 1-96–1-97
---

## Notes

- These are the names you can ask for, and the values the manual lists:

| Name | What it is in the dialog | Values |
| --- | --- | --- |
| `"selection"` | Selection | `"complete"`, `"actual"`, or the name of a characteristics group |
| `"clearOldRes"` | Clear existing results | `True` or `False` |
| `"meMode"` | Order of the run | `"cf"` or `"me"` |
| `"naviMode"` | Navigate feature to feature | `"byUser"` or `"automatic"` |
| `"runMode"` | Run Mode | `"normal"`, `"slowToFirst"`, `"stepMode"` or `"manually"` |
| `"baseSystemType"` | Type of alignment | `"baseSystem"` or `"startSystem"` |
| `"baseSystemRealName"` | Name of alignment | the name of the alignment |
| `"printer"` | Printer | `TRUE` or `False` |
| `"speed"` | Speed | the speed as a *String*, or `"VMax"` |
| `"manAlignment"` | Manual Alignment | `TRUE` or `False` |
| `"activeTechnology"` | Strategy to be performed | the name of the strategy |

- **Documented:** The value of `"clearOldRes"` is a *Boolean* (p. 1-60).
- **Not verified:** Whether `"printer"` and `"manAlignment"` give a *Boolean* too. The manual only lists their values.
