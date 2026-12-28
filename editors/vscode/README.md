# PCM for CALYPSO (unofficial)

Write PCM (Parameter Coded Measurement) scripts for ZEISS CALYPSO in Visual Studio Code.

Checked against CALYPSO 2021. Other versions may differ.

This is an independent project. It is not made, endorsed or supported by ZEISS. ZEISS and CALYPSO are trademarks of their respective owners.

## What it does

- **Highlighting** in the colours of your own theme. CALYPSO's internal functions carry the mark that themes use for deprecated names.
- **Completion** of keywords, the built-in functions that ZEISS's manual documents or that ran in a test on CALYPSO 2021, and the parameter names already used in the file. After a dot, as in `getActual("Circle1").`, it lists attributes.
- **Call hints** inside the brackets of a function call: the call form, the current argument in bold, and a short description. A function with several call forms lets you switch with the up and down arrow keys.
- **Snippets** for the PCM blocks: `if`, `ifelse`, `for`, `forstep`, `repeat`, `selectCase` and `function`. Type the word, choose the snippet from the list, and press Tab to move between the parts to fill in.
- **Error checking** as you type. The extension includes [`pcm-lint`](../../docs/lint.md), underlines what it finds and lists it in the Problems panel. Each finding links to its explanation. No finding means that no check fired, not that the script is correct.
- **A warning about lost letters** when a file opens with `�` in place of letters such as `ä`, `°` or `µ`.

The extension does not run your scripts or send them anywhere. Everything also works in Restricted Mode, in a folder you have not trusted.

## Which files count as PCM

Files that end in `.para`, and files whose names end in `_pcm.txt`. Every other `.txt` file stays plain text until you pick PCM for it:

- **For now:** click "Plain Text" at the right of the status bar and choose "PCM". If `�` then shows in the text, do not save. Run "Change File Encoding" from the Command Palette, then "Reopen with Encoding" and "Western (Windows 1252)".
- **For good:** add a pattern to your `settings.json`. This one makes every `.txt` file in a folder named `PCM jobs` a PCM file, and lets the extension pick its encoding too:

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

Or run `code --install-extension pcm-lang-X.Y.Z.vsix` in a terminal. To update, install the newer file the same way.

Error checking works on Windows and Linux, each on Intel or AMD 64-bit processors and on ARM ones. On other systems, set `pcm.lint.path` to a `pcm-lint` you built yourself; everything else works without it.

## Settings

Search for `pcm.lint` or `pcm.format` in the Settings editor.

| Setting | Default | What it does |
| --- | --- | --- |
| `pcm.lint.run` | `onType` | When scripts are checked. `onType`: when a script opens and shortly after each edit. `onSave`: when it opens and when you save it; until then, the old findings stay. `off`: never. |
| `pcm.lint.externalParams` | `false` | Also reports parameters that a script reads but never assigns. Their values may come from the measurement plan. This is [`--external-params`](../../docs/lint.md). |
| `pcm.lint.extraWarnings` | `false` | Also runs the extra checks, which may fire on correct scripts. This is [`--extra-warnings`](../../docs/lint.md). |
| `pcm.lint.path` | empty | Full path of another `pcm-lint` to run, v1.1.0 or later. Empty runs the included one. A project folder cannot set it. |
| `pcm.format.path` | empty | Full path of another `pcm-fmt` to run for "Format Document". Empty runs the included one. A project folder cannot set it. |

## Changed editor defaults

The extension changes these VS Code defaults for PCM files only:

| Setting | Value | Why |
| --- | --- | --- |
| `files.autoGuessEncoding` | `true` | Opens a file in the encoding it was saved in, so that letters such as `ä`, `°` and `µ` survive a save. |
| `files.candidateGuessEncodings` | `["utf8", "windows1252"]` | The two encodings to choose from. |
| `files.eol` | `"\r\n"` | New files get CR LF line ends, because CALYPSO does not end a line at a [bare line feed](../../docs/lint.md#bare-line-feed-error). Existing files keep theirs. |
| `editor.tabSize` | `4` | One indent is four columns. |
| `editor.insertSpaces` | `true` | The Tab key inserts spaces. |
| `editor.detectIndentation` | `false` | Keeps those two the same in every file, whatever indentation it already has. |
| `editor.acceptSuggestionOnEnter` | `"smart"` | Enter starts a new line when the chosen suggestion would change nothing. Tab always accepts. |

These win over your general settings. To choose another value for PCM files, put it under `[pcm]` in your `settings.json`:

```json
"[pcm]": {
  "editor.tabSize": 2
}
```

## When something is wrong

- **"… has letters that could not be read":** do not save yet. Run "Change File Encoding" from the Command Palette, then "Reopen with Encoding" and "Western (Windows 1252)". VS Code guesses the encoding from the start of a file, so a long file whose first special letter comes late can open wrongly. If `�` was already saved into the file, reopening cannot bring the letter back.
- **"… was not checked":** `pcm-lint` could not run, and the message says why. A warning stays in the status bar while such a file is open. Click it for the "PCM" log. Highlighting, completion and snippets keep working.

## More

- [What each check means](../../docs/lint.md)
- [PCM Language Reference](../../docs/reference/README.md)
- [Report a problem](https://github.com/youdoof/pcm-lang/issues)
