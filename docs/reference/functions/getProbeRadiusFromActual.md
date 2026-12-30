---
name: getProbeRadiusFromActual
group: CMM Access
task: Styli and probes
description: "Radius in mm of the stylus that measured a point of a feature."
calls:
  - getProbeRadiusFromActual(feature, [pointIndex], [featureIndex])
arguments:
  - name: feature
  - name: pointIndex
  - name: featureIndex
labels: [Documented]
manual: p. 1-111
old_notes: "`featureIndex` can only follow `pointIndex`. `pointIndex` is 1 by default; `featureIndex` selects a feature of a pattern."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-111)"
---
