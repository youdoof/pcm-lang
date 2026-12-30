---
title: PCM Language Reference
---

# What do you want to do?

PCM (Parameter Coded Measurement) is the language in which you give ZEISS CALYPSO instructions in a measurement plan. A *function* is a ready-made command that you use by its name. For example, `inStr` finds one *String*, which is a piece of text, in another. Pick a task to see the functions for it, or go to [all functions](/docs/reference/functions/).

Checked against CALYPSO 2021. Other versions may differ.

{{< tasks >}}

## New to PCM?

- [Getting started](/site/content/getting-started.md): find and repair a mistake in a small *script*, which is a list of PCM instructions. You don't need to know how to write code.
- [Why write PCM outside CALYPSO](/site/content/why.md): what other programs can do for your scripts, and what only CALYPSO can do.

## The language

These pages show how to write a script:

- [Core syntax](/docs/reference/core-syntax.md): how to write names, *Numbers* and *Strings*, and *comments*, which are notes that CALYPSO skips. An *expression* is something that CALYPSO can work out to one value, such as `25 + 2`.
- [Where code goes and when it runs](/docs/reference/where-code-goes.md): the places for a script in a measurement plan, and scripts in files outside it.
- [Parameters](/docs/reference/parameters.md): a *parameter* is a name with a value, such as `nominal = 25`.
- [Control flow](/docs/reference/control-flow.md): run lines only when a *condition* is true, such as `nominal > 20`, or repeat them. Repeated lines are called a *loop*.
- [Attributes](/docs/reference/attributes.md): an *attribute* is a named part of a value, written after a dot, such as `.diameter`.

[PCM language](/site/content/reference/_index.md) lists the same pages. The [examples on GitHub](/examples/README.md) are scripts to copy. [About](/site/content/about.md) explains the labels that show where a statement comes from.

## How-to guides

Each [guide](/site/content/guides/_index.md) solves one task:

{{% guides-list %}}

## Tools

None of the [tools](/site/content/tools/_index.md) needs CALYPSO, and none runs your script.

- [pcm-lint](/docs/lint.md) reads a script and names the lines with mistakes. [Install it](/docs/install.md) on Windows or Linux.
- [pcm-fmt](/docs/fmt.md) tidies the spaces in a script.
- [VS Code](/editors/vscode/README.md): PCM in colors, with suggestions while you type. Mistakes are underlined.
- [Notepad++](/editors/notepadpp/INSTALL.txt): PCM in colors, with suggestions if you want them.
- [Pygments](/lexers/pygments/README.md): PCM in colors, for documents made with Python tools.
