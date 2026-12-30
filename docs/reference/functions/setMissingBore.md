---
name: setMissingBore
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Sets a search distance for the first probing and slows the travel up to that distance.
calls:
  - setMissingBore([featureName], searchDistance)
arguments:
  - name: featureName
    type: String
    text: The name of the feature. You can leave it out in the pre settings of the current feature.
  - name: searchDistance
    type: Number
    text: The search distance.
labels: [Documented]
manual: p. 1-104
---

## Notes

- To find out whether the bore is missing, read `getActual("foo").boreIsMissing` with the name of your feature. It is `true` if the bore is missing. See [`getActual`](/docs/reference/functions/getActual.md).
- **Not verified:** The unit of `searchDistance`.
- **Not verified:** What the call returns. The manual ends its section with "The return value is true or false", which may mean this call or `boreIsMissing`.
