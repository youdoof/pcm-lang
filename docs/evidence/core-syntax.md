# Evidence for Core syntax

These are the runs behind **Observed in CALYPSO** on the page [Core syntax](/docs/reference/core-syntax.md). An entry that an old record lacks says "not recorded".

## A `//` inside quotes

- **Claim:** `foo = "A//B"` stores an empty *String* and warns about a missing quotation mark.
- **Script:** excerpt from a longer test script: `v023 = "A//B"`, then `text(len(v023))` and `text(v023)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** The length was `0` and the text was empty. A warning said `Second exclamation mark missed at:  A`. An internal error came up just before that warning. The record does not say which line caused it.
- **Run by:** the maintainer

## Spaces that change nothing

- **Claim:** Empty lines, comment lines, indented blocks, spaces and tabs at the end of these lines, and one space on each side of `=` or of an operator between two values change no result.
- **Script:** excerpt from a longer test script, whose other lines wrote these values to a file. In the group with `v129`, spaces, a tab or both stand at the end of every line but `v130 = 8`:

  ```text
  v001 = 20
  v003 = 20
  v007 = 7
  v008=7
  v017 = v001 + 12
  v018 = v001+12
  v021 = v001 - 12
  v022 = v001-12
  v025 = v001 * 3
  v026 = v001*3
  v028 = v001 / 8
  v029 = v001/8
  v031 = v001 ** 2
  v032 = v001**2
  v034 = v001 < 30
  v035 = v001<30
  v037 = v001 > 30
  v038 = v001>30
  v040 = v001 <= 20
  v041 = v001<=20
  v043 = v001 >= 20
  v044 = v001>=20
  v046 = v001 == v003
  v047 = v001==v003
  v049 = v001 <> v003
  v050 = v001<>v003

  v129 = 7  
     	
  // comment  
  v130 = 7	
  if v130 == 7 then 	
  v130 = 8
  endif 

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
  v135 = 0
  for v134 = 1 to 3
      if v134 == 2 then
          v135 = v135 + 10
      else
          selectCase v134
              // about case 1
              case 1
                  v135 = v135 + 100
              caseElse
                  v135 = v135 + 1000
          endSelect
      endif
  next v134
  v136 = 0
  for v134 = 1 to 3
  	if v134 == 2 then
  		v136 = v136 + 10
  	else
  		selectCase v134
  			case 1
  				v136 = v136 + 100
  			caseElse
  				v136 = v136 + 1000
  		endSelect
  	endif
  next v134
  ```

- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-23
- **Result:** Both spellings of each expression gave the same value. The three nested blocks gave the same total. The lines with spaces or tabs at the end worked as usual.
- **Run by:** the maintainer

## Spaces that change the result

- **Claim:** A space or a tab in these places changes the result.
- **Script:** excerpt from a longer test script: `selectCase v001 + 1` with `case v001+1` and with `case v001 + 1`; `for v158=-1 to 1` and `for v158 = -1 to 1`; `(not false)` and `( not false)`; `v004 and true` with spaces, with a tab after `and`, and with a tab before `and`; `(1e-5)` and `( 1e-5 )`; `(.5)`, `( .5 )` and `(.5 )`. `v001` was 20 and `v004` was `true`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-23
- **Result:** `case v001+1` matched and `case v001 + 1` did not. The tight `for` line ran 3 times and the spaced one never. `(not false)` gave `true` and `( not false)` gave `9999`. The `and` with spaces gave `true`, and both with a tab gave `9999`. `(1e-5)` gave `0.000010000000000` and `( 1e-5 )` gave `-4`. `(.5)` gave `0.500000000000000`, and the two with a space gave `9999`. Three warnings name their line: `'case  v001 + 1' has been used incorrectly.`, and `Parameter: v004 and true is not defined.` twice, once with the tab after `and` and once with it before. Four more messages do not: `Parameter:  is not defined.`, with no name in it, came up three times, and an internal error once.
- **Run by:** the maintainer

## `pi`, and `TRUE` in capitals

- **Claim:** `pi` is the number π and `TRUE` is the *Boolean* `true`. After `PI = 4`, `PI` is 4 and `pi` is still π.
- **Script:** excerpt from a longer test script: `PI = 4`, `v017 = PI`, `v018 = pi`, `v019 = TRUE`, then `text(v017)`, `text(round(v018,5))` and `text(v019)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `4`, `3.141590000000000` and `true`, with no warning about these names.
- **Run by:** the maintainer

