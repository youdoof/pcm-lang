---
name: print
group: Input / Output
task: Print
description: Adds values to the printout, once you have switched on the print command.
calls:
  - print(value, ...)
arguments:
  - name: value
    type: Any
    text: What to print. Put commas between several values.
labels: [Documented, Known from use]
manual: p. 1-70
---

## Example

```pcm
foo = 42
print("foo is ", foo)  // foo is 42, in the printout
```

## Notes

- **Documented:** Nothing prints until you switch the command on: choose **Plan > Advanced > PCM-Test settings** and tick **Activate print command** (2021 manual, pp. 1-37 and 1-70). Page 1-40 names the check box **Test printout** instead, but **PCM-Test printout** is a different one: it logs every formula (p. 1-37).
- **Documented:** The values go into the default printout (p. 1-40). The manual says to switch the command on only for testing (p. 1-38).
- **Known from use:** You see them in the default printout after a CNC run.
- **Known from use:** Where you call `print` decides where the values stand. From the pre settings of the plan they come before the whole printout, and from its post settings after it. From the pre settings of a characteristic they come before that characteristic, and from its post settings after it. From the settings of a feature they come before or after the characteristic that belongs to the feature.
- **Documented:** Separate the values with commas. The manual's syntax line and one example use semicolons (p. 1-70), but its other examples use commas (pp. 1-40 and 1-47), as does its rule for functions (p. 1-60).
