# addToFileUtf8: evidence

## Codes from 1 to 4096

- **Claim:** Each call adds one line to the file. The characters with the codes from 1 to 4096 all go into the file in UTF-8, where `addToFile` writes `!` for most of those above 255.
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
- **Result:** line by line, the file of `addToFileUtf8` held the Unicode characters 1 to 4096 in order. Code 13 stood in it as a line end of two characters, 13 and 10. In the file of `addToFile`, 256 to 4096 stood as `!`, except ten of them: 338, 339, 352, 353, 376, 381, 382, 402, 710 and 732.
- **Run by:** the maintainer
