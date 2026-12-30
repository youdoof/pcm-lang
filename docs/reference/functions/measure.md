---
name: measure
group: Measurement Functions
task: Read results and nominal values
description: Reads an actual value of a feature, alignment or bore pattern, or of the current characteristic.
calls:
  - measure()
  - measure(featureName, [loopIndex]).attribute
arguments:
  - name: featureName
    type: String
    text: The name of the feature, alignment or bore pattern, in quotes, as it appears in the plan. Leave the brackets empty to read the current characteristic.
  - name: loopIndex
    type: Number
    text: The index of the feature, such as `3` or a parameter that holds it. You can leave it out.
returns:
  type: Any
  text: The value of the attribute you ask for. Without arguments, the current value of the characteristic.
labels: [Documented]
manual: p. 1-99
---

## Example

<!-- docscheck-expect: 2: advisory [external-parameter-read] -->

```pcm
foo = measure("Foo").diameter
display(foo)  // the actual diameter of the feature Foo
```

## Notes

- **Documented:** The manual describes `measure` in the same words as [`getActual`](/docs/reference/functions/getActual.md) (2021 manual, pp. 1-87 and 1-99). It shows no `stepNumber` for `measure`, so use `getActual` for a single step of a stepped cylinder.
- Write `measure` with a small `m`. The heading in the manual says `Measure`, but every call has a small `m`, and PCM is case-sensitive.
- The attributes are the same as for `getActual`: see [the attributes of features](/docs/reference/attributes.md#features-alignments-and-bore-patterns).
- **Documented:** Coordinate values always refer to the base alignment of the current feature (2021 manual, p. 1-83).
- **Not verified:** Whether `measure` does anything different from `getActual` in a run, for example whether it can make CALYPSO measure the feature, so that the machine moves.
