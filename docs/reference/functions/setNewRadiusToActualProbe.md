---
name: setNewRadiusToActualProbe
group: Undocumented functions
task: Styli
description: Overwrites the radius of the active stylus for good.
calls:
  - setNewRadiusToActualProbe(radius)
arguments:
  - name: radius
    type: Number
    text: The new radius of the active stylus.
returns:
  type: Number
  text: The new radius.
labels: [Known from use]
warning: This overwrites the data of the active stylus for good. Read the old values with `getProbe` and save them first. Check which units your measurement plan uses.
---

## Example

```pcm
// the old radius: write it down before you change anything
display(getProbe().radius)

// The next line overwrites the radius of the active stylus.
// Uncomment the line below only if you know what you are doing.
// setNewRadiusToActualProbe(1.5)
```

## Notes

- CALYPSO logs the change.
- **Known from use:** In a plan that runs automatically, the post settings of a feature are a good place for this call. The stylus that measured the feature is then the active one.
- **Known from use:** [`changeStylusNo`](/docs/reference/functions/changeStylusNo.md) is another way to make a stylus the active one.
- **Known from use:** [`setNewGeoStatToActualProbe`](/docs/reference/functions/setNewGeoStatToActualProbe.md) overwrites the offsets and the direction of the active stylus in the same way.
- **Not verified:** These may expect millimeters even in an inch plan.
