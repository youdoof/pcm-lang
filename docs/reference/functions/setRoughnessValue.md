---
name: setRoughnessValue
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Sets the nominal value and the upper and lower values of one roughness parameter.
calls:
  - setRoughnessValue(characteristicName, roughnessParameter, nominal, upperValue, [lowerValue])
arguments:
  - name: characteristicName
    type: String
    text: The name of the roughness characteristic.
  - name: roughnessParameter
    type: String
    text: The name of the roughness parameter. You can use any that the characteristic offers.
  - name: nominal
    type: Number
    text: The nominal value.
  - name: upperValue
    type: Number
    text: The upper tolerance or the maximum value.
  - name: lowerValue
    type: Number
    text: The lower tolerance or the minimum value. You can leave it out.
returns:
  type: Number
  text: "`0` if there is no error, or a negative number. See the notes."
labels: [Documented]
manual: p. 1-108
---

## Notes

- Whether `upperValue` and `lowerValue` are tolerances or limits depends on the **Max/Min dimension** column in the feature window.
- These are the numbers that the call returns:

| Returns | Meaning |
| --- | --- |
| `0` | No error |
| `-1` | Wrong number of parameters |
| `-2` | Characteristic not available |
| `-4` | Parameter not available |
| `-5` | Wrong value |

- **Not verified:** What happens to the lower value if you leave out `lowerValue`.
