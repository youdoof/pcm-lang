# Zip files in a folder with today's date: evidence

The runs behind the **Observed in CALYPSO** statements in this example. The whole script has no recorded run.

## A function shares its parameters with the script

- **Claim:** A function reads parameters that the script set before the call, and the parameters it sets are still there after the call.
- **Script:** excerpt from a longer test script. The lines that wrote the results to a file are left out, and so is a later definition of `FN_A`.

  ```pcm
  defineFunctionStart("FN_A")
  FN_TMP=21*2
  defineFunctionEnd("FN_TMP")

  PRESET=5
  defineFunctionStart("FN_B")
  FN_OUT=PRESET+PRESET
  defineFunctionEnd("FN_OUT")
  ```

- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `executeFunctionNamed("FN_A")` returned `42`. After that call, `FN_TMP` read `42` in the script, without a warning. `executeFunctionNamed("FN_B")` returned `10`.
- **Run by:** the maintainer

## `+` with a *String* and a *Number*

- **Claim:** `+` joins a *String* and a *Number* into one *String*.
- **Script:** `v010 = "5" + 1`, an excerpt from a longer test script. The next line wrote `text(v010)` to a file.
- **Run with:** **Compute**, on an idle scratch measurement plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v010` stored the joined text `51`.
- **Run by:** the maintainer