## Quotation marks inside a String

- **Claim:** Two quotation marks inside a *String* stand for one, and an apostrophe needs nothing.
- **Script:** excerpt from a longer test script: `("say ""hi""")` and `("it's fine")`, each joined to other *Strings* and written to a file
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `say "hi"` and `it's fine`.
- **Run by:** the maintainer

## Mistakes in a value

- **Claim:** Each of these lines stores what the result says. The first two bring up the warnings quoted.
- **Script:** excerpt from a longer test script: `v020 = 12,5`, `v021 = "Trial plate`, `v022 = "`, each read back with `text`. On 2026-12-08, `("unbalanced "x quote probe")`, joined to other *Strings* and written to a file
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded for the run of 2026-12-08; 7.2.20 (CALYPSO 2021) for the run of 2026-12-17
- **Date:** 2026-12-08, 2026-12-17
- **Result:** `v020 = 12,5` warned `The number 12,5 contains a comma instead of a decimal point`. Reading it warned `Parameter: v020 is not defined.` and gave `9999`. The warning `Second exclamation mark missed at:  Trial plate` came up twice, and `v021` held `Trial plat`. Then came `Second exclamation mark missed at:  [End of Line]` and an internal error, before the next line that names itself, `v023 = "A//B"`. That neither came from another line than `v022 = "` is a conclusion from their order. `v022` read `9999` without a warning that it is not defined. On 2026-12-08, `Second exclamation mark missed at:  [End of Line]` came up once in the part of the script with the *String* that has one quotation mark too many, which came out as `unbalanced "x quote probe`. The warning does not name the line. The script went on after each.
- **Run by:** the maintainer

## A String in a calculation

