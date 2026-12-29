package highlight

import "pcm-lang/internal/vocabulary"

// FunctionClass returns the token class of a row of the built-in functions
// page. ok is false for a row that names no function: a block name, a word
// operator, a name only the DMIS preprocessor has, or one that the build lists
// outside its function tables.
func FunctionClass(f vocabulary.Function) (class Class, ok bool) {
	if vocabulary.OutsideTables[f.Name] {
		return "", false
	}
	switch f.Kind {
	case vocabulary.BuiltInFunction:
		return BuiltInFunction, true
	case vocabulary.UndocumentedFunction:
		return UndocumentedFunction, true
	}
	return "", false
}
