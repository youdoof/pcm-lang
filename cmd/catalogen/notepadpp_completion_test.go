package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
)

const notepadppCompletionFolder = "editors/notepadpp/autoCompletion/"

// completionFile is a Notepad++ completion file, as Notepad++ reads it.
type completionFile struct {
	AutoComplete struct {
		Language    string `xml:"language,attr"`
		Environment struct {
			IgnoreCase     string `xml:"ignoreCase,attr"`
			StartFunc      string `xml:"startFunc,attr"`
			StopFunc       string `xml:"stopFunc,attr"`
			ParamSeparator string `xml:"paramSeparator,attr"`
		}
		KeyWords []completionKeyWord `xml:"KeyWord"`
	}
}

type completionKeyWord struct {
	Name      string `xml:"name,attr"`
	Func      string `xml:"func,attr"`
	Overloads []struct {
		// Notepad++ skips an overload without this attribute.
		RetVal *string `xml:"retVal,attr"`
		Descr  string  `xml:"descr,attr"`
		Params []struct {
			Name string `xml:"name,attr"`
		} `xml:"Param"`
	} `xml:"Overload"`
}

func readCompletionFile(t *testing.T, content []byte) completionFile {
	t.Helper()
	var file completionFile
	if err := xml.Unmarshal(content, &file); err != nil {
		t.Fatal(err)
	}
	return file
}

// The file names are the names of the two languages: Notepad++ finds a
// completion file by the name of the language.
func TestCommittedNotepadppCompletionMatchesThePages(t *testing.T) {
	files, err := generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	var contents [][]byte
	for _, language := range []string{"pcm-lang-light", "pcm-lang-dark"} {
		path := notepadppCompletionFolder + language + ".xml"
		want, ok := files[path]
		if !ok {
			t.Fatalf("%s is not generated", path)
		}
		got, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(normalizeEOL(got), want) {
			t.Errorf("%s is stale: run make generate", path)
		}
		if named := readCompletionFile(t, got).AutoComplete.Language; named != language {
			t.Errorf("%s names the language %q", path, named)
		}
		contents = append(contents, bytes.ReplaceAll(want, []byte(language), nil))
	}
	if !bytes.Equal(contents[0], contents[1]) {
		t.Error("the two files differ in more than the language name")
	}
}

// renderedNotepadppCompletion returns the completion file made of the pages.
func renderedNotepadppCompletion(t *testing.T, p pages) completionFile {
	t.Helper()
	content, err := renderNotepadppCompletion("pcm-lang-light")(p)
	if err != nil {
		t.Fatal(err)
	}
	return readCompletionFile(t, content)
}

// Names match in exact case, for which Notepad++ needs them in byte order:
// capitals, then the underscore, then small letters.
func TestNotepadppCompletionOffersEachNameOnceInByteOrder(t *testing.T) {
	functions := []vocabulary.Function{
		{Name: "for_next", Kind: vocabulary.BlockName, Status: vocabulary.Documented},
		{Name: "len", Kind: vocabulary.BuiltInFunction, Status: vocabulary.Documented, OwnFile: true, Calls: []string{"len(text)"}, Description: "Number of characters."},
		{Name: "observed", Kind: vocabulary.UndocumentedFunction, Status: vocabulary.Observed, Description: "Returns 9999."},
		{Name: "unlabelled", Kind: vocabulary.UndocumentedFunction, Status: vocabulary.NeitherLabel},
		{Name: "withPage", Kind: vocabulary.UndocumentedFunction, OwnFile: true, Calls: []string{"withPage()"}, Description: "Moves.", Warning: "This moves the machine."},
	}
	file := renderedNotepadppCompletion(t, pages{
		functions: functions,
		keywords: vocabulary.Keywords{
			Words: []vocabulary.Word{{Text: "to", Block: "for"}, {Text: "to", Block: "selectCase"}, {Text: "endSelect"}},
			Operators: []vocabulary.Operator{
				{Text: "+", Group: vocabulary.Arithmetic},
				{Text: "and", Group: vocabulary.Logical},
			},
			Values: []vocabulary.Value{{Text: "pi"}},
		},
		attributes: []vocabulary.Attribute{
			{Name: "x"}, {Name: "len"}, {Name: "deviation"}, {Name: "Deviation"}, {Name: "a_b"}, {Name: "aB"}, {Name: "ab"}, {Name: "deviation"},
			{Name: "asString", Values: "Strings"}, {Name: "even", Values: "Numbers", Unsure: true}, {Name: "n", Values: "Lists"},
		},
	})
	var names []string
	for _, word := range file.AutoComplete.KeyWords {
		names = append(names, word.Name)
	}
	want := []string{"Deviation", "aB", "a_b", "ab", "and", "asString", "deviation", "endSelect", "len", "pi", "to"}
	if !slices.Equal(names, want) {
		t.Errorf("got  %q\nwant %q", names, want)
	}
	if file.AutoComplete.Environment.IgnoreCase != "no" {
		t.Error("names do not match in exact case")
	}
}

