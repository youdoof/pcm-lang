package highlight

import "pcm-lang/internal/vocabulary"

// FunctionClass returns the token class of a row of the built-in functions
// page. ok is false for a row that names no function: a block name, a word
// operator, or a name only the DMIS preprocessor has.
func FunctionClass(f vocabulary.Function) (class Class, ok bool) {
	switch f.Kind {
	case vocabulary.BuiltInFunction:
		return BuiltInFunction, true
	case vocabulary.UndocumentedFunction:
		return UndocumentedFunction, true
	}
	return "", false
}
