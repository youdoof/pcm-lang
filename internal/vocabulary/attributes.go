package vocabulary

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Attribute is one row of docs/reference/attributes.md: a name written after
// a dot, and either the functions the manual lists it for or the kind of values
// that has it. A name has a row for each meaning, so it can be in several.
type Attribute struct {
	Name        string
	Functions   []string // names of built-in functions; none when the manual lacks it
	Description string
	Citation    string // "" when the manual lacks it, as Status and Notes
	Status      Label
	Notes       string // "" when the cell holds a dash
	Values      string // one of valueSections, or "" for a row of the manual's
	Unsure      bool   // the row says Not tested or Not verified; without that, Values are known from use
}

// ReadAttributes reads and checks the attributes page at path.
func ReadAttributes(path string) ([]Attribute, error) {
	return readPage(path, ParseAttributes)
}

var (
	attributeColumns = []string{"Attribute", "Functions", "Description", "Manual citation", "Evidence status", "Notes"}

	// The tables of what the manual lacks: the headings they stand under, each
	// a kind of value, and their columns. The last two hold an example.
	valueSections = []string{"Strings", "Numbers", "Booleans", "Lists"}
	valueColumns  = []string{"Attribute", "What it gives", "`foo`", "Result"}

	notVerifiedRe = regexp.MustCompile(`\*\*Not verified:\*\* \S`)
	anyMarkRe     = regexp.MustCompile(`(?i)not (tested|verified)`)

	attributeNameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
	functionsRe     = regexp.MustCompile("^`[A-Za-z0-9_]+`(, `[A-Za-z0-9_]+`)*$")
)

// notTested is all that What it gives says in a row nobody has tried.
const notTested = "**" + string(NotTested) + "**"

// ParseAttributes returns the rows of every table of the attributes page, in
// page order, or an error that names the line of the first malformed one. It
// cannot tell whether a function exists: ReadFunctionSet says that.
func ParseAttributes(page string) ([]Attribute, error) {
	tables, err := ParseTables(page)
	if err != nil {
		return nil, err
	}
	if len(tables) == 0 {
		return nil, errors.New("the page holds no table")
	}
	type use struct{ name, owner string } // of a function, or a kind of values
	listed := map[use]bool{}
	var attributes []Attribute
	for _, table := range tables {
		columns, parse := attributeColumns, parseAttribute
		if slices.Contains(valueSections, table.Section) {
			columns, parse = valueColumns, parseValueAttribute
		}
		if !slices.Equal(table.Columns, columns) {
			return nil, fmt.Errorf("line %d: the columns of %q are %q, want %q", table.Line, table.Section, table.Columns, columns)
		}
		for _, row := range table.Rows {
			attribute, err := parse(row)
			if err != nil {
				return nil, err
			}
			owners, preposition := attribute.Functions, "for"
			if len(owners) == 0 {
				attribute.Values = table.Section
				owners, preposition = []string{table.Section}, "under"
			}
			for _, owner := range owners {
				if at := (use{attribute.Name, owner}); listed[at] {
					return nil, row.errorf("%q is listed twice %s %q", attribute.Name, preposition, owner)
				} else {
					listed[at] = true
				}
			}
			attributes = append(attributes, attribute)
		}
	}
	return attributes, nil
}

func parseAttribute(row Row) (Attribute, error) {
	name, err := row.Code("Attribute")
	if err != nil {
		return Attribute{}, err
	}
	if !attributeNameRe.MatchString(name) {
		return Attribute{}, row.errorf("%q is not an attribute name", name)
	}
	cell := row.Cell("Functions")
	if !functionsRe.MatchString(cell) {
		return Attribute{}, row.errorf("Functions: want code spans joined by commas, got %q", cell)
	}
	functions := strings.Split(strings.ReplaceAll(cell, "`", ""), ", ")
	description := row.Cell("Description")
	if !strings.HasSuffix(description, ".") {
		return Attribute{}, row.errorf("Description: want one sentence, got %q", description)
	}
	citation, status, err := row.Evidence()
	if err != nil {
		return Attribute{}, err
	}
	if citation == "" {
		return Attribute{}, row.errorf("an attribute needs a manual citation: the page lists only names the manual gives")
	}
	notes := row.Cell("Notes")
	if notes != None && !strings.HasSuffix(notes, ".") {
		return Attribute{}, row.errorf("Notes: want a sentence or a dash, got %q", notes)
	}
	return Attribute{
		Name: name, Functions: functions, Description: description,
		Citation: citation, Status: status, Notes: textOf(notes),
	}, nil
}

// parseValueAttribute reads a row of the tables under valueSections.
func parseValueAttribute(row Row) (Attribute, error) {
	code, err := row.Code("Attribute")
	if err != nil {
		return Attribute{}, err
	}
	name, dotted := strings.CutPrefix(code, ".")
	if !dotted || !attributeNameRe.MatchString(name) {
		return Attribute{}, row.errorf("%q is not an attribute name with its dot", code)
	}
	description, value, result := row.Cell("What it gives"), row.Cell("`foo`"), row.Cell("Result")
	attribute := Attribute{Name: name, Description: description}
	if description == notTested {
		if value != "" || result != "" {
			return Attribute{}, row.errorf("a row that is %s has no example", notTested)
		}
		attribute.Unsure = true
		return attribute, nil
	}
	// A mark written any other way must not pass for a row known from use.
	for _, cell := range []string{description, value, result} {
		if anyMarkRe.MatchString(notVerifiedRe.ReplaceAllString(cell, "")) {
			return Attribute{}, row.errorf("want %s alone in What it gives, or **Not verified:** and what is open, got %q", notTested, cell)
		}
		attribute.Unsure = attribute.Unsure || notVerifiedRe.MatchString(cell)
	}
	if !strings.HasSuffix(description, ".") {
		return Attribute{}, row.errorf("What it gives: want sentences, got %q", description)
	}
	if (value == "") != (result == "") || value == "" && !attribute.Unsure {
		return Attribute{}, row.errorf("want a value and its result; only a row that is not verified can leave out both")
	}
	return attribute, nil
}
