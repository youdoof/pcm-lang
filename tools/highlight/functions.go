package highlight

import (
	"slices"

	"pcm-lang/internal/vocabulary"
)

// Categories of the built-in functions page.
var (
	noFunctionCategories = []string{"Control flow", "Logical operator", "DMIS preprocessor"}
	internalCategories   = []string{"Internal", "Private"}
)

// FunctionClass returns the token class of a row of the built-in functions
// page. ok is false for a row that names no function: a block name, a word
// operator, or a name only the DMIS preprocessor has.
func FunctionClass(f vocabulary.Function) (class Class, ok bool) {
	if slices.Contains(noFunctionCategories, f.Category) {
		return "", false
	}
	if slices.Contains(internalCategories, f.Category) && f.Citation == "" && f.Status == vocabulary.NeitherLabel {
		return InternalFunction, true
	}
	return BuiltInFunction, true
}
