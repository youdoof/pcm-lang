# PCM Language Reference

## Scope and how to read this reference

This is a tool-independent reference for Parameter Coded Measurement (PCM) in **ZEISS CALYPSO 2021**. A script runs statements, such as assignments and commands. A formula evaluates an expression to supply a value in a measurement plan. Check the stated entry point before using a rule or example: the editor's **Compute** action can execute selected statements or evaluate a selected expression.

### Evidence labels

A supported claim about CALYPSO behavior carries one of two labels:

- **Documented:** The cited printed page states this behavior. Citations use the section title and printed page number in ZEISS's *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902). A claim derived from several documented facts is also Documented when the derivation is shown and every input is Documented.
- **Observed in CALYPSO:** The behavior was checked on the stated 2021 build, with the stated entry point and measurement-plan setup. The observation applies to that build and context. Every claim carrying this label states its check: the build (CALYPSO 2021) and the entry point and plan setup (**Compute** on an idle scratch plan) it was verified on (2026-12-08). Build attribution is recorded once here: the install used for the observed checks reports its working directory under a `CALYPSO 7.2` path, and the maintainer confirmed on 2026-12-08 that this path is the CALYPSO 2021 release — future observations need not re-open that attribution. A catalog page may state this check once for all its rows — the build, entry point, and plan setup, with the run’s date — and carry the status alone in each row. For the built-in functions, it is stated [below](#evidence-for-the-built-in-functions).

  The check may also be a reader's, when they send complete proof: a screenshot or recording that shows CALYPSO 2021 as the version, the exact snippet, how it was run, and the result. A claim that rests on a reader's proof also says "reported by a reader" and links the issue.

Two states carry no label:

- **Unverified:** neither the manual nor a build supports the behavior. It is stated plainly and ends with the inline clause `(not verified on an installed 2021 build)`. It never cites the manual as support; a citation in the same sentence may cover only what the page states.
- **Linter-only:** a statement about `pcm-lint` that is checkable in this repository. It asserts nothing about CALYPSO's runtime behavior.

When sources disagree, the reference leads with the manual's statement and keeps the differing behavior only as unverified prose naming the contrary page. An unverified diagnostic, for example, does not make a documented spelling uncertain.

### Evidence for the built-in functions

Each function that the manual documents has a [file of its own](functions/). All of them are also in the function tables of the 2021 build. The other names that CALYPSO 2021 recognizes are in `docs/reference/other-names.md`, which states its own checks.

- The labels of a function describe its name. Observed in CALYPSO means that the function ran on an installed CALYPSO 2021 build, with **Compute** on an idle scratch plan: in the combined [test coupon](../../GLOSSARY.md) run of 2026-12-08, unless its notes name coupon bundle 1 or 2, which ran on build 7.2.20 on 2026-12-17. A function with Documented alone has no such run.
- The call forms, the description and the notes are Documented from the pages cited for the function, unless a note says otherwise. A note that starts with "The build" says what the function tables hold, and nothing about behavior. "This page" marks our own reading where the manual is unclear, contradicts itself or has a misprint; no run has checked it. "Exercised by coupon bundle" says only that the function ran.

### Using the examples

Each [example](../../examples/README.md) pairs a plain-text `.para` snippet with a Markdown companion. Copy the snippet as written and use the companion's entry point and setup. Follow those instructions rather than using the file suffix to choose how to run it. The companion distinguishes what the code does, any diagnostic you should expect, and any result returned or displayed.

## Contents

1. [Core syntax: comments, whitespace, names, and literals](core-syntax.md)
2. [Parameters and indexed access](parameters.md)
3. [Expressions and function calls](expressions.md)
4. [Control flow](control-flow.md)
5. [Statement words, operators, and built-in values](keywords.md)
6. [Built-in functions: the name catalog](functions/)
7. [Attributes: the names written after a dot](attributes.md)
8. Scripts, formulas, and measurement-plan context
   - [Scripts, formulas, and measurement-plan context](measurement-plan-context.md)
   - [PCM files in a measurement plan](pcm-files.md)
9. [PCM linter guide: every check, with examples and evidence](../lint.md)
