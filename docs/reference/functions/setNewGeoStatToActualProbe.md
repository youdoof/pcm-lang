---
name: setNewGeoStatToActualProbe
group: Undocumented functions
task: Styli
description: Overwrites the offsets and the direction of the active stylus for good.
calls:
  - setNewGeoStatToActualProbe(notKnown)
arguments:
  - name: notKnown
    type: unknown
    text: This only holds the place. Which values the function takes, and in what order, is not known.
returns:
  type: unknown
  text: The offsets.
labels: [Known from use]
warning: This overwrites the data of the active stylus for good. Read the old values with `getProbe` and save them first. Check which units your measurement plan uses.
---

## Notes

- CALYPSO logs the change.
- **Known from use:** `getProbe().probeVector` gives you the offsets of the active stylus, and `getProbe().shaftDirection` the direction of its shaft. See [`getProbe`](/docs/reference/functions/getProbe.md).
- **Known from use:** In a plan that runs automatically, the post settings of a feature are a good place for this call. The stylus that measured the feature is then the active one.
- **Known from use:** [`changeStylusNo`](/docs/reference/functions/changeStylusNo.md) is another way to make a stylus the active one.
- **Known from use:** To overwrite the radius, use [`setNewRadiusToActualProbe`](/docs/reference/functions/setNewRadiusToActualProbe.md).
- **Not verified:** Which values it takes, and in what order. The name `notKnown` in the call form only holds the place.
- **Not verified:** These may expect millimeters even in an inch plan.
