# sin: evidence

## An extra value, with a parameter named `sin` set

- **Claim:** In a script that has set a parameter `sin`, `sin(0,90)` gives `0`, the same as `sin(0)`.
- **Script:** `sin = 5`, `v012 = sin(0)` and `v014 = sin(0,90)`, in this order, the last two read back with `text`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `0` and `0`. An internal error window came up in this part of the test. It names no line, so whether `sin(0,90)` caused it is not recorded. No run called `sin(0,90)` without the parameter `sin`
- **Run by:** the maintainer

## No value, or a String, with a parameter named `sin` set

- **Claim:** In a script that has set a parameter `sin`, `sin()` and `sin("zero")` give `9999`.
- **Script:** `v028 = sin()` and `v037 = sin("zero")`, each read back with `text`, as an excerpt from a longer test script. Before both, the script had set a parameter `sin = 5`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `9999` and `9999`. Internal errors came up near these lines. They name no line, so which line caused which is not recorded, nor whether the parameter `sin` had a part in it. No run made these calls without that parameter.
- **Run by:** the maintainer
