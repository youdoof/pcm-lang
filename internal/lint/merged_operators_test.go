package lint

import (
	"fmt"
	"testing"
)

func TestFirstInvalidPair(t *testing.T) {
	tests := []struct {
		name         string
		masked       string
		bracketsOnly bool
		pair         string
		found        bool
	}{
		{"times then minus", "2*-3", false, "*-", true},
		{"plus then minus", "a+-1", false, "+-", true},
		{"reversed not-equal", "a >< b", false, "><", true},
		{"reversed ordering", "a=<b", false, "=<", true},
		{"power is an operator", "2**3", false, "", false},
		{"three characters read as ** then *", "2***3", false, "", false},
		{"<= then > is two tokens", "a<=>b", false, "", false},
		{">= then a sign is two tokens", "a>=-1", false, "", false},
		{"the first invalid pair wins", "a*/b+-c", false, "*/", true},
		{"a valid pair is skipped whole", "a<>-b", false, "", false},
		{"a spaced sign is not a pair", "3 - -1", false, "", false},
		{"one operator at the end", "a+", false, "", false},
		{"inside the index", "y[a+-1]", true, "+-", true},
		{"outside the index is the target's", "a+-b", true, "", false},
		{"after the index is the target's", "y[1]+-b", true, "", false},
		{"a stray closer does not go negative", "a]+-b[c*-1]", true, "*-", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pair, found := firstInvalidPair(test.masked, test.bracketsOnly)
			if pair != test.pair || found != test.found {
				t.Fatalf("firstInvalidPair(%q, %v) = (%q, %v), want (%q, %v)",
					test.masked, test.bracketsOnly, pair, found, test.pair, test.found)
			}
		})
	}
}

func TestMergedPairFix(t *testing.T) {
	tests := []struct {
		pair string
		want string
	}{
		{"><", "To test that two values differ, write <>."},
		{"=<", "To compare, write <=."},
		{"=>", "To compare, write >=."},
		{"=-", "To compare, write ==, and put a signed operand in parentheses, as in a == (-1)."},
		{"=+", "To compare, write ==, and drop the plus, as in a == 1."},
		{"*-", "Put the signed operand in parentheses, as in a * (-1)."},
		{"/+", "Drop the plus, as in a * 1."},
		{"*/", "Write one operator between two operands."},
		{"=*", "Write one operator between two operands."},
	}
	for _, test := range tests {
		t.Run(test.pair, func(t *testing.T) {
			if got := mergedPairFix(test.pair); got != test.want {
				t.Fatalf("mergedPairFix(%q) = %q, want %q", test.pair, got, test.want)
			}
		})
	}
}

// mergedAt spells the merged-pair finding out in full, independent of the
// production helper.
func mergedAt(line int, pair string) Finding {
	return Finding{line, Error, fmt.Sprintf(mergedOperatorMessage, pair, pair, mergedPairFix(pair)), CheckMergedOperator}
}

func compoundAt(line int, op, operand string) Finding {
	return Finding{line, Error, fmt.Sprintf(compoundAssignMessage, op, op, op, operand), CheckMergedOperator}
}

func gluedAt(line int, run string) Finding {
	return Finding{line, Error, fmt.Sprintf(gluedValueMessage, run), CheckMergedOperator}
}

