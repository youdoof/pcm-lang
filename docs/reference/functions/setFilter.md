---
name: setFilter
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Sets the filter for a feature, characteristic or alignment.
calls:
  - setFilter(name, [subelement], filterMethod)
  - setFilter(name, [subelement], filterMethod, filterType, criterion, limit1, [limit2], [connectSegments])
arguments:
  - name: name
    type: String
    text: The name of a feature, characteristic or alignment.
  - name: subelement
    type: String
    text: Which part of a characteristic or alignment you mean. Name it whenever `name` is not a feature. The values are in the notes.
  - name: filterMethod
    type: String
    text: "`\"gauss\"`, `\"spline\"` or `\"2 RC\"`. In the short form, `\"off\"` switches the filter off, and `\"fromFeature\"` (characteristics only) takes it from the feature."
  - name: filterType
    type: String
    text: "`\"low\"`, `\"band\"` or `\"high\"`, for low-pass, band-pass or high-pass."
  - name: criterion
    type: String
    text: "`\"wavelength\"` (wavelength Lc) or `\"undulation\"` (undulations per revolution)."
  - name: limit1
    type: Number
    text: The first number for `criterion`.
  - name: limit2
    type: Number
    text: The second number for `criterion`. The manual's band-pass examples give two.
  - name: connectSegments
    type: Boolean
    text: "`true` connects the segments. In the manual's examples without it, they are not connected."
returns:
  type: Number
  text: "`0` if it worked, or `1` to `5` for an error. See the notes."
labels: [Documented]
manual: pp. 1-101–1-104
---

## Notes

- The manual's syntax line marks nothing as optional. The two call forms follow its text and examples. If you leave out `subelement`, leave out its comma too.
- **Documented:** With a feature named `foo`, the manual's low-pass example reads `setFilter("foo", "gauss", "low", "wavelength", 3.0)`, with `3.0` in mm. Its band-pass example reads `setFilter("foo", "2 RC", "band", "undulation", 50, 300)` (p. 1-103).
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
| `3` | Filter not permitted for the element |
| `4` | Wrong data type |
| `5` | Wrong value |

- **Observed in CALYPSO:** A call with one argument, `setFilter("x")`, returned `-1`. The manual lists no `-1`; its code for a wrong number of parameters is `1`. To find out whether a call worked, compare the result with `0`.
- **Not verified:** How many numbers a high-pass takes.
- **Not verified:** Whether `connectSegments` works right after a single number. No example of the manual shows that.
