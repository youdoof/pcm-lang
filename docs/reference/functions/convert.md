---
name: convert
group: Undocumented functions
task: Convert units
description: Converts a value from one unit to another.
calls:
  - convert(value, kind, fromUnit, toUnit)
arguments:
  - name: value
    type: Number
    text: The value to convert.
  - name: kind
    type: String
    text: The kind of unit, which is length, temperature or angle. The exact words are not verified, see the notes.
  - name: fromUnit
    type: String
    text: The unit that `value` is in. The names are in the notes.
  - name: toUnit
    type: String
    text: The unit you want. It takes the same names as `fromUnit`.
returns:
  type: Number
  text: The value in the new unit.
labels: [Known from use]
---

## Example

```pcm
// 25.4 millimeters, in inches
foo = convert(25.4, "length", "mm", "inch")
display(foo)

// 100 degrees Celsius, in Fahrenheit
bar = convert(100, "temperature", "celsius", "fahrenheit")
display(bar)
```

## Notes

- The units of length are `"micrometer"`, `"micro"`, `"millimeter"`, `"mm"` and `"inch"`.
- The units of temperature are `"celsius"` and `"fahrenheit"`.
- `"Input"` and `"Protocol"` also work as units.
- **Documented:** For angles, the manual has [`deg`](/docs/reference/functions/deg.md), which turns radians into degrees, and [`rad`](/docs/reference/functions/rad.md), which turns degrees into radians (p. 1-62).
- **Not verified:** The exact words for `kind`. The example uses `"length"` and `"temperature"`, and an angle may need `"angle"`. Check the result with a value you know.
- **Not verified:** What `"Input"` and `"Protocol"` stand for.
- **Not verified:** Whether the units of angle are `"degree"` and `"radiant"`, or `"degrees"` and `"radiants"`.
