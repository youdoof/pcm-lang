package main

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"pcm-lang/internal/vocabulary"
)

// renderNotepadppCompletion returns a renderer of the Notepad++ completion
// file for one of our languages. Notepad++ finds the file by its name, which
// must be the language's, so each language needs a copy.
func renderNotepadppCompletion(language string) func(pages) ([]byte, error) {
	return func(p pages) ([]byte, error) {
		var b bytes.Buffer
		fmt.Fprintf(&b, `<?xml version="1.0" encoding="UTF-8" ?>
<!-- %s -->
<NotepadPlus>
  <AutoComplete language="%s">
    <Environment ignoreCase="no" startFunc="(" stopFunc=")" paramSeparator="," />
`, generatedNote, language)
		c := readCompletion(p)
		functions := map[string]vocabulary.Function{}
		for _, f := range p.functions {
			if offered(f) {
				functions[f.Name] = f
			}
		}
		for _, name := range notepadppNames(c) {
			f := functions[name]
			if len(f.Calls) == 0 {
				fmt.Fprintf(&b, "    <KeyWord name=\"%s\" />\n", name)
				continue
			}
			tips := callTips(f)
			if size := callTipBytes(name, tips); size > maxCallTipBytes {
				return nil, fmt.Errorf("the call tip of %q takes %d bytes, and Notepad++ shows at most %d", name, size, maxCallTipBytes)
			}
			fmt.Fprintf(&b, "    <KeyWord name=\"%s\" func=\"yes\">\n", name)
			for _, tip := range tips {
				fmt.Fprintf(&b, "      <Overload retVal=\"\" descr=\"%s\">\n", escapeXML(tip.description))
				for _, parameter := range tip.parameters {
					fmt.Fprintf(&b, "        <Param name=\"%s\" />\n", escapeXML(parameter))
				}
				b.WriteString("      </Overload>\n")
			}
			b.WriteString("    </KeyWord>\n")
		}
		b.WriteString("  </AutoComplete>\n</NotepadPlus>\n")
		return b.Bytes(), nil
	}
}

// notepadppNames returns the names Notepad++ offers, each once. Notepad++
// needs them in byte order to match them in exact case. It offers attributes
// everywhere, not only after a dot, so those of one letter stay out.
func notepadppNames(c completion) []string {
	names := map[string]bool{}
	for _, word := range slices.Concat(c.Words, c.Values) {
		names[word.Name] = true
	}
	for _, f := range c.Functions {
		names[f.Name] = true
	}
	for _, attribute := range c.Attributes {
		if len(attribute.Name) > 1 {
			names[attribute.Name] = true
		}
	}
	return slices.Sorted(maps.Keys(names))
}

// callTip is what Notepad++ shows for one call form. It writes the name and
// the parameters in brackets, then the description on the next line.
type callTip struct {
	parameters  []string // in the notation of the function files
	description string
}

// callTips returns the call tips of a function, one for each call form.
// Notepad++ can show nothing after the closing bracket, so a form that goes on
// there stands in full above the description. The warning of a function ends
// each tip, because the user sees one at a time.
func callTips(f vocabulary.Function) []callTip {
	text := breakLines(plainText(f.Description))
	if f.Warning != "" {
		text += "\n" + breakLines(plainText("Warning: "+f.Warning))
	}
	var tips []callTip
	for _, call := range f.Calls {
		list, after, _ := strings.Cut(strings.TrimPrefix(call, f.Name+"("), ")")
		tip := callTip{description: text}
		if list != "" {
			tip.parameters = strings.Split(list, ", ")
		}
		if after != "" {
			tip.description = call + "\n" + text
		}
		tips = append(tips, tip)
	}
	return tips
}

// markRe finds text in backticks or asterisks, the marks of Markdown.
var markRe = regexp.MustCompile("`([^`]+)`" + `|\*+([^\s*](?:[^*]*[^\s*])?)\*+`)

// plainText returns the text of a function file without its Markdown, which a
// call tip would show as it stands.
func plainText(text string) string {
	return markRe.ReplaceAllString(linkRe.ReplaceAllString(text, "$1"), "$1$2")
}

// maxCallTipLine is how many characters a line of text in a call tip holds.
// Notepad++ does not wrap it, so a longer one could run off the screen.
const maxCallTipLine = 100

// breakLines breaks text between words into lines of at most maxCallTipLine
// characters. A longer word gets a line of its own.
func breakLines(text string) string {
	var lines []string
	line := ""
	for word := range strings.FieldsSeq(text) {
		switch {
		case line == "":
			line = word
		case utf8.RuneCountInString(line+" "+word) > maxCallTipLine:
			lines = append(lines, line)
			line = word
		default:
			line += " " + word
		}
	}
	return strings.Join(append(lines, line), "\n")
}

// maxCallTipBytes is what the Notepad++ manual allows for all the text of one
// function. Notepad++ cuts off the rest.
const maxCallTipBytes = 2043

// callTipBytes returns how much of maxCallTipBytes a function takes: its text
// in all its call tips, 2 bytes for each parameter, and 24 for two or more tips.
func callTipBytes(name string, tips []callTip) int {
	size := 0
	if len(tips) > 1 {
		size = 24
	}
	for _, tip := range tips {
		size += len(name) + len(tip.description)
		for _, parameter := range tip.parameters {
			size += len(parameter) + 2
		}
	}
	return size
}

// escapeXML returns text for an XML attribute. The Notepad++ manual asks for
// special characters as hexadecimal entities.
func escapeXML(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r < ' ' || r > '~' || strings.ContainsRune(`"&<>`, r) {
			fmt.Fprintf(&b, "&#x%X;", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
