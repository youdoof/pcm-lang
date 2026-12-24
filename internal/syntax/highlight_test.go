package syntax

import (
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

// readHighlightSamples returns the shared samples by name.
func readHighlightSamples(t *testing.T) map[string]highlight.Sample {
	t.Helper()
	samples, err := highlight.ReadSamples(os.DirFS("../../tools/highlight/samples"))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]highlight.Sample{}
	for _, sample := range samples {
		byName[sample.Name] = sample
	}
	return byName
}

// The expected token lists, written by hand from the highlighting model, must
// say what the lexer's tokens say once the vocabulary pages class them.
func TestHighlightSamplesMatchTheLexerAndTheVocabulary(t *testing.T) {
	words := readClassedWords(t)
	for name, sample := range readHighlightSamples(t) {
		t.Run(name, func(t *testing.T) {
			var got []highlight.Token
			for i, line := range sample.Lines {
				got = append(got, words.tokens(i+1, line)...)
			}
			for _, token := range got {
				if !slices.Contains(sample.Tokens, token) {
					t.Errorf("the list does not hold %+v", token)
				}
			}
			for _, token := range sample.Tokens {
				if !slices.Contains(got, token) {
					t.Errorf("the lexer and the vocabulary do not give %+v", token)
				}
			}
		})
	}
}

// Between them the lists show every token class, every statement word, every
// operator and every built-in value.
func TestHighlightSamplesCoverTheVocabulary(t *testing.T) {
	shown := map[string]highlight.Class{}
	classes := map[highlight.Class]bool{highlight.Plain: true} // never listed
	for _, sample := range readHighlightSamples(t) {
		for _, token := range sample.Tokens {
			shown[token.Text] = token.Class
			classes[token.Class] = true
		}
	}
	for _, class := range highlight.Classes() {
		if !classes[class] {
			t.Errorf("no sample shows the class %s", class)
		}
	}
	for text, class := range readClassedWords(t).fixed {
		if shown[text] != class {
			t.Errorf("%q is shown as %q, want a sample that shows it as %s", text, shown[text], class)
		}
	}
}

// The places where the highlighting model differs from the linter on purpose.
// Each row names a line of a sample, a token of it, the class the list gives
// that token ("" for plain), and a check that the linter still reads the line
// its own way. A row that stops holding is a difference that is gone.
func TestHighlightModelDiffersFromTheLinterOnPurpose(t *testing.T) {
	lexed := func(line string, kind tokenKind, text string) bool {
		tokens, _ := lexLine(line)
		return slices.ContainsFunc(tokens, func(tok token) bool { return tok.kind == kind && tok.text == text })
	}
	samples := readHighlightSamples(t)
	for _, tt := range []struct {
		name, sample, line, text string
		class                    highlight.Class
		linter                   func(line string) bool
	}{
		{
			"a keyword CALYPSO accepts in capitals is a parameter",
			"casing", "FOR i = 1 TO 3", "FOR", highlight.Parameter,
			func(line string) bool { return parseLine(line).Kind == For },
		},
		{
			"a function name with a space before its ( is a parameter",
			"functions", "b = sin (30)", "sin", highlight.Parameter,
			func(line string) bool { return parseLine(line).Value.Kind == CallExpr },
		},
		{
			"a keyword is one even where the line assigns to it",
			"loops", "step = 2", "step", highlight.LoopKeyword,
			func(line string) bool { return parseLine(line).Target == "step" },
		},
		{
			"a to inside a name of a for header is no keyword",
			"loops", "for total = 1 to 3", "total", highlight.Parameter,
			func(line string) bool { return ForSplitShifted(strings.TrimPrefix(line, "for")) },
		},
		{
			"an unclosed string is a string up to the line end",
			"strings", `open = "no end + 5`, `"no end + 5`, highlight.String,
			func(line string) bool {
				_, unterminated := lexLine(line)
				return unterminated && !lexed(line, tkString, `"no end + 5`)
			},
		},
		{
			"two operator characters that form no operator are two tokens",
			"operators", "y = 3*-2", "*", highlight.Operator,
			func(line string) bool { return lexed(line, tkOp, "*-") },
		},
		{
			"a name that starts with a digit is plain",
			"numbers", "far = 5KM + 3", "5KM", "",
			func(line string) bool { return lexed(line, tkName, "5KM") },
		},
		{
			"a label of digits is a number",
			"labels", "200", "200", highlight.Number,
			func(line string) bool { return parseLine(line).Kind == Label },
		},
		{
			"a line that ends in a colon but holds more than a word is no label",
			"labels", "i=5:", "i", highlight.Parameter,
			func(line string) bool { return parseLine(line).Kind == Label },
		},
		{
			"a line that starts with a digit is no label",
			"numbers", "5KM=K*10", "K", highlight.Parameter,
			func(line string) bool { return parseLine(line).Kind == Label },
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sample := samples[tt.sample]
			number := slices.Index(sample.Lines, tt.line) + 1
			if number == 0 {
				t.Fatalf("the sample %s does not hold the line %q", tt.sample, tt.line)
			}
			var class highlight.Class
			for _, token := range sample.Tokens {
				if token.Line == number && token.Text == tt.text {
					class = token.Class
				}
			}
			if class != tt.class {
				t.Errorf("the list gives %q the class %q, want %q", tt.text, class, tt.class)
			}
			if !tt.linter(tt.line) {
				t.Error("the linter no longer reads the line its own way")
			}
		})
	}
}

