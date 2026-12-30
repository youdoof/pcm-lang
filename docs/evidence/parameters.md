# Evidence for Parameters

These are the runs behind **Observed in CALYPSO** on the page [Parameters](/docs/reference/parameters.md). An entry that an old record lacks says "not recorded".

## A parameter on both sides

- **Claim:** `SS = SS + gg` adds to the old value of `SS`.
- **Script:** excerpt from a longer test script: `SS = 0`, `for gg = 1 to 3`, `SS = SS + gg`, `next gg`, then `text(SS)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `6`
- **Run by:** the maintainer

## Plus and equals together

- **Claim:** `v049 += 1` does not change `v049` and warns.
- **Script:** excerpt from a longer test script: `v049 = 5`, `v049 += 1`, then `text(v049)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** A warning said `Invalid parameter name!` and `v049 +   ->   1`. `v049` was still `5`.
- **Run by:** the maintainer

## A parameter without a value

- **Claim:** Reading a parameter that has no value warns and gives `9999`.
- **Script:** excerpt from a longer test script: `text(KM)`, with nothing stored under `KM`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** A warning said `Parameter: KM is not defined.` and the value was `9999`.
- **Run by:** the maintainer

## A number that was never set

- **Claim:** With only `PX[2]` set, reading `PX[9]` warns and gives `9999`.
- **Script:** excerpt from a longer test script: `PX[2]=6`, `PI=2`, then `text(PX[2])`, `text(PX[PI])` and `text(PX[9])`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `6`, `6`, and then the warning `Parameter: PX[9] is not defined.` and `9999`.
- **Run by:** the maintainer

## An index with decimals

- **Claim:** Reading with an index that has decimals gives the value at the next lower whole number.
- **Script:** excerpt from a longer test script: `v015[2] = 7`, `v015[-1] = 4`, `v016 = v015[2.9]`, `v018 = v015[-0.5]`, each read back with `text`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `7` and `4`. No warning named `v015`. One internal error came up in this part of the script. The record does not say which line caused it.
- **Run by:** the maintainer

## Parameters in a function of your own

- **Claim:** A function defined in a script reads a parameter set before the call, and a parameter set in the function can be read after the call.
- **Script:** excerpt from a longer test script: `defineFunctionStart("FN_A")`, `FN_TMP=21*2`, `defineFunctionEnd("FN_TMP")`, then `text(executeFunctionNamed("FN_A"))` and `text(FN_TMP)`. Then `PRESET=5`, `defineFunctionStart("FN_B")`, `FN_OUT=PRESET+PRESET`, `defineFunctionEnd("FN_OUT")` and `text(executeFunctionNamed("FN_B"))`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `42` and `42`, then `10`.
- **Run by:** the maintainer

## Warnings about parameters

- **Claim:** These are the warnings for a parameter without a value, a number that was never set, a name that is not allowed, and an assignment with nothing on the right.
- **Script:** excerpt from a longer test script: on 2026-12-08, `text(KM)` and `text(PX[9])` with neither set, and `5 KM=K*10` in a `for` loop that ran three times. On 2026-12-17, `v007 =`, then `text(v007 == "")` and `text(len(v007))`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded for the run of 2026-12-08; 7.2.20 (CALYPSO 2021) for the run of 2026-12-17
- **Date:** 2026-12-08, 2026-12-17
- **Result:** `Parameter: KM is not defined.` and `Parameter: PX[9] is not defined.`, each with the value `9999`. `Invalid parameter name!` with `5 KM   ->   20`, then `40`, then `70`, and nothing stored under `KM`. For `v007`, one warning `Parameter: v007 is not defined.`, then `false` and `9999`.
- **Run by:** the maintainer
