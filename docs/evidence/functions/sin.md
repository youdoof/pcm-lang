# sin: evidence

## An extra value

- **Claim:** `sin(0,90)` gives `0`, the same as `sin(0)`.
- **Script:** `v009 = sin(0)` and `v014 = sin(0,90)`, each read back with `text`, as an excerpt from a longer test script. Before `v014`, the script had set a parameter `sin = 5`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `0` and `0`
- **Run by:** the maintainer

## No value, or a String

- **Claim:** `sin()` and `sin("zero")` leave the parameter with `9999`.
- **Script:** `v028 = sin()` and `v037 = sin("zero")`, each read back with `text`, as an excerpt from a longer test script. Before both, the script had set a parameter `sin = 5`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `9999` and `9999`. Internal errors came up near these lines. They name no line, so which line caused which is not recorded.
- **Run by:** the maintainer
