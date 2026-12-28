# Install pcm-lint and pcm-fmt

`pcm-lint` checks PCM scripts for ZEISS CALYPSO 2021 and `pcm-fmt` formats them. Each is a single file. You need no installer, administrator rights, separate runtime or CALYPSO, only a folder you can write to.

Both run on Windows and Linux. You use them in a terminal: a window where you type a command and press Enter. This page shows how to open one.

For other programs, follow their own guides:

- **VS Code:** the [extension](../editors/vscode/README.md#install-from-a-vsix-file) includes both tools, so you need nothing from this page.
- **Notepad++:** the [install notes](../editors/notepadpp/INSTALL.txt) cover colours and completion.
- **Pygments:** the [lexer guide](../lexers/pygments/README.md#install) covers colours in Python tools.

## Download

Open the [releases page](https://github.com/youdoof/pcm-lang/releases/latest) and download the file for your system under "Assets". Take the linter, the formatter or both.

| System | Processor | Linter | Formatter |
| --- | --- | --- | --- |
| Windows | Intel or AMD | `pcm-lint-windows-amd64.zip` | `pcm-fmt-windows-amd64.zip` |
| Windows | ARM | `pcm-lint-windows-arm64.zip` | `pcm-fmt-windows-arm64.zip` |
| Linux | Intel or AMD | `pcm-lint-linux-amd64.tar.gz` | `pcm-fmt-linux-amd64.tar.gz` |
| Linux | ARM | `pcm-lint-linux-arm64.tar.gz` | `pcm-fmt-linux-arm64.tar.gz` |

Most PCs have an Intel or AMD processor. To find out:

- **Windows:** open Settings > System > About and read "System type". It says "x64-based processor" for Intel or AMD, and "ARM-based processor" for ARM.
- **Linux:** run `uname -m` in a terminal. It prints `x86_64` for Intel or AMD, and `aarch64` for ARM.

## Install on Windows

The steps show the linter for Intel or AMD. For the formatter, or for ARM, use the name of the file you downloaded.

1. In your Documents folder, make a new folder named `PCM tools`.
2. Right-click the downloaded `.zip`, choose "Extract All..." and extract it.
3. Move `pcm-lint.exe` from the extracted folder to `PCM tools`. If you use the formatter, do the same with `pcm-fmt.exe`.
4. Open `PCM tools` in File Explorer. Click the address bar at the top, type `powershell` and press Enter. A terminal opens that works in this folder.
5. Type this command and press Enter:

   ```powershell
   .\pcm-lint.exe --version
   ```

It prints the name and the release, such as `pcm-lint v1.5.0`. For the formatter, run `.\pcm-fmt.exe --version`.

**If Windows shows a SmartScreen warning:** the programs are not signed by a registered publisher, so Windows may warn on the first run. GitHub Actions builds them from the public source code of the release. If you trust the download, choose "More info", then "Run anyway". You can [check the download](#check-the-download) first.

### First run on Windows

Try the linter on a script with a mistake in it. In the same terminal, the first command writes a file named `first.txt` with one line, an `if` without its `endif`. The second checks it:

```powershell
Set-Content first.txt "if ready then"
.\pcm-lint.exe first.txt
```

The linter prints the file, the line number and the mistake:

```text
first.txt:1: error: Missing endif for this if block. [unclosed-block]
```

Now check a script of your own. Put its full path in quotes. You can give several files at once:

```powershell
.\pcm-lint.exe "C:\PCM jobs\setup.para" "C:\PCM jobs\probe.txt"
```

The linter only reads your scripts and never runs or changes them. If it prints nothing, no check found a problem. That does not prove that the script is correct.

The formatter can change your scripts, so start with `--check`. It lists the files that would change and leaves them as they are:

```powershell
.\pcm-fmt.exe --check "C:\PCM jobs\setup.para" "C:\PCM jobs\probe.txt"
```

To format the files, use `--write` instead. It replaces their old content, so keep a copy if you may want it back:

```powershell
.\pcm-fmt.exe --write "C:\PCM jobs\setup.para" "C:\PCM jobs\probe.txt"
```

## Install on Linux

The steps show the linter for Intel or AMD. For the formatter, or for ARM, use the name of the file you downloaded.

1. Open a terminal.
2. Make a folder for the tools and go to it:

   ```sh
   mkdir -p ~/pcm-tools
   cd ~/pcm-tools
   ```

3. Unpack the download there. This command expects it in your `Downloads` folder:

   ```sh
   tar -xzf ~/Downloads/pcm-lint-linux-amd64.tar.gz
   ```

4. Check that the program runs:

   ```sh
   ./pcm-lint --version
   ```

It prints the name and the release, such as `pcm-lint v1.5.0`. For the formatter, run `./pcm-fmt --version`.

### First run on Linux

Try the linter on a script with a mistake in it. The first command writes a file named `first.txt` with one line, an `if` without its `endif`. The `\r\n` ends the line the way [CALYPSO expects](lint.md#bare-line-feed-error). The second command checks the file:

```sh
printf 'if ready then\r\n' > first.txt
./pcm-lint first.txt
```

The linter prints the file, the line number and the mistake:

```text
first.txt:1: error: Missing endif for this if block. [unclosed-block]
```

Now check a script of your own. Put its path in quotes. You can give several files at once:

```sh
./pcm-lint "/home/me/PCM jobs/setup.para" "/home/me/PCM jobs/probe.txt"
```

The linter only reads your scripts and never runs or changes them. If it prints nothing, no check found a problem. That does not prove that the script is correct.

The formatter can change your scripts, so start with `--check`. It lists the files that would change and leaves them as they are:

```sh
./pcm-fmt --check "/home/me/PCM jobs/setup.para" "/home/me/PCM jobs/probe.txt"
```

To format the files, use `--write` instead. It replaces their old content, so keep a copy if you may want it back:

```sh
./pcm-fmt --write "/home/me/PCM jobs/setup.para" "/home/me/PCM jobs/probe.txt"
```

## Check the download

This step is optional. It shows whether your file is the one on the releases page. Download `SHA256SUMS.txt` from the same release. It lists a checksum for each file: a long number that changes when the file does.

**Windows:** open the folder with the downloads in File Explorer, type `powershell` in its address bar and press Enter. Then run:

```powershell
Get-FileHash pcm-lint-windows-amd64.zip
```

Open `SHA256SUMS.txt` and compare the "Hash" with the number beside the same file name. Capital and small letters do not matter.

**Linux:** in the folder with the downloads, run:

```sh
sha256sum --check --ignore-missing SHA256SUMS.txt
```

It prints the file name and `OK` for each download that matches.

## Update or remove

To update, download the newer release and replace the old program with the new one. To remove a tool, delete its file. Neither tool changes any system settings.

## Next

- The [linter guide](lint.md) explains each finding, the options and the exit statuses.
- The [formatter guide](fmt.md) shows the style, the options and what the formatter never changes.
