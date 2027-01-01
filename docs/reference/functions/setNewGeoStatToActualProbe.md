---
name: setNewGeoStatToActualProbe
group: Undocumented functions
task: Styli
description: Overwrites the offsets and the direction of the active stylus for good.
calls:
  - setNewGeoStatToActualProbe(x, y, z, nx, ny, nz)
arguments:
  - name: x
    type: Number
    text: x component of the probe geometry
  - name: y
    type: Number
    text: y component of the probe geometry
  - name: z
    type: Number
    text: z component of the probe geometry
  - name: nx
    type: Number
    text: nx (i) component of the probe vector
  - name: ny
    type: Number
    text: ny (j) component of the probe vector
  - name: nz
    type: Number
    text: nz (k) component of the probe vector
returns:
  type: Vector
  text: The x, y, z offsets passed to the function.
labels: [Known from use]
warning: This overwrites the data of the active stylus for good. Read the old values with `getProbe` and save them first. Check which units your measurement plan uses.
---

## Notes

- CALYPSO logs the change to the stylus as "edited by the user"
- **Known from use:** `getProbe().probeVector` gives you the offsets of the active stylus, and `getProbe().shaftDirection` the direction of its shaft. See [`getProbe`](/docs/reference/functions/getProbe.md).
- **Known from use:** In a plan that runs automatically, the post settings of a feature are a good place for this call. The stylus that measured the feature is then the active one.
- **Known from use:** [`changeStylusNo`](/docs/reference/functions/changeStylusNo.md) is another way to make a stylus the active one.
- **Known from use:** To overwrite the radius, use [`setNewRadiusToActualProbe`](/docs/reference/functions/setNewRadiusToActualProbe.md).
- **Not verified:** These may expect millimeters even in an inch plan.
