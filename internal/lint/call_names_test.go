package lint

import "testing"

// Quirks 52 and 53: a call whose name is not in the builtin catalog, and a
// call that spells a catalog name in another case. Each case pins the
// line's full findings.
func TestCallNamesAnalyze(t *testing.T) {
	unknown := func(line int, name string) Finding {
		return Finding{line, Error, name + " is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented.", CheckUnknownFunction}
	}
	miscased := func(line int, name, catalog string) Finding {
		return Finding{line, Error, name + " is not a PCM function name, and PCM names are case-sensitive. Write the function as " + catalog + ".", CheckMiscasedFunction}
	}
	tests := []struct {
		name    string
		source  string
		options Options
		want    []Finding
	}{
		{"an unknown name in a value", "total = nosuch(1)", Options{}, []Finding{unknown(1, "nosuch")}},
		{"a name in another case", "angle = SIN(0)", Options{}, []Finding{miscased(1, "SIN", "sin")}},
		{"a mixed-case name in a call statement", "Message(1)", Options{}, []Finding{miscased(1, "Message", "message")}},
		{"a name spelled exactly is silent", "total = sin(0) + sqrt(4)", Options{}, nil},
		{"a blank before the parenthesis is silent", "total = sin (0)", Options{}, nil},
		{"a name that runs without a function-table row is silent", `total = getActualCurvePoint("feature", 1)`, Options{}, nil},
		{"that name in another case", `total = getactualcurvepoint("feature", 1)`, Options{}, []Finding{miscased(1, "getactualcurvepoint", "getActualCurvePoint")}},
		{"a bare name that matches a builtin is a parameter read", "sin = 3\ntotal = sin + SIN", Options{}, nil},
		{"quoted text that spells a call is silent", `message("nosuch(1)")`, Options{}, nil},
		{"calls are reported in written order", "total = nosuch(SIN(0))", Options{}, []Finding{
			unknown(1, "nosuch"), miscased(1, "SIN", "sin"),
		}},
		// A listed name with no handler is catalog data: neither reported
		// nor suggested.
		{"a listed name without a handler is silent", "deleteTechnologyPoints(1)", Options{}, nil},
		{"a block name written as a call is silent", "if_endif(1)", Options{}, nil},
		{"a name without a handler is never suggested", "deletetechnologypoints(1)", Options{}, []Finding{unknown(1, "deletetechnologypoints")}},
		{"a block name is never suggested", "x = IF_ENDIF(1)", Options{}, []Finding{unknown(1, "IF_ENDIF")}},
		// A near miss names why the name is not a function.
		{"the manual's spelling", "p = calculatePointOnHelx(1, 2, 3, 4, 5)", Options{}, []Finding{
			{1, Error, "calculatePointOnHelx is the manual's spelling, not a PCM function name. Write the function as calculatePointOnHelix.", CheckUnknownFunction},
		}},
		{"a preprocessor name with a catalog twin", "total = sqared(2)", Options{}, []Finding{
			{1, Error, "sqared is a DMIS preprocessor name, not a PCM function name. Write the function as squared.", CheckUnknownFunction},
		}},
		{"a preprocessor name", "error(1)", Options{}, []Finding{
			{1, Error, "error is a DMIS preprocessor name, not a PCM function name. Call a function from the documented catalog, spelled exactly as documented.", CheckUnknownFunction},
		}},
		{"an operator word written as a call", "total = and(1, 2)", Options{}, []Finding{
			{1, Error, "and is a logical operator, not a PCM function name. Write it between two operands, as in a and b.", CheckUnknownFunction},
		}},
		{"an operator word in another case", "OR(a, b)", Options{}, []Finding{
			{1, Error, "OR is a logical operator, not a PCM function name. Write it between two operands, as in a or b.", CheckUnknownFunction},
		}},
		{"an operator word before a group is the operator", "total = a and (b)\nx = not(false)", Options{}, nil},
		{"a name outside the function tables", "defineCFAttribute(1)", Options{}, []Finding{
			{1, Error, "defineCFAttribute is listed outside the PCM function tables, so it is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented.", CheckUnknownFunction},
		}},
		// A function the script defines is called with executeFunctionNamed.
		{"a direct call to a function the script defines", "defineFunctionStart(\"SUM\")\nC = A + B\ndefineFunctionEnd(C)\nERG = SUM(1)", Options{}, []Finding{
			{4, Error, `SUM is a function this script defines with defineFunctionStart, not a PCM function name. Call it with executeFunctionNamed("SUM").`, CheckUnknownFunction},
		}},
		{"a direct call before the definition", "ERG = SUM()\ndefineFunctionStart(\"SUM\")\nC = 1\ndefineFunctionEnd(C)", Options{}, []Finding{
			{1, Error, `SUM is a function this script defines with defineFunctionStart, not a PCM function name. Call it with executeFunctionNamed("SUM").`, CheckUnknownFunction},
		}},
		{"executeFunctionNamed is the documented call", "defineFunctionStart(\"SUM\")\nC = 1\ndefineFunctionEnd(C)\nERG = executeFunctionNamed(\"SUM\")", Options{}, nil},
		{"a defined name in another case is an unknown name", "defineFunctionStart(\"SUM\")\nC = 1\ndefineFunctionEnd(C)\nERG = Sum(1)", Options{}, []Finding{unknown(4, "Sum")}},
		// The header slots the parser keeps as text.
		{"a call in an if condition", "if Sqrt(x) > 1 then\nendif", Options{}, []Finding{miscased(1, "Sqrt", "sqrt")}},
		{"a call in an until condition", "repeat\nx = x + 1\nuntil nosuch(x) > 3", Options{}, []Finding{unknown(3, "nosuch")}},
		{"a call in a selectCase test", "selectCase SIN(1)\ncase 1\nx = 1\nendSelect", Options{}, []Finding{miscased(1, "SIN", "sin")}},
		{"calls in for header fields", "for i = Abs(1) to Len(\"abc\") step nosuch(1)\nnext i", Options{}, []Finding{
			miscased(1, "Abs", "abs"), miscased(1, "Len", "len"), unknown(1, "nosuch"),
		}},
		{"operator words before groups in a condition are operators", "if (a) or (b) and(c) then\nendif\nif not(a) then\nendif", Options{}, nil},
		{"a call after a name is not a call shape", "if a.b(1) > 1 then\nendif", Options{}, nil},
		{"quoted text in a condition is silent", "if x == \"nosuch(1)\" then\nendif", Options{}, nil},
		{"a case match part is read", "selectCase x\ncase nosuch(1)\ny = 1\nendSelect", Options{},
			[]Finding{{2, Error, "nosuch is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented.", CheckUnknownFunction}}},
		// The loop scans close a repeat or a for on a line that starts with
		// until or next, with no space needed, so such a line is a closer
		// and its text is no call.
		{"an until glued to its condition closes the repeat", "repeat\nn = n + 1\nuntil(n < 2)", Options{}, nil},
		{"a line that starts with next is not judged", "for i = 1 to 2\nNEXT(i)\nnextValue = nosuch(1)", Options{}, []Finding{
			{2, Error, "The text after next is not a single index name, so the index name is broken. Name the loop index after next.", CheckMalformedNext},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Analyze(tt.source, tt.options)
			checkFindings(t, got, tt.want)
		})
	}
}
