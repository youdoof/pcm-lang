---
name: getActual
group: Measurement Functions
task: Read results and nominal values
description: Reads an actual value of a feature, alignment or bore pattern, or of the current characteristic.
calls:
  - getActual()
  - getActual(featureName, [loopIndex], [stepNumber]).attribute
arguments:
  - name: featureName
    type: String
    text: The name of the feature, alignment or bore pattern, in quotes, as it appears in the plan. Leave all the brackets empty to read the current characteristic.
  - name: loopIndex
    type: Number
    text: The index of the feature, such as `3` or a parameter that holds it. You can leave it out.
  - name: stepNumber
    type: Number
    text: Only for stepped and parallel cylinders. It picks a step or a single cylinder. Without it, a parallel cylinder gives the value of its main axis.
returns:
  type: Any
  text: The value of the attribute you ask for. Without arguments, the current value of the characteristic.
labels: [Documented]
manual: pp. 1-87–1-91
---

## Example

<!-- docscheck-expect: 2: advisory [external-parameter-read] -->

```pcm
foo = getActual("Foo").diameter
display(foo)  // the actual diameter of the feature Foo
```

## Notes

- **Known from use:** During a run, a `getActual` call can make CALYPSO measure the feature, also without an attribute, so the machine can move when you don't expect it. The guide [Change the order a pattern is measured in](/site/content/guides/pattern-order.md) uses this on purpose.
- To read what this run measured, read it after the feature has been measured, such as in the [post settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) of the measurement plan.
- To give `stepNumber` without `loopIndex`, keep the empty place between the commas, as in `getActual("Foo",,4).diameter`.
- Which attributes work depends on the feature. See [the attributes of features](/docs/reference/attributes.md#features-alignments-and-bore-patterns). The manual writes `Deviation` and `Distance` with a capital letter, and PCM is case-sensitive.
- For the nominal value, use [`getNominal`](/docs/reference/functions/getNominal.md).
- **Documented:** Coordinate values always refer to the base alignment of the current feature (2021 manual, p. 1-83).
- **Observed in CALYPSO:** `getActual("no_such_feature")`, without an attribute, gave `9999` with **Compute**. Check the spelling of the name if you get that.
- **Not verified:** Whether that call also shows a warning. A warning that named the feature appeared in the same run, but it did not say which line caused it.
- **Not verified:** What you get with an attribute for a name that is not in the plan. It may be `9999` with a warning, and during a run CALYPSO may ask to stop.
- **Not verified:** Whether you can get the value of an earlier run if the feature has not been measured in this one and the results were not cleared.
- **Not verified:** Whether, with **Compute** on a feature that has not been measured, the number you see comes from a measurement. It may not be an actual value.
