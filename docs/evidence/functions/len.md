# len: evidence

## Characters are counted

- **Claim:** `len("abcde")` gives `5`.
- **Script:** `text(len("abcde"))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `5`
- **Run by:** the maintainer

## A line break and a quotation mark count as one

- **Claim:** `len(cr())` and `len(qm())` each give `1`.
- **Script:** `text(len(cr()))` and `text(len(qm()))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `1` and `1`
- **Run by:** the maintainer

## A tab counts as one

- **Claim:** `len` of a String that holds one tab gives `1`.
- **Script:** a parameter was set to a String with one tab in it, and then read with `text(len(...))`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `1`
- **Run by:** the maintainer

## A single parenthesis in quotes draws a warning

- **Claim:** `len("a(b")` draws a warning about a missing bracket and gives no value. `len("a)")` draws a warning and gives `2`.
- **Script:** `len("a)")` and `len("a(b")` were each assigned to a parameter, and the parameters were read with `text`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** for `len("a)")`, the warning `Second exclamation mark missed at:  )` and the value `2`. For `len("a(b")`, the warning `Second bracket missid at:  ("a(b")`; reading the parameter then gave the warning `Parameter: v047 is not defined.` and the value `9999`. The record lists the warnings in the order they appeared, without the line that drew each one.
- **Run by:** the maintainer
