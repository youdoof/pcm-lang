package vocabulary

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Function is one row of docs/reference/builtins.md. A field is empty when its
// cell holds a dash.
type Function struct {
	Line        int
	Section     string // the group: the ## or ### heading above the row
	Name        string // a function, or another name Kind tells apart
	Kind        FunctionKind
	Calls       []string // the call forms, in the page's notation
	Description string
	Category    string
	Citation    string
	Status      Status
	Notes       string
	OwnFile     bool // the name links to the function's own file, functions/<name>.md
	Outside     bool // no call reaches the name; see OutsideTables
}

// FunctionKind says what a row of the functions page names. Most rows name a
// function; the page also records the other names the build knows.
type FunctionKind string

const (
	BuiltInFunction      FunctionKind = "built-in function"
	UndocumentedFunction FunctionKind = "undocumented function" // GLOSSARY.md defines it
	BlockName            FunctionKind = "block name"            // such as for_next
	WordOperator         FunctionKind = "word operator"
	PreprocessorName     FunctionKind = "DMIS preprocessor name"
)

// The sections of the functions page that code names.
const (
	PrivateSection      = "Private"
	InternalSection     = "Internal"
	ControlFlowSection  = "Conditions / Loops"
	DMISSection         = "DMIS"
	PreprocessorSection = "DMIS Preprocessor"
)

// wordOperators are operators wherever the page lists them.
var wordOperators = []string{"and", "or", "not"}

// functionKind is the one place that decides what a row names. The category
// has no say: it is prose for the reader.
func functionKind(section, name, citation string) FunctionKind {
	switch {
	case slices.Contains(wordOperators, name):
		return WordOperator
	case section == ControlFlowSection:
		return BlockName
	case section == PreprocessorSection:
		return PreprocessorName
	case citation == "" && section != DMISSection:
		return UndocumentedFunction
	}
	return BuiltInFunction
}

// functionColumns are the columns every table of names has, in any order.
var functionColumns = []string{"Name", "Call", "Description", "Category", "Manual citation", "Evidence status", "Notes"}

var (
	nameRe      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	namedLinkRe = regexp.MustCompile("^\\[`([^`]+)`\\]\\(([^()]*)\\)$")
	parameterRe = regexp.MustCompile(`^(?:([a-z][A-Za-z0-9]*)|\[([a-z][A-Za-z0-9]*)\])$`)
	attributeRe = regexp.MustCompile(`^(\.[A-Za-z][A-Za-z0-9]*)?$`)
)

// countsSection is the one section whose table holds no names.
const countsSection = "Counts"

// OutsideTables names the rows filed in a function group that are not in the
// function tables themselves, so no call reaches them. The page notes each one.
// not is no such row: the build's math table has it.
var OutsideTables = map[string]bool{
	"and":               true,
	"defineCFAttribute": true,
	"or":                true,
}

// ReadFunctions reads and checks the functions page at path.
func ReadFunctions(path string) ([]Function, error) {
	return readPage(path, ParseFunctions)
}

// ParseFunctions returns the rows of the functions page in page order, or an
// error that names the line of the first malformed one.
func ParseFunctions(page string) ([]Function, error) {
	tables, err := ParseTables(page)
	if err != nil {
		return nil, err
	}
	var functions []Function
	for _, table := range tables {
		if table.Section == countsSection && !slices.Contains(table.Columns, "Name") {
			continue
		}
		if !slices.Equal(slices.Sorted(slices.Values(table.Columns)), slices.Sorted(slices.Values(functionColumns))) {
			return nil, fmt.Errorf("line %d: the columns of %q are %q, want %q", table.Line, table.Section, table.Columns, functionColumns)
		}
		for _, row := range table.Rows {
			function, err := parseFunction(row)
			if err != nil {
				return nil, err
			}
			function.Section = table.Section
			function.Kind = functionKind(table.Section, function.Name, function.Citation)
			function.Outside = OutsideTables[function.Name] || function.Kind == PreprocessorName
			functions = append(functions, function)
		}
	}
	return functions, nil
}

