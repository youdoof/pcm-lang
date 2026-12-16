package lint

import "testing"

// gluedLogicalWordAt spells quirk 81 out in full, so the table pins the
// wording the guide documents: the word as written and its left neighbor.
func gluedLogicalWordAt(line int, word, neighbor string) Finding {
	return Finding{line, Error, "The " + word + " is glued to the " + neighbor + " on its left, so it is not a logical word: and and or are operators only after a space. Put a space before the " + word + ".", CheckGluedLogicalWord}
}

// TestGluedLogicalWordFindings runs the whole default analysis, so each case
// pins the line's complete output, including the quirks that share it.
func TestGluedLogicalWordFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"an and glued to a closing parenthesis", "x = (a > 0)and(b > 0)", []Finding{gluedLogicalWordAt(1, "and", ")")}},
		{"an or glued to a group with a spaced right side", "x = (a)or b", []Finding{gluedLogicalWordAt(1, "or", ")")}},
		{"an and glued to an index", "x = list[1]and b", []Finding{gluedLogicalWordAt(1, "and", "]")}},
		{"an or glued to a closing quote", "x = \"a\"or b", []Finding{gluedLogicalWordAt(1, "or", "\"")}},
		{"an and after a tab", "x = a\tand b", []Finding{gluedLogicalWordAt(1, "and", "tab")}},
		{"a word in capitals keeps its spelling", "x = (a)OR(b)", []Finding{gluedLogicalWordAt(1, "OR", ")")}},
		{"an and glued inside a group", "x = ((a)and b)", []Finding{gluedLogicalWordAt(1, "and", ")")}},
		{"an and glued inside a call argument", "x = sin((a)and b)", []Finding{gluedLogicalWordAt(1, "and", ")")}},
		{"an and glued in an if condition", "if (a > 0)and(b > 0) then\nendif", []Finding{gluedLogicalWordAt(1, "and", ")")}},
		{"an or glued in an until condition", "repeat\nuntil (a > 0)or(b > 0)", []Finding{gluedLogicalWordAt(2, "or", ")")}},
		{"an and glued in a selectCase test", "selectCase (a)and b\ncase 1\nendSelect", []Finding{gluedLogicalWordAt(1, "and", ")")}},
		{"an and glued in a for field", "for i = 1 to (n)and m\nnext i", []Finding{gluedLogicalWordAt(1, "and", ")")}},
		{"an and glued in a case value", "selectCase t\ncase (a)and b\nendSelect", []Finding{gluedLogicalWordAt(2, "and", ")")}},
		{"an and glued in a target index", "m[list[1]and b] = 1", []Finding{gluedLogicalWordAt(1, "and", "]")}},
		{"the first glued word on a line is the one finding", "x = (a)and(b)or(c)", []Finding{gluedLogicalWordAt(1, "and", ")")}},
		{"a glued word after a spaced one", "x = a and (b)or c", []Finding{gluedLogicalWordAt(1, "or", ")")}},
		// A word glued only on its right, or with a space on its left, is an
		// operator; so is a glued not, which quirk 79 already names.
		{"a word glued on its right is silent", "x = (a > 0) and(b > 0)", nil},
		{"a spaced word is silent", "x = (a > 0) and (b > 0)", nil},
		{"a spaced word in capitals is silent", "x = a AND b", nil},
		{"a name holding a logical word is silent", "x = sand + order", nil},
		{"a not glued to an operator stays with quirk 79", "x = a ==not b", []Finding{notAfterOperatorAt(1, "==", "a == (not b)")}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
