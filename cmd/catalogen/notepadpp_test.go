package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

const (
	lightLanguage = "editors/notepadpp/pcm-lang-light.xml"
	darkLanguage  = "editors/notepadpp/pcm-lang-dark.xml"
)

// userLang is the part of a Notepad++ language file that the tests look at,
// declared apart from the generator's own types.
type userLang struct {
	Name     string `xml:"name,attr"`
	Ext      string `xml:"ext,attr"`
	Version  string `xml:"udlVersion,attr"`
	DarkMode string `xml:"darkModeTheme,attr"`
	Global   struct {
		CaseIgnored string `xml:"caseIgnored,attr"`
	} `xml:"Settings>Global"`
	Lists []struct {
		Name  string `xml:"name,attr"`
		Words string `xml:",chardata"`
	} `xml:"KeywordLists>Keywords"`
	Styles []struct {
		Name       string `xml:"name,attr"`
		Colour     string `xml:"fgColor,attr"`
		ColorStyle string `xml:"colorStyle,attr"`
		FontStyle  string `xml:"fontStyle,attr"`
		Nesting    string `xml:"nesting,attr"`
	} `xml:"Styles>WordsStyle"`
}

func (l userLang) list(t *testing.T, name string) string {
	t.Helper()
	for _, list := range l.Lists {
		if list.Name == name {
			return list.Words
		}
	}
	t.Errorf("%s: no list %q", l.Name, name)
	return ""
}

// colour returns the text colour of a style, or an empty string.
func (l userLang) colour(name string) string {
	for _, style := range l.Styles {
		if style.Name == name {
			return style.Colour
		}
	}
	return ""
}

func decodeLanguage(t *testing.T, content []byte) userLang {
	t.Helper()
	var file struct {
		Languages []userLang `xml:"UserLang"`
	}
	if err := xml.Unmarshal(content, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Languages) != 1 {
		t.Fatalf("the file holds %d languages, want 1", len(file.Languages))
	}
	return file.Languages[0]
}

