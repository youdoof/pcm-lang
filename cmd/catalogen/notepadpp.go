package main

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"slices"
	"strings"

	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

// The parts of a Notepad++ language file ("user defined language" 2.1).
type notepadFile struct {
	XMLName  xml.Name `xml:"NotepadPlus"`
	Language notepadLanguage
}

type notepadLanguage struct {
	XMLName      xml.Name       `xml:"UserLang"`
	Name         string         `xml:"name,attr"`
	Ext          string         `xml:"ext,attr"`
	DarkMode     string         `xml:"darkModeTheme,attr,omitempty"`
	Version      string         `xml:"udlVersion,attr"`
	Global       notepadGlobal  `xml:"Settings>Global"`
	Prefix       notepadPrefix  `xml:"Settings>Prefix"`
	KeywordLists []notepadList  `xml:"KeywordLists>Keywords"`
	Styles       []notepadStyle `xml:"Styles>WordsStyle"`
}

type notepadGlobal struct {
	CaseIgnored         string `xml:"caseIgnored,attr"`
	AllowFoldOfComments string `xml:"allowFoldOfComments,attr"`
	FoldCompact         string `xml:"foldCompact,attr"`
	ForcePureLC         int    `xml:"forcePureLC,attr"`      // 0: a comment may start anywhere on a line
	DecimalSeparator    int    `xml:"decimalSeparator,attr"` // 0: a dot
}

// notepadPrefix says of each keyword group whether its words may also start a
// longer one.
type notepadPrefix struct {
	Group1 string `xml:"Keywords1,attr"`
	Group2 string `xml:"Keywords2,attr"`
	Group3 string `xml:"Keywords3,attr"`
	Group4 string `xml:"Keywords4,attr"`
	Group5 string `xml:"Keywords5,attr"`
	Group6 string `xml:"Keywords6,attr"`
	Group7 string `xml:"Keywords7,attr"`
	Group8 string `xml:"Keywords8,attr"`
}

type notepadList struct {
	Name  string `xml:"name,attr"`
	Words string `xml:",chardata"`
}

type notepadStyle struct {
	Name       string `xml:"name,attr"`
	Foreground string `xml:"fgColor,attr"`
	Background string `xml:"bgColor,attr"`
	ColorStyle int    `xml:"colorStyle,attr"`
	FontName   string `xml:"fontName,attr"`
	FontStyle  int    `xml:"fontStyle,attr"`
	Nesting    int    `xml:"nesting,attr"`
}

const (
	// foregroundOnly makes Notepad++ use the text colour of a style and leave
	// the background to the user's theme. White space always has the theme's
	// background, so any other colour behind the words would show as boxes.
	foregroundOnly = 1

	underlined = 4

	// commentInside lets the second delimiter, a comment, start inside a
	// string.
	commentInside = 0x2

	// maxNotepadList is the length in bytes from which Notepad++ does not
	// import a word list.
	maxNotepadList = 30720
)

// notepadStyles is every style of a language file, in Notepad++'s order, with
// the token classes that share it. A style with no class is never used.
var notepadStyles = []struct {
	name    string
	classes []highlight.Class
	nesting int
}{
	{name: "DEFAULT", classes: []highlight.Class{highlight.Parameter, highlight.JumpLabel}},
	{name: "COMMENTS"},
	{name: "LINE COMMENTS", classes: []highlight.Class{highlight.Comment}},
	{name: "NUMBERS", classes: []highlight.Class{highlight.Number}},
	{name: "KEYWORDS1", classes: []highlight.Class{highlight.BuiltInFunction}},
	{name: "KEYWORDS2", classes: []highlight.Class{highlight.InternalFunction}},
	{name: "KEYWORDS3", classes: []highlight.Class{highlight.LoopKeyword}},
	{name: "KEYWORDS4", classes: []highlight.Class{highlight.ConditionKeyword, highlight.WordOperator, highlight.BuiltInValue}},
	{name: "KEYWORDS5", classes: []highlight.Class{highlight.Attribute}},
	{name: "KEYWORDS6"},
	{name: "KEYWORDS7"},
	{name: "KEYWORDS8"},
	{name: "OPERATORS", classes: []highlight.Class{highlight.Operator}},
	{name: "FOLDER IN CODE1", classes: []highlight.Class{highlight.ConditionKeyword}},
	{name: "FOLDER IN CODE2", classes: []highlight.Class{highlight.LoopKeyword}},
	{name: "FOLDER IN COMMENT", classes: []highlight.Class{highlight.BuiltInFunction}},
	{name: "DELIMITERS1", classes: []highlight.Class{highlight.String}, nesting: commentInside},
	{name: "DELIMITERS2", classes: []highlight.Class{highlight.Comment}},
	{name: "DELIMITERS3"},
	{name: "DELIMITERS4"},
	{name: "DELIMITERS5"},
	{name: "DELIMITERS6"},
	{name: "DELIMITERS7"},
	{name: "DELIMITERS8"},
}

