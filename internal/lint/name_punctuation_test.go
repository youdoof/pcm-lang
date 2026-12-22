package lint

import "testing"

// TestNamePunctuationAnalyze pins the operands that hold $, : or a comma
// between two name characters (docs/grammar.md, quirk 97): each reads as one
// name, so the slot that holds it is one expression.
func TestNamePunctuationAnalyze(t *testing.T) {
	malformed := []Finding{{1, Error, valueNotExpressionMessage, CheckMalformedValue}}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a dollar sign", "x = a$b", nil},
		{"a colon", "x = a:b", nil},
		{"a comma", "x = a,5", nil},
		{"more than one mark", "x = a$b:c,5", nil},
		{"an operand of an operator", "x = 2 * a$b + 1", nil},
		{"a digit-led operand is no name", "x = 5$b", malformed},
		{"a trailing mark", "x = a$", malformed},
		{"two marks together", "x = a$:b", malformed},
		{"a blank after the mark", "x = a, 5", malformed},
		{"a blank before the mark", "x = a $b", malformed},
		{"a decimal point after the mark", "x = a,5.5", malformed},
		{"another character", "x = a#b", malformed},
		{"a logical word starts no name", "x = c and and$b", malformed},
		{"a comma separates call arguments", "x = max(a$b,5)", nil},
		{"an empty argument after the comma", "x = max(a$b,)", malformed},
		{"two operands in an argument", "x = max(a$b,5 c)", malformed},
		{"a comma before a broken argument", "x = max(a$b,5$c)", malformed},
		{"a comma in a group inside an argument", "x = max((a,5), 2)", nil},
		{"a comma in an index inside an argument", "x = max(p[a,5], 2)", nil},
		{"an argument after a nested call", "x = max(mod(a$b,5),5$c)", malformed},
		{"a name written as an index", "x = p[a$b]", nil},
		{"an indexed name", "x = a$b[1]", nil},
		{"a property read from the name", "x = a$b.c", nil},
		{"a property's own name", "x = a.b$c", malformed},
		{"a called name", "x = a$b(1)", malformed},
		{"a called name after a comma", "x = a,max(1, 2)", malformed},
		{"a command line's argument", "message(a$b)", nil},
		{"a command line that is one name", "a:b", nil},
		{"a jump label keeps its reading", "goto a$b\nx = 1\na$b:", nil},
		{"an if condition", "if a$b > 1 then\nendif", nil},
		{"an until condition", "repeat\nx = x + 1\nuntil x > a:b", nil},
		{"a selectCase test", "selectCase a,5\ncase 1\nx = 1\nendSelect", nil},
		{"a broken condition beside the name", "if a$b > then\nendif", []Finding{
			{1, Error, "The condition of this if header, a$b >, is not one expression. Write the condition as one expression, such as count > 0.", CheckMalformedCondition},
		}},
		{"for header fields", "for i = a$b to a:b step a,5\nnext i", nil},
		{"a for header fault after the name", "for i = a$b to 5 x\nnext i", []Finding{
			{1, Error, "The end value of this for header, 5 x, is not one expression. Write the header as for index = start to end, with an optional step increment.", CheckMalformedForHeader},
		}},
		{"a for index is no read", "for a$b = 1 to 3\nnext i", []Finding{
			{1, Error, "This for header does not start with an index name and =. Write the header as for index = start to end, with an optional step increment.", CheckMalformedForHeader},
		}},
		{"another fault on the line", "x = a$b c", malformed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, got, test.want)
		})
	}
}
