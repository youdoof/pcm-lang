# PCM Language Reference

<!--
Maintainers: layouts/home.html puts the search box above the first "##". The
groups below are those of docs/reference/builtins.md, in its order, and
test/home.test.js compares the two.
-->

PCM (Parameter Coded Measurement) is the language in which you give ZEISS CALYPSO instructions in a measurement plan. Here you can look up every part of the language, and find programs that check what you write.

Checked against CALYPSO 2021. Other versions may differ.

## Functions

A *function* is a ready-made command that you use by its name. For example, `inStr` finds one text in another. See [all functions](/docs/reference/builtins.md), or go to a group from the PCM editor's window **Edit > Function**:

- [Operators](/docs/reference/builtins.md#operators)
- [Mathematical Functions](/docs/reference/builtins.md#mathematical-functions)
- [String Handling](/docs/reference/builtins.md#string-handling)
- [Input / Output](/docs/reference/builtins.md#input--output)
- [File Handling](/docs/reference/builtins.md#file-handling)
- [Measurement Functions](/docs/reference/builtins.md#measurement-functions)
- [CMM Access](/docs/reference/builtins.md#cmm-access)
- [System Access](/docs/reference/builtins.md#system-access)
- [Protocol Access](/docs/reference/builtins.md#protocol-access)
- [Conditions / Loops](/docs/reference/builtins.md#conditions--loops)
- [CAD](/docs/reference/builtins.md#cad)
- [Edit](/docs/reference/builtins.md#edit)
- [Service](/docs/reference/builtins.md#service)
- [Not in the Editor’s List](/docs/reference/builtins.md#not-in-the-editors-list)

## The language

A list of PCM instructions is called a *script*. These pages show how to write one:

- [Core syntax](/docs/reference/core-syntax.md): how to write names, numbers and text, and *comments*, which are notes that CALYPSO skips.
- [Parameters](/docs/reference/parameters.md): a *parameter* is a name with a value, such as `nominal = 25`.
- [Expressions](/docs/reference/expressions.md): an *expression* is something that CALYPSO can work out to one value, such as `nominal + 2`.
- [Control flow](/docs/reference/control-flow.md): run lines only when a *condition* is true, such as `nominal > 20`, or repeat them. Repeated lines are called a *loop*.
- [Keywords](/docs/reference/keywords.md): *keywords* are the fixed words of the language, such as `if` and `endif`.
- [Attributes](/docs/reference/attributes.md): an *attribute* is a named part of a value, written after a dot, such as `.diameter`.
- [Scripts and measurement plans](/docs/reference/measurement-plan-context.md): when a script runs, and how it reads nominal and actual values.
- [PCM files](/docs/reference/pcm-files.md): scripts and parameter values in files outside the measurement plan.

The [examples](/examples/README.md) are scripts to copy. The [Reference's own front page](/docs/reference/README.md) says how to read these pages, and [About](/site/content/about.md) explains the labels that show where a statement comes from.

## Tools

None of these needs CALYPSO, and none runs your script.

- [pcm-lint](/docs/lint.md) reads a script and names the lines with mistakes. [Install it](/docs/install.md) on Windows or Linux.
- [pcm-fmt](/docs/fmt.md) tidies the spaces in a script.
- [VS Code](/editors/vscode/README.md): PCM in colours, with suggestions while you type. Mistakes are underlined.
- [Notepad++](/editors/notepadpp/INSTALL.txt): PCM in colours, with suggestions if you want them.
- [Pygments](/lexers/pygments/README.md): PCM in colours, for documents made with Python tools.

## New to PCM

- [Getting started](/site/content/getting-started.md): find and repair a mistake in a small script. You do not need to know how to write code.
- [Why write PCM outside CALYPSO](/site/content/why.md): what other programs can do for your scripts, and what only CALYPSO can do.
