---
name: getProbe
group: CMM Access
task: Styli and probes
description: Gives you one property of a stylus, such as its radius or its name.
calls:
  - getProbe().attribute
  - getProbe(stylus).attribute
  - getProbe(stylus, plate).attribute
arguments:
  - name: stylus
    type: String
    text: The name of the stylus. If you leave the parentheses empty, you get the current stylus.
  - name: plate
    type: String
    text: The name of the plate. If you give only a stylus name, the stylus is looked up in the active stylus system.
returns:
  type: Any
  text: The value of the attribute you name after the dot.
labels: [Documented, Known from use]
manual: pp. 1-110–1-111
---

## Example

```pcm
display(getProbe().radius)     // the radius of the current stylus
display(getProbe().probeName)  // the name of the current stylus
```

## Notes

- Name an attribute after the dot, such as `.radius`, `.diameter` or `.probeName`. The [attributes page](/docs/reference/attributes.md#styli) lists those in the manual.
- **Documented:** Put the stylus name and the plate name in straight quotes, as in `getProbe("probe_+Y", "plate_A").radius`.
- **Documented:** `.probeVector` is a vector with `.x`, `.y` and `.z`.
- **Known from use:** The second name is the name of the stylus system. `.confName` gives the system of a stylus and `.probeName` gives the stylus name.
- **Known from use:** `.calibMode` is `tensor`, `normal` or `manual`, for how the stylus was qualified.
- **Known from use:** `.probeDate` is the date of the last qualification, such as `1/1/23`.
- **Known from use:** `.ident`, which is not in the manual, gives the number of the stylus.
- **Known from use:** `.openingAngle`, which is not in the manual, gives the sphere coverage at qualification, such as `180`.
- **Not verified:** What you get if you give a plate name without a stylus name.
- **Not verified:** Whether lengths such as `.radius` are in inches in a measurement plan that uses inches.
