---
description: Find out why nothing happened.
weight: 50
---

# My script did nothing: what to check

Go down the list in this order.

1. **Is it in the right place?** Pre settings run before their feature, characteristic or measurement plan, and post settings run after it. The settings of a feature run only when that feature is measured. See [Where code goes and when it runs](/docs/reference/where-code-goes.md).
2. **Did it run at all?** Put `display("It runs")` on the first line and run again. If the window opens, go on with the next check. If it does not, go back to the first one. One exception: after `display("#displayOFF")`, CALYPSO ignores every `display` until `display("#displayON")`. See [`display`](/docs/reference/functions/display.md).
3. **Is the parameter set?** `foo` and `Foo` are two different names. If you read a name that has no value, CALYPSO warns that it is not defined, and you get `9999`. Look at the value with `display(foo)`. See [Parameters](/docs/reference/parameters.md).
4. **Are the quotes right?** A *String* needs them, and so does the name of a feature: `getActual("Bore1")`. The name of a parameter, a *Number*, `true` and `false` go without. `"true"` is a *String*, not a *Boolean*. See [Core syntax](/docs/reference/core-syntax.md).
5. **Does the condition use `==`?** `if foo = 1 then` runs neither branch, and CALYPSO warns about the condition. Write `if foo == 1 then`. See [Control flow](/docs/reference/control-flow.md#if).

**Observed in CALYPSO:** What a name without a value gives, and what a single `=` does in an `if` ([record](/docs/evidence/guides/script-did-nothing.md)).

[`pcm-lint`](/docs/lint.md) finds a single `=` in a condition before you run the script.
