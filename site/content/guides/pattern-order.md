---
description: Take several points at each position before moving on to the next position.
weight: 10
---

# Change the order a pattern is measured in

A groove has a point on the left, the bottom and the right, repeated along it with a pattern. Without a script, CALYPSO measures all the left points, then all the bottom points, then all the right points. A short script is made to measure left, bottom and right at each position instead. This can save time and suit the groove better, but it takes some planning.

**Known from use:** The order CALYPSO takes without the script, and what the other order gains you.

**Not verified:** Nobody has run this whole script in CALYPSO yet. Try it in a measurement plan made for testing.

{{< groove >}}

## Set up the features

1. Make three features and name them in the order you want them measured: `Point1` on the left, `Point2` on the bottom and `Point3` on the right.
2. Put all three in one group.
3. Use the same pattern for all three.

## Add the script

> **Warning:** This changes the order the machine drives in. Check that the retract distances, the clearance distances and any subclearance plane suit the new path. Run at a low speed, and keep a hand on the speed knob.

A groove may need a subclearance plane of its own.

The script goes in the **post settings** of the first feature, `Point1`:

1. Select `Point1` in the list of features.
2. Right-click and choose **Parameter**. The **Settings (Parameter)** window opens.
3. Enter the script in the box at the bottom.
4. Click **OK**.

```pcm
// Post settings of the first feature, Point1
for i = 2 to 3
    getActual("Point" + i)
next i
```

- [`getActual`](/docs/reference/functions/getActual.md) reads an actual value of a feature. During a run, the call can also make CALYPSO measure the feature. For that you need no assignment and no attribute.
- `"Point" + i` joins the *String* and the number, so you get `Point2`, then `Point3`. For other names, give all three the same start with `1`, `2` and `3` after it, and write that start in place of `"Point"`.
- The post settings of `Point1` run once for each position of the pattern. At position 1 the script measures `Point2` and `Point3` there, then CALYPSO goes on to position 2.
- The loop starts at 2 because `Point1` has just been measured.
- The loop ends at the number of **features** in the group, not the number of positions in the pattern. With four features, `Point1` to `Point4`, write `for i = 2 to 4`.

**Documented:** The post settings of a feature are its output parameters, and they run when its measurement is complete (2021 manual, pp. 1-8 and 1-22 to 1-23). `getActual` returns an actual value of a feature (p. 1-87). [`for`](/docs/reference/control-flow.md#count-with-for) runs the lines down to `next` once for each number from the start to the end (pp. 1-125 to 1-126).

**Observed in CALYPSO:** `+` joins a *String* and a *Number* ([record](/docs/evidence/guides/pattern-order.md#a-string-and-a-number)).

**Known from use:** The post settings run once for each position, and a `getActual` call can make CALYPSO measure a feature during a run.

## Run it

1. Clear the existing results.
2. Run from the features list in the run menu.
3. Watch the first position. The machine should measure left, bottom and right there before it moves to the next position.

- **Not verified:** Whether you set the pattern on the group or on each feature.
- **Not verified:** Whether [`measure`](/docs/reference/functions/measure.md) does the same here as `getActual`. The manual states no difference between the two.
