package vocabulary

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// OtherNames holds the rows of docs/reference/other-names.md, in page order:
// the names CALYPSO knows that have no function file.
type OtherNames struct {
	Path  string
	Names []OtherName
}

// OtherName is one of them.
type OtherName struct {
	Name        Field
	Kind        FunctionKind
	Group       string // one of the groups in function-groups.md
	Description string // "" when nobody knows what it does
	Status      Status
	Notes       string // Markdown; its links are relative to docs/reference/
	Outside     bool   // no call reaches it, because the main function tables lack it
}

// Errorf returns an error that names the page and a line of it.
func (o OtherNames) Errorf(line int, format string, args ...any) error {
	return pageErrorf(o.Path, line, format, args...)
}

// The sections of the page. Each says what kind of names its tables hold.
const (
	undocumentedSection = "Undocumented functions"
	dmisNamesSection    = "DMIS names"
	wordOperatorSection = "Word operators"
	blockNameSection    = "Block names"
)

var otherSections = []string{undocumentedSection, dmisNamesSection, wordOperatorSection, blockNameSection}

// The columns of a table, in any order. One that says the same for every row
// can be left out: a table without Description has none, one without Evidence
// status has no labels, and one without Callable holds nothing that speaks against
// a call.
var (
	otherColumns         = []string{"Name", "Group", "Notes"}
	otherOptionalColumns = []string{"Description", "Evidence status", "Callable"}
)

// What the column Callable says of a name that no call reaches. Any other name
// has None there.
const (
	notCallable      = "no"
	preprocessorOnly = "DMIS preprocessor only"
)

// ReadOtherNames reads and checks the page of other names at path.
func ReadOtherNames(path string) (OtherNames, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return OtherNames{}, err
	}
	return ParseOtherNames(path, string(content))
}

// ParseOtherNames reads and checks the content of the page of other names at
// path. The error names the page and the line of the first fault.
func ParseOtherNames(path, content string) (OtherNames, error) {
	page := OtherNames{Path: path}
	tables, err := ParseTables(content)
	if err != nil {
		return OtherNames{}, fmt.Errorf("%s: %w", path, err)
	}
	for _, table := range tables {
		if err := checkOtherTable(table); err != nil {
			return OtherNames{}, pageErrorf(path, table.Line, "%w", err)
		}
		for _, row := range table.Rows {
			name, err := parseOtherName(table, row)
			if err != nil {
				return OtherNames{}, fmt.Errorf("%s: %w", path, err)
			}
			page.Names = append(page.Names, name)
		}
	}
	return page, nil
}

// checkOtherTable checks where a table stands and which columns it has.
func checkOtherTable(table Table) error {
	if !slices.Contains(otherSections, table.Section) {
		return fmt.Errorf(`a table stands under %q, want one of "%s"`, table.Section, strings.Join(otherSections, `", "`))
	}
	for i, column := range table.Columns {
		switch {
		case !slices.Contains(otherColumns, column) && !slices.Contains(otherOptionalColumns, column):
			last := len(otherOptionalColumns) - 1
			return fmt.Errorf("unknown column %q; want %s, and %s or %s if need be", column, strings.Join(otherColumns, ", "),
				strings.Join(otherOptionalColumns[:last], ", "), otherOptionalColumns[last])
		case slices.Contains(table.Columns[:i], column):
			return fmt.Errorf("the column %q is there twice", column)
		}
	}
	for _, column := range otherColumns {
		if !slices.Contains(table.Columns, column) {
			return fmt.Errorf("the column %q is missing", column)
		}
	}
	return nil
}

func parseOtherName(table Table, row Row) (OtherName, error) {
	// optional returns a cell of a column that the table may lack.
	optional := func(column, otherwise string) string {
		if !slices.Contains(table.Columns, column) {
			return otherwise
		}
		return row.Cell(column)
	}
	text, err := row.Code("Name")
	if err != nil {
		return OtherName{}, err
	}
	description := optional("Description", None)
	name := OtherName{
		Name:        Field{text, row.Line},
		Group:       row.Cell("Group"),
		Description: textOf(description),
		Status:      Status(optional("Evidence status", None)),
		Notes:       textOf(row.Cell("Notes")),
	}
	switch name.Status {
	case None:
		name.Status = NeitherLabel
	case Documented, Observed, KnownFromUse, NotTested:
	default:
		return OtherName{}, row.errorf("Evidence status: want %s, %s, %s, %s or %s, got %q", Documented, Observed, KnownFromUse, NotTested, None, name.Status)
	}
	callable := optional("Callable", None)
	name.Outside = callable != None
	switch table.Section {
	case undocumentedSection:
		name.Kind = UndocumentedFunction
	case dmisNamesSection:
		name.Kind = BuiltInFunction
		if callable == preprocessorOnly {
			name.Kind = PreprocessorName
		}
	case wordOperatorSection:
		name.Kind = WordOperator
	case blockNameSection:
		name.Kind = BlockName
	}
	function := name.Kind != WordOperator && name.Kind != BlockName
	switch {
	case !nameRe.MatchString(text):
		return OtherName{}, row.errorf("%q is not a name", text)
	case name.Group == "" || name.Group == None:
		return OtherName{}, row.errorf("Group: want the name of a group")
	case row.Cell("Notes") == "":
		return OtherName{}, row.errorf("Notes: the cell is empty")
	case description != None && !strings.HasSuffix(description, "."):
		return OtherName{}, row.errorf("Description: want one sentence or %s, got %q", None, description)
	case description != None && name.Status == NeitherLabel:
		return OtherName{}, row.errorf("Description: a name without an evidence status has none")
	case description != None && name.Status == NotTested:
		return OtherName{}, row.errorf("Description: a name that is not tested has none")
	case function && name.Status == Documented:
		return OtherName{}, row.errorf("the manual documents %q, so it needs a file of its own", text)
	case !function && name.Status == NeitherLabel:
		return OtherName{}, row.errorf("%q needs an evidence status", text)
	case !function && name.Status == NotTested:
		return OtherName{}, row.errorf("%q is no function, so it cannot be %q", text, NotTested)
	case callable != None && callable != notCallable && callable != preprocessorOnly:
		return OtherName{}, row.errorf("Callable: want %s, %s or %s, got %q", notCallable, preprocessorOnly, None, callable)
	case callable == preprocessorOnly && table.Section != dmisNamesSection:
		return OtherName{}, row.errorf("a name that only the DMIS preprocessor has stands under %q", dmisNamesSection)
	}
	return name, nil
}
