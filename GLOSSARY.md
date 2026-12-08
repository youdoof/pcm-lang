# PCM

This project describes the PCM language and provides tools for working with it.

## Language

**PCM**:
Parameter Coded Measurement, the scripting language used in ZEISS CALYPSO measurement plans.

**PCM Language Reference**:
A tool-independent description of **PCM** as it behaves in ZEISS CALYPSO 2021.

**PCM script**:
A sequence of **PCM** statements intended for execution, such as statements in a script file or a measurement-plan hook.

**External parameter**:
A parameter a **PCM script** reads without assigning it in that script. Its value may be supplied by the measurement plan (parameters entered for the plan), by a hook that ran earlier in the same plan, or by a parameter import. Whether the value is present at run time is invisible to static tools: the **PCM linter** can only report that a script *may* read such a parameter before assigning it, never that the read will fail.


**PCM linter**:
A tool that reports potential problems in a **PCM script** without executing it.

**Shape check**:
A recognition method that inspects the literal form of an expression — tokens, signs, and grouping structure — without evaluating values. The **PCM linter** uses shape checks wherever a behavior depends only on form, such as a literal `step 0` or operator grouping; the behavior itself carries its evidence label like any other claim. Distinct from value evaluation, which stays out of scope.
