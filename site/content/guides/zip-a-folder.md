---
description: Make a few files, copy them to a folder with today's date, zip the folder and delete the originals.
weight: 100
full_example: true
draft: true
---

# Zip files in a folder with today's date

<!--
Maintainers: "draft: true" above keeps this page off the site until the whole
script has run in CALYPSO. Before you delete that line, write the run's record in
docs/evidence/guides/zip-a-folder.md and settle the "Not verified" points below.
-->

Use this script as a starting point when you want to collect files in a folder, zip them and clean up afterwards. It makes three small files of its own, so you can try it without touching yours. Then it copies them to a folder named after today's date, zips that folder, and deletes the three originals.

It also shows how to write a function of your own, and how to check that a step worked before you delete anything.

## Prepare

1. Open a measurement plan made for testing.
2. Open the PCM editor, type `getRESULTS()`, highlight it, right-click and select **Compute**. CALYPSO should show [the folder for the results](/docs/reference/functions/getRESULTS.md).
3. Look in that folder. If it already holds a folder named `pcm-example`, rename that one.

## The script

This goes in the PCM editor. You run it by hand with **Compute**, not as part of a measurement run.

```pcm
// Make three small files, copy them to a folder with today's date,
// zip that folder, then delete the three files.

// A function of our own: it takes the String in dirty and puts a - in place
// of every character that causes trouble in a folder name.
defineFunctionStart("cleanName")
    clean = ""
    for i = 1 to len(dirty)
        letter = mid(dirty, i, 1)
        if inStr("/.: ", letter) > 0 then
            letter = "-"
        endif
        clean = clean + letter
    next i
defineFunctionEnd("clean")

// Everything happens in this folder.
work = getRESULTS() + "\pcm-example"
dirty = dateInNumbers()
folder = work + "\" + executeFunctionNamed("cleanName")

// Stop if the folder is already there. fileExists may not find a folder,
// so look for every file that this script would write or delete, too.
taken = fileExists(work) or fileExists(folder + ".zip") or fileExists(folder + "\about.txt")
for n = 1 to 3
    name = "\foo" + n + ".txt"
    taken = taken or fileExists(work + name) or fileExists(folder + name)
next n

if taken then
    display("The folder is already there. Rename it, then try again:", cr(), work)
else
    // addToFile has to make the folder too. The manual does not say whether it does.
    addToFile(folder + "\about.txt", "Copies of foo1, foo2 and foo3")
    for n = 1 to 3
        name = "\foo" + n + ".txt"
        addToFile(work + name, "This is file number " + n)
        copyFile(work + name, folder + name)
    next n

    // zipDir is not in the manual. The zip file gets the name of the folder.
    zipDir(folder)

    if fileExists(folder + ".zip") then
        // This deletes for good, but only the three files made above.
        for n = 1 to 3
            deleteFile(work + "\foo" + n + ".txt")
        next n
        display("Done. The zip file is here:", cr(), folder + ".zip")
    else
        display("There is no zip file, so nothing was deleted.")
    endif
endif
```

**The function**

- The lines between `defineFunctionStart` and `defineFunctionEnd` belong to the function `cleanName`. [`executeFunctionNamed`](/docs/reference/functions/executeFunctionNamed.md) runs them.
- The call takes only the name of the function. That's why the script puts the date in `dirty` first, and the function reads it there.
- The function takes the date one character at a time. It replaces each `/`, `.`, `:` and space with a `-`, so `12/07/03` becomes `12-07-03`.
- `clean`, `letter` and `i` still have their values after the call. If your own script uses the same names, the function overwrites them.

**The files**

- `work` is the folder for everything the script makes. Change `pcm-example` to use another name.
- Each path is built with `+`, and each folder needs a `\` between it and the file name.
- Before it writes anything, the script looks for the folder and for each file that it would write or delete. If it finds one, it stops. That protects a file of yours that has the same name.
- `"\foo" + n + ".txt"` gives `\foo1.txt`, then `\foo2.txt` and `\foo3.txt`.
- [`zipDir`](/docs/reference/functions/zipDir.md) is **not in the manual**. It packs a folder into a `.zip` file with the same name. The script then looks for that file beside the folder.
- [`deleteFile`](/docs/reference/functions/deleteFile.md) deletes for good. Here it runs only if the `.zip` file exists, and it names only the three files that the script made. The check finds the `.zip` file but does not look inside it. If you change the script to zip your own files, take out the lines with `deleteFile`. Open the `.zip` file yourself before you delete an original.

**Documented:** A function stands between `defineFunctionStart` and `defineFunctionEnd`, and `executeFunctionNamed` runs it (2021 manual, pp. 1-85 to 1-87). `dateInNumbers()` gives a date such as `12/07/03` (p. 1-120).

**Known from use:** `zipDir` gives the `.zip` file the name of the folder. A path needs the `\` before the file name. `display` takes several values and joins them.

**Observed in CALYPSO:** A function reads parameters that the script set before the call, and what it sets is still there afterwards ([record](/docs/evidence/guides/zip-a-folder.md#a-function-shares-its-parameters-with-the-script)).

**Observed in CALYPSO:** `+` joins a *String* and a *Number* ([record](/docs/evidence/guides/zip-a-folder.md#-with-a-string-and-a-number)).

## Run it

1. Paste the script into the PCM editor.
2. Highlight all of it, right-click and select **Compute**.
3. Read the window that opens. It should say "Done." and give the path of the `.zip` file.
4. Open `pcm-example` in the results folder. It should hold the `.zip` file and a folder with the same name. In that folder are `about.txt` and the copies of `foo1.txt`, `foo2.txt` and `foo3.txt`. The originals beside it should be gone.

If the window says that the folder is already there, the script has changed nothing. Rename `pcm-example` and run the script again.

If it says that there is no zip file, the script has deleted nothing.

## What is not verified

- **Not verified:** Whether `addToFile` makes a folder that does not exist yet. The manual says only that it makes the file (p. 1-71). The script depends on this.
- **Not verified:** Whether `fileExists` finds a folder. The manual speaks only of files (p. 1-73). That's why the script looks for its files too. If it finds none of them, it goes on, even when `pcm-example` is already there with other files in it. It does not change or delete those.
- **Not verified:** Whether `display` starts a new line at `cr()`. The manual shows `cr()` only in `message`.
- **Not verified:** How `dateInNumbers` writes the date on your computer. If it uses a character that `cleanName` does not replace, add that character to `"/.: "`.
- **Not verified:** Whether the files are directly in the `.zip` file or inside a folder in it.
