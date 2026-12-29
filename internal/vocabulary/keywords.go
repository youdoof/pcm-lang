package vocabulary

import (
	"fmt"
	"regexp"
	"slices"
)

// Keywords holds the rows of docs/reference/keywords.md, in page order.
type Keywords struct {
	Words     []Word
	Operators []Operator
	Values    []Value
}

// Word is one statement word in one block.
type Word struct {
	Text  string
	Block string // the word that opens the block, or "" for a word that stands alone
	Role  Role
	Entry
}

// Role is what a statement word does in its block.
type Role string

const (
	Opens        Role = "opens"
	Branches     Role = "branches"
	Closes       Role = "closes"
	InsideHeader Role = "inside a header"
	StandsAlone  Role = "stands alone"
)

// Group is what an operator is for.
type Group string

const (
	Assignment Group = "Assignment"
	Arithmetic Group = "Arithmetic"
	Comparison Group = "Comparison"
	Logical    Group = "Logical"
)

// Operator is one operator, a symbol or a word.
type Operator struct {
	Text  string
	Group Group
	Entry
}

// ValueKind is the type of a built-in value.
type ValueKind string

const (
	Boolean ValueKind = "Boolean"
	Number  ValueKind = "Number"
)

// Value is one built-in value.
type Value struct {
	Text string
	Kind ValueKind
	Entry
}

// holds reports whether the page lists a word or symbol.
func (k Keywords) holds(text string) bool {
	return slices.ContainsFunc(k.Words, func(w Word) bool { return w.Text == text }) ||
		slices.ContainsFunc(k.Operators, func(o Operator) bool { return o.Text == text }) ||
		slices.ContainsFunc(k.Values, func(v Value) bool { return v.Text == text })
}

// holdsLogical reports whether the page lists a logical operator.
func (k Keywords) holdsLogical(text string) bool {
	return slices.ContainsFunc(k.Operators, func(o Operator) bool { return o.Text == text && o.Group == Logical })
}

var (
	roles  = []Role{Opens, Branches, Closes, InsideHeader, StandsAlone}
	groups = []Group{Assignment, Arithmetic, Comparison, Logical}
	kinds  = []ValueKind{Boolean, Number}

	wordRe     = regexp.MustCompile(`^[A-Za-z]+$`)
	operatorRe = regexp.MustCompile(`^([A-Za-z]+|[-+*/<>=]{1,2})$`)
)

// The page's sections that hold a table, and the columns each table starts
// with. The columns of entryColumns follow in all three.
const (
	wordSection     = "Statement words"
	operatorSection = "Operators"
	valueSection    = "Built-in values"
)

var keywordColumns = map[string][]string{
	wordSection:     {"Word", "Block", "Role"},
	operatorSection: {"Operator", "Group"},
	valueSection:    {"Value", "Kind"},
}

// ReadKeywords reads and checks the keywords page at path.
func ReadKeywords(path string) (Keywords, error) {
	return readPage(path, ParseKeywords)
}

// ParseKeywords returns the rows of the keywords page, or an error that names
// the line of the first malformed one.
func ParseKeywords(page string) (Keywords, error) {
	tables, err := keywordTables(page)
	if err != nil {
		return Keywords{}, err
	}
	var keywords Keywords
	if keywords.Words, err = parseWords(tables[wordSection].Rows); err != nil {
		return Keywords{}, err
	}
	// A statement word has one row per block, but no name is in two tables.
	seen := map[string]bool{}
	for _, word := range keywords.Words {
		seen[word.Text] = true
	}
	unique := func(row Row, text string) error {
		if seen[text] {
			return row.errorf("%q is listed twice", text)
		}
		seen[text] = true
		return nil
	}
	for _, row := range tables[operatorSection].Rows {
		operator, err := parseOperator(row)
		if err == nil {
			err = unique(row, operator.Text)
		}
		if err != nil {
			return Keywords{}, err
		}
		keywords.Operators = append(keywords.Operators, operator)
	}
	for _, row := range tables[valueSection].Rows {
		value, err := parseValue(row)
		if err == nil {
			err = unique(row, value.Text)
		}
		if err != nil {
			return Keywords{}, err
		}
		keywords.Values = append(keywords.Values, value)
	}
	return keywords, nil
}

