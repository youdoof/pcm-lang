# Formatter guide: evidence

These are the runs behind **Observed in CALYPSO** on the [formatter guide](/docs/fmt.md).

Every script here is an excerpt from a longer test script. Its results were written to a file with `text`. The arrow `→` stands for a tab. Decimals are shown without the zeros at their end, except `-5.0`, which is the exact text.

## Spacing around `=` and operators

- **Claim:** These spacings change no result: around the assignment `=`, with a name or an indexed name as its target, and around `+`, `-`, `*`, `/`, `**`, `<`, `>`, `<=`, `>=`, `==` and `<>` between two operands.
- **Script:**

  ```pcm
  v007 = 7
  v008=7
  v009   =   7
  v010→=→7
  v011 = -12
  v012=-12
  v013 =-12
  v014 = 1e-5
  v015=1e-5
  v016[1] = 7
  v016[2]=7
  v016[3]   = 7

  v001 = 20
  v003 = 20
  v017 = v001 + 12
  v018 = v001+12
  v019 = v001   +   12
  v020 = v001→+→12
  v021 = v001 - 12
  v022 = v001-12
  v023 = v001 -12
  v024 = v001- 12
  v025 = v001 * 3
  v026 = v001*3
  v027 = v001→*→3
  v028 = v001 / 8
  v029 = v001/8
  v030 = v001  /  8
  v031 = v001 ** 2
  v032 = v001**2
  v033 = v001  **  2
  v034 = v001 < 30
  v035 = v001<30
  v036 = v001  <  30
  v037 = v001 > 30
  v038 = v001>30
  v039 = v001  >  30
  v040 = v001 <= 20
  v041 = v001<=20
  v042 = v001  <=  20
  v043 = v001 >= 20
  v044 = v001>=20
  v045 = v001  >=  20
  v046 = v001 == v003
  v047 = v001==v003
  v048 = v001  ==  v003
  v049 = v001 <> v003
  v050 = v001<>v003
  v051 = v001  <>  v003
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** All spellings of a line gave the same value: `7`, `-12`, `0.00001` and `7` for the assignments, then `32`, `8`, `60`, `2.5`, `400`, `true`, `false`, `true`, `true`, `true` and `false` for the operators, in the order above.
- **Run by:** the maintainer

## Several spaces around `and` and `or`

- **Claim:** Several spaces around `and` or `or` give the same result as one.
- **Script:**

  ```pcm
  v004 = true
  v005 = false
  v063 = v004 and v005
  v064 = v004   and   v005
  v065 = v005 or v004
  v066 = v005   or   v004
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `false` twice, then `true` twice.
- **Run by:** the maintainer

## A space before the bracket of `sin`

