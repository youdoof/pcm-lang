# Changelog

What changed in the extension, newest version first. The extension shares its version number with `pcm-lint`, `pcm-fmt` and the other downloads, so a version can have no change here. The [release page](https://github.com/youdoof/pcm-lang/releases) describes what changed in the others.

## 1.6.0 - 2027-01-01

- The list of suggestions shows a warning for a risky function, and what a function returns.
- Call hints show the type of the argument you are typing and what it means. They show the warning of a risky function too.
- Some functions that ZEISS's manual doesn't document have a call hint, which starts with "Not in the manual."
- All 118 functions that CALYPSO 2021 recognizes and the manual doesn't document carry the mark that themes use for deprecated names. It was 65 of them before.
- After a dot, the list also has attributes that are missing from the manual but known from use.
- The suggestions no longer offer `getActualCurvePoint`, which the manual doesn't document.
- The descriptions of the functions are rewritten.

## 1.5.0 - 2026-12-27

- **Format Document** formats a PCM script with `pcm-fmt`, which is included. Formatting on save is off until you turn it on.
- The setting `pcm.format.path` names another `pcm-fmt` to run.

## 1.4.0 - 2026-12-27

- First version: highlighting, completion, call hints, snippets, and error checking with `pcm-lint`, which is included.
- PCM files open in the encoding they were saved in, and a warning appears if letters were lost.
