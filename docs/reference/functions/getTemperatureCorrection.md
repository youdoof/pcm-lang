---
name: getTemperatureCorrection
group: CMM Access
task: Temperature
description: Gives you one property of the temperature correction.
calls:
  - getTemperatureCorrection().attribute
returns:
  type: Boolean or Number
  text: The value of the attribute after the dot.
labels: [Documented]
manual: pp. 1-113–1-114
---

## Notes

- The attributes include `temperatureCorrection`, which says whether the correction is active, and `tempWp`, the workpiece temperature that the CNC run uses. The full list is on the [Attributes](/docs/reference/attributes.md) page.
- The four table temperatures, from `temperatureTableFrontBottom` to `temperatureTableRearTop`, exist only on PRISMO ultra and ACCURA II machines with the TFK (thermal guideway bending correction) option.
