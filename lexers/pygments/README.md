# PCM for Pygments (unofficial)

Colours PCM (Parameter Coded Measurement) scripts for ZEISS CALYPSO with [Pygments](https://pygments.org/), the highlighter behind many Python documentation tools.

Checked against CALYPSO 2021. Other versions may differ.

This is an independent project. It is not made, endorsed or supported by ZEISS. ZEISS and CALYPSO are trademarks of their respective owners.

## Install

You need Python 3.9 or later. The package is one file, a wheel, on the [releases page](https://github.com/youdoof/pcm-lang/releases/latest). Download it, then install it with `pip`, with the version of your file in place of `X.Y.Z`:

```sh
pip install pygments_pcm-X.Y.Z-py3-none-any.whl
```

`pip` also installs Pygments 2.21.1 or later if you do not have it. To update, install the newer file the same way.

## Colour a script

Show a script in the terminal:

```sh
pygmentize -l pcm setup.para
```

Write it to a web page of its own:

```sh
pygmentize -l pcm -f html -O full,style=pcm-light -o setup.html setup.para
```

Programs that use Pygments know the language by the same name, `pcm`.

## Which files count as PCM

Without `-l pcm`, Pygments goes by the file name:

- files whose names end in `.para`
- files whose names end in `_pcm.txt`, when at least a quarter of the lines that are not empty look like PCM: comments, assignments, calls, labels, and lines such as `endif` or `for i = 1 to 3`

Upper and lower case count: `SETUP.PARA` and `setup_PCM.txt` are not recognized. For any other file, give `-l pcm`.

A program that guesses the language from the text alone may take a short list of assignments, such as `name = "x"`, for PCM.

## The two styles

`pcm-light` is for a white background and `pcm-dark` for a dark one. Their colours are based on those of the CALYPSO PCM editor.

```sh
pygmentize -l pcm -f 16m -O style=pcm-dark setup.para
```

`-f 16m` is for a terminal that shows 24-bit colour. In a terminal with fewer colours, use `-f 256`, which takes the nearest ones. Without `-f`, `pygmentize` ignores the style in some terminals.

Every other Pygments style works too. Only `pcm-light` and `pcm-dark` mark undocumented functions, which CALYPSO knows but its manual does not document: they underline them and give them a colour of their own. Any other style shows them as ordinary built-in functions.

Colours do not check a script. [`pcm-lint`](https://github.com/youdoof/pcm-lang/blob/master/docs/lint.md) does.

## More

- [PCM Language Reference](https://github.com/youdoof/pcm-lang/blob/master/docs/reference/README.md)
- [Report a problem](https://github.com/youdoof/pcm-lang/issues)
