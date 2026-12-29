// Package highlight holds what every PCM highlighter shares: the token
// classes and the palette that colours them.
package highlight

// Class names a token class of the highlighting model.
type Class string

// The token classes. This is the one list of them in Go.
const (
	Plain                Class = "plain"
	Number               Class = "number"
	Comment              Class = "comment"
	String               Class = "string"
	LoopKeyword          Class = "loop-keyword"
	ConditionKeyword     Class = "condition-keyword"
	WordOperator         Class = "word-operator"
	Operator             Class = "operator"
	BuiltInValue         Class = "built-in-value"
	BuiltInFunction      Class = "built-in-function"
	UndocumentedFunction Class = "undocumented-function"
	Parameter            Class = "parameter"
	JumpLabel            Class = "jump-label"
	Attribute            Class = "attribute"
)

// Classes returns every token class.
func Classes() []Class {
	return []Class{
		Plain, Number, Comment, String, LoopKeyword, ConditionKeyword,
		WordOperator, Operator, BuiltInValue, BuiltInFunction,
		UndocumentedFunction, Parameter, JumpLabel, Attribute,
	}
}
