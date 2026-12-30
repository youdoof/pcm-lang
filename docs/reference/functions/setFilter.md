---
name: setFilter
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: "Sets the filter for a feature, characteristic, or alignment."
calls:
  - setFilter(name, [subelement], filterMethod, [filterType], [criterion], [limit1], [limit2], [connectSegments])
arguments:
  - name: name
  - name: subelement
  - name: filterMethod
  - name: filterType
  - name: criterion
  - name: limit1
  - name: limit2
  - name: connectSegments
labels: [Documented, Observed in CALYPSO]
manual: p. 1-101
old_notes: "Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** without `subelement`, the call acts on the feature itself, or on Feature 1 when `name` is a characteristic or alignment; the manual says to name the subelement in that case. The manual’s syntax line marks no parameter as optional and does not show the one or two numbers after `criterion`. This page takes the optional parameters from its text and examples (pp. 1-102–1-104). `\"off\"` and `\"fromFeature\"` (characteristics only) end the call. The low-pass example gives one number, the band-pass examples two. Without `connectSegments`, segments are not connected; no example gives it after a single number. Returns 0, or a number from 1 to 5 for an error (p. 1-103). **Observed in CALYPSO:** the run’s call with one argument, `setFilter(\"x\")`, returned `-1`, which the manual does not list."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101)"
---
