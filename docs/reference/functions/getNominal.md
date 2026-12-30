---
name: getNominal
group: Measurement Functions
task: Read results and nominal values
description: Reads one of the nominal values of a feature.
calls:
  - getNominal(featureName, [loopIndex], [stepNumber]).attribute
arguments:
  - name: featureName
    type: String
    text: The name of the feature, in quotes, as it appears in the plan.
  - name: loopIndex
    type: Number
    text: The index of the feature, such as `3` or a parameter that holds it. You can leave it out.
  - name: stepNumber
    type: Number
    text: Only for stepped and parallel cylinders. It picks a step or a single cylinder.
returns:
  type: Any
  text: The nominal value of the attribute you ask for.
labels: [Documented]
manual: p. 1-95
---

## Example

<!-- docscheck-expect: 2: advisory [external-parameter-read] -->

```pcm
foo = getNominal("Foo").diameter
display(foo)  // the nominal diameter of the feature Foo
```

## Notes

- Which attributes you can ask for is the same as for [`getActual`](/docs/reference/functions/getActual.md). See [the attributes of features](/docs/reference/attributes.md#features-alignments-and-bore-patterns).
- To give `stepNumber` without `loopIndex`, keep the empty place between the commas, as in `getNominal("Foo",,4).diameter`. The manual shows this for `getActual`, which has the same call form (p. 1-87).
- **Documented:** Coordinate values always refer to the base alignment of the current feature (2021 manual, p. 1-83).
- **Not verified:** Whether you can call it before the feature has been measured.
- **Not verified:** What you get for a name that is not in the plan. It may be `9999`, so check the spelling if you see that.
