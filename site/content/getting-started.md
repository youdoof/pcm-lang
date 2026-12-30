# Getting started

<!-- Maintainers: remove the second paragraph once every step has been run in CALYPSO 2021. -->

On this page you find a mistake in a small PCM program and repair it. You need ZEISS CALYPSO 2021. You do not need to know how to write code.

Nobody has done these exact steps in CALYPSO yet, so what you see may differ (not verified on an installed 2021 build). Where we saw CALYPSO do something similar, the page says so.

## Before you start

1. Open a measurement plan made for testing. Do not use one that you need for real parts.
2. Install `pcm-lint`, the program that finds the mistake. The [install page](/docs/install.md#install-on-windows) shows how. Come back here when it prints its version.

You do not need a part or a connection to a machine. If a machine traffic light is present, it must be green (not verified on an installed 2021 build).

## Read the example

PCM is the language in which you give CALYPSO instructions. A list of instructions is called a *script*. This one compares a measured size with a nominal size:

<!-- docscheck-expect: 4: error [unclosed-block] -->

```pcm
nominal = 25
measured = 27
deviation = measured - nominal
if deviation > 1 then
    message("Deviation: ", deviation)
```

Each line is one instruction, called a *statement*. CALYPSO starts at the top and works down.

- **Lines 1 and 2** each store a number under a name. Such a name with its value is called a *parameter*. The `=` means "store the value on the right under the name on the left".
- **Line 3** subtracts the two numbers and stores the answer, `2`, as `deviation`.
- **Line 4** asks a question: is `deviation` greater than `1`? A question with the answer true or false is called a *condition*. The words `if` and `then` stand around it.
- **Line 5** is for the case that the answer is true. It shows a message. `message` is a *function*: a ready-made command that you use by its name. The values for it stand in the round brackets, with a comma between them. The quotes mark `Deviation: ` as *text*, to be shown as it is. Without quotes, `deviation` stands for the stored number.

The script has a mistake on purpose. Leave it in for now.

## Run it in CALYPSO

1. Copy the script above.
2. Open the PCM editor in your test plan and paste the script there.
3. Select all five lines. **Compute** works only on [what you select](/docs/reference/where-code-goes.md#try-code-with-compute).
4. Choose **Compute**. CALYPSO runs the selected lines.

The message with the deviation should not appear. Instead, expect a warning like this one:

> The if condition cannot be calculated without the 'endif' expression.

We saw CALYPSO 2021 show [this warning](/docs/lint.md#miscased-if-word-warning) for a very similar mistake. It had run the lines before the `if`, and [then it stopped](/docs/reference/control-flow.md#branch-with-if).

Close the warning.

## Find the mistake with pcm-lint

`pcm-lint` reads a script without running it, and names the line with the mistake.

1. Open Notepad, the text editor of Windows.
2. Paste the script into it.
3. Save it as `size-check.txt` in the folder `PCM tools`, the one with `pcm-lint.exe`.
4. Open `PCM tools` in File Explorer. Click the address bar at the top, type `powershell` and press Enter. A window opens in which you type commands. It is called a *terminal*.
5. Type this command and press Enter:

<!-- docscheck-not-a-script: a command -->

```powershell
.\pcm-lint.exe size-check.txt
```

It prints one line:

<!-- docscheck-output: size-check.txt -->

```text
size-check.txt:4: error: Missing endif for this if block. [unclosed-block]
```

Read it from left to right:

- `size-check.txt` is the file.
- `4` is the number of the line.
- `error` means that the script is broken there.
- Then comes the mistake in words. The name in square brackets helps you find it in the [linter guide](/docs/lint.md).

So what is missing? An `if` needs an end. CALYPSO must know which lines belong to it, and the word `endif` marks where they stop. The lines from `if` to `endif` are called a *block*. The spaces at the start of line 5 only make this easier for you to see.

## Repair it

1. In Notepad, add a new line at the end and type `endif`.
2. Compare your script with this one:

```pcm
nominal = 25
measured = 27
deviation = measured - nominal
if deviation > 1 then
    message("Deviation: ", deviation)
endif
```

3. Save the file.
4. In the terminal, run the same command again. It now prints nothing. That means `pcm-lint` found no mistake.

## Run it again

1. In Notepad, copy the whole script.
2. In the PCM editor, delete the old script and paste the new one.
3. Select all six lines and choose **Compute**.

A message should now open with the text `Deviation: ` and the number `2`. Close it.

You have found and repaired your first mistake. Try one more thing: change `27` to `25` and choose **Compute** again. The deviation is now `0`, so the condition is false. CALYPSO skips the line with `message`, and no message should appear.

## Put a calculation in a field

A script gives instructions. Often you need only one value, for example a nominal diameter. For that you write an *expression*: something that CALYPSO can work out to one value, such as `25+2`.

First try it in the PCM editor:

1. On a new line, type `25+2`.
2. Select only `25+2` and choose **Compute**. CALYPSO should show `27`.

Now use it in the plan. An expression in a field is called a *formula*:

1. In your test plan, open a feature that you can change without harm, such as a circle.
2. Open the formula box of its nominal diameter.
3. Type `25+2` and confirm. Leave no spaces in it: the CALYPSO manual [does not allow them in formulas](/docs/reference/core-syntax.md#comments-and-whitespace).

The nominal diameter should become `27`. CALYPSO works out the formula [when it needs the value of the field](/docs/reference/where-code-goes.md#formula-box).

## What pcm-lint cannot know

`pcm-lint` sees only the script. It does not see your measurement plan.

For example, `getActual("Bore").diameter` asks CALYPSO for the measured diameter of the feature named "Bore". `pcm-lint` checks that this is written correctly. It does not know whether your measurement plan has a feature named "Bore". It also cannot tell whether your numbers are right.

So when `pcm-lint` prints nothing, still try the script in a test plan before you use it on real parts.

## Where to go next

- [Control flow](/docs/reference/control-flow.md) shows `else`, for the case that a condition is false, and how to repeat lines.
- [Functions](/docs/reference/functions/) lists what you can use besides `message`.
- [Where code goes and when it runs](/docs/reference/where-code-goes.md) shows the places for a script.
- [`getNominal`](/docs/reference/functions/getNominal.md) reads a nominal value of a feature, and [`getActual`](/docs/reference/functions/getActual.md) a measured one.
- The [how-to guides](/site/content/guides/_index.md) each solve one task.
- The [examples on GitHub](/examples/README.md) are more scripts to copy.
- [PCM language](/site/content/reference/_index.md) lists the pages about the whole language.
