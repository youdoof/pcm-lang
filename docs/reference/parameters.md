# Parameters

A parameter is a value with a name. You set it once and then use the name wherever you need the value. The manual also calls it a variable.

| You want to | Go to |
| --- | --- |
| Store a value, or change it | [Set a parameter](#set-a-parameter) |
| Use the value | [Read a parameter](#read-a-parameter) |
| Keep many values under one name | [Numbered parameters](#numbered-parameters) |
| Know whether a script can use a value from somewhere else | [Which parameters a script can see](#which-parameters-a-script-can-see) |
| Find out where a warning or a `9999` comes from | [What goes wrong](#what-goes-wrong) |

## Set a parameter

Write the name, one equals sign and the value.

```pcm
foo = 8
foo = foo + 2
display(foo)  // 10
```

**Documented:** (2021 manual, pp. 1-10–1-11 and 1-60)

- The first time you give a name a value, you also create the parameter. You don't have to announce it first.
- The value can be of any [kind](/docs/reference/core-syntax.md#kinds-of-values): a *Number*, a *String*, a *Boolean*, a *List*, a point or a vector.
- Capitals count. `foo` and `Foo` are two parameters. For the other rules, see [Names](/docs/reference/core-syntax.md#names).

**Observed in CALYPSO:** The right side can use the parameter you are setting. CALYPSO takes the old value, works out the new one and stores it. ([record](/docs/evidence/parameters.md#a-parameter-on-both-sides))

There is no short form for this:

<!-- docscheck-expect: 4: error [merged-operator] -->

```pcm
foo = 5

// Wrong
foo += 1

// Right
foo = foo + 1
```

**Observed in CALYPSO:** `foo += 1` warned `Invalid parameter name!`, and `foo` stayed 5. ([record](/docs/evidence/parameters.md#plus-and-equals-together))

If the name itself is in a *String*, use [`setParameterNamed`](/docs/reference/functions/setParameterNamed.md).

## Read a parameter

Write the name without quotes. `foo` is the value of the parameter, and `"foo"` is a *String* with three letters.

```pcm
foo = 8
display(foo * 2)  // 16
display("foo")  // foo
```

- **Documented:** If a parameter has no value when the plan runs, you get a warning (2021 manual, p. 1-11). To check first, use [`isParameterDefined`](/docs/reference/functions/isParameterDefined.md).
- **Documented:** To read a parameter whose name you put together in the script, use [`getParameterNamed`](/docs/reference/functions/getParameterNamed.md) (2021 manual, pp. 1-95–1-96).
- **Observed in CALYPSO:** Without a value, you get `9999` after the warning. ([record](/docs/evidence/parameters.md#a-parameter-without-a-value))

## Numbered parameters

Put a number in square brackets after the name, and one name can hold many values. The manual calls this an array, and the number is its **index**.

<!-- docscheck-expect: 4: advisory [external-parameter-read] -->

```pcm
for bar = 1 to 3
    foo[bar] = bar * 10
next bar
display(foo[2])  // 20
```

**Documented:** (2021 manual, pp. 1-60–1-61)

- The index is a whole number, or a parameter that holds one. So you can fill the values in a loop.
- Use the same brackets to read one value, as in `foo[2]`.

Less common cases:

- **Observed in CALYPSO:** Each number has to get its own value. With only `foo[2]` set, reading `foo[9]` warned and gave `9999`. ([record](/docs/evidence/parameters.md#a-number-that-was-never-set))
- **Observed in CALYPSO:** When you read, an index with decimals was rounded down in both cases tried: `foo[2.9]` gave the value of `foo[2]`, and `foo[-0.5]` gave that of `foo[-1]`. Use whole numbers. ([record](/docs/evidence/parameters.md#an-index-with-decimals))
- **Linter-only:** `pcm-lint` reports an index [in quotes](/docs/lint.md#string-literal-as-index-error) and one [with decimals](/docs/lint.md#fractional-literal-index-warning).
- **Not verified:** Whether an index with decimals is also rounded down when you set a value.
- **Not verified:** Whether setting `foo[1]` gives `foo` itself a value. Numbered parameters are not a [*List*](/docs/reference/functions/list.md), which is one value that holds several.

## Which parameters a script can see

The first question is whether something has set the parameter before your script reads it.

**Documented:** (2021 manual, pages as given) CALYPSO keeps the values of parameters in one place for the whole measurement plan (p. 1-10).

| Where the value comes from | What to know |
| --- | --- |
| The [Parameter window](/docs/reference/where-code-goes.md#parameter-window) of the plan | It is available in the whole plan (pp. 1-10 and 1-19). |
| Pre settings and post settings | They set temporary parameters (p. 1-20). The value is there only after those lines have run. [The order in a run](/docs/reference/where-code-goes.md#the-order-in-a-run) says when that is. |
| A file loaded with [`readPCMFile`](/docs/reference/functions/readPCMFile.md) | A value from the file replaces the one of the same name, for this run only. The next CNC run starts with the original value again (p. 1-74). |

- **Documented:** [`clearParameter()`](/docs/reference/functions/clearParameter.md) deletes all parameters except those from the Parameter window (2021 manual, p. 1-84).
- **Observed in CALYPSO:** A [function you define yourself](/docs/reference/functions/defineFunctionStart.md) shares its parameters with the script that calls it. It could read a value set before the call, and a value set inside it was still there afterwards. ([record](/docs/evidence/parameters.md#parameters-in-a-function-of-your-own))

If a script needs a value, set it in the pre settings of the plan. They run before the plan does (2021 manual, p. 1-8), and you know where the value came from.

**Not verified:**

- Whether any other script or formula in the plan can read, later in the same run, a value set in the pre or post settings of one feature.
- Whether a value that a script sets comes before one with the same name from the Parameter window, and whether it changes what stands in that window.
- Whether a value from a script is still there in the next run of the same plan if **Clear existing results** is off.

## What goes wrong

**Observed in CALYPSO:** The names are examples. You see your own. ([record](/docs/evidence/parameters.md#warnings-about-parameters))

| What you see | Cause and fix |
| --- | --- |
| `Parameter: foo is not defined.` The value is `9999`. | Nothing has set `foo` yet, or the line that should have set it failed. Look for an earlier warning, then compare the capitals in both places. |
| `Parameter: foo[9] is not defined.` The value is `9999`. | Nothing has set the number 9 of `foo`. |
| `Invalid parameter name!` with a name, an arrow and a value | The name on the left of `=` is not allowed, such as `5 foo`. The value was worked out but not stored. You see this each time the line runs. |
| `Parameter: foo is not defined.` in a script that has a line `foo =` | Nothing stands on the right of `=`, so `foo` has no value. Write a value there. |

**Linter-only:** With `--external-params`, `pcm-lint` lists [parameters that the script reads but may not have set](/docs/lint.md#the-external-parameter-advisory---external-params). It stops looking at the first call of nearly any function, so a parameter that is not in the list can still have no value. With `--extra-warnings`, it reports [two names that differ only in capitals](/docs/lint.md#case-twin-names-warning).
