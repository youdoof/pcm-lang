---
name: getRTData
group: CMM Access
task: Rotary table
description: Gives you one property of the rotary table.
calls:
  - getRTData(property)
arguments:
  - name: property
    type: String
    text: The name of the property, such as `"rtId"`. The names are listed under Notes.
returns:
  type: Any
  text: The value of the property you ask for.
labels: [Documented]
manual: p. 1-112
---

## Notes

- These are the names for `property`:
  - `"rtId"`: the ID of the rotary table. If there is no ID you get `""`, or `"0"` in Simulation.
  - `"rtAvailable"`: `true` if a rotary table is available
  - `"rtActivated"`: `true` if the rotary table is enabled
  - `"rtActivatedOrPassive"`: `true` if it is enabled or passive
  - `"passiveRT"`: `true` if it is passive
  - `"mobileRT"`: `true` if it is mobile
  - `"lowerableRT"`: `true` if it can be lowered
  - `"mtmValue"`: the current mass moment of inertia in kg·m²
  - `"axisDate"`: the date and time of the last axis qualification, as a *String*
  - `"location"`: the position of the rotary table in machine coordinates, as a vector
  - `"orientation"`: the normal vector of the rotary table in machine coordinates
  - `"wobble"`: the wobble angle of the rotary table axis
  - `"eccentricity"`: the eccentricity of the axis in mm
  - `"angleToMainAxis"`: the angle between the axis and the main axis
- **Not verified:** The unit of the two angles, `"wobble"` and `"angleToMainAxis"`.
