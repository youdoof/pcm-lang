# isParameterDefined: evidence

## A name with a dollar sign was defined, one with a dot was not

- **Claim:** After `u1c$d = 3`, `isParameterDefined("u1c$d")` gave `true`. After `u1a.b = 3`, `isParameterDefined("u1a.b")` gave `false`.
- **Script:** `u1a.b = 3`, `u1c$d = 3`, `isParameterDefined("u1a.b")` and `isParameterDefined("u1c$d")`, each result written to a file with `text`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `false` for `u1a.b` and `true` for `u1c$d`
- **Run by:** the maintainer