// classedWords is what the vocabulary pages say about a word or symbol.
type classedWords struct {
	fixed      map[string]highlight.Class // statement words, operators, values
	functions  map[string]highlight.Class
	attributes map[string]bool
}

func readClassedWords(t *testing.T) classedWords {
	t.Helper()
	words := classedWords{map[string]highlight.Class{}, map[string]highlight.Class{}, map[string]bool{}}
	keywords := readKeywords(t)
	loop := map[string]bool{"for": true, "repeat": true}
	for _, word := range keywords.Words {
		// to has a row in two blocks; the loop's row decides.
		if loop[word.Block] {
			words.fixed[word.Text] = highlight.LoopKeyword
		} else if words.fixed[word.Text] == "" {
			words.fixed[word.Text] = highlight.ConditionKeyword
		}
	}
	for _, operator := range keywords.Operators {
		words.fixed[operator.Text] = highlight.Operator
		if operator.Group == vocabulary.Logical {
			words.fixed[operator.Text] = highlight.WordOperator
		}
	}
	for _, value := range keywords.Values {
		words.fixed[value.Text] = highlight.BuiltInValue
	}
	functions, err := vocabulary.ReadFunctions("../../docs/reference/builtins.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, function := range functions {
		if class, ok := highlight.FunctionClass(function); ok {
			words.functions[function.Name] = class
		}
	}
	attributes, err := vocabulary.ReadAttributes("../../docs/reference/attributes.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, attribute := range attributes {
		words.attributes[attribute.Name] = true
	}
	return words
}

// tokens returns the coloured tokens of a line: the lexer's, with the two
// lexical differences TestHighlightModelDiffersFromTheLinterOnPurpose names
// (an unclosed string, a pair that is no operator), classed by the pages.
func (w classedWords) tokens(number int, line string) []highlight.Token {
	var out []highlight.Token
	add := func(pos int, text string, class highlight.Class) {
		if class != highlight.Plain {
			column := utf8.RuneCountInString(line[:pos]) + 1
			out = append(out, highlight.Token{Line: number, Column: column, Text: text, Class: class, Optional: class == highlight.JumpLabel})
		}
	}
	code, _, hasComment := strings.Cut(line, "//")
	lexed, unterminated := lexLine(code)
	end := 0
	for i, tok := range lexed {
		end = tok.pos + len(tok.text)
		switch tok.kind {
		case tkString:
			add(tok.pos, tok.text, highlight.String)
		case tkNumber:
			add(tok.pos, tok.text, highlight.Number)
		case tkOp:
			if w.fixed[tok.text] == highlight.Operator {
				add(tok.pos, tok.text, highlight.Operator)
				continue
			}
			for j := range tok.text {
				add(tok.pos+j, tok.text[j:j+1], w.fixed[tok.text[j:j+1]])
			}
		case tkName:
			afterGoto := i > 0 && lexed[i-1].text == "goto"
			add(tok.pos, tok.text, w.nameClass(code, tok, afterGoto))
		}
	}
	if unterminated {
		start := end + strings.Index(code[end:], `"`)
		add(start, code[start:], highlight.String)
	}
	if hasComment {
		add(len(code), line[len(code):], highlight.Comment)
	}
	return out
}

func (w classedWords) nameClass(code string, name token, afterGoto bool) highlight.Class {
	rest := code[name.pos+len(name.text):]
	switch {
	case isDigit(name.text[0]):
		return highlight.Plain
	case name.before == '.' && w.attributes[name.text]:
		return highlight.Attribute
	case name.before == '.':
		return highlight.Plain
	case w.fixed[name.text] != "":
		return w.fixed[name.text]
	case strings.HasPrefix(rest, "(") && w.functions[name.text] != "":
		return w.functions[name.text]
	case afterGoto || code == name.text+":":
		return highlight.JumpLabel
	}
	return highlight.Parameter
}
