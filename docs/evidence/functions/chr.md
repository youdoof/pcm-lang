# chr: evidence

## 65 and 111

- **Claim:** `chr(65)` gives `A` and `chr(111)` gives `o`.
- **Script:** `chr(65)` and `chr(111)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-08
- **Result:** `A` and `o`
- **Run by:** the maintainer

## Codes from 1 to 4096

- **Claim:** For each code from 1 to 4096, `chr` gives the character with that number in Unicode. So 34, 176, 177, 181, 216 and 256 give `"`, `°`, `±`, `µ`, `Ø` and `Ā`, and 128 to 159 give control characters. `addToFile` writes `!` for 128 to 159 and for 256 to 4096; `addToFileUtf8` writes the characters.
- **Script:** each character was added to two files as one line:

  ```pcm
  for char = 1 to 4096
      addToFile(getRESULTS() + "\chr-out.txt", chr(char))
      addToFileUtf8(getRESULTS() + "\chr-out-utf8.txt", chr(char))
  next char
  ```
- **Run with:** not recorded
- **Build:** CALYPSO 2021; build number not recorded
- **Date:** 2026-12-17
- **Result:** line by line, the UTF-8 file held the Unicode characters 1 to 4096 in order. Code 13 stood in the file as a line end of two characters, 13 and 10. In the other file, 128 to 159 and 256 to 4096 each stood as `!`.
- **Run by:** the maintainer

## 9 is a tab

- **Claim:** A String that holds one tab is equal to `chr(9)`.
- **Script:** a parameter was set to a String with one tab in it, and then compared with `chr(9)`, as an excerpt from a longer test script
- **Run with:** **Compute**, on an idle scratch plan
- **Build:** CALYPSO 2021, build 7.2.20
- **Date:** 2026-12-23
- **Result:** `true`
- **Run by:** the maintainer