// foldWords holds the words that open and close the blocks of one fold slot.
type foldWords struct{ open, close []string }

// notepadFolds returns the fold words of the three slots. A word that folds
// must be in no keyword group.
func notepadFolds(p pages) (code1, code2, comment foldWords, err error) {
	for _, word := range p.keywords.Words {
		slot := &code1
		switch word.Block {
		case "for", "repeat":
			slot = &code2
		case "if", "selectCase", "":
		default:
			return code1, code2, comment, fmt.Errorf("block %q has no fold slot", word.Block)
		}
		switch {
		case word.Text == "then":
			// This slot also matches inside longer names, and "if" stands in
			// many of them, so "then" opens the if block.
			slot.open = append(slot.open, word.Text)
		case word.Role == vocabulary.Opens && word.Text != "if":
			slot.open = append(slot.open, word.Text)
		case word.Role == vocabulary.Closes:
			slot.close = append(slot.close, word.Text)
		}
	}
	// This slot matches whole words only, in code as well as in comments.
	comment = foldWords{[]string{"defineFunctionStart"}, []string{"defineFunctionEnd"}}
	for _, name := range slices.Concat(comment.open, comment.close) {
		if !slices.ContainsFunc(p.functions, func(f vocabulary.Function) bool {
			class, ok := highlight.FunctionClass(f)
			return f.Name == name && ok && class == highlight.BuiltInFunction
		}) {
			return code1, code2, comment, fmt.Errorf("%q folds, but the functions page does not list it as a function", name)
		}
	}
	return code1, code2, comment, nil
}

// notepadGroups returns the words of each token class that stand in a keyword
// group, sorted. No word is in two of them: a function that is also an
// attribute is a function.
func notepadGroups(p pages, folds ...foldWords) map[highlight.Class][]string {
	groups := map[highlight.Class][]string{}
	taken := map[string]bool{}
	for _, fold := range folds {
		for _, word := range slices.Concat(fold.open, fold.close) {
			taken[word] = true
		}
	}
	add := func(class highlight.Class, word string) {
		if !taken[word] {
			taken[word] = true
			groups[class] = append(groups[class], word)
		}
	}
	for _, function := range p.functions {
		if class, ok := highlight.FunctionClass(function); ok {
			add(class, function.Name)
		}
	}
	for word, class := range highlight.WordClasses(p.keywords) {
		add(class, word)
	}
	for _, attribute := range p.attributes {
		add(highlight.Attribute, attribute.Name)
	}
	for _, words := range groups {
		slices.Sort(words)
	}
	return groups
}

