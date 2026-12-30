# PCM Language Reference

## Scope and how to read this reference

This is a tool-independent reference for Parameter Coded Measurement (PCM) in **ZEISS CALYPSO 2021**. A script runs statements, such as assignments and commands. A formula evaluates an expression to supply a value in a measurement plan. Check the stated entry point before using a rule or example: the editor's **Compute** action can execute selected statements or evaluate a selected expression.

### Evidence labels

A label says where a statement about CALYPSO comes from. This site means CALYPSO 2021 everywhere.

- **Documented:** ZEISS's manual says this, on the printed page given as "2021 manual, p. 1-64". The manual is *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902). A statement that follows from several documented facts is Documented too, when the page shows how it follows.
- **Observed in CALYPSO:** Someone ran this in CALYPSO 2021 and recorded the result. The label links to the evidence file with the script, the setup and the result. The result holds for that setup.
- **Known from use:** The maintainer has used this in CALYPSO 2021 and it worked as described. There is no recorded run.
- **Not tested:** CALYPSO 2021 has a function with this name. We don't know how to call it or what it does. On an attribute, the label means that only its name is known, not what it gives.

A statement that starts with **Not verified:** has none of these behind it. Try it in a measurement plan made for testing before you rely on it.

**Linter-only** marks a statement about `pcm-lint`. It says nothing about CALYPSO.

A function's labels cover its card: the call forms, the arguments and the return value. A card can show Documented together with Observed in CALYPSO or Known from use. A statement elsewhere on the page with different support says so itself.

When a recorded run contradicts the manual, the page describes what the run showed and notes what the manual says. When the maintainer's experience contradicts the manual, the manual leads.

### Evidence for the built-in functions

Each function that the manual documents has a [file of its own](functions/), and so do 16 functions that it does not document. The other names that CALYPSO 2021 recognizes are in `docs/reference/other-names.md`, which states its own checks.

A function whose card is Observed in CALYPSO has an [evidence file](../evidence/README.md), `docs/evidence/functions/<name>.md`, with the record of the run.

### Using the examples

Each [example](../../examples/README.md) pairs a plain-text `.para` snippet with a Markdown companion. Copy the snippet as written and use the companion's entry point and setup. Follow those instructions rather than using the file suffix to choose how to run it. The companion distinguishes what the code does, any diagnostic you should expect, and any result returned or displayed.

## Contents

1. [Core syntax: comments, spaces, names, values, operators and function calls](core-syntax.md)
2. [Where code goes and when it runs: scripts, formulas, and PCM files](where-code-goes.md)
3. [Parameters](parameters.md)
4. [Control flow](control-flow.md)
5. [Attributes: the names written after a dot](attributes.md)
6. [Statement words, operators, and built-in values](keywords.md)
7. [Built-in functions: the name catalog](functions/)
8. [PCM linter guide: every check, with examples and evidence](../lint.md)
