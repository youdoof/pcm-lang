# PCM

This project describes the PCM language and provides tools for working with it.

## Language

**PCM**:
Parameter Coded Measurement, the scripting language used in ZEISS CALYPSO measurement plans.

**PCM Language Reference**:
A tool-independent description of **PCM** as it behaves in ZEISS CALYPSO 2021.

**Offline copy**:
The docs site as it stood at one release, packed to be read without an internet connection. It carries the version number of that release; the live docs site has none.
_Avoid_: offline site, offline docs, site archive

**PCM vocabulary**:
The fixed words and symbols of **PCM**: statement words, operators, built-in values, built-in function names, and **attribute** names. Names a script author chooses, such as parameter names, are not part of it.

**Undocumented function**:
A built-in function that CALYPSO 2021 recognizes and the CALYPSO 2021 PCM manual does not document.
_Avoid_: internal function, secret function, hidden function

**Attribute**:
A named part of a value, or a new value worked out from it, written after a dot, such as `.diameter` in `getActual("Bore").diameter`. CALYPSO fixes the names; a script author does not choose them. The CALYPSO 2021 PCM manual lists most of them.
_Avoid_: instance variable, property

**Token class**:
What a highlighter takes a piece of **PCM** text to be, such as a comment, a parameter or an **undocumented function**. Every highlighter uses the same classes, and each class has one color in the shared palette. The DMIS names are never classed as **undocumented functions**: those that only the DMIS preprocessor has get no class, and the others count as built-in functions.
_Avoid_: scope, style, token type

**PCM script**:
A sequence of **PCM** statements intended for execution, such as statements in a script file or a measurement-plan hook.

**Line end**:
Where one line of a **PCM script** stops and the next begins: a carriage return, alone or followed by a line feed. A line feed with no carriage return before it (a **bare line feed**) is not a line end, so the text on either side of it is one line.

**Jump label**:
A line of a **PCM script** that a `goto` can land on. It is written either as one token starting with a digit, or as one word followed by a final colon (the colon is not part of the label's text). A jump label runs nothing, even when its text looks like an assignment.

**External parameter**:
A parameter a **PCM script** reads without assigning it in that script. Its value may be supplied by the measurement plan (parameters entered for the plan), by a hook that ran earlier in the same plan, or by a parameter import. Whether the value is present at run time is invisible to static tools: the **PCM linter** can only report that a script *may* read such a parameter before assigning it, never that the read will fail.


**PCM linter**:
A tool that reports potential problems in a **PCM script** without executing it.

**Reference implementation**:
The PCM implementation shipped inside CALYPSO 2021. Its behavior defines what a **PCM script** does; the **PCM linter**'s maintainers treat it as behavioral ground truth, and a claim about it enters public material only as **Observed in CALYPSO** or **Known from use**.

**Evidence file**:
A public record of the runs behind one page's **Observed in CALYPSO** statements. The page explains; its evidence file proves.
_Avoid_: proof file, test log

**Known from use**:
The label for behavior the maintainer has seen in their own work with CALYPSO 2021, without a recorded run. Weaker than **Observed in CALYPSO**, which has one.
_Avoid_: confirmed, tested

**Grammar document**:
A formal, evidence-labeled description of **PCM**'s syntax — statement forms, token rules, and expression grammar — serving as the contract a tool checks **PCM** constructs against, as distinct from the prose **PCM Language Reference**.

**Quirk**:
A behavior of **PCM** as implemented in ZEISS CALYPSO 2021 that differs from what the language documentation or a script author would naturally expect. The **PCM linter** reports a quirk it can recognize statically as a finding with its own severity and evidence label, rather than silently tolerating it.

**Check name**:
The stable identifier a **PCM linter** finding prints after its message, naming the check that produced it. There is one check name per check section of the linter guide, and it stays the same when that section is reworded, its severity changes, or it moves between default and extra warnings. Distinct from a **Quirk**, which is a behavior of **PCM**; check names are what users see.
_Avoid_: rule ID, quirk number, check code

**Shape check**:
A recognition method that inspects the literal form of an expression — tokens, signs, and grouping structure — without evaluating values. The **PCM linter** uses shape checks wherever a behavior depends only on form, such as a literal `step 0` or operator grouping; the behavior itself carries its evidence label like any other claim. Distinct from value evaluation, which stays out of scope.

**Lint-only fragment**:
A short **PCM**-looking snippet kept in a test fixture to pin **PCM linter** output, headed by a comment stating that it is not a runnable script. The header keeps an operator from mistaking the fragment for executable **PCM** material, as distinct from a **PCM script** checked at run time.

**Highlighting sample**:
A short **PCM**-looking text paired with the list of its tokens and the **token class** of each, which every highlighter must reproduce. It is headed by a comment stating that it is not a runnable script. Distinct from a **Lint-only fragment**, which pins **PCM linter** output.

**Neutral gap**:
A place in a **PCM script** where adding, removing or changing spaces and tabs does not change what the script does, such as the start of a line. Not every gap between two tokens is one: the spaces inside a `case` value are not.
_Avoid_: insignificant whitespace

**Test coupon**:
A runnable **PCM** artifact whose probes record expected-versus-observed rows at the paste-select-**Compute** boundary of the PCM editor. A maintainer runs it on an installed build; the results are written back into the **PCM Language Reference** under its evidence labels. Malformed constructs that must never be executed belong in a **Lint-only fragment** instead.
