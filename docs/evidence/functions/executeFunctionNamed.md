# executeFunctionNamed: evidence

## The call gives the value of the parameter

- **Claim:** The call gives the value of the parameter that `defineFunctionEnd` names.
- **Script:** excerpt from a longer test script: `defineFunctionStart("FN_A")`, `FN_TMP=21*2`, `defineFunctionEnd("FN_TMP")`, then `text(executeFunctionNamed("FN_A"))`. Then `PRESET=5`, `defineFunctionStart("FN_B")`, `FN_OUT=PRESET+PRESET`, `defineFunctionEnd("FN_OUT")` and `text(executeFunctionNamed("FN_B"))`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `42`, then `10`.
- **Run by:** the maintainer

## A second definition replaces the first

- **Claim:** After `FN_A` was defined a second time with another body, the call gave the new value.
- **Script:** excerpt from a longer test script: `defineFunctionStart("FN_A")`, `FN_TMP=21*2`, `defineFunctionEnd("FN_TMP")`, then later `defineFunctionStart("FN_A")`, `FN_TMP=100`, `defineFunctionEnd("FN_TMP")` and `text(executeFunctionNamed("FN_A"))`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `100`, where the first definition had given `42`.
- **Run by:** the maintainer
