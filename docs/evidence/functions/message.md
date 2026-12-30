# message: evidence

## A String showed in a window with an OK button

- **Claim:** `message("a)")` opens a window titled **PCM-User message** that shows `a)` and has an **OK** button.
- **Script:** `message("a)")`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** an information window titled `PCM-User message`, with the text `a)` and an **OK** button. The same script also drew the warning `Second exclamation mark missed at:  )` twice. The warning names no line, so the record does not show whether this call drew one of them.
- **Run by:** the maintainer
