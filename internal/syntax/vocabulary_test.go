package syntax

import (
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/vocabulary"
)

const keywordsPage = "../../docs/reference/keywords.md"

func readKeywords(t *testing.T) vocabulary.Keywords {
	t.Helper()
	page, err := vocabulary.ReadKeywords(keywordsPage)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// headerWordScript writes every word the parser reads inside a statement
// line, once per block.
const headerWordScript = `if a then
endif
for i = 1 to 9 step 2
next i
selectCase a
case 1 to 2
case is > 2
endSelect`

// The keywords page and the parser must hold the same statement words, each in
// the same block and role. Casing is not compared: the parser's tables hold
// the casing CALYPSO tolerates, the page the documented spelling.
func TestKeywordsPageMatchesParserWords(t *testing.T) {
	type row struct {
		word, block string
		role        vocabulary.Role
	}
	add := func(rows map[row]bool, word, block string, role vocabulary.Role) {
		rows[row{strings.ToLower(word), strings.ToLower(block), role}] = true
	}

	page := map[row]bool{}
	for _, word := range readKeywords(t).Words {
		add(page, word.Text, word.Block, word.Role)
	}

	parser := map[row]bool{}
	for opener, form := range BlockForms {
		add(parser, string(opener), string(opener), vocabulary.Opens)
		add(parser, string(form.Closer), string(opener), vocabulary.Closes)
	}
	for word, block := range closingWords {
		role := vocabulary.Branches
		if strings.EqualFold(word, string(BlockForms[block].Closer)) {
			role = vocabulary.Closes
		}
		add(parser, word, string(block), role)
	}
	for word := range statementWords {
		// elseif is only recognized to report that PCM does not support it.
		if !parser[row{word, word, vocabulary.Opens}] && word != "elseif" {
			add(parser, word, "", vocabulary.StandsAlone)
		}
	}
	tree, _ := Parse(strings.ReplaceAll(headerWordScript, "\n", "\r\n"))
	for _, stmt := range flatten(tree.Stmts) {
		block := string(stmt.Kind)
		if stmt.Kind == Case {
			block = string(SelectCase)
		}
		for i, token := range stmt.Tokens {
			if i > 0 && token.Role == KeywordRole {
				add(parser, token.Text, block, vocabulary.InsideHeader)
			}
		}
	}

	for r := range parser {
		if !page[r] {
			t.Errorf("the parser reads %q in block %q with role %q; the page has no such row", r.word, r.block, r.role)
		}
	}
	for r := range page {
		if !parser[r] {
			t.Errorf("the page lists %q in block %q with role %q; the parser does not read it so", r.word, r.block, r.role)
		}
	}
}

// Every symbol the parser reads between two operands is on the page, and no
// other. The probe tries each run of one or two operator characters, the
// longest run the lexer makes one token.
func TestKeywordsPageMatchesParserOperators(t *testing.T) {
	var parser []string
	const chars = "+-*/><="
	for _, first := range chars {
		for _, second := range " " + chars {
			symbol := strings.TrimSpace(string(first) + string(second))
			stmt := parseLine("if a " + symbol + " b then")
			if len(stmt.Tokens) == 5 && stmt.Tokens[2].Role == OperatorRole {
				parser = append(parser, symbol)
			}
		}
	}
	parser = append(parser, "=")

	var page []string
	for _, operator := range readKeywords(t).Operators {
		if IsLogicalWord(operator.Text) {
			if operator.Group != vocabulary.Logical {
				t.Errorf("the page groups %q under %q, want Logical", operator.Text, operator.Group)
			}
			continue
		}
		page = append(page, operator.Text)
		if (operator.Text == "=") != (operator.Group == vocabulary.Assignment) {
			t.Errorf("the page groups %q under %q", operator.Text, operator.Group)
		}
	}
	slices.Sort(parser)
	slices.Sort(page)
	if !slices.Equal(page, parser) {
		t.Errorf("the page lists the symbols %q, the parser reads %q", page, parser)
	}
}
