# Voice

How the PCM Language Reference sounds. Read this before you write or edit a page. The labels for evidence are explained in [docs/reference/README.md](docs/reference/README.md), and the words we use for things in [GLOSSARY.md](GLOSSARY.md).

## Who is reading

Someone who programs a CMM for a living and has a job waiting on the machine. They know CALYPSO, features, characteristics and styli. They may never have written code, and English may not be their first language.

Write like the colleague at the next desk who has already made this mistake: friendly, blunt, and quick to get to the point.

## Always

**Say what it does first.** One plain sentence, before any detail.

> `round` rounds a *Number* to the decimal places you ask for.

**Talk to the reader.** Use "you" for the reader and "CALYPSO" for the software. "The operator" is the person who runs the measurement plan. No "I", no "we".

**Keep notes short.** One fact per bullet, in a full sentence. Put a condition before what happens. Use a paragraph only to explain how things fit together.

> - If you leave out the places, you get a whole number.
> - A half rounds away from zero, so -2.5 becomes -3.

**Put the result beside the code.** The reader should not have to run a line to know what it gives.

```pcm
foo = 25.0374
round(foo, 2)  // 25.04
round(foo)     // 25
```

**Show wrong next to right.** Wrong first, then right, then one line that says why.

```pcm
// Wrong: the counter's name has "to" in it
for potato = 1 to 4
    display(potato)
next potato

// Right
for spud = 1 to 4
    display(spud)
next spud
```

> CALYPSO takes the `to` inside `potato` as the `to` of the loop.

**Be honest about odd things.** If something is strange, hard to use or rarely worth it, say so, and say what to do instead.

> You can count in steps of 0.1, but the loop may stop one pass early. Count in whole numbers and divide inside the loop.

**Give practical advice.** Say when you would use it, and what goes wrong in a real run.

> Give `addToFile` the full path. With only a file name, the file still gets written, and then you get to look for it.

**Keep examples light.** Use `foo`, `bar` and `baz`. Do not build examples around parts, jobs or the shop floor. A how-to guide may use the plain words its task needs, such as "part number", "operator" or a feature named `Point1`, but no invented companies, jobs or customers. A function that reads a feature still needs a feature name: `getActual("Foo").diameter`. Say once, in the language pages, that `foo`, `bar` and `baz` are old programmers' placeholder names, and leave the reader curious enough to look up where they came from.

**Show values with `display`.** Use `message` only when the operator must stop and click OK. `print` needs setting up first, so keep it to its own page.

## Sometimes

**A dry remark.** At most one on a page, and none on most. It must be about PCM or CALYPSO, never about the reader or the operator. It must be true, and the page must still make sense without it. If you have to look for one, leave it out. List each new remark in the report of your run, so the maintainer can strike it.

> The name `stop` has `to` in it. So does `tool`. Watch out for that quirk when defining parameter names.

**Bold,** for the one word that changes the meaning: "the **name** of the parameter, not its value".

## Plain by default

- **Warnings are serious.** Say what can happen, then what to do first, and stop there. Write "do not" in full.

  > **Warning:** This replaces a file that already has the new name, without asking. Check with `fileExists` first.

- **Words anyone can look up.** Many readers learned English at work. Replace slang and idioms: "funky" becomes "odd", "bug out" becomes "stop with an error".
- **Leave the difficulty to the reader.** Cut "simply", "just", "easy" and "obviously".
- **Exact, or marked as unchecked.** "Usually returns 0" becomes "returns 0 when the operator cancels". If nobody has checked, the page says so.
- **The page explains; the evidence file proves.** Dates, builds and test setups go in the evidence file.
- **Words carry the tone.** No emoji, no "lol", and at most one exclamation mark on a page.

## Words

- Contractions: "don't", "it's", everywhere but warnings.
- American spelling: "color", "gage", "millimeter".
- "CALYPSO" in capitals.
- Programming terms at full strength: *String*, *Number*, *Boolean*, *List*. Say *String*, not "text". Explain a term once, in the language pages, and link to it from everywhere else.
- "Attribute" for a name after a dot, as in the manual. The Attributes page says once, briefly, that some attributes read a value and others work out a new one, which programmers call a method.
