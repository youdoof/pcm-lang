---
name: cmmCanUseNavigator
group: CMM Access
task: Run state
description: Tells you whether the VAST navigator option can be used.
calls:
  - cmmCanUseNavigator()
returns:
  type: Boolean
  text: "`true` if the option can be used, otherwise `false`."
labels: [Documented]
manual: p. 1-109
---

## Example

```pcm
foo = cmmCanUseNavigator()
display(foo)  // true or false
```

## Notes

- You get `true` if the CMM is suitable for the option and the option is available.
- In Simulation mode you can get `true` even if the option is not available.
- **Not verified:** Whether the CMM must be suitable in Simulation mode too. The manual's sentence can be read both ways.