func parseFunction(row Row) (Function, error) {
	name, ownFile, err := parseName(row)
	if err != nil {
		return Function{}, err
	}
	if !nameRe.MatchString(name) {
		return Function{}, row.errorf("%q is not a name", name)
	}
	calls, err := parseCalls(row, name)
	if err != nil {
		return Function{}, err
	}
	description := row.Cell("Description")
	if description != None && !strings.HasSuffix(description, ".") {
		return Function{}, row.errorf("Description: want one sentence or %s, got %q", None, description)
	}
	for _, column := range []string{"Category", "Notes"} {
		if row.Cell(column) == "" {
			return Function{}, row.errorf("%s: the cell is empty", column)
		}
	}
	citation, status, err := row.Evidence()
	switch {
	case err != nil:
		return Function{}, err
	case calls != nil && citation == "":
		return Function{}, row.errorf("Call: a call form needs a manual citation")
	case description != None && status == NeitherLabel:
		return Function{}, row.errorf("Description: a row with status %q has none", status)
	}
	return Function{
		Line:        row.Line,
		Name:        name,
		Calls:       calls,
		Description: textOf(description),
		Category:    textOf(row.Cell("Category")),
		Citation:    citation,
		Status:      status,
		Notes:       textOf(row.Cell("Notes")),
		OwnFile:     ownFile,
	}, nil
}

// parseName returns the name of a row, and whether it links to the function's
// own file.
func parseName(row Row) (name string, ownFile bool, err error) {
	m := namedLinkRe.FindStringSubmatch(row.Cell("Name"))
	if m == nil {
		name, err = row.Code("Name")
		return name, false, err
	}
	if want := "functions/" + m[1] + ".md"; m[2] != want {
		return "", false, row.errorf("Name: want a link to %s, got %q", want, m[2])
	}
	return m[1], true, nil
}

// textOf returns the text of a cell, "" when it holds a dash.
func textOf(cell string) string {
	if cell == None {
		return ""
	}
	return cell
}

// parseCalls returns the call forms of a row, or none when the cell holds a
// dash. Forms are code spans joined by <br>.
func parseCalls(row Row, name string) ([]string, error) {
	cell := row.Cell("Call")
	if cell == None {
		return nil, nil
	}
	var calls []string
	for _, span := range strings.Split(cell, "<br>") {
		m := codeRe.FindStringSubmatch(span)
		if m == nil {
			return nil, row.errorf("Call: want code spans joined by <br>, got %q", cell)
		}
		if err := checkCall(m[1], name); err != nil {
			return nil, row.errorf("Call: %v", err)
		}
		if slices.Contains(calls, m[1]) {
			return nil, row.errorf("Call: `%s` is listed twice", m[1])
		}
		calls = append(calls, m[1])
	}
	return calls, nil
}

// checkCall checks one call form against the page's notation: parameters
// separated by a comma and a space, [name] for an optional one, a last ... that
// repeats the one before it, and an optional .attribute after the call.
func checkCall(call, name string) error {
	rest, ok := strings.CutPrefix(call, name+"(")
	if !ok {
		return fmt.Errorf("`%s` does not call `%s`", call, name)
	}
	list, attribute, ok := strings.Cut(rest, ")")
	if !ok {
		return fmt.Errorf("`%s` has no closing parenthesis", call)
	}
	if !attributeRe.MatchString(attribute) {
		return fmt.Errorf("`%s` ends with %q; only an .attribute may follow the call", call, attribute)
	}
	if list == "" {
		return nil
	}
	parameters := strings.Split(list, ", ")
	seen := map[string]bool{}
	for i, parameter := range parameters {
		if parameter == "..." {
			if i == 0 || i != len(parameters)-1 {
				return fmt.Errorf("`%s`: ... repeats the parameter before it and comes last", call)
			}
			break
		}
		m := parameterRe.FindStringSubmatch(parameter)
		if m == nil {
			return fmt.Errorf("%q is not a parameter: want name or [name], in camelCase, separated by a comma and a space", parameter)
		}
		if seen[m[1]+m[2]] {
			return fmt.Errorf("%q is named twice in `%s`", m[1]+m[2], call)
		}
		seen[m[1]+m[2]] = true
	}
	return nil
}