- **Claim:** A space between `sin` and its `(` does not change the result.
- **Script:** `v009 = sin(0)` and `v010 = sin (0)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** Both gave `0`.
- **Run by:** the maintainer

## Spaces and tabs around commas and brackets

- **Claim:** These spacings change no result: spaces before and after a comma, spaces before the `(` of a call, spaces just inside the brackets of a group, a call or an index, and tabs just inside the brackets of a group, a call or an index that is read.
- **Script:**

  ```pcm
  v069 = max(3, 9)
  v070 = max(3,9)
  v071 = max(3 , 9)
  v072 = max(3   ,   9)

  v086 = (v001 + 1) * 2
  v087 = ( v001 + 1 ) * 2
  v088 = (→v001 + 1→) * 2

  v089 = max(3, 9)
  v090 = max( 3, 9 )
  v091 = max(→3, 9→)

  v094 = v016[1]
  v095 = v016[ 1 ]
  v096 = v016[→1→]

  v101 = max(3, 9)
  v102 = max (3, 9)
  v103 = max   (3, 9)

  v106[1] = 5
  v106[ 2 ] = 5
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** Each group gave one value for all its lines: `9`, `42`, `9`, `7`, `9` and `5`. Before this, `v001` was 20 and `v016[1]` was 7.
- **Run by:** the maintainer

## A `for` header, spaced and tight

- **Claim:** A `for` header runs with or without spaces around `=`.
- **Script:**

  ```pcm
  SS = 0
  for gg = 1 to 3
  SS = SS + gg
  next gg

  T1 = 0
  for tt=1 to 3
  T1 = T1 + tt
  next tt
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** Both totals were `6`, so each loop ran three passes.
- **Run by:** the maintainer

## Glued `to`, `step` and `then`

- **Claim:** A `to` or `step` glued to a whole number or a round bracket, or to a minus sign after it, reads like the spaced form. So does a `then` glued to a whole number or a round bracket.
- **Script:**

  ```pcm
  for v127 = 1 to 5 step 2
  for v127=1to5step2
  for v118 = (1)to(5)step(2)
  for v138 = 1 to -1 step -1
  for v138 = 1 to-1 step -1
  for v138 = 1 to-1 step-1

  if v001 == 20 then
  if v001==20then
  if (v001 == 20)then
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** Every `for` ran three passes. With `v001` at 20, every `if` ran its body. The lines that count, and the closing lines, are left out here.
- **Run by:** the maintainer

## Wide gaps in block headers

- **Claim:** Several spaces after `if`, `for`, `until`, `selectCase` and `next`, before `then`, and around `to` and `step`, change nothing. Neither does a tab after `until` or `selectCase`.
- **Script:**

  ```pcm
  if   v001==20   then
  selectCase   v001+1
  until   v115>=3
  until→v142 >= 3
  selectCase→v001 + 1
  for   v118=1   to   5   step   2
  next   v118
  for v122=1   to   -1   step   -1
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** Each block ran like the same block with single spaces. The other lines of the blocks are left out here.
- **Run by:** the maintainer

## Indented blocks

- **Claim:** Indenting nested `for`, `if`, `else` and `selectCase` blocks, with spaces or with tabs, changes no result.
- **Script:**

  ```pcm
  v133 = 0
  for v134 = 1 to 3
  if v134 == 2 then
  v133 = v133 + 10
  else
  selectCase v134
  case 1
  v133 = v133 + 100
  caseElse
  v133 = v133 + 1000
  endSelect
  endif
  next v134
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `1110`. The same blocks indented by four spaces for each level gave `1110`, and so did the same blocks indented by one tab for each level.
- **Run by:** the maintainer

## An indented jump label

- **Claim:** A `goto` reaches a jump label indented by four spaces, and three spaces after the `goto` do not stop the jump.
- **Script:**

  ```pcm
  v145 = 0
  if 1 == 1 then
      goto   v146
      v145 = 50
      v146:
      v145 = v145 + 1
  endif
  v146:
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `v145` was `1`, so the jump went to the label inside the `if`.
- **Run by:** the maintainer

## An indented function body

- **Claim:** A function whose body is indented by four spaces returns the same value as one with a flat body.
- **Script:**

  ```pcm
  defineFunctionStart("FnA")
  v147 = 5
  v147 = v147 * 2
  defineFunctionEnd(v147)
  defineFunctionStart("FnB")
      v148 = 5
      v148 = v148 * 2
  defineFunctionEnd(v148)
  v149 = executeFunctionNamed("FnA")
  v150 = executeFunctionNamed("FnB")
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** Both returned `10`. Two warnings came up, one for each function: `Parameter: v147 is not defined.` and `Parameter: v148 is not defined.` Their cause was not looked into.
- **Run by:** the maintainer

## A name that starts with `next` closes a loop

- **Claim:** The line `nextstep=0` closes a loop.
- **Script:**

  ```pcm
  v062 = 0
  for v063 = 1 to 2
  v062 = v062 + 1
  nextstep=0
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v062` was `2`, so both passes ran. Reading `v063` after the loop gave the warning `Parameter: v063 is not defined.` once, and the value `9999`.
- **Run by:** the maintainer

## Spaces and tabs at the end of a line

- **Claim:** Spaces and tabs at the end of an assignment, an `if` line, an `endif` line, a comment line and a blank line change nothing.
- **Script:**

  ```pcm
  v129 = 7  
     →
  // comment  
  v130 = 7→
  if v130 == 7 then →
  v130 = 8
  endif 
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `v129` was `7` and `v130` was `8`, so the `if` ran its body.
- **Run by:** the maintainer

## A comment glued to a number

- **Claim:** A comment straight after a number reads like one after a space.
- **Script:** `v131 = 7 // note` and `v132 = 7// note`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** Both stored `7`.
- **Run by:** the maintainer

## A blank before `not`

- **Claim:** A blank between `(` and `not` changes the result.
- **Script:** `v160 = (not false)` and `v161 = ( not false)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `true` and `9999`. Any message for the second line is not recorded: see [the messages without a line](#messages-without-a-line).
- **Run by:** the maintainer

## A sign after `*`

- **Claim:** A `*` directly before a minus sign does not multiply by the negative number, with or without spaces.
- **Script:** `v031 = 2*-1` and `v029 = 2 * -1`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `2*-1` stored a description of an object, not a number. `2 * -1` stored `19997`. Neither stored `-2`. Warnings `Parameter:  is not defined.`, with no name in them, came up during the script. They name no line, so whether these lines caused any of them is not known.
- **Run by:** the maintainer

## `and` glued on its left

- **Claim:** An `and` glued to the closing bracket on its left does not work.
- **Script:** `v035 = (1>0)and(2>0)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The warning `Second bracket missed at:  (2>0` and the value `9999`. Several internal errors came up during the script, which held other mistakes too. None names a line, so whether this one caused any of them is not known.
- **Run by:** the maintainer

## A tab beside `and`, and `and` glued on its right

- **Claim:** A tab on either side of `and` changes the result. An `and` glued only to a bracket on its right gives the same as the spaced form.
- **Script:**

  ```pcm
  v004 = true
  v005 = false
  v162 = v004 and true
  v163 = v004 and→true
  v165 = v004→and true
  v067 = v004 and (v005)
  v068 = v004 and(v005)
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `true` with spaces and `9999` with a tab on either side. Each line with a tab drew a warning: `Parameter: v004 and→true is not defined.` and `Parameter: v004→and true is not defined.`, with a wide gap where the tab stands here. The last two lines both gave `false`.
- **Run by:** the maintainer

## Exponents inside an expression

- **Claim:** `1e-5` works alone but gives a wrong value in `1e-5 + 1`.
- **Script:** `v026 = 1e-5` and `v025 = 1e-5 + 1`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `0.00001` and `-3`.
- **Run by:** the maintainer

## Blanks around the sign of a `d` exponent

- **Claim:** Blanks around the sign of a `d` exponent change the value.
- **Script:** `v153 = 1d-5` and `v154 = 1d - 5`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `0.00001` and `-4`. Any message for the second line is not recorded: see [the messages without a line](#messages-without-a-line).
- **Run by:** the maintainer

## Padding around a number in brackets

- **Claim:** In a group, the padding around some numbers changes the value. In the two calls tried, it does not.
- **Script:**

  ```pcm
  v151 = (1e-5)
  v152 = ( 1e-5 )
  v172 = (.5)
  v173 = ( .5 )
  v174 = (.5 )
  v155 = text((-5))
  v156 = text((-5 ))

  v080 = min(1e-5,2)
  v081 = min( 1e-5 ,2)
  v092 = max(-9, -3)
  v093 = max( -9, -3 )
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `(1e-5)` gave `0.00001` and `( 1e-5 )` gave `-4`. `(.5)` gave `0.5`, and `( .5 )` and `(.5 )` gave `9999`. `text((-5))` gave `-5` and `text((-5 ))` gave `-5.0`. Both `min` lines gave `0.00001`, and both `max` lines gave `-3`. Which of the padded groups drew a message is not recorded: see [the messages without a line](#messages-without-a-line).
- **Run by:** the maintainer

## Spaces around `=` in a `for` header

- **Claim:** Spaces around the `=` change the loop when the start value begins with a minus sign or a decimal point.
- **Script:** `for v158=-1 to 1`, `for v158 = -1 to 1`, `for v176=.5 to 2` and `for v176 = .5 to 2`, each around a line that counts the passes
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** Three passes, none, two passes and none. Which of the headers drew a message is not recorded: see [the messages without a line](#messages-without-a-line).
- **Run by:** the maintainer

## Spacing in a `case` value

- **Claim:** Spaces around the `+` or `-` in a `case` value can change whether it matches.
- **Script:**

  ```pcm
  v001 = 20
  v170 = 0
  selectCase v001 + 1
  case v001+1
  v170 = 1
  endSelect
  v171 = 0
  selectCase v001 + 1
  case v001 + 1
  v171 = 1
  endSelect
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `v170` was `1` and `v171` was `0`: `case v001+1` matched and `case v001 + 1` did not. The same blocks with `v001 - 12` gave the same. Each spaced form drew a warning, such as `'case  v001 + 1' has been used incorrectly.`, with two spaces after `case`.
- **Run by:** the maintainer

## A command that starts with a digit

- **Claim:** Removing the blank from a command that starts with a digit can stop it from running.
- **Script:** `5KM=addToFile(outFile,"T2-01-53|ran")` and `5 KM=addToFile(outFile,"T2-01-54|ran")`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** The first wrote nothing. The second wrote its line to the file and gave the warning `Invalid parameter name!`, with `5 KM  ->  0` on its second line.
- **Run by:** the maintainer

## A tab after `if`

- **Claim:** An `if` with a tab straight after it does not test its condition.
- **Script:**

  ```pcm
  v178 = 0
  if→1 == 2 then
  v178 = 1
  endif
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `v178` was `1`, so the body ran. Two warnings came up: `Parameter: if→1 is not defined.`, with a wide gap where the tab stands here, and `Parameter: endif is not defined.`
- **Run by:** the maintainer

## An unclosed quote

- **Claim:** An unclosed quote loses the last character of the text.
- **Script:** `v021 = "Trial plate`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** Stored `Trial plat`. The warning `Second exclamation mark missed at:  Trial plate` came up twice.
- **Run by:** the maintainer

## A bare line feed

- **Claim:** A line feed with no carriage return before it does not end a line.
- **Script:** `v058 = 1`, a line feed with no carriage return before it, and `v059 = 2`, in a file of their own. Both names were `0` before.
- **Run with:** `runPCMFile`, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-17
- **Result:** `v058` held a description of an object, not a number, and `v059` was still `0`. The two ran as one statement. The same kind of file with a carriage return and a line feed between its two lines stored `1` and `2`. No message came up.
- **Run by:** the maintainer

## Messages without a line

- **Claim:** Three messages of this run came up without a record of the line that drew them.
- **Script:** `v152 = ( 1e-5 )`, `v154 = 1d - 5`, `v156 = text((-5 ))`, the loop `for v158 = -1 to 1` and `v161 = ( not false)`; later `v173 = ( .5 )`, `v174 = (.5 )` and the loop `for v176 = .5 to 2`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** The warning `Parameter:  is not defined.`, with no name in it, and the error `Internal error: "Subscript out of bounds: 3"` came from one or two of the first five. A second warning `Parameter:  is not defined.` came from one of the last three. The order of the messages allows no closer match.
- **Run by:** the maintainer