- **Claim:** `"5" + 1` gives `51`.
- **Script:** excerpt from a longer test script: `v010 = "5" + 1`, then `text(v010)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `51`. One internal error came up in this part of the script. The record does not say which line caused it.
- **Run by:** the maintainer

## One equals sign, and two

- **Claim:** `if v070 = 1 then` runs neither branch and warns. `v001 == 2` on a line of its own does not change `v001`.
- **Script:** excerpt from a longer test script: an `if` block with the line `if v070 = 1 then`, with `v070` set to 1; and `v001 = 1`, `v001 == 2`, then `text(v001)`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** Neither branch ran, and a warning said `Error in if condition: PCM condition  v070 = 1  does not supply a boolean value`. `v001` was still `1`, with no warning.
- **Run by:** the maintainer

## Comparing Strings

- **Claim:** `"5" == 5` is `false`, and `"a" < "B"` is `true`.
- **Script:** excerpt from a longer test script: `v013 = "5" == 5` and `v014 = "a" < "B"`, each read back with `text`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `false` and `true`. One internal error came up in this part of the script. The record does not say which line caused it.
- **Run by:** the maintainer

## `and` and `or` with Numbers

- **Claim:** `5 or 3` gives `7` and `true and 5` gives `5`.
- **Script:** excerpt from a longer test script: `v006 = 5 or 3` and `v007 = true and 5`, each read back with `text`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `7` and `5`. One internal error came up in this part of the script. The record does not say which line caused it.
- **Run by:** the maintainer

## Which operator goes first

- **Claim:** These expressions, written without parentheses, give the values in the result.
- **Script:** excerpt from a longer test script: `v002 = 2**3**2`, `v003 = true or false and false`, `v004 = -2**2`, `v008 = 1 == 1 or 2 == 3`, `v009 = 0 + 1 > 0`, `v037 = 1 > 0 + 1`, each read back with `text`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `64`, `false`, `-4`, `false`, `true` and `9999`. Internal errors came up during the script, and the record does not say which lines caused them. That the values fit one order of operators is a conclusion, not a result.
- **Run by:** the maintainer

## Mistakes with operators

- **Claim:** Each of these expressions gives the value in the result, not the one it seems to ask for.
- **Script:** excerpt from a longer test script: `v029 = 2 * -1`, `v023 = .5 + 1`, `v025 = 1e-5 + 1`, `v032 = true and not false`, `v033 = not 1 > 2`, `v035 = (1>0)and(2>0)`, `v039 = 1/0`, each read back with `text`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `19997`, `10000`, `-3`, `9999`, `9999`, `9999` and `9999`. Two messages name their line by what they say: the warning `Second bracket missed at:  (2>0`, and an internal error about a zero denominator, for `1/0`. The others do not. Three warnings `Parameter:  is not defined.`, with no name in it, and several more internal errors came up during the script, which held other mistakes too. The script went on after each.
- **Run by:** the maintainer

## Calls that work

- **Claim:** An argument can hold other calls and an operator, and a space before the parenthesis changes nothing.
- **Script:** excerpt from a longer test script: on 2026-12-08, `text(qm()==chr(34))`. On 2026-12-17, `v009 = sin(0)` and `v010 = sin (0)`, each read back with `text`
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded for the run of 2026-12-08; 7.2.20 (CALYPSO 2021) for the run of 2026-12-17
- **Date:** 2026-12-08, 2026-12-17
- **Result:** `true`; `0` and `0`.
- **Run by:** the maintainer

## Mistakes in a call

- **Claim:** Each of these lines leaves the parameter with the value in the result, or with none.
- **Script:** excerpt from a longer test script: `v024 = SIN(0)`, `v025 = nosuch(1)`, `v028 = sin()`, `v027 = 1+sin()`, `v037 = sin("zero")`, `v042 = 1 + (2`, `v013 = mod(7)`, `v014 = sin(0,90)`, each read back with `text`. Before all of these except `v042`, the script had set a parameter `sin = 5`. `sin(0)` still gave `0` after that
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** 7.2.20 (CALYPSO 2021)
- **Date:** 2026-12-17
- **Result:** `v024` and `v025` warned `Function: SIN not defined` and `Function: nosuch not defined`. Reading them warned that the parameter is not defined and gave `9999`. `v028`, `v027` and `v037` each gave `9999`. Two identical internal errors came up between the messages before `v027` and those after `v028`, and a different one near `v037`. `v042` warned `Second bracket missed at:  (2` and gave `9999`, and an internal error came up after that warning. `v013` and `v014` gave `0`. One internal error came up between the lines `v007 =` and `v020 = 12,5`, where these two stand. None of the internal errors names a line, so which line caused which is not recorded.
- **Run by:** the maintainer

## Numbers as Strings

- **Claim:** A *Number* turned into a *String* can end in `d`, have extra zeros or be a fraction.
- **Script:** excerpt from a longer test script: on 2026-12-08, `text(mod(22,8))`, `text(2.5)`, `text(round(35.335,2))`, `text(sqrt(225))` and `text(angle(1,30,0))`. On 2026-12-17, `v011 = 7/2`, then `text(v011)`; and `7/2` selected alone
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded for the run of 2026-12-08; 7.2.20 (CALYPSO 2021) for the run of 2026-12-17
- **Date:** 2026-12-08, 2026-12-17
- **Result:** `6`, `2.5d`, `35.34d`, `15.0d` and `(3 / 2)`; `3.500000000000000`; and `3.500000` shown by **Compute**.
- **Run by:** the maintainer
