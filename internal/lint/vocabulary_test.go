package lint

import (
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
)

// The linter's own word lists and the keywords page must hold the same words,
// block pairings included. Casing is not compared: the lists fold it. The
// parser's tables have the same test in internal/syntax.
func TestKeywordsPageMatchesLinterWords(t *testing.T) {
	page, err := vocabulary.ReadKeywords("../../docs/reference/keywords.md")
	if err != nil {
		t.Fatal(err)
	}
	var statement, header, expression, values, opened, closed []string
	for _, word := range page.Words {
		text := strings.ToLower(word.Text)
		pair := strings.ToLower(word.Block) + " " + text
		switch word.Role {
		case vocabulary.Opens:
			opened = append(opened, pair)
		case vocabulary.Closes:
			closed = append(closed, pair)
		}
		if word.Role == vocabulary.InsideHeader {
			header = append(header, text)
		} else {
			statement = append(statement, text)
		}
	}
	for _, operator := range page.Operators {
		if operator.Group == vocabulary.Logical {
			expression = append(expression, operator.Text)
		}
		if got := isComparisonOperator(operator.Text); got != (operator.Group == vocabulary.Comparison) {
			t.Errorf("the page groups %q under %q; isComparisonOperator reports %v", operator.Text, operator.Group, got)
		}
	}
	for _, value := range page.Values {
		values = append(values, strings.ToLower(value.Text))
	}

	var listOpened, listClosed []string
	for _, kind := range []blockKind{ifBlock, forBlock, repeatBlock, selectBlock} {
		opening := strings.ToLower(kind.opening)
		listOpened = append(listOpened, opening+" "+opening)
		listClosed = append(listClosed, opening+" "+strings.ToLower(kind.closing))
	}
	var listStatement []string
	for _, word := range statementKeywords {
		listStatement = append(listStatement, strings.ToLower(word))
	}
	// The expression scans know elseif, which PCM does not support, and not
	// is, which only a case match holds and the parser reads.
	pcm := slices.Concat(statement, header, expression, []string{"elseif"})
	pcm = slices.DeleteFunc(pcm, func(word string) bool { return word == "is" })

	for _, tt := range []struct {
		list      string
		got, want []string
	}{
		{"statementKeywords", listStatement, statement},
		{"pcmKeywords", keys(pcmKeywords), pcm},
		{"the blockKind openers", listOpened, opened},
		{"the blockKind closers", listClosed, closed},
		{"builtInValues", keys(builtInValues), values},
	} {
		for _, word := range tt.got {
			if !slices.Contains(tt.want, word) {
				t.Errorf("%s holds %q; the page does not", tt.list, word)
			}
		}
		for _, word := range tt.want {
			if !slices.Contains(tt.got, word) {
				t.Errorf("the page holds %q; %s does not", word, tt.list)
			}
		}
	}
}

func keys(set map[string]bool) []string {
	var words []string
	for word := range set {
		words = append(words, word)
	}
	return words
}
