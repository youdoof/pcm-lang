---
description: Take several points at each position before moving on to the next position.
weight: 10
---

# Change the order a pattern is measured in

A groove has a point on the left, the bottom and the right, repeated along it with a pattern. Without a script, CALYPSO measures all the left points, then all the bottom points, then all the right points. The script on this page is meant to change that: left, bottom and right at the first position, then the same at the next one. This can save time and suit the groove better, but it takes some planning.

**Known from use:** The order CALYPSO takes without a script, and what the other order can gain you.

**Not verified:** Nobody has run this whole script in CALYPSO yet. Try it in a measurement plan made for testing.

{{< groove >}}

## Set up the features

1. Make three features and name them in the order you want them measured: `Point1` on the left, `Point2` on the bottom and `Point3` on the right.
2. Put all three in one group.
3. Use the same pattern for all three.

**Not verified:** Whether you set the pattern on the group or on each feature. If the order is wrong when you try the script, set the pattern the other way and try again.

## Add the script

> **Warning:** This changes the order the machine drives in. Check that the retract distances, the clearance distances and any subclearance plane suit the new path. Run at a low speed, and keep a hand on the speed knob.

A groove may need a subclearance plane of its own.

The script goes in the [post settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) of the first feature, `Point1`, and nowhere else. CALYPSO runs post settings after it has measured the feature.

1. Select `Point1` in the list of features.
2. Right-click and choose **Parameter**. The **Settings (Parameter)** window opens.
3. Enter the script below in the box at the bottom. That box holds the post settings.
4. Click **OK**.

```pcm
// Post settings of the first feature, Point1
for i = 2 to 3
    getActual("Point" + i)
next i
```

- The lines from `for` to `next` are a [loop](/docs/reference/control-flow.md#for). It runs the line in the middle twice: first `i` is 2, then `i` is 3.
- `"Point" + i` puts the number after the name, so you get `Point2`, then `Point3`. If your features are named `Groove1`, `Groove2` and `Groove3`, write `"Groove"` in place of `"Point"`.
- [`getActual`](/docs/reference/functions/getActual.md) reads an actual value of a feature. During a run, the call also makes CALYPSO measure a feature that has no measured data yet, and that is what the script uses it for. The manual puts an [attribute](/docs/reference/attributes.md) such as `.x` after the call, to say which value you want. To make CALYPSO measure, you need no attribute, and you don't have to store the value.
- The post settings of `Point1` run once for each position of the pattern. At position 1 the script is meant to measure `Point2` and `Point3` there, before CALYPSO goes on to position 2.
- The loop starts at 2 because `Point1` has just been measured.
- The loop ends at the number of **features** in the group, not the number of positions in the pattern. With four features, `Point1` to `Point4`, write `for i = 2 to 4`.

**Documented:** The manual calls post settings output parameters. They run when the measurement of the feature is complete, and you open them as in the steps above (2021 manual, pp. 1-8 and 1-22 to 1-23). `getActual` returns an actual value of a feature (p. 1-87). `for` runs the lines down to `next` once for each number from the start to the end (pp. 1-125 to 1-126).

**Observed in CALYPSO:** `+` joins a *String*, such as `"Point"`, and a *Number* ([record](/docs/evidence/guides/pattern-order.md#a-string-and-a-number)).

**Known from use:** The post settings run once for each position. During a run, a `getActual` call makes CALYPSO measure a feature that has no measured data yet, also without an attribute.

## Run it

1. Clear the existing results.
2. Start the run from the features list in the run menu.
3. Watch the first position. The machine should measure left, bottom and right there before it moves to the next position.

- **Not verified:** Whether CALYPSO measures `Point2` and `Point3` a second time when it reaches them in the list. If it does, you lose the time that the new order saves.
- **Not verified:** Whether [`measure`](/docs/reference/functions/measure.md) does the same here as `getActual`. The manual states no difference between the two.
