---
name: setOutlier
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Sets the outlier elimination for a feature, characteristic or alignment.
calls:
  - setOutlier(name, [subelement], innerFactor)
  - setOutlier(name, [subelement], innerFactor, outerFactor, dataReduction, [pointCount], [toFeature], iterations, criterion, limit1, limit2)
arguments:
  - name: name
    type: String
    text: The name of a feature, characteristic or alignment.
  - name: subelement
    type: String
    text: Which part of a characteristic or alignment you mean. Name it whenever `name` is not a feature. The values are in the notes.
  - name: innerFactor
    type: Number or String
    text: The factor for outliers inside the workpiece. In the short form, `"off"` switches the elimination off, and `"fromFeature"` (characteristics only) takes it from the feature.
  - name: outerFactor
    type: Number or String
    text: The factor for outliers outside the workpiece. The manual also lists `"off"` and `"fromFeature"` here.
  - name: dataReduction
    type: String
    text: "`\"onlyOutliers\"`, `\"adjacentPoints\"` or `\"fromFeature\"` (characteristics only)."
  - name: pointCount
    type: Number
    text: The number of adjacent points. Give it only with `"adjacentPoints"`.
  - name: toFeature
    type: Boolean
    text: The manual calls it "To associated feature". Give it only with `"adjacentPoints"`.
  - name: iterations
    type: Number
    text: The number of iterations.
  - name: criterion
    type: String
    text: "`\"wavelength\"` (wavelength Lc) or `\"undulation\"` (undulations per revolution)."
  - name: limit1
    type: Number
    text: The first of the two numbers for `criterion`.
  - name: limit2
    type: Number
    text: The second of the two numbers for `criterion`.
returns:
  type: Number
  text: "`0` if it worked, or `1` to `5` for an error. See the notes."
labels: [Documented]
manual: pp. 1-104–1-107
---

## Notes

- The manual's syntax line marks nothing as optional, and leaves out some of the values. The two call forms follow its text and examples. If you leave out `subelement`, leave out its comma too.
- **Documented:** With a feature named `foo`, the manual's example `setOutlier("foo", 3, 3, "onlyOutliers", 1, "wavelength", 0, 1000)` uses factors 3 and 3, one iteration and a wavelength Lc from 0 mm to 1000 mm (p. 1-106).
- **Documented:** With adjacent points, the manual's example is `setOutlier("foo", 5, 5, "adjacentPoints", 0, false, 1, "undulation", 0, 4000)`. Here `0` is the number of points, and `false` turns "To associated feature" off (pp. 1-106–1-107).
- **Documented:** The manual's last example passes `2` as the number of iterations, but the text below it says 1 (p. 1-107).
- These are the values for `subelement`:

| `subelement` | Meaning |
| --- | --- |
| left out | The feature, or Feature 1 |
| `"featureElement"` | Combined feature |
| `"featureElement1"` | Feature 1 |
| `"featureElement2"` | Feature 2 |
| `"primaryDatum"` | Primary datum |
| `"secondaryDatum"` | Secondary datum |
| `"tertiaryDatum"` | Tertiary datum |
| `"rotationSpace"` | Spatial rotation |
| `"rotationPlane"` | Planar rotation |
| `"translationX"` | X origin |
| `"translationY"` | Y origin |
| `"translationZ"` | Z origin |

- These are the numbers that the call returns:

| Returns | Meaning |
| --- | --- |
| `0` | It worked |
| `1` | Wrong number of parameters |
| `2` | Elements not found |
| `3` | Outlier elimination not permitted for the element |
| `4` | Wrong data type |
| `5` | Wrong value |
