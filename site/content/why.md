# Why write PCM outside CALYPSO

<!-- Maintainers: a sentence about CALYPSO needs a source in docs/, and a link to it. -->

A PCM *script* is a list of instructions for CALYPSO. You can write it in CALYPSO's own PCM editor. You can also write it in a *text editor*, a program for plain text such as Notepad, Notepad++ or VS Code, and bring it into CALYPSO when it is ready.

The reason: other programs can check the script before CALYPSO runs it. You still need CALYPSO to run it.

## What the PCM editor does

The PCM editor works inside your measurement plan. Select some lines and choose **Compute**, and CALYPSO [runs them at once](/docs/reference/where-code-goes.md#try-code-with-compute), with the values that the plan has at that moment. No tool on this site can do that. Its window **Edit > Function** also offers the *functions* of PCM, which are ready-made commands, [in groups](/docs/reference/functions/#groups).

## Some mistakes are hard to see

CALYPSO opens a message for some mistakes, such as [a missing quotation mark](/docs/reference/core-syntax.md#mistakes-in-a-value). Others show late, or let the script run on.

**Late:** lines that depend on a question start with `if` and end with `endif`.

**Observed in CALYPSO:** One script had both words in capital letters, `IF` and `ENDIF`. CALYPSO [ran the lines before the `IF`](/docs/reference/control-flow.md#a-block-with-no-last-line), then stopped with a message that `endif` is missing ([record](/docs/evidence/control-flow.md#if--endif-in-capitals-and-a-missing-endif)).

Write both words in small letters.

**No stop:** this line should subtract 1 from the value called `a`.

<!-- docscheck-expect: 1: error [text-in-arithmetic] -->

```pcm
x = "a" - 1
```

The quotes are the mistake. A name with a value, such as `a`, is a *parameter*. In quotes, `"a"` is a *String*: here, the letter itself. You can't subtract from a letter.

**Observed in CALYPSO:** For `"a" - 1`, CALYPSO [stored something that is not a number](/docs/lint.md#text-operand-of-arithmetic-error), and the script went on to the next line ([record](/docs/evidence/lint.md#strings-in-a-calculation)).

## What other programs add

**A check before the run.** [`pcm-lint`](/docs/lint.md) is a free program that reads a whole script without running it. It reports both mistakes above. For the line with the quotes, it prints:

<!-- docscheck-output: example.txt -->

```text
example.txt:1: error: The - has text as an operand, "a", and text is never converted to a number, so the arithmetic gives no value. Write the number without quotes, or put arithmetic that follows joined text in parentheses. [text-in-arithmetic]
```

The `1` is the number of the line. Then comes what is wrong, and at the end how to repair it: "Write the number without quotes".

**Work without CALYPSO.** `pcm-lint` doesn't need CALYPSO, so you can prepare and check a script on another computer.

**Help while you type.** With the free [extension for VS Code](/editors/vscode/README.md), the editor suggests names, shows which values a function needs, and underlines what `pcm-lint` finds.

**The same layout everywhere.** [`pcm-fmt`](/docs/fmt.md) sets the spaces in a script by fixed rules, so that you can see which lines belong together.

## Bring the script into CALYPSO

There are two ways:

- **Paste it.** Copy the script into the PCM editor, select it and choose **Compute**.
- **Leave it in its file.** The command [`runPCMFile("setup.txt")`](/docs/reference/functions/runPCMFile.md) runs the script in the file `setup.txt`, which must be in the folder of the measurement plan. For a file somewhere else, give the full path. The command needs the option PCM Technology. CALYPSO also [looks for files with certain names](/docs/reference/where-code-goes.md#files-that-run-by-themselves), such as `inspection_start_pcm.txt` at the beginning of a run.

One thing to watch: a text file marks the end of each line with characters that you don't see. Windows uses two, called CR LF. Some programs write only the second one, LF, and then CALYPSO [reads two lines as one](/docs/lint.md#bare-line-feed-error). `pcm-lint` reports this. The VS Code extension uses CR LF for every new PCM file.

## What only CALYPSO can tell you

`pcm-lint` sees only the script. It does not see your measurement plan, so it can't know whether a feature exists or whether your numbers are right. When it prints nothing, no check found a mistake. That doesn't prove that the script is correct.

So run each script in a measurement plan made for testing before you use it on real parts.

## Try it

[Getting started](/site/content/getting-started.md) takes you through one small script: run it, find its mistake with `pcm-lint`, and repair it.