// TestMergedOperatorFindings runs the whole default analysis, so each case
// pins the line's complete output: the merged-operator finding and the
// findings it replaces or leaves alone.
func TestMergedOperatorFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a sign glued after an operator in a value", "x = 2*-3", []Finding{mergedAt(1, "*-")}},
		{"a reversed not-equal in a value", "x = a >< b", []Finding{mergedAt(1, "><")}},
		{"a pair after the value's own =", "x = a =/ b", []Finding{mergedAt(1, "=/")}},
		{"a pair in a command line", "message(a*-1)", []Finding{mergedAt(1, "*-")}},
		{"a guarded line is read whole", "message(a =< b)", []Finding{mergedAt(1, "=<")}},
		{"a pair in the target index", "y[a+-1] = 2", []Finding{mergedAt(1, "+-")}},
		{"a pair in the target name is the target's", "a+-b = 1", []Finding{
			{1, Error, "The assignment target a+-b contains +, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", CheckSignedTarget},
		}},
		{"a compound plus", "total += 1", []Finding{compoundAt(1, "+", "1")}},
		{"a glued compound minus", "total-= 1", []Finding{compoundAt(1, "-", "1")}},
		{"a compound times", "total *= 2", []Finding{compoundAt(1, "*", "2")}},
		{"a compound divide", "total/= 2", []Finding{compoundAt(1, "/", "2")}},
		{"a compound power", "total **= 2", []Finding{compoundAt(1, "**", "2")}},
		{"an indexed compound", "totals[1] += 1", []Finding{compoundAt(1, "+", "1")}},
		{"a value glued to *", "total =*2", []Finding{gluedAt(1, "*")}},
		{"a value glued to **", "total =**2", []Finding{gluedAt(1, "**")}},
		{"a value glued to <", "total =<1", []Finding{gluedAt(1, "<")}},
		{"a value glued to >", "total =>1", []Finding{gluedAt(1, ">")}},
		{"a glued minus is a negative value", "total =-1", nil},
		{"a glued plus is a signed value", "total =+1", nil},
		{"a pair after a glued plus", "total =+-1", []Finding{mergedAt(1, "+-")}},
		{"a spaced operator start keeps the value-slot error", "total = *2", []Finding{
			{1, Error, valueNotExpressionMessage, CheckMalformedValue},
		}},
		{"a run of three keeps the value-slot error", "x = 2***3", []Finding{
			{1, Error, valueNotExpressionMessage, CheckMalformedValue},
		}},
		{"a spaced sign is not a pair", "x = 3 - -1", []Finding{signAfterAt(1, "-")}},
		{"a sign after a two-character operator is not a pair", "x = a>=-1", []Finding{signAfterAt(1, ">=")}},
		{"a valid pair is silent", "x = a<>b", nil},
		{"a quoted pair is silent", `label = "a*-b"`, nil},
		{"a first-= split line keeps quirk 42", "total == a*-1", []Finding{
			{1, Error, "This line reads as a comparison, but the linter splits a command line at its first =, so it reads as an assignment to total. Use == only in a condition; write a single = to assign.", CheckFirstEqualsSplit},
		}},
		{"an elseif line keeps quirk 3", "if a == 1 then\nelseif a >< b then\nendif", []Finding{
			{2, Error, elseifMessage, CheckElseifLine},
		}},
		{"an if condition", "if a >< b then\nendif", []Finding{mergedAt(1, "><")}},
		{"a reversed ordering replaces the single-= error", "if a =< b then\nendif", []Finding{mergedAt(1, "=<")}},
		{"a glued sign replaces the single-= error", "if a=-1 then\nendif", []Finding{mergedAt(1, "=-")}},
		{"a glued plus replaces the single-= error and is dropped", "if a=+1 then\nendif", []Finding{
			{1, Error, "The operator characters =+ are written together, and PCM has no =+ operator. To compare, write ==, and drop the plus, as in a == 1.", CheckMergedOperator},
		}},
		{"a single = keeps its error", "if a = 1 then\nendif", []Finding{
			{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition},
		}},
		{"text after then is not the condition", "if a > b then x = 2*-3\nendif", []Finding{
			{1, Error, "This if line has text after then. Move it to its own line inside the block.", CheckMalformedBlockHeader},
		}},
		{"a condition cut inside quotes is skipped", `if a == "then" then` + "\nendif", nil},
		{"a glued keyword line", "if(a =< b) then\nendif", []Finding{
			mergedAt(1, "=<"),
			{2, Error, "This endif closes no open block. Remove it or add the block it should close.", CheckStrayCloser},
		}},
		{"an until condition", "repeat\nx = 1\nuntil a +- b", []Finding{mergedAt(3, "+-")}},
		{"a selectCase test", "selectCase a*-1\ncase 1\nx = 1\nendSelect", []Finding{mergedAt(1, "*-")}},
		{"a case part", "selectCase a\ncase is >< 3\nx = 1\ncase 1, 2*-1\nx = 2\nendSelect", []Finding{
			mergedAt(2, "><"), mergedAt(4, "*-"),
		}},
		{"a for end field", "for i = 1 to a*-1\nnext i", []Finding{mergedAt(1, "*-")}},
		{"a for step field", "for i = 1 to 3 step 0-*1\nnext i", []Finding{mergedAt(1, "-*")}},
		{"a sign glued to the for header's = is the start value", "for i =-1 to 3\nnext i", nil},
		{"a merged pair takes the line from the grouping warning", "x = a --> b", []Finding{mergedAt(1, "--")}},
		{"a goto destination is never evaluated", "goto a*-b", []Finding{
			{1, Error, "This goto names a*-b, but no label in the script has that text. Add the label at the top level, or correct the destination.", CheckUnknownLabel},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
