# PCM Language Reference

## Scope and how to read this reference

This is a tool-independent reference for Parameter Coded Measurement (PCM) in **ZEISS CALYPSO 2021**. A script runs statements, such as assignments and commands. A formula evaluates an expression to supply a value in a measurement plan. Check the stated entry point before using a rule or example: the editor's **Compute** action can execute selected statements or evaluate a selected expression.

### Evidence labels

- **Documented:** The CALYPSO 2021 PCM manual describes this behavior. Citations use the section title and printed page number in ZEISS's *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902).
- **Observed in CALYPSO:** The behavior was checked on the stated 2021 build, with the stated entry point and measurement-plan setup. The observation applies to that build and context.

When sources disagree, the reference leads with what was observed for the tested build and context. Where there is no observation, the reference names what remains unverified. An unverified diagnostic, for example, does not make a documented spelling uncertain.

### Using the examples

Each [example](../../examples/README.md) pairs a plain-text `.para` snippet with a Markdown companion. Copy the snippet as written and use the companion's entry point and setup. Follow those instructions rather than using the file suffix to choose how to run it. The companion distinguishes what the code does, any diagnostic you should expect, and any result returned or displayed.

## Contents

1. [Core syntax: comments, whitespace, names, and literals](core-syntax.md)
2. [Parameters and indexed access](parameters.md)
3. [Expressions and function calls](expressions.md)
4. [Control flow](control-flow.md)
5. Scripts, formulas, and measurement-plan context
   - [Scripts, formulas, and measurement-plan context](measurement-plan-context.md)
   - [PCM files in a measurement plan](pcm-files.md)
6. [PCM linter guide: every check, with examples and evidence](../lint.md)
