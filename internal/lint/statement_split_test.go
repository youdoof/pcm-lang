package lint

import (
	"fmt"
	"testing"
)

func TestStatementSplitFindings(t *testing.T) {
	guarded := []Finding{{1, Error, guardedSplitMessage, CheckFirstEqualsSplit}}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a statement-level == assigns to the name before it",
			source: "a == b\n",
			want:   []Finding{{1, Error, fmt.Sprintf(comparisonSplitMessage, "a"), CheckFirstEqualsSplit}},
		},
		{
			name:   "an unspaced == splits the same way",
			source: "a==b\n",
			want:   []Finding{{1, Error, fmt.Sprintf(comparisonSplitMessage, "a"), CheckFirstEqualsSplit}},
		},
		{
			name:   "an indexed name before == is still a target",
			source: "a[2] == b\n",
			want:   []Finding{{1, Error, fmt.Sprintf(comparisonSplitMessage, "a[2]"), CheckFirstEqualsSplit}},
		},
		{
			name:   "an operand expression before == is no name",
			source: "a + 1 == b\n",
			want:   []Finding{{1, Error, fmt.Sprintf(comparisonInvalidSplitMessage, "a + 1"), CheckFirstEqualsSplit}},
		},
		{
			name:   ">= leaves the > in the target",
			source: "x >= 1\n",
			want:   []Finding{{1, Error, fmt.Sprintf(orderingSplitMessage, ">=", "x >", ">="), CheckFirstEqualsSplit}},
		},
		{
			name:   "<= leaves the < in the target",
			source: "x <= 1\n",
			want:   []Finding{{1, Error, fmt.Sprintf(orderingSplitMessage, "<=", "x <", "<="), CheckFirstEqualsSplit}},
		},
		{
			name:   "a comparison inside a target index splits inside the index",
			source: "a[i >= 1] = 2\n",
			want:   []Finding{{1, Error, fmt.Sprintf(orderingSplitMessage, ">=", "a[i >", ">="), CheckFirstEqualsSplit}},
		},
		{
			name:   "a chained = names the value as written",
			source: "a = b = c\n",
			want:   []Finding{{1, Error, fmt.Sprintf(chainedSplitMessage, "b = c"), CheckFirstEqualsSplit}},
		},
		{
			name:   "a lone = inside a value group is chained too",
			source: "a = max(b = c, 1)\n",
			want:   []Finding{{1, Error, fmt.Sprintf(chainedSplitMessage, "max(b = c, 1)"), CheckFirstEqualsSplit}},
		},
		{name: "a call before the = makes one expression", source: "count(x) = 1\n", want: guarded},
		{name: "a parenthesis in a target index makes one expression", source: "a[f(1)] = 2\n", want: guarded},
		{name: "a parenthesized target makes one expression", source: "(a) = 1\n", want: guarded},
		{
			name:   "a split inside a block reports on its own line",
			source: "if ready then\n    a == b\nendif\n",
			want:   []Finding{{2, Error, fmt.Sprintf(comparisonSplitMessage, "a"), CheckFirstEqualsSplit}},
		},
		// Negative cases: the split agrees with the spelling, or another
		// finding owns the line.
		{name: "a plain assignment", source: "a = 1\n"},
		{name: "a comparison in the value is an ordinary value", source: "flag = a == b\n"},
		{name: "an ordering in the value is an ordinary value", source: "flag = a >= b\n"},
		{name: "<> holds no =", source: "a <> b\n"},
		{name: "a comparison after a call is one comparison expression", source: "count(x) == 1\n"},
		{name: "an = inside a string is text", source: "message(\"a=b\")\n"},
		{name: "a ( after the = guards nothing", source: "a[1] = f(2)\n"},
		{name: "a quoted target index yields to quirk 34", source: "a[\"1\"] = 2\n"},
		{name: "a comparison in a condition is a condition", source: "if a == b then\nendif\n"},
		{name: "a line that starts with its = has no target text", source: "== b\n"},
		{name: "an unbalanced chained line keeps the group finding", source: "total = (if ready = then 2.\n"},
		{name: "an unbalanced guarded line keeps the group finding", source: "count(x = 1\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, statementSplitFindings(parseSource(t, test.source)), test.want)
		})
	}
}

// The split owns the line: no other default or extra finding restates it.
func TestStatementSplitIsTheLinesOnlyFinding(t *testing.T) {
	for _, source := range []string{"a == b\n", "x >= \"true\"\n", "a + 1 == b\n", "a = b = c\n", "count(x) = \"true\"\n", "5 >= KM\n"} {
		findings, _ := Analyze(source, Options{ExtraWarnings: true})
		if len(findings) != 1 {
			t.Errorf("%q: want one finding, got %v", source, findings)
		}
	}
	findings, _ := Analyze("a[\"1\"] = 2\n", Options{})
	if len(findings) != 1 || findings[0].Message == guardedSplitMessage {
		t.Errorf("a quoted target index: want quirk 34 alone, got %v", findings)
	}
}