// Notepad++ shows a call tip as "name (parameters)", then the description on
// the next line. It has no place for text after the bracket, so a form that
// ends in an attribute stands in full at the start of the description.
func TestNotepadppCallTips(t *testing.T) {
	functions := []vocabulary.Function{
		{Name: "date", Kind: vocabulary.BuiltInFunction, OwnFile: true, Calls: []string{"date()"}, Description: "Current date."},
		{Name: "getMaxActual", Kind: vocabulary.BuiltInFunction, OwnFile: true,
			Calls:       []string{"getMaxActual(bestFitName).deviation", "getMaxActual(name, [loopIndex], ...)"},
			Description: "Largest “deviation” < 1 & more."},
	}
	// A name that is an attribute too must keep its call tip.
	p := pages{functions: functions, attributes: []vocabulary.Attribute{{Name: "date"}}}
	var got []string
	for _, word := range renderedNotepadppCompletion(t, p).AutoComplete.KeyWords {
		got = append(got, word.Name+" func="+word.Func)
		for _, overload := range word.Overloads {
			if overload.RetVal == nil {
				t.Errorf("%s: an overload has no retVal", word.Name)
			}
			var parameters []string
			for _, parameter := range overload.Params {
				parameters = append(parameters, parameter.Name)
			}
			got = append(got, "("+strings.Join(parameters, "|")+") "+overload.Descr)
		}
	}
	want := []string{
		"date func=yes",
		"() Current date.",
		"getMaxActual func=yes",
		"(bestFitName) getMaxActual(bestFitName).deviation\nLargest “deviation” < 1 & more.",
		"(name|[loopIndex]|...) Largest “deviation” < 1 & more.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// notepadppTips returns the text below the call in each call tip of a function.
func notepadppTips(t *testing.T, f vocabulary.Function) []string {
	t.Helper()
	f.Name, f.Kind, f.OwnFile = "copy", vocabulary.BuiltInFunction, true
	var tips []string
	for _, word := range renderedNotepadppCompletion(t, pages{functions: []vocabulary.Function{f}}).AutoComplete.KeyWords {
		for _, overload := range word.Overloads {
			tips = append(tips, overload.Descr)
		}
	}
	return tips
}

// A user sees one call form at a time, so each has the warning.
func TestNotepadppCallTipsEndWithTheWarning(t *testing.T) {
	got := notepadppTips(t, vocabulary.Function{
		Calls: []string{"copy(from)", "copy(from, to).done"}, Description: "Copies a file.", Warning: "This replaces a file.",
	})
	want := []string{
		"Copies a file.\nWarning: This replaces a file.",
		"copy(from, to).done\nCopies a file.\nWarning: This replaces a file.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// The text of a function file is Markdown, and a call tip is plain text.
func TestNotepadppCallTipsHoldNoMarkdown(t *testing.T) {
	got := notepadppTips(t, vocabulary.Function{
		Calls: []string{"copy()"}, Description: "Returns `true`, a *Boolean*, or 2 * 3.", Warning: "Check with [`fileExists`](fileExists.md) **first**.",
	})
	want := []string{"Returns true, a Boolean, or 2 * 3.\nWarning: Check with fileExists first."}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// Notepad++ does not wrap a call tip: a long line runs off the screen, and the
// end of a warning with it.
func TestNotepadppCallTipsBreakLongLines(t *testing.T) {
	got := notepadppTips(t, vocabulary.Function{
		Calls:       []string{"copy(aVeryLongArgumentName, anotherVeryLongArgumentName, theLastVeryLongArgumentName).done"},
		Description: "Copies.",
		Warning:     "This replaces a file that already has the new name, without asking. Check with `fileExists` first.",
	})
	want := []string{"copy(aVeryLongArgumentName, anotherVeryLongArgumentName, theLastVeryLongArgumentName).done\n" +
		"Copies.\n" +
		"Warning: This replaces a file that already has the new name, without asking. Check with fileExists\n" +
		"first."}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// The Notepad++ manual asks for hexadecimal entities, and rules out decimal ones.
func TestNotepadppCallTipsEscapeSpecialCharacters(t *testing.T) {
	content, err := renderNotepadppCompletion("pcm-lang-light")(pages{functions: []vocabulary.Function{{
		Name: "f", Kind: vocabulary.BuiltInFunction, OwnFile: true, Calls: []string{"f().x"}, Description: `The feature’s "a" < b & c.`,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `descr="f().x&#xA;The feature&#x2019;s &#x22;a&#x22; &#x3C; b &#x26; c."`
	if !strings.Contains(string(content), want) {
		t.Errorf("got %s\nwant it to contain %s", content, want)
	}
}

// By the Notepad++ manual, all text of a function, plus 2 bytes for each
// parameter, plus 24 for two or more call forms, must fit in 2,043 bytes.
func TestNotepadppRefusesACallTipOverTheLimit(t *testing.T) {
	tests := []struct {
		name        string
		calls       []string
		description int // bytes that still fit
	}{
		{"no parameters", []string{"long()"}, 2043 - len("long")},
		{"parameters", []string{"long(ab, [c])"}, 2043 - len("long") - len("ab") - 2 - len("[c]") - 2},
		{"text after the bracket", []string{"long().x"}, 2043 - len("long") - len("long().x\n")},
		{"two call forms", []string{"long()", "long(a)"}, (2043 - 24 - 2*len("long") - len("a") - 2) / 2},
	}
	for _, tt := range tests {
		render := func(description string) error {
			_, err := renderNotepadppCompletion("pcm-lang-light")(pages{functions: []vocabulary.Function{
				{Name: "long", Kind: vocabulary.BuiltInFunction, OwnFile: true, Calls: tt.calls, Description: description},
			}})
			return err
		}
		if err := render(strings.Repeat("d", tt.description)); err != nil {
			t.Errorf("%s: a call tip at the limit is refused: %v", tt.name, err)
		}
		// One character more, and the same number of characters in more bytes.
		for _, description := range []string{strings.Repeat("d", tt.description+1), strings.Repeat("d", tt.description-1) + "’"} {
			if err := render(description); err == nil || !strings.Contains(err.Error(), `"long"`) {
				t.Errorf("%s: err = %v, want one that names the function", tt.name, err)
			}
		}
	}
}
