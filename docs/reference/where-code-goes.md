# Where code goes and when it runs

You can put PCM code in several places of a measurement plan. The place decides when CALYPSO runs it.

**Documented:** (2021 manual, pp. 1-2, 1-4, 1-8–1-9, 1-18–1-31, 1-50, 1-75)

| Place | When it runs | Use it for |
| --- | --- | --- |
| [Parameter window](#parameter-window) | Its values are set before the run | Values for the whole plan, such as a size that differs from part to part |
| [Pre settings](#pre-settings-and-post-settings) | Before the plan, feature, characteristic, condition or loop they belong to | Questions to the operator, and values that something later in the run needs |
| [Post settings](#pre-settings-and-post-settings) | After the plan, feature, characteristic, condition or loop they belong to | Reading a result and doing something with it |
| [Formula box](#formula-box) | During the run, at least for some fields | One value, such as a nominal diameter |
| [External file](#external-files) | When a script calls it, or at a fixed point if it has the right name | Code that you share between plans |
| [PCM editor](#try-code-with-compute) | When you select it and choose **Compute** | Writing code and trying it |

**Observed in CALYPSO:** **Compute** works in the PCM editor ([record](/docs/evidence/where-code-goes.md#compute-shows-the-value-of-an-expression)). The manual describes it for the pre settings and post settings.

**Documented:** The Parameter window, pre settings, post settings and files need the PCM Technology option. Formulas, conditions and loops work without it (2021 manual, pp. 1-2, 1-18).

## Parameter window

The Parameter window holds values for the whole measurement plan.

```pcm
foo = 25
bar = "Ready"
```

**Documented:** (2021 manual, pp. 1-4–1-7, 1-18–1-20)

- Open it with **Plan > Advanced > Parameter**. The manual calls this window Parameter Input.
- A plan that uses `foo` can measure another size when you change this one line.
- You can save the values to a file and open them in another plan. The file name must end in `.para`.

**Not verified:** Whether these values are set before or after the pre settings of the plan run.

## Pre settings and post settings

Pre settings run before something, post settings run after it. The manual calls them input and output parameters.

<!-- docscheck-expect: 3: advisory [external-parameter-read] -->

```pcm
// Post settings of a characteristic
foo = getActual("Foo").diameter
if foo > 25 then
    display("Foo is larger than 25")
endif
```

**Documented:** (2021 manual, pp. 1-20–1-23)

A measurement plan, a macro, a feature, a characteristic, a condition and a loop can each have both. This is how you open them:

| For | Do this |
| --- | --- |
| The whole plan | In the list of characteristics, make sure that nothing is selected. Right-click and choose **Parameter**. |
| A feature or a characteristic | Select it in its list. Right-click and choose **Parameter**. |
| A condition or a loop | Click **Settings** in the Condition window or the Loop window. |

The upper box holds the pre settings, the lower box the post settings.

### The order in a run

**Documented:** (2021 manual, pp. 1-8–1-9, 1-22)

1. The pre settings of the plan run.
2. CALYPSO goes through the characteristics in the order of their list. For each one:
   1. The condition and the loop come first, in the order in which they were entered. Their own pre settings run before the condition is checked or the loop starts.
   2. The pre settings of the characteristic run.
   3. When the characteristic has its result, its post settings run.
   4. The post settings of the condition and the loop run after what they enclose.
3. The post settings of the plan run when the run is complete.

If a feature has to be measured for a characteristic, its pre settings run before the measurement and its post settings after it. The manual doesn't say how this fits between the steps for the characteristic. It warns that the settings of an inner object, such as a feature, can run before those of the object that contains it.

This order leads to three rules:

- Read the result of a characteristic in its post settings. Its pre settings run before the characteristic is worked out.
- Don't set a value for a condition in the pre settings of the same characteristic. They run after the condition is checked. Use the pre settings of the condition, or those of the plan.
- Don't count on the post settings of a condition. They don't run if the condition skips the characteristic or stops the run.

**Known from use:** If a feature has a pattern, its post settings run once for each position of the pattern. The guide [Change the order a pattern is measured in](/site/content/guides/pattern-order.md) uses this.

**Not verified:**

- Whether every plan runs in this order. No recorded run shows it.
- Whether the pre settings of a characteristic run before its features are measured. To give a feature a value, use the pre settings of the plan.
- If a characteristic uses a feature that is already measured, the pre settings and post settings of that feature don't run again.

### Code can run while you edit

**Documented:** After you enter PCM functions, CALYPSO calls them, so a dialog can open before you start any run. To let dialogs open only in a CNC run, choose **Plan > Advanced > PCM-Test settings** and tick **Open PCM dialogs in CNC mode only** (2021 manual, pp. 1-37–1-38).

## Formula box

A formula box belongs to one field of the plan. Its formula works out the value of that field.

**Documented:** (2021 manual, pp. 1-2, 1-19, 1-22, 1-24, 1-46, 1-48, 1-50)

- Right-click the field and choose **Formula**.
- Write what gives the value, such as `foo+2`. If `foo` is 25, the field gets 27.
- An assignment, such as `bar = foo+2`, belongs in one of the other places.
- A condition takes a formula too, such as `foo==1`.
- A yellow field holds a parameter or a formula.
- The formula for the space axis of a feature is worked out during the run.
- If the characteristic has a loop, a formula in its feature can use the index of the loop, such as `LOOP1`. The field then gets a new value in each pass.

**Not verified:** When CALYPSO works out the formulas of other fields, and whether a field follows a parameter that changes during the run.

## Try code with Compute

**Compute** runs the lines you select, without a run of the plan.

**Documented:** (2021 manual, pp. 1-25, 1-29–1-31)

- **Don't try a movement command this way unless the path is clear.** The machine carries it out.
- In the pre settings or post settings, select the code, right-click and choose **Compute**.
- The code uses the values that the parameters have at that moment. CALYPSO tells you if one isn't defined.
- Open the PCM editor with **Plan > Advanced > PCM Editor**. Code in it doesn't belong to a feature or a characteristic. When it works, copy it into the pre settings or post settings where it should run.

**Observed in CALYPSO:** **Compute** works in the PCM editor too. With only `7/2` selected, it displayed `3.500000` ([record](/docs/evidence/where-code-goes.md#compute-shows-the-value-of-an-expression)).

**Known from use:** In the PCM editor, **Compute** is in the right-click menu and in the toolbar.

**Not verified:** If the selection has more than one line or an `=` in it, CALYPSO runs it as a script and shows no value. This includes a comparison such as `foo == 2`. Use [`display`](/docs/reference/functions/display.md) to see a value from a script.

## External files

Several plans can use the same file. You can change the file without changing the plans.

| You want to | Do this |
| --- | --- |
| Run a file at a point you choose | Call [`runPCMFile`](/docs/reference/functions/runPCMFile.md) there |
| Run a file at a fixed point without a call | Give it [one of the names below](#files-that-run-by-themselves) |
| Load values from a file | Call [`readPCMFile`](/docs/reference/functions/readPCMFile.md), or open the file in the [Parameter window](#parameter-window) |

**Documented:** Values from `readPCMFile` replace parameters of the same name for this run only. The next CNC run starts with the original values (2021 manual, p. 1-74).

### Files that run by themselves

CALYPSO looks for files with certain names and runs them. The plan holds no call.

**Documented:** (2021 manual, pp. 1-26–1-28)

| File name | When it runs |
| --- | --- |
| `inspection_post_load_pcm.txt` | After the plan is loaded |
| `inspection_pre_start_dialog_pcm.txt` | Before the start dialog |
| `inspection_start_pcm.txt` | At the beginning of the run |
| `plugin_preFeature_pcm.txt` | Before the pre settings of each feature |
| `plugin_postFeature_pcm.txt` | Before the post settings of each feature |
| `plugin_preCharacteristic_pcm.txt` | Before the pre settings of each characteristic |
| `plugin_postCharacteristic_pcm.txt` | Before the post settings of each characteristic |
| `measurement_end_pcm.txt` | After the measurement, before the characteristics are worked out |
| `calculation_end_pcm.txt` | After the characteristics are worked out, before the reports. Not in a run with a selection of features |
| `inspection_end_pcm.txt` | After the run and its reports |
| `report_end_pcm.txt` | After all reports and files are finished, also those that another program makes, if CALYPSO started them. Not in a run with a selection of features |
| `inspection_pre_save_pcm.txt` | Before the plan is saved |

The name decides when the file runs. A name of your own, such as `foo_pcm.txt`, isn't on the list, so the file doesn't run by itself.

The folder decides for which plans it runs:

| Folder | Runs for |
| --- | --- |
| `<user directory>\workarea\inspections` | Every plan |
| The folder in it with the name of a plan | That plan |

- The folders for actual values work the same way.
- If both folders have a file of the same name, both files run, first the one for every plan.

To limit a file in the folder for every plan, let it check the name of the plan:

```pcm
// In inspection_start_pcm.txt
if getRecordHead("planid") == "foo" then
    display("This is the plan foo")
endif
```

**Documented:** [`getRecordHead`](/docs/reference/functions/getRecordHead.md) reads a value from the header of the report, and the manual uses `"planid"` for the name of the plan (2021 manual, pp. 1-27, 1-123). The manual's own example has a single `=` and no `then`. Write `==` and `then`, as its pages on comparisons and on `if` do (pp. 1-61, 1-126).

**Not verified:**

- Nobody has run this example. Whether `"planid"` already holds the name when each of the files runs is open too. Try it with `display(getRecordHead("planid"))` in the file.
- Whether CALYPSO tells you that a file is missing or has a wrong name. Put a `display` in the file to see that it runs.

### A file name without a path

Give the full path whenever you can. This example makes one for a file in the results folder:

```pcm
foo = getRESULTS() + "\foo.txt"
display(foo)
```

**Observed in CALYPSO:** A path made this way with [`getRESULTS`](/docs/reference/functions/getRESULTS.md) worked in `addToFile` ([record](/docs/evidence/where-code-goes.md#a-path-made-with-getresults)).

**Documented:** This holds for `runPCMFile`, `readPCMFile`, `addToFile`, `copyFile`, `deleteFile` and `renameFile` (2021 manual, pp. 1-71, 1-74–1-76).

- A file name alone, such as `"foo.txt"`, means the folder of the current measurement plan.
- A path without a drive starts from the "current directory". The manual doesn't say which folder that is.

**Not verified:** Whether a path such as `"bar\foo.txt"` starts from the folder of the plan.

## Stop a script or a run

**Known from use:** **Ctrl+Y** stops any running script. Use it when a loop doesn't end.

**Documented:** Two functions end a CNC run from a script (2021 manual, pp. 1-25, 1-86, 1-109).

- [`endInspection`](/docs/reference/functions/endInspection.md) finishes the current feature or characteristic, creates the reports and ends the run.
- [`cncBreak`](/docs/reference/functions/cncBreak.md) breaks off the run, and the machine stops. You get no printouts.

## Find the code in a plan

**Documented:** (2021 manual, pp. 1-32, 1-34–1-35)

- To mark the features that hold code, turn on **Show features with formulas and parameters** in the **View** menu. An `f` marks a formula, a `p` marks pre settings or post settings, and `fp` marks both.
- To list the features and characteristics with pre settings or post settings, and those of the plan, choose **Plan > Advanced > Search > Features with parameters**.
- To find a word in the code, choose **Plan > Advanced > Search > PCM Text**.
