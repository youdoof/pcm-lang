# PCM Language Reference

<!--
Maintainers: layouts/home.html puts the search box above the first "##". The
groups below are those of docs/reference/function-groups.md, in its order, and
test/home.test.js compares the two.
-->

PCM (Parameter Coded Measurement) is the language in which you give ZEISS CALYPSO instructions in a measurement plan. Here you can look up every part of the language, and find programs that check what you write.

Checked against CALYPSO 2021. Other versions may differ.

## Functions

A *function* is a ready-made command that you use by its name. For example, `inStr` finds one text in another. See [all functions](/docs/reference/functions/), or go to a group from the PCM editor's window **Edit > Function**:

- [Operators](/docs/reference/functions/#operators)
- [Mathematical Functions](/docs/reference/functions/#mathematical-functions)
- [String Handling](/docs/reference/functions/#string-handling)
- [Input / Output](/docs/reference/functions/#input--output)
- [File Handling](/docs/reference/functions/#file-handling)
- [Measurement Functions](/docs/reference/functions/#measurement-functions)
- [CMM Access](/docs/reference/functions/#cmm-access)
- [System Access](/docs/reference/functions/#system-access)
- [Protocol Access](/docs/reference/functions/#protocol-access)
- [Conditions / Loops](/docs/reference/functions/#conditions--loops)
- [CAD](/docs/reference/functions/#cad)
- [Edit](/docs/reference/functions/#edit)
- [Service](/docs/reference/functions/#service)
- [Not in the Editor’s List](/docs/reference/functions/#not-in-the-editors-list)

## The language

A list of PCM instructions is called a *script*. These pages show how to write one:

- [Core syntax](/docs/reference/core-syntax.md): how to write names, numbers and text, and *comments*, which are notes that CALYPSO skips. An *expression* is something that CALYPSO can work out to one value, such as `25 + 2`.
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
- [VS Code](/editors/vscode/README.md): PCM in colours, with suggestions while you type. Mistakes are underlined.
- [Notepad++](/editors/notepadpp/INSTALL.txt): PCM in colours, with suggestions if you want them.
- [Pygments](/lexers/pygments/README.md): PCM in colours, for documents made with Python tools.

## New to PCM

- [Getting started](/site/content/getting-started.md): find and repair a mistake in a small script. You do not need to know how to write code.
- [Why write PCM outside CALYPSO](/site/content/why.md): what other programs can do for your scripts, and what only CALYPSO can do.
