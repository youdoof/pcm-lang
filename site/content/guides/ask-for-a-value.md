---
description: Ask the operator for a value such as an order number, and ask again when the answer cannot be right.
weight: 30
---

# Ask for a value and check it

You want an order number in the report header, and you want to catch a number of the wrong length before anything is measured. On its own, [`inquireText`](/docs/reference/functions/inquireText.md) accepts almost anything the operator types. This script asks for the number at the start of the run and counts the characters. If the count is wrong, the operator can try again or stop the run.

**Not verified:** Nobody has run this whole script in CALYPSO yet. Try it in a measurement plan made for testing.

## Set up the check

1. Decide what a good answer looks like. The script below wants exactly 6 characters.
2. Find the name of the header variable that you want to fill. The script uses `order`. The manual says that the full list is in the operating instructions for the base module, under "Printout header data".

## Add the script

1. Open the list of characteristics, and make sure that nothing in it is highlighted.
2. Right-click and select **Parameter**. The **Settings (Parameter)** window of the measurement plan opens.
3. Enter this in the box at the top, the pre settings:

```pcm
// Pre settings of the measurement plan
repeat
    answer = inquireText("Enter the order number, 6 characters:")
    good = len(answer) == 6
    again = false
    if not good then
        again = confirm("An order number has 6 characters. Try again?")
    endif
until not again

if good then
    setRecordHead("order", answer)
else
    cncBreak()
endif
```

4. Click **OK**.

- `good` is true when the answer has 6 characters. For another length, change the 6 in that line and in both texts.
- [`len`](/docs/reference/functions/len.md) counts every character, spaces included. It does not know whether the order exists: `ABCDEF` passes too.
- [`confirm`](/docs/reference/functions/confirm.md) asks a question and gives true for **Yes** and false for **No**.
- [`repeat`](/docs/reference/control-flow.md#repeat) runs its lines again until the condition after `until` is true. Here it ends when `again` is false: after a good answer, or after **No**.
- [`setRecordHead`](/docs/reference/functions/setRecordHead.md) puts the answer in the header variable. To fill another one, change `"order"`.
- **No** is the way out of the loop for an operator who has no good answer. [`cncBreak`](/docs/reference/functions/cncBreak.md) then stops the run.

**Documented:** The pre settings of the measurement plan are its input parameters, and they run before the plan does (2021 manual, pp. 1-8 and 1-22 to 1-23). `inquireText` asks for a *String* (p. 1-69), `len` gives its length, and the manual's example counts the spaces too (pp. 1-65 to 1-66), and `confirm` gives true or false (pp. 1-66 to 1-67). `repeat` tests its condition after each pass (p. 1-127). `setRecordHead` sets a variable of the report header (p. 1-125), and `order` is the name of one in the manual's example (p. 1-85). `cncBreak` cancels the run (p. 1-109), and you get no report (p. 1-25).

**Known from use:** `inquireText` accepts almost anything.

## Run it

1. Start the measurement plan and enter `123`. You should get the question whether to try again.
2. Click **Yes** and enter `ABC123`. The run should go on.
3. Look for `ABC123` in the header of the report.
4. Start the plan again, enter `123` and click **No**. The run should stop.

- **Not verified:** What `inquireText` gives when the operator clicks **Cancel**. If it is an empty *String*, the script asks whether to try again.
- **Not verified:** Whether `order` is the variable that your report shows as the order number. The manual gives the name without saying what it holds.
- **Not verified:** Which value ends up in the report if CALYPSO also asks for the order number at the start of the run.
