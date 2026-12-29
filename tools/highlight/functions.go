package highlight

import "pcm-lang/internal/vocabulary"

// FunctionClass returns the token class of a name that the files about
// functions hold. ok is false for one that is no function: a block name, a word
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
