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

// the radius of the stylus with the name Foo
display(getProbe("Foo").radius)
```

## Notes

- Name an attribute after the dot, such as `.radius`, `.diameter` or `.probeName`. The [attributes page](/docs/reference/attributes.md#styli) lists those in the manual.
- Put the names in straight quotes, as in `getProbe("Foo", "Bar").radius`.
- **Known from use:** The plate name is the name of the stylus system, which `.confName` gives you.
- **Known from use:** These attributes from the manual hold:
  - `.calibMode`: how the stylus was qualified, as `tensor`, `normal` or `manual`
  - `.probeDate`: the date of the last qualification, such as `1/1/23`, without zeros in front
  - `.probeForce`: the qualification force in mN, in its `.x`
  - `.probeVector`: the offsets of the stylus, in `.x`, `.y` and `.z`
  - `.shaftDirection`: the direction of the shaft, in `.x`, `.y` and `.z`
  - `.stdProbeDev`: the sigma of the qualification
- **Known from use:** These attributes are not in the manual:
  - `.ident`: the number of the stylus
  - `.openingAngle`: the sphere coverage at qualification, such as `180`
  - `.probeType`: `sphere`, `disc`, `cylinder` or `temptip`
- **Known from use:** `.radius`, `.probeVector` and `.stdProbeDev` change with the unit of the measurement plan. Check which unit your plan uses before you compare them with a fixed number.
- **Not verified:** Whether the other lengths, such as `.diameter` and `.shaftLen`, change with the unit too.
- **Not verified:** What you get if you give a plate name without a stylus name.
