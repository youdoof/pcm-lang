# Getting started

<!-- Maintainers: the maintainer keeps a second copy of the two scripts for a test run in CALYPSO. Name a change to them in the pull request, so that both stay the same. Remove the "Not verified" line below once every step has been run in CALYPSO 2021. -->

Here you find a mistake in a small PCM program and repair it. You need ZEISS CALYPSO 2021. You don't need to know how to write code.

**Not verified:** Nobody has run these exact steps in CALYPSO yet. Try it in a measurement plan made for testing.

## Before you start

1. Open a measurement plan made for testing. Do not use one that you need for real parts.
2. Install `pcm-lint`, the program that finds the mistake. The [install page](/docs/install.md#install-on-windows) shows how. Come back here when it prints its version.

None of these steps has a command that moves the machine.

**Not verified:** Whether you need a part, a connected machine or a green traffic light for the machine.

## Read the example

PCM is the language in which you give CALYPSO instructions. A list of instructions is called a *script*. This one works out how far a measured size is from the nominal size, and shows it if it is more than 1:

<!-- docscheck-expect: 4: error [unclosed-block] -->

```pcm
nominal = 25
measured = 27
deviation = measured - nominal
if deviation > 1 then
    display("Deviation: ", deviation)
```

Each line is one instruction, called a *statement*. CALYPSO starts at the top and works down.

- **Lines 1 and 2** each store a number under a name. Such a name with its value is called a *parameter*. The `=` means "store the value on the right under the name on the left".
- **Line 3** subtracts the two numbers and stores the answer, `2`, as `deviation`.
- **Line 4** asks a question: is `deviation` greater than `1`? A question with the answer true or false is called a *condition*. It stands between the words `if` and `then`.
- **Line 5** runs only if the answer is true. It shows a window, and the script doesn't stop to wait for you. [`display`](/docs/reference/functions/display.md) is a *function*: a ready-made command that you use by its name. What you give it stands in the round brackets, with a comma between the two values.
- The quotes make `Deviation: ` a *String*: characters that are shown as they are. Without quotes, `deviation` stands for the stored number.

**Known from use:** `display` takes several values and joins them without spaces. That is why there is a space after the colon. The manual shows `display` with one value.

The script has a mistake on purpose. Leave it in for now.

## Run it in CALYPSO

1. Copy the script above.
2. In your test plan, open the PCM editor with **Plan > Advanced > PCM Editor**.
3. Paste the script there.
4. Select all five lines. **Compute** works only on [what you select](/docs/reference/where-code-goes.md#try-code-with-compute).
5. Choose **Compute**. CALYPSO runs the selected lines.

**Not verified:** Where you find **Compute** in the PCM editor. In the windows for pre settings and post settings, you right-click the selected code (2021 manual, p. 1-25). Try the same here.

No window with the deviation should appear. Expect a warning like this one instead:

> The if condition cannot be calculated without the 'endif' expression.

**Observed in CALYPSO:** A script that wrote `IF` and `ENDIF` in capital letters, which is a similar mistake, drew [this warning](/docs/lint.md#miscased-if-word-warning). CALYPSO had run the lines before the `IF`, and [then it stopped](/docs/reference/control-flow.md#a-block-with-no-last-line) ([record](/docs/evidence/control-flow.md#if--endif-in-capitals-and-a-missing-endif)).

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

So what is missing? An `if` needs an end. CALYPSO has to know which lines belong to it, and the word `endif` marks where they stop. The lines from `if` to `endif` are called a *block*. The spaces at the start of line 5 only help you see it.

## Repair it

1. In Notepad, add a new line at the end and type `endif`.
2. Compare your script with this one:

```pcm
nominal = 25
measured = 27
deviation = measured - nominal
if deviation > 1 then
    display("Deviation: ", deviation)
endif
```

3. Save the file.
4. In the terminal, run the same command again. It now prints nothing. That means `pcm-lint` found no mistake.

## Run it again

1. In Notepad, copy the whole script.
2. In the PCM editor, delete the old script and paste the new one.
3. Select all six lines and choose **Compute**.

A window should now open and show `Deviation: ` and the number `2`. Close it.

You have found and repaired your first mistake. Try one more thing: change `27` to `25` and choose **Compute** again. The deviation is now `0`, so the condition is false. CALYPSO skips the line with `display`, and no new window should appear.

## Put a calculation in a field

A script gives instructions. Often you need only one value, such as a nominal diameter. For that you write an *expression*: something that CALYPSO can work out to one value, such as `25+2`.

First try it in the PCM editor:

1. On a new line, type `25+2`.
2. Select only `25+2` and choose **Compute**. CALYPSO should show `27`.

Now use it in the plan. An expression in a field is called a *formula*:

1. In your test plan, open a feature that you can change without harm, such as a circle.
2. Right-click the field of its nominal diameter and choose **Formula**.
3. Type `25+2` and confirm. Leave no spaces in it: the CALYPSO manual [does not allow them in formulas](/docs/reference/core-syntax.md#spaces-and-empty-lines).

The nominal diameter should become `27`. For more about formulas, see [Formula box](/docs/reference/where-code-goes.md#formula-box).

## What pcm-lint cannot know

`pcm-lint` sees only the script. It doesn't see your measurement plan.

For example, `getActual("Bore").diameter` asks CALYPSO for the measured diameter of the feature named "Bore". `pcm-lint` checks that this is written correctly. It does not know whether your measurement plan has a feature named "Bore". It can't tell whether your numbers are right either.

So when `pcm-lint` prints nothing, still try the script in a test plan before you use it on real parts.

## Where to go next

- [Control flow](/docs/reference/control-flow.md) shows `else`, for when a condition is false, and how to repeat lines.
- [Functions](/docs/reference/functions/) lists what you can use besides `display`.
- [`getNominal`](/docs/reference/functions/getNominal.md) reads a nominal value of a feature, and [`getActual`](/docs/reference/functions/getActual.md) a measured one.
- The [examples on GitHub](/examples/README.md) are more scripts to copy.
- [PCM language](/site/content/reference/_index.md) lists the pages about the whole language.
- [Where code goes and when it runs](/docs/reference/where-code-goes.md) shows the places for a script.
- The [how-to guides](/site/content/guides/_index.md) each solve one task.
