---
name: cmmCanUseNavigator
group: CMM Access
task: Run state
description: Tells you whether the VAST navigator option can be used.
calls:
  - cmmCanUseNavigator()
returns:
  type: Boolean
  text: "`true` if the CMM is suitable for the VAST navigator option, and the option is available or CALYPSO runs in Simulation mode. Otherwise `false`."
labels: [Documented]
manual: p. 1-109
---

## Example

```pcm
foo = cmmCanUseNavigator()
display(foo)  // true or false
```

## Notes

- **Not verified:** Whether the CMM must also be suitable when CALYPSO runs in Simulation mode. The manual's sentence can be read both ways.
