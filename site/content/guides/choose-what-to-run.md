---
description: Show a list at the start, and run what the operator picks.
weight: 20
---

# Let the operator choose what to run

You have one measurement plan, but not every run needs all of it. Without a script, CALYPSO runs what is selected for the CNC start. With this script, the operator gets a list at the start of the run and picks from it. The script then selects the mini-plans that belong to the choice.

**Not verified:** Nobody has run this whole script in CALYPSO yet. Try it in a measurement plan made for testing.

## Set up the mini-plans

Make a mini-plan for each part of the work that must be able to run on its own. The script below expects two, named `Bores` and `Planes`.

1. Select the characteristics that belong in the mini-plan.
2. Define the mini-plan under **Plan** in the menu.
3. Give it a name.
4. Do the same for the next one.
5. Write down the names exactly, capitals included. They go into the script.

**Known from use:** These steps make a mini-plan.

**Not verified:** The exact words in the menu. Look for **Mini-Plan**, then **Define**.

## Add the script

1. Open the list of characteristics, and make sure that nothing in it is highlighted.
2. Right-click and select **Parameter**. The **Settings (Parameter)** window of the measurement plan opens.
3. Enter this in the box at the top, the pre settings:

```pcm
// Pre settings of the measurement plan
choice = inquireList("What do you want to measure?", "Bores", "Planes", "Both")
selectCase choice
    case "Bores"
        setRunID("Bores")
    case "Planes"
        setRunID("Planes")
    case "Both"
        setRunID("Bores", "Planes")
    caseElse
        message("Nothing was chosen. The run stops.")
        cncBreak()
endSelect
```

4. Click **OK**.

- The first text in [`inquireList`](/docs/reference/functions/inquireList.md) is the title of the list. The others are the choices.
- [`selectCase`](/docs/reference/control-flow.md#selectcase) compares the choice with each `case`. Write the same text in the list and after `case`, capitals included.
- Don't put a comma in a choice. CALYPSO [splits the `case` line there](/docs/lint.md#quoted-comma-in-a-case-list-warning), even inside quotes.
- Put the names of your mini-plans in [`setRunID`](/docs/reference/functions/setRunID.md). The choice itself can have any other text: `case "Bores"` can call `setRunID("Mini-plan 1")`.
- To run several mini-plans, name them all in one call, as under `case "Both"`. A second call replaces the first.
- To add a choice, add its text to the list, and a `case` line with its own `setRunID` line above `caseElse`.
- The lines after `caseElse` run when the operator clicks **Cancel**, or clicks **OK** without a choice. [`message`](/docs/reference/functions/message.md) says why the run stops, and [`cncBreak`](/docs/reference/functions/cncBreak.md) stops it.

**Documented:** The pre settings of the measurement plan are its input parameters, and they run before the plan does (2021 manual, pp. 1-8 and 1-22 to 1-23). `inquireList` returns the text of the choice (pp. 1-67 to 1-68). In the manual's own example, an empty *String* means that the operator canceled (p. 1-49). `selectCase` runs the lines of the first `case` that matches, and those of `caseElse` when none does (p. 1-128). `setRunID` replaces the selection that was saved before, and all the mini-plans in one call run together (pp. 1-108 to 1-109). `cncBreak` cancels the run (p. 1-109), and you get no report (p. 1-25).

**Known from use:** **OK** without a choice gives an empty *String* too.

## Run it

1. Start the measurement plan.
2. Pick `Bores` and click **OK**. Only the characteristics in that mini-plan should run.
3. Start it again for each of the other choices, and check what was measured.
4. Start it once more and click **Cancel**. You should see the message, and the run should stop.

- **Not verified:** Whether the new selection counts for the run that has already started. The manual has `setRunID` in an example for the pre settings of a measurement plan, but only in a comment (p. 1-55).
- **Not verified:** Whether a mini-plan must already be selected at the CNC start for the script to work.
- **Not verified:** Whether `setRunID` wants the name of the mini-plan or of a characteristic group. The manual uses both words for it (p. 1-108).
