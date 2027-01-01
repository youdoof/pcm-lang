---
description: Keep one text file that gains a row for each part.
weight: 40
---

# Add a row of results to a file

You measure one part after another and want a few results from all of them in one place. This script adds one row to a text file at the end of each run: the date, the serial number and two diameters. The commas between the values make the columns.

**Not verified:** Nobody has run this whole script in CALYPSO yet. Try it in a measurement plan made for testing.

## Set up the measurement plan

1. Name the two features whose diameters you want `Bore1` and `Bore2`, or put your own names in the script.
2. Make sure that the run measures both.
3. Find out which printout header variable holds your serial number. The script reads `partnbinc`, the incremental part number. If yours is another one, change the name in the script.

The PCM manual doesn't list the header variables. It sends you to “Printout header data” in the operating instructions for the base module.

## Add the script

The script goes in the **post settings** of the measurement plan, so that it runs after everything is measured:

1. Open the list of characteristics and make sure that none is highlighted.
2. Right-click and choose **Parameter**.
3. Enter the script in the box at the bottom. The manual calls this box the output parameters.
4. Click **OK**.

```pcm
// Post settings of the measurement plan
path = getRESULTS() + "\results.csv"

// A new file gets the column names first.
if not fileExists(path) then
    addToFile(path, "Date,Serial number,Bore1,Bore2")
endif

// Build one row, then add it to the file.
row = dateInNumbers() + "," + getRecordHead("partnbinc")
row = row + "," + formatL(getActual("Bore1").diameter, 0, 4)
row = row + "," + formatL(getActual("Bore2").diameter, 0, 4)
addToFile(path, row)
```

- [`getRESULTS`](/docs/reference/functions/getRESULTS.md) gives the folder for the results of the measurement plan. To see which folder that is, add the line `display(path)` below the line that sets `path`.
- [`fileExists`](/docs/reference/functions/fileExists.md) looks for the file, so the column names are written only once.
- [`formatL`](/docs/reference/functions/formatL.md) rounds each diameter. The `4` is the number of decimal places, and the `0` means no minimum length.
- To add a third feature, add its name to the line with the column names, and copy the line for `Bore2` with the new name in it. Do this before the first run, or move the old file away: the script doesn't change column names that are already in the file.
- A comma inside a value starts a new column. If your serial number has a comma in it, the row gets one column too many.
- During a run, a [`getActual`](/docs/reference/functions/getActual.md) call can make CALYPSO measure the feature. Let the run measure both features before the script reads them.

**Documented:** The output parameters of the measurement plan run when the run is complete (2021 manual, p. 1-8), and pp. 1-22 to 1-23 say how to open them. `addToFile` adds a line and creates the file if there is none (p. 1-71). `fileExists` checks for a file (p. 1-73). `formatL` rounds to the decimal places you give (p. 1-65). The pointer to the list of header variables is on p. 1-125.

**Observed in CALYPSO:** `addToFile` created a file in the folder from `getRESULTS` and added lines to it ([record](/docs/evidence/guides/results-to-a-file.md#a-new-file-in-the-results-folder)).

**Known from use:** During a run, a `getActual` call makes CALYPSO measure a feature that has no measured data yet. `partnbinc` is the header variable of the incremental part number.

## Run it

1. Run the measurement plan twice, with a different serial number each time.
2. Open `results.csv` in the results folder with Notepad. You should see the column names and two rows.
3. Compare the diameters with the report.

The file should look like this, with your own values:

<!-- docscheck-not-a-script: what the file holds after two runs -->

```text
Date,Serial number,Bore1,Bore2
12/07/03,101,25.0123,30.0045
12/07/03,102,25.0098,30.0061
```

- **Not verified:** How the date looks on your computer. The manual's example for [`dateInNumbers`](/docs/reference/functions/dateInNumbers.md) is `12/07/03` (p. 1-120).
- **Not verified:** Whether Excel puts each value in its own column when you open the file.

## Write a new file for each part instead

This script puts the serial number in the file name. Use it in place of the first one:

```pcm
// Post settings of the measurement plan
// The serial number is part of the file name, so each part gets its own file.
path = getRESULTS() + "\results-" + getRecHdForFil("partnbinc") + ".csv"
addToFile(path, "Feature,Diameter")
addToFile(path, "Bore1," + formatL(getActual("Bore1").diameter, 0, 4))
addToFile(path, "Bore2," + formatL(getActual("Bore2").diameter, 0, 4))
```

- [`getRecHdForFil`](/docs/reference/functions/getRecHdForFil.md) reads the header variable like [`getRecordHead`](/docs/reference/functions/getRecordHead.md), but replaces the characters that a file name can't have.
- If you run the same serial number again, the script adds three more lines to the file that is already there.

**Documented:** Use `getRecHdForFil` when the value becomes part of a file name (2021 manual, p. 1-123).
