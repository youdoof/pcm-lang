package lint

import (
	"fmt"
	"testing"
)

func TestFunctionDefinitionAnalyze(t *testing.T) {
	unclosed := func(line int) Finding {
		return Finding{line, Error, functionDefinitionUnclosedMessage, CheckUnclosedFunction}
	}
	endInside := func(line, endLine int, block string) Finding {
		return Finding{line, Error, fmt.Sprintf("The defineFunctionEnd at line %d is inside %s, so it never closes the function definition opened here, and the lines after it are collected into the function instead of running. Write defineFunctionEnd(value) on the definition's own level instead.", endLine, block), CheckFunctionEndInBlock}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a paired definition", "defineFunctionStart(\"SUM\")\nC = A + B\ndefineFunctionEnd(C)", nil},
		{"an opener with no end", "defineFunctionStart(\"SUM\")\nC = A + B", []Finding{unclosed(1)}},
		{"an opener on the last line", "x = 1\ndefineFunctionStart(\"SUM\")", []Finding{unclosed(2)}},
		{"an opener inside an assignment value", "f = defineFunctionStart(\"SUM\")\nC = 1", []Finding{unclosed(1)}},
		{"an end inside an assignment value closes", "defineFunctionStart(\"SUM\")\nC = 1\nr = defineFunctionEnd(C)", nil},
		{"an end on the opener's line closes", "x = defineFunctionStart(\"F\") + defineFunctionEnd(0)", nil},
		{"a second opener is part of the open definition", "defineFunctionStart(\"A\")\ndefineFunctionStart(\"B\")\nx = 1", []Finding{unclosed(1)}},
		{"the first end closes; a later stray end is silent", "defineFunctionStart(\"A\")\nx = 1\ndefineFunctionEnd(x)\ndefineFunctionEnd(x)", nil},
		{"a stray end alone is silent", "defineFunctionEnd(0)", nil},
		{"a later definition after a paired one", "defineFunctionStart(\"A\")\ndefineFunctionEnd(0)\ndefineFunctionStart(\"B\")", []Finding{unclosed(3)}},
		{"the opener's name is exact-case", "definefunctionStart(\"A\")\nx = 1", []Finding{
			{1, Error, "definefunctionStart is not a PCM function name, and PCM names are case-sensitive. Write the function as defineFunctionStart.", CheckMiscasedFunction},
		}},
		{"the end's name is exact-case", "defineFunctionStart(\"A\")\ndefinefunctionEnd(0)", []Finding{
			unclosed(1),
			{2, Error, "definefunctionEnd is not a PCM function name, and PCM names are case-sensitive. Write the function as defineFunctionEnd.", CheckMiscasedFunction},
		}},
		{"a quoted name is not a call", "label = \"defineFunctionStart(1)\"", nil},
		{"a quoted end is not a call", "defineFunctionStart(\"A\")\nlabel = \"defineFunctionEnd(0)\"", []Finding{unclosed(1)}},
		{"an opener inside an if, ended after it", "if ready then\ndefineFunctionStart(\"A\")\nx = 1\nendif\ndefineFunctionEnd(x)", nil},
		{"an opener inside an if, ended inside it", "if ready then\ndefineFunctionStart(\"A\")\nx = 1\ndefineFunctionEnd(x)\nendif", nil},
		{"an opener inside an if with no end", "if ready then\ndefineFunctionStart(\"A\")\nendif\nx = 1", []Finding{unclosed(2)}},
		{"an end inside a later if", "defineFunctionStart(\"A\")\nif a then\ndefineFunctionEnd(0)\nendif",
			[]Finding{endInside(1, 3, "the if at line 2")}},
		{"an end inside an else branch", "defineFunctionStart(\"A\")\nif a then\nx = 1\nelse\ndefineFunctionEnd(0)\nendif",
			[]Finding{endInside(1, 5, "the else branch of the if at line 2")}},
		{"an end in the other branch of the opener's if", "if a then\ndefineFunctionStart(\"A\")\nelse\ndefineFunctionEnd(0)\nendif",
			[]Finding{endInside(2, 4, "the else branch of the if at line 1")}},
		{"an end inside a sibling block of the opener's", "if a then\ndefineFunctionStart(\"A\")\nendif\nif b then\ndefineFunctionEnd(0)\nendif",
			[]Finding{endInside(2, 5, "the if at line 4")}},
		{"an end inside a for", "defineFunctionStart(\"A\")\nfor i = 1 to 3\ndefineFunctionEnd(i)\nnext i",
			[]Finding{endInside(1, 3, "the for at line 2")}},
		{"an end inside a repeat", "defineFunctionStart(\"A\")\nrepeat\ndefineFunctionEnd(0)\nuntil done",
			[]Finding{endInside(1, 3, "the repeat at line 2")}},
		{"an end inside a case branch", "defineFunctionStart(\"A\")\nselectCase x\ncase 1\ndefineFunctionEnd(0)\nendSelect",
			[]Finding{endInside(1, 4, "the selectCase at line 2")}},
		{"an end in another case branch than the opener's", "selectCase x\ncase 1\ndefineFunctionStart(\"A\")\ncase 2\ndefineFunctionEnd(0)\nendSelect",
			[]Finding{endInside(3, 5, "the case at line 4")}},
		{"an end in a caseElse branch", "selectCase x\ncase 1\ndefineFunctionStart(\"A\")\ncaseElse\ndefineFunctionEnd(0)\nendSelect",
			[]Finding{endInside(3, 5, "the caseElse at line 4")}},
		{"the first nested end is named", "defineFunctionStart(\"A\")\nif a then\ndefineFunctionEnd(0)\nendif\nif b then\ndefineFunctionEnd(1)\nendif",
			[]Finding{endInside(1, 3, "the if at line 2")}},
		{"a nested end before a reachable one is silent", "defineFunctionStart(\"A\")\nif a then\ndefineFunctionEnd(0)\nendif\ndefineFunctionEnd(1)", nil},
		{"an end inside a body block that never closes", "defineFunctionStart(\"A\")\nif a then\nx = 1\ndefineFunctionEnd(x)", []Finding{
			endInside(1, 4, "the if at line 2"),
			{2, Error, "Missing endif for this if block.", CheckUnclosedBlock},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
