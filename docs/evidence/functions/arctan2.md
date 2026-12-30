# arctan2: evidence

## A negative divisor

- **Claim:** `arctan2(1,1)` gives `45.0d` and `arctan2(1,-1)` gives `-45.0d`, as Strings.
- **Script:** `text(arctan2(1,1))` and `text(arctan2(1,-1))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `45.0d` and `-45.0d`
- **Run by:** the maintainer

## One value

- **Claim:** `arctan2(1)` leaves the parameter with `9999`.
- **Script:** `v015 = arctan2(1)`, then `text(v015)`, as an excerpt from a longer test script. The script had set a parameter `sin = 5` before it
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `9999`. An internal error came up among the messages of this part of the script. It names no line, so which line caused it is not recorded.
- **Run by:** the maintainer
