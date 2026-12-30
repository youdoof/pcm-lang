# getActual: evidence

## A name that is not in the plan gave 9999

- **Claim:** `getActual("no_such_feature")`, without an attribute, gave `9999`.
- **Script:** `v036 = getActual("no_such_feature")`, with its value written to a file by `text(v036)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `9999`. The warning `Parameter: no_such_feature is not defined` appeared in the same script, which also called `getActualCurvePoint("no_such_feature",1)` earlier. The warning names no line.
- **Run by:** the maintainer

## `getActualCurvePoint` with a name that is not in the plan

- **Claim:** `getActualCurvePoint("no_such_feature",1)` ran without the dialog `Function: … not defined` and gave `9999`.
- **Script:** `v035 = getActualCurvePoint("no_such_feature",1)`, with its value written to a file by `text(v035)`, as an excerpt from the same test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `9999`. No dialog said that the function is not defined.
- **Run by:** the maintainer
