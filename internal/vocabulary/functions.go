package vocabulary

import (
	"fmt"
	"regexp"
	"strings"
)

// Function is what the generated files are made from: a name, and what its
// function file or its row in other-names.md says about it. A field is empty when
// nothing is recorded.
type Function struct {
	Group       string
	Task        string // within the group; only a name with a function file has one
	Name        string // a function, or another name Kind tells apart
	Kind        FunctionKind
	Calls       []string // the call forms, in the notation checkCall describes
	Arguments   []FunctionValue
	Repeats     int            // how many arguments a last ... repeats together; 0 for one
	Returns     *FunctionValue // without a name; nil when it returns nothing or nobody knows
	Labels      []Label        // of the card: the calls, the arguments and what it returns; only a name with a function file has them
	Manual      string         // the pages
	Evidence    string         // the path of the evidence file in the docs folder; empty when there is none
	Description string
	Warning     string // what the function can destroy or move; only a function file has one
	OwnFile     bool   // the name has a function file, and so a page on the docs site
	Outside     bool   // no call reaches the name; see OtherName
}

// FunctionValue is an argument of a function, or what it returns, which has no
// name. The generated files hold it in this form.
type FunctionValue struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
	Text string `json:"text"` // Markdown; its links are relative to docs/reference/
}

// FunctionKind says what a name is. Most are functions; the pages also record
// the other names the build knows.
type FunctionKind string

const (
	BuiltInFunction      FunctionKind = "built-in function"
	UndocumentedFunction FunctionKind = "undocumented function" // GLOSSARY.md defines it
	BlockName            FunctionKind = "block name"            // such as for_next
	WordOperator         FunctionKind = "word operator"
	PreprocessorName     FunctionKind = "DMIS preprocessor name"
)

var (
	nameRe      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	parameterRe = regexp.MustCompile(`^(?:([a-z][A-Za-z0-9]*)|\[([a-z][A-Za-z0-9]*)\])$`)
	attributeRe = regexp.MustCompile(`^(\.[A-Za-z][A-Za-z0-9]*)?$`)
)

// textOf returns the text of a cell, "" when it holds a dash.
func textOf(cell string) string {
	if cell == None {
		return ""
	}
	return cell
}

// checkCall checks one call form against the notation: parameters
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
