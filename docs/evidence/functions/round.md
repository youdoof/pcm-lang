# round: evidence

## 35.335 to two places

- **Claim:** `text(round(35.335,2))` gives `35.34d`.
- **Script:** `text(round(35.335,2))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `35.34d`
- **Run by:** the maintainer

## 2.5, -2.5 and 0.125 went away from zero

- **Claim:** `round(2.5)` gives `3`, `round(-2.5)` gives `-3`, and `round(0.125,2)` gives `0.13`.
- **Script:** `text(round(2.5))`, `text(round(-2.5))` and `text(round(0.125,2))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `3`, `-3` and `0.13d`
- **Run by:** the maintainer

## pi to 5 places shows with extra zeros

- **Claim:** `pi` rounded to 5 places shows as `3.141590000000000` with `text`.
- **Script:** `v018 = pi`, then `text(round(v018,5))`, as an excerpt from a longer test script. Just before, the script had set a parameter `PI = 4`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `3.141590000000000`
- **Run by:** the maintainer

## Three values give no Number

- **Claim:** `round(1,1,2)`, shown with `text`, is the name of an internal object.
- **Script:** `v032 = round(1,1,2)`, then `text(v032)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** the name of an internal object; no warning named the line
- **Run by:** the maintainer
