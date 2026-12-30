# strElement: evidence

## The number in the last place gives a warning and no value

- **Claim:** `strElement("a","b",1)` draws a warning, and the parameter it is assigned to gets no value.
- **Script:** `strElement("a","b",1)` was assigned to a parameter, and the parameter was read with `text`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** the warning `Incorrect parameter type - text expected.`, followed by the line `v038 = strElement("a","b",1)` and, below it, `1`. The box offered **OK** and **Cancel**, and **OK** was clicked. Reading the parameter then gave the warning `Parameter: v038 is not defined.` and the value `9999`.
- **Run by:** the maintainer
