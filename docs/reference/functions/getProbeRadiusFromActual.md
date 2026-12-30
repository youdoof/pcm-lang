---
name: getProbeRadiusFromActual
group: CMM Access
task: Styli and probes
description: Gives you the current stylus radius, in mm, for a measured point of a feature.
calls:
  - getProbeRadiusFromActual(feature, [pointIndex], [featureIndex])
arguments:
  - name: feature
    type: String
    text: The name of the feature.
  - name: pointIndex
    type: Number
    text: Which measuring point of the feature. It is 1 if you leave it out.
  - name: featureIndex
    type: Number
    text: Which feature of a pattern. You can give it only after `pointIndex`.
returns:
  type: Number
  text: The stylus radius in mm.
labels: [Documented]
manual: pp. 1-111–1-112
---

## Notes

- To pick a feature of a pattern, give both numbers: `getProbeRadiusFromActual("foo", 1, 4)` gives you the radius for the first point of the fourth feature in the pattern `foo`.
- **Not verified:** Which feature of a pattern is used if you leave out `featureIndex`.