// committedLanguage returns the committed language file at path, which must be
// what the pages and the palette generate.
func committedLanguage(t *testing.T, path string) userLang {
	t.Helper()
	files, err := generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	want, ok := files[path]
	if !ok {
		t.Fatalf("catalogen does not generate %s", path)
	}
	got, err := os.ReadFile("../../" + path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(normalizeEOL(got), want) {
		t.Fatalf("%s is stale: run make generate", path)
	}
	return decodeLanguage(t, got)
}

func TestLightLanguageColoursTheLoopKeywords(t *testing.T) {
	light := committedLanguage(t, lightLanguage)
	for list, want := range map[string]string{
		"Folders in code2, open":  "for repeat",
		"Folders in code2, close": "next until",
		"Keywords3":               "step to",
	} {
		if got := light.list(t, list); got != want {
			t.Errorf("%s = %q, want %q", list, got, want)
		}
	}
	for _, style := range []string{"FOLDER IN CODE2", "KEYWORDS3"} {
		if got := light.colour(style); !strings.EqualFold(got, "9F20DF") {
			t.Errorf("%s has the colour %q, want 9F20DF", style, got)
		}
	}
}

func TestLanguagesClaimParaInOneModeEach(t *testing.T) {
	for path, want := range map[string]struct{ name, darkMode string }{
		lightLanguage: {"pcm-lang-light", ""},
		darkLanguage:  {"pcm-lang-dark", "yes"},
	} {
		l := committedLanguage(t, path)
		if l.Name != want.name || l.DarkMode != want.darkMode {
			t.Errorf("%s: name %q, darkModeTheme %q, want %q and %q", path, l.Name, l.DarkMode, want.name, want.darkMode)
		}
		if l.Ext != "para" || l.Global.CaseIgnored != "no" || l.Version != "2.1" {
			t.Errorf("%s: ext %q, caseIgnored %q, udlVersion %q, want para, no and 2.1", path, l.Ext, l.Global.CaseIgnored, l.Version)
		}
	}
}

// An editor of the file must learn from its opening note that the colours have
// a source of their own.
func TestLanguagesNameTheirSources(t *testing.T) {
	files, err := generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{lightLanguage, darkLanguage} {
		note, _, _ := strings.Cut(string(files[path]), "-->")
		for _, source := range []string{"docs/reference/", "tools/highlight/palette.json"} {
			if !strings.Contains(note, source) {
				t.Errorf("%s: the opening note does not name %s", path, source)
			}
		}
	}
}

// The agreed slots, written out here so that a change to the generator is a
// change made on purpose.
func TestLanguagesFollowTheSlotTable(t *testing.T) {
	lists := map[string]string{
		"Comments":                 "00// 01 02 03 04",
		"Operators1":               "** <= <> == >= * + - / < = > ( ) [ ] , .",
		"Folders in code1, open":   "then selectCase",
		"Folders in code1, close":  "endif endSelect",
		"Folders in code2, open":   "for repeat",
		"Folders in code2, close":  "next until",
		"Folders in comment, open": "defineFunctionStart", "Folders in comment, close": "defineFunctionEnd",
		"Keywords3": "step to",
		"Keywords4": "case caseElse else goto if is and not or false pi true",
		// A string ends at a quote or the line end, and so does a comment
		// inside one.
		"Delimiters": `00" 01 02((" EOL)) 03// 04 05((" EOL)) 06 07 08 09 10 11 12 13 14 15 16 17 18 19 20 21 22 23`,
	}
	// The groups too long to write out, and all that must stay empty.
	other := []string{"Keywords1", "Keywords2", "Keywords5"}
	colours := map[string][2]string{
		"DEFAULT":       {"008000", "5CC45C"},
		"LINE COMMENTS": {"5D5DFF", "8080FF"}, "DELIMITERS2": {"5D5DFF", "8080FF"},
		"NUMBERS":   {"000000", "D4D4D4"},
		"KEYWORDS1": {"0000FF", "4DB8FF"}, "FOLDER IN COMMENT": {"0000FF", "4DB8FF"},
		"KEYWORDS2": {"D00000", "FF6464"},
		"KEYWORDS3": {"9F20DF", "C77DF2"}, "FOLDER IN CODE2": {"9F20DF", "C77DF2"},
		"KEYWORDS4": {"B65B00", "FF9933"}, "FOLDER IN CODE1": {"B65B00", "FF9933"},
		"KEYWORDS5":   {"806600", "E2CF5A"},
		"OPERATORS":   {"757575", "A0A0A0"},
		"DELIMITERS1": {"CE00CE", "FF70FF"},
	}
	for i, path := range []string{lightLanguage, darkLanguage} {
		l := committedLanguage(t, path)
		if len(l.Lists) != 28 || len(l.Styles) != 24 {
			t.Errorf("%s: %d lists and %d styles, want 28 and 24", path, len(l.Lists), len(l.Styles))
		}
		for _, list := range l.Lists {
			if want := lists[list.Name]; list.Words != want && !slices.Contains(other, list.Name) {
				t.Errorf("%s: %s = %q, want %q", path, list.Name, list.Words, want)
			}
		}
		for name, want := range colours {
			if got := l.colour(name); got != want[i] {
				t.Errorf("%s: %s has the colour %q, want %q", path, name, got, want[i])
			}
		}
		for _, style := range l.Styles {
			font, nesting := "0", "0"
			if style.Name == "KEYWORDS2" {
				font = "4" // underlined: neither bold (1) nor italic (2)
			}
			if style.Name == "DELIMITERS1" {
				nesting = "2" // the second delimiter may start inside
			}
			if style.FontStyle != font || style.Nesting != nesting || style.ColorStyle != "1" {
				t.Errorf("%s: %s has fontStyle %s, nesting %s and colorStyle %s, want %s, %s and 1",
					path, style.Name, style.FontStyle, style.Nesting, style.ColorStyle, font, nesting)
			}
		}
	}
}

func TestLanguagesListEachWordOnce(t *testing.T) {
	for _, path := range []string{lightLanguage, darkLanguage} {
		l := committedLanguage(t, path)
		slot := map[string]string{}
		for _, list := range l.Lists {
			if !strings.HasPrefix(list.Name, "Keywords") && !strings.HasPrefix(list.Name, "Folders") {
				continue
			}
			for _, word := range strings.Fields(list.Words) {
				if before, ok := slot[word]; ok {
					t.Errorf("%s: %q is in %q and in %q", path, word, before, list.Name)
				}
				slot[word] = list.Name
			}
		}
		for word, want := range map[string]string{
			"sin": "Keywords1", "bitAnd": "Keywords1", "goHome": "Keywords1",
			"len":         "Keywords1", // a function and an attribute
			"executeCode": "Keywords2", "setProbeOffset": "Keywords2",
			"getActualCurvePoint": "Keywords2", "defineCFAttribute": "Keywords2",
			"diameter": "Keywords5", "x": "Keywords5",
			"then": "Folders in code1, open", "defineFunctionStart": "Folders in comment, open",
			"error": "", "setProbe": "", // no functions
		} {
			if got := slot[word]; got != want {
				t.Errorf("%s: %q is in %q, want %q", path, word, got, want)
			}
		}
	}
}

// languagePages returns pages small enough to spoil in one place.
func languagePages(t *testing.T) pages {
	t.Helper()
	data, err := os.ReadFile("../../tools/highlight/palette.json")
	if err != nil {
		t.Fatal(err)
	}
	palette, err := highlight.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return pages{
		functions: []vocabulary.Function{
			{Name: "defineFunctionStart", Kind: vocabulary.BuiltInFunction},
			{Name: "defineFunctionEnd", Kind: vocabulary.BuiltInFunction},
		},
		keywords: vocabulary.Keywords{Words: []vocabulary.Word{
			{Text: "if", Block: "if", Role: vocabulary.Opens},
			{Text: "then", Block: "if", Role: vocabulary.InsideHeader},
			{Text: "endif", Block: "if", Role: vocabulary.Closes},
		}},
		palette: palette,
	}
}

func TestLanguageRefusesWhatNotepadppCannotShow(t *testing.T) {
	attributes := func(bytes int) []vocabulary.Attribute {
		return []vocabulary.Attribute{{Name: strings.Repeat("a", bytes)}}
	}
	tests := []struct {
		name  string
		spoil func(*pages)
		want  string
	}{
		{"the longest list it imports", func(p *pages) { p.attributes = attributes(30719) }, ""},
		{"a list it does not import", func(p *pages) { p.attributes = attributes(30720) },
			`list "Keywords5" holds 30720 bytes`},
		{"a block with no fold slot", func(p *pages) {
			p.keywords.Words = append(p.keywords.Words, vocabulary.Word{Text: "while", Block: "while", Role: vocabulary.Opens})
		}, `block "while" has no fold slot`},
		{"a fold word the page lost", func(p *pages) { p.functions = p.functions[:1] },
			`"defineFunctionEnd" folds, but the functions page does not list it as a function`},
		{"two colours for one style", func(p *pages) {
			p.palette.Classes = maps.Clone(p.palette.Classes)
			p.palette.Classes[highlight.BuiltInValue] = p.palette.Classes[highlight.Comment]
		}, "condition-keyword and built-in-value share the style KEYWORDS4"},
	}
	for _, tt := range tests {
		p := languagePages(t)
		tt.spoil(&p)
		_, err := renderNotepadppLight(p)
		if got := fmt.Sprint(err); tt.want == "" && err != nil || !strings.Contains(got, tt.want) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
}