// notepadLists returns every word list of a language file, in Notepad++'s
// order.
func notepadLists(p pages) ([]notepadList, error) {
	code1, code2, comment, err := notepadFolds(p)
	if err != nil {
		return nil, err
	}
	groups := notepadGroups(p, code1, code2, comment)
	// Notepad++ takes the first symbol that matches, so a longer one stands
	// before any it starts with.
	operators := slices.SortedFunc(slices.Values(groups[highlight.Operator]), func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
	})
	// Names beside these are recognised only when they are operators too.
	operators = append(operators, "(", ")", "[", "]", ",", ".")
	shared := slices.Concat(groups[highlight.ConditionKeyword], groups[highlight.WordOperator], groups[highlight.BuiltInValue])

	list := func(name string, words ...string) notepadList {
		return notepadList{name, strings.Join(words, " ")}
	}
	lists := []notepadList{
		// The start, continuation and end of a line comment, then the start
		// and end of a block comment, which PCM does not have.
		list("Comments", "00//", "01", "02", "03", "04"),
		list("Numbers, prefix1"),
		list("Numbers, prefix2"),
		list("Numbers, extras1"),
		list("Numbers, extras2"),
		list("Numbers, suffix1"),
		list("Numbers, suffix2"),
		list("Numbers, range"),
		list("Operators1", operators...),
		list("Operators2"),
		list("Folders in code1, open", code1.open...),
		list("Folders in code1, middle"),
		list("Folders in code1, close", code1.close...),
		list("Folders in code2, open", code2.open...),
		list("Folders in code2, middle"),
		list("Folders in code2, close", code2.close...),
		list("Folders in comment, open", comment.open...),
		list("Folders in comment, middle"),
		list("Folders in comment, close", comment.close...),
		list("Keywords1", groups[highlight.BuiltInFunction]...),
		list("Keywords2", groups[highlight.InternalFunction]...),
		list("Keywords3", groups[highlight.LoopKeyword]...),
		list("Keywords4", shared...),
		list("Keywords5", groups[highlight.Attribute]...),
		list("Keywords6"),
		list("Keywords7"),
		list("Keywords8"),
		// The start, escape and end of eight delimiters. The first is a
		// string, which also ends at the line end. A doubled quote ends one
		// string and starts the next. The second is a comment inside a
		// string. The comment list above cannot serve there: such a comment
		// takes the line end with it, so the string would go on in the next
		// line. This one stops at the closing quote and leaves the line end to
		// the string.
		list("Delimiters", `00"`, "01", `02((" EOL))`, "03//", "04", `05((" EOL))`, "06", "07", "08", "09", "10", "11",
			"12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23"),
	}
	for _, list := range lists {
		if len(list.Words) >= maxNotepadList {
			return nil, fmt.Errorf("list %q holds %d bytes: Notepad++ imports fewer than %d", list.Name, len(list.Words), maxNotepadList)
		}
	}
	return lists, nil
}

// renderLightLanguage returns the Notepad++ language file for a light theme.
func renderLightLanguage(p pages) ([]byte, error) {
	return renderLanguage(p, "pcm-lang-light", "", func(c highlight.Colours) string { return c.Light })
}

// renderDarkLanguage returns the Notepad++ language file for dark mode.
func renderDarkLanguage(p pages) ([]byte, error) {
	return renderLanguage(p, "pcm-lang-dark", "yes", func(c highlight.Colours) string { return c.Dark })
}

// renderLanguage returns one Notepad++ language file. darkMode is "yes" for
// the language that Notepad++ picks in dark mode.
func renderLanguage(p pages, name, darkMode string, pick func(highlight.Colours) string) ([]byte, error) {
	lists, err := notepadLists(p)
	if err != nil {
		return nil, err
	}
	hex := func(c highlight.Colours) string { return strings.TrimPrefix(pick(c), "#") }
	var styles []notepadStyle
	for _, slot := range notepadStyles {
		style := p.palette.Classes[highlight.Plain]
		for i, class := range slot.classes {
			if i == 0 {
				style = p.palette.Classes[class]
			} else if p.palette.Classes[class] != style {
				return nil, fmt.Errorf("%s and %s share the style %s, so the palette must draw them alike", slot.classes[0], class, slot.name)
			}
		}
		fontStyle := 0
		if style.Underline {
			fontStyle = underlined
		}
		styles = append(styles, notepadStyle{
			Name: slot.name, Foreground: hex(style.Colours), Background: hex(p.palette.Background),
			ColorStyle: foregroundOnly, FontStyle: fontStyle, Nesting: slot.nesting,
		})
	}
	content, err := xml.MarshalIndent(notepadFile{Language: notepadLanguage{
		Name: name, Ext: "para", DarkMode: darkMode, Version: "2.1",
		Global:       notepadGlobal{CaseIgnored: "no", AllowFoldOfComments: "no", FoldCompact: "no"},
		Prefix:       notepadPrefix{"no", "no", "no", "no", "no", "no", "no", "no"},
		KeywordLists: lists,
		Styles:       styles,
	}}, "", "  ")
	if err != nil {
		return nil, err
	}
	head := `<?xml version="1.0" encoding="UTF-8" ?>` + "\n<!-- " + generatedNote + "\n     " + p.palette.About + " -->\n"
	return []byte(head + string(content) + "\n"), nil
}
