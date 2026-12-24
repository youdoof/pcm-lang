package vocabulary

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// Attribute is one row of docs/reference/attributes.md: a name written after
// a dot and the functions the manual lists it for. A name has a row for each
// meaning, so it can be in several.
type Attribute struct {
	Name        string
	Functions   []string // names on the built-in functions page
	Description string
	Citation    string
	Status      Status
	Notes       string // "" when the cell holds a dash
}

// ReadAttributes reads and checks the attributes page at path.
func ReadAttributes(path string) ([]Attribute, error) {
	page, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	attributes, err := ParseAttributes(string(page))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return attributes, nil
}

var (
	attributeColumns = []string{"Attribute", "Functions", "Description", "Manual citation", "Evidence status", "Notes"}

	nameRe      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
	functionsRe = regexp.MustCompile("^`[A-Za-z0-9]+`(, `[A-Za-z0-9]+`)*$")
)

// ParseAttributes returns the rows of every table of the attributes page, in
// page order, or an error that names the line of the first malformed one. It
// cannot tell whether a function exists: the functions page says that.
func ParseAttributes(page string) ([]Attribute, error) {
	tables, err := ParseTables(page)
	if err != nil {
		return nil, err
	}
	if len(tables) == 0 {
		return nil, errors.New("the page holds no table")
	}
	type use struct{ name, function string }
	listed := map[use]bool{}
	var attributes []Attribute
	for _, table := range tables {
		if !slices.Equal(table.Columns, attributeColumns) {
			return nil, fmt.Errorf("line %d: the columns of %q are %q, want %q", table.Line, table.Section, table.Columns, attributeColumns)
		}
		for _, row := range table.Rows {
			attribute, err := parseAttribute(row)
			if err != nil {
				return nil, err
			}
			for _, function := range attribute.Functions {
				if at := (use{attribute.Name, function}); listed[at] {
					return nil, row.errorf("%q is listed twice for %q", attribute.Name, function)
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
	if !nameRe.MatchString(name) {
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
	switch {
	case notes == None:
		notes = ""
	case !strings.HasSuffix(notes, "."):
		return Attribute{}, row.errorf("Notes: want a sentence or a dash, got %q", notes)
	}
	return Attribute{name, functions, description, citation, status, notes}, nil
}