// keywordTables returns the page's three tables by section, their columns
// checked.
func keywordTables(page string) (map[string]Table, error) {
	tables, err := ParseTables(page)
	if err != nil {
		return nil, err
	}
	bySection := map[string]Table{}
	for _, table := range tables {
		own, ok := keywordColumns[table.Section]
		if !ok {
			return nil, fmt.Errorf("line %d: section %q holds a table; no table belongs there", table.Line, table.Section)
		}
		if _, ok := bySection[table.Section]; ok {
			return nil, fmt.Errorf("line %d: section %q holds a second table", table.Line, table.Section)
		}
		if want := slices.Concat(own, entryColumns); !slices.Equal(table.Columns, want) {
			return nil, fmt.Errorf("line %d: the columns of %q are %q, want %q", table.Line, table.Section, table.Columns, want)
		}
		bySection[table.Section] = table
	}
	for _, section := range []string{wordSection, operatorSection, valueSection} {
		if _, ok := bySection[section]; !ok {
			return nil, fmt.Errorf("section %q holds no table", section)
		}
	}
	return bySection, nil
}

func parseWords(rows []Row) ([]Word, error) {
	type place struct{ word, block string }
	var words []Word
	listed := map[place]bool{}
	opened, closed := map[string]bool{}, map[string]bool{}
	for _, row := range rows {
		word, err := parseWord(row)
		if err != nil {
			return nil, err
		}
		if at := (place{word.Text, word.Block}); listed[at] {
			return nil, row.errorf("%q is listed twice in block %q", word.Text, word.Block)
		} else {
			listed[at] = true
		}
		switch word.Role {
		case Opens:
			opened[word.Block] = true
		case Closes:
			if closed[word.Block] {
				return nil, row.errorf("block %q closes twice", word.Block)
			}
			closed[word.Block] = true
		}
		words = append(words, word)
	}
	for i, word := range words {
		if word.Block != "" && !opened[word.Block] {
			return nil, rows[i].errorf("no row opens block %q", word.Block)
		}
		if word.Block != "" && !closed[word.Block] {
			return nil, rows[i].errorf("no row closes block %q", word.Block)
		}
	}
	return words, nil
}

func parseWord(row Row) (Word, error) {
	text, err := row.Code("Word")
	if err != nil {
		return Word{}, err
	}
	if !wordRe.MatchString(text) {
		return Word{}, row.errorf("%q is not a word", text)
	}
	role := Role(row.Cell("Role"))
	if !slices.Contains(roles, role) {
		return Word{}, row.errorf("unknown role %q", role)
	}
	block := ""
	if row.Cell("Block") != None {
		if block, err = row.Code("Block"); err != nil {
			return Word{}, err
		}
	}
	switch {
	case role == StandsAlone && block != "":
		return Word{}, row.errorf("%q stands alone but names a block", text)
	case role != StandsAlone && block == "":
		return Word{}, row.errorf("%q %s a block but names none", text, role)
	case role == Opens && block != text:
		return Word{}, row.errorf("%q opens block %q; a block is named after its opening word", text, block)
	}
	entry, err := row.Entry()
	return Word{text, block, role, entry}, err
}

func parseOperator(row Row) (Operator, error) {
	text, err := row.Code("Operator")
	if err != nil {
		return Operator{}, err
	}
	if !operatorRe.MatchString(text) {
		return Operator{}, row.errorf("%q is not an operator", text)
	}
	group := Group(row.Cell("Group"))
	if !slices.Contains(groups, group) {
		return Operator{}, row.errorf("unknown group %q", group)
	}
	entry, err := row.Entry()
	return Operator{text, group, entry}, err
}

func parseValue(row Row) (Value, error) {
	text, err := row.Code("Value")
	if err != nil {
		return Value{}, err
	}
	if !wordRe.MatchString(text) {
		return Value{}, row.errorf("%q is not a word", text)
	}
	kind := ValueKind(row.Cell("Kind"))
	if !slices.Contains(kinds, kind) {
		return Value{}, row.errorf("unknown kind %q", kind)
	}
	entry, err := row.Entry()
	return Value{text, kind, entry}, err
}
