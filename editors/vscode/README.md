# PCM for CALYPSO (unofficial)

Write PCM (Parameter Coded Measurement) scripts for ZEISS CALYPSO in Visual Studio Code.

Checked against CALYPSO 2021. Other versions may differ.

This is an independent project. It is not made, endorsed or supported by ZEISS. ZEISS and CALYPSO are trademarks of their respective owners.

## What it does

- **Highlighting** in the colors of your own theme. CALYPSO's undocumented functions carry the mark that themes use for deprecated names.
- **Completion** of keywords, the built-in functions that ZEISS's manual documents, and the parameter names already used in the file. Beside a function you see what it does, a warning if it is risky, and what it returns. Functions that the manual doesn't document are never suggested.
- **Attributes** after a dot, as in `getActual("Circle1").`. The list also has attributes that are missing from the manual but known from use. Their description starts with "Not in the manual."
- **Call hints** inside the brackets of a function call: the call form, a short description, a warning if the function is risky, and the current argument in bold with its type and what it means. A function with several call forms lets you switch with the up and down arrow keys. Some undocumented functions have a hint too, which starts with "Not in the manual."
- **Snippets** for the PCM blocks: `if`, `ifelse`, `for`, `forstep`, `repeat`, `selectCase` and `function`. Type the word, choose the snippet from the list, and press Tab to move between the parts to fill in.
- **Error checking** as you type. The extension includes [`pcm-lint`](../../docs/lint.md), underlines what it finds and lists it in the Problems panel. Each finding links to its explanation. No finding means that no check fired, not that the script is correct.
- **Formatting** of the indentation and the spaces in a script, with "Format Document" or each time you save. The extension includes [`pcm-fmt`](../../docs/fmt.md) for it. See [Formatting](#formatting).
- **A warning about lost letters** when a file opens with `�` in place of letters such as `ä`, `°` or `µ`.

The extension doesn't run your scripts or send them anywhere. Everything also works in Restricted Mode, in a folder you haven't trusted.

## Which files count as PCM

Files that end in `.para`, and files whose names end in `_pcm.txt`. Every other `.txt` file stays plain text until you pick PCM for it:

- **For now:** click "Plain Text" at the right of the status bar and choose "PCM". If `�` then shows in the text, don't save. Run "Change File Encoding" from the Command Palette, then "Reopen with Encoding" and "Western (Windows 1252)".
- **Every time:** add a pattern to your `settings.json`. This one makes every `.txt` file in a folder named `PCM jobs` a PCM file, and lets the extension pick its encoding too:

  ```json
  "files.associations": {
    "**/PCM jobs/*.txt": "pcm"
  }
  ```

## Install from a .vsix file

You need Visual Studio Code 1.100 or later. Download `pcm-lang-X.Y.Z.vsix` from the [releases page](https://github.com/youdoof/pcm-lang/releases/latest); `X.Y.Z` is the version of the release.

1. Open the Extensions view (Ctrl+Shift+X).
2. Open its "..." menu and choose "Install from VSIX...".
3. Choose the downloaded file.

Or run `code --install-extension pcm-lang-X.Y.Z.vsix` in a terminal. To update, install the newer file the same way, then close VS Code and open it again. The "Restart Extensions" button that VS Code offers isn't enough: settings that are new in a version can stay missing until then.

Error checking and formatting work on Windows and Linux, each on Intel or AMD 64-bit processors and on ARM ones. On other systems, set `pcm.lint.path` to a `pcm-lint` and `pcm.format.path` to a `pcm-fmt` that you built yourself; everything else works without them.

## Formatting

Run "Format Document" from the Command Palette or the editor's right-click menu, or press Shift+Alt+F (Ctrl+Shift+I on Linux). `pcm-fmt` then changes the whitespace of the script and nothing else, and one undo takes it all back. The [formatter guide](../../docs/fmt.md) shows the style, and the places it leaves alone.

**On save:** to format PCM files each time you save them, add this to your `settings.json`. Other languages keep their own setting.

```json
"[pcm]": {
  "editor.formatOnSave": true
}
```

This is off by default, so that saving an old script doesn't rewrite it without asking. Some of the formatting rules are also not verified on CALYPSO yet; the [formatter guide](../../docs/fmt.md) says which.

**Indent:** each block is indented by the editor's tab size, four spaces unless you [change it for PCM files](#changed-editor-defaults).

**Whole documents only:** "Format Selection" doesn't work for PCM files. With `editor.formatOnSaveMode` set to `modifications`, a save doesn't format them.

**Notes:** `pcm-fmt` can leave a line or the indentation of a file as it is, for example when an `endif` is missing. It then writes a [note](../../docs/fmt.md#notes) with the reason to the "PCM" log. To read it, open the Output panel (View > Output) and choose "PCM" in its list.

## Settings

Search for `pcm.lint` or `pcm.format` in the Settings editor.

| Setting | Default | What it does |
| --- | --- | --- |
| `pcm.lint.run` | `onType` | When scripts are checked. `onType`: when a script opens and shortly after each edit. `onSave`: when it opens and when you save it; until then, the old findings stay. `off`: never. |
| `pcm.lint.externalParams` | `false` | Also reports parameters that a script reads but never assigns. Their values may come from the measurement plan. This is [`--external-params`](../../docs/lint.md). |
| `pcm.lint.extraWarnings` | `false` | Also runs the extra checks, which may fire on correct scripts. This is [`--extra-warnings`](../../docs/lint.md). |
| `pcm.lint.path` | empty | Full path of another `pcm-lint` to run, v1.1.0 or later. Empty runs the included one. A project folder can't set it. |
| `pcm.format.path` | empty | Full path of another `pcm-fmt` to run, v1.1.0 or later. Empty runs the included one. A project folder can't set it. |

## Changed editor defaults

The extension changes these VS Code defaults for PCM files only:

| Setting | Value | Why |
| --- | --- | --- |
| `files.autoGuessEncoding` | `true` | Opens a file in the encoding it was saved in, so that letters such as `ä`, `°` and `µ` survive a save. |
| `files.candidateGuessEncodings` | `["utf8", "windows1252"]` | The two encodings to choose from. |
| `files.eol` | `"\r\n"` | New files get CR LF line ends, because CALYPSO doesn't end a line at a [bare line feed](../../docs/lint.md#bare-line-feed-error). Existing files keep theirs. |
| `editor.tabSize` | `4` | One indent is four columns. |
| `editor.insertSpaces` | `true` | The Tab key inserts spaces. |
| `editor.detectIndentation` | `false` | Keeps those two the same in every file, whatever indentation it already has. |
| `editor.acceptSuggestionOnEnter` | `"smart"` | Enter starts a new line when the chosen suggestion would change nothing. Tab always accepts. |

For PCM files, these replace your general settings. To choose another value for PCM files, put it under `[pcm]` in your `settings.json`:

```json
"[pcm]": {
  "editor.tabSize": 2
}
```

## When something is wrong

- **"… has letters that could not be read":** don't save yet. Run "Change File Encoding" from the Command Palette, then "Reopen with Encoding" and "Western (Windows 1252)". VS Code guesses the encoding from the start of a file, so a long file whose first special letter comes late can open wrongly. If `�` was already saved into the file, reopening can't bring the letter back.
- **"… was not checked":** `pcm-lint` couldn't run, and the message says why. A warning stays in the status bar while such a file is open. Click it for the "PCM" log. Highlighting, completion and snippets keep working.
- **"… was not formatted":** `pcm-fmt` couldn't run or gave no usable result, and the message says why. The script stays as it was, and a save still goes ahead. "Show log" opens the "PCM" log with the details, and "Open settings" leads to `pcm.format.path`: if you set it, check the path or empty it to run the included `pcm-fmt` again. When formatting on save keeps failing, the message normally comes only once until you restart VS Code; "Format Document" shows it every time. If the message says that the fault is in `pcm-fmt`, please [report it](https://github.com/youdoof/pcm-lang/issues).

## More

- [What each check means](../../docs/lint.md)
- [What the formatter changes](../../docs/fmt.md)
- [PCM Language Reference](../../docs/reference/README.md)
- [Report a problem](https://github.com/youdoof/pcm-lang/issues)
