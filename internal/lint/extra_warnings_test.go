package lint

import (
	"fmt"
	"testing"
)

func TestExtraExpressionFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "and and or in one group",
			source: "x = a and b or c\n",
			want:   []Finding{{1, Warning, andOrGroupingMessage, CheckMixedAndOr}},
		},
		{
			name:   "chained power",
			source: "x = 2**3**2\n",
			want:   []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}},
		},
		{
			name:   "both warnings on one line keep the and/or check first",
			source: "x = a and b or c + 2**3**2\n",
			want: []Finding{
				{1, Warning, andOrGroupingMessage, CheckMixedAndOr},
				{1, Warning, powerGroupingMessage, CheckChainedPower},
			},
		},
		{
			name:   "inner parentheses keep the grouping explicit",
			source: "x = (a and b) or c\n",
		},
		{
			name:   "an unbalanced line is left to the default checks",
			source: "x = (a and b or c\n",
		},
		{
			name:   "an unreliable line stays silent",
			source: "x = \"a and b or c\n",
		},
		{
			// The condition slot is still text, so the manifest's and-or-mixing
			// fixture keeps the scan path until the flip wires conditions to
			// the parser.
			name:   "a condition line keeps the scan path",
			source: "if ready and count > 0 or pieces > 2 then\nendif\n",
			want:   []Finding{{1, Warning, andOrGroupingMessage, CheckMixedAndOr}},
		},
		{
			// The scan carried its per-level flags across an indexed target's
			// brackets, so an and in the index and an or in the value shared
			// one level; the tree's units combine their level flags the same
			// way (bracket transparency is unverified — flip item).
			name:   "index and value flags combine across the assignment",
			source: "x[i and j] = k or l\n",
			want:   []Finding{{1, Warning, andOrGroupingMessage, CheckMixedAndOr}},
		},
		{
			name:   "mixing inside call arguments stays quiet",
			source: "x = a and f(b or c)\n",
		},
		{
			name:   "a parenthesized chain stays quiet",
			source: "x = (2**3)**2\n",
		},
		{
			// The for header is still text, so the scan path keeps the
			// header's chain finding (and its =-resets-blocked quirk) until
			// the flip wires the header parts to the parser.
			name:   "a for header keeps the scan path",
			source: "for i = 2**3**2 to 10\nnext i\n",
			want:   []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}},
		},
		{
			// A repeat line's tail is dropped text: quirk 49 reports it,
			// and the tail is never judged as an expression.
			name:   "grouping in a repeat line's tail is not judged",
			source: "repeat x = a and b or c until done\n",
		},
		{
			name:   "mixing inside call arguments is reported",
			source: "x = f(a and b or c)\n",
			want:   []Finding{{1, Warning, andOrGroupingMessage, CheckMixedAndOr}},
		},
		{
			// not is a unary node over the tree, as it was a sign-less
			// operator to the scan; it neither mixes nor blocks.
			name:   "not does not stand between the mixing operators",
			source: "x = not a and b or c\n",
			want:   []Finding{{1, Warning, andOrGroupingMessage, CheckMixedAndOr}},
		},
		{
			name:   "a chain inside call arguments is reported",
			source: "x = f(2**3**2)\n",
			want:   []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}},
		},
		{
			name:   "a chain inside the callee's group is reported",
			source: "x = (a**b**c)(d)\n",
			want:   []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}},
		},
		{
			name:   "a unary sign does not separate the powers",
			source: "x = 2**-3**2\n",
			want:   []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}},
		},
		{
			name:   "a chain inside an indexed read is reported",
			source: "x = a[b**c**d]\n",
			want:   []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}},
		},
		{
			name:   "a chain inside the receiver's call arguments is reported",
			source: "x = f(a**b**c).d\n",
			want:   []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, extraExpressionFindings(parseSource(t, test.source)), test.want)
		})
	}
}

func TestCaseTwinFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a case-distinct spelling is reported once at the later line",
			source: "a = 1\nA = 2\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "A", "a"), CheckCaseTwinName},
			},
		},
		{
			name:   "repeating a spelling stays quiet",
			source: "a = 1\na = 2\n",
		},
		{
			name:   "each new spelling is reported against the first",
			source: "aB = 1\nAB = 2\nAb = 3\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "AB", "aB"), CheckCaseTwinName},
				{3, Warning, fmt.Sprintf(caseTwinMessage, "Ab", "aB"), CheckCaseTwinName},
			},
		},
		{
			name:   "call names are not parameters",
			source: "foo(x)\nFOO(y)\n",
		},
		{
			name:   "a goto target is a label",
			source: "goto x\ngoto X\n",
		},
		{
			name:   "Boolean literals stay out",
			source: "x = True\ny = TRUE\n",
		},
		{
			name:   "keywords stay out",
			source: "then = 1\nTHEN = 2\n",
		},
		{
			name:   "an indexed base counts as a name",
			source: "a[1] = 2\nA[1] = 3\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "A", "a"), CheckCaseTwinName},
			},
		},
		{
			name:   "an unreliable line stays silent",
			source: "a = \"x\nA = 2\n",
		},
		{
			// The if line takes the scan path and registers aB; the tree path
			// reports AB against it. Registration order across the two paths
			// is the scan's line order.
			name:   "a name registered on the scan path is reported from the tree path",
			source: "if aB == 1 then\nAB = 2\nendif\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "AB", "aB"), CheckCaseTwinName},
			},
		},
		{
			// The attribute receiver reads like an operand (the scan never
			// saw a dot); the called attribute name stays out.
			name:   "an attribute receiver counts, a called attribute does not",
			source: "x = a.b(x)\nA = 2\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "A", "a"), CheckCaseTwinName},
			},
		},
		{
			name:   "a call name over the tree stays out",
			source: "x = foo(x)\nFOO = 1\n",
		},
		{
			// A repeat line's tail is dropped text: its names define
			// nothing, so they neither register nor report as case twins.
			name:   "names in a repeat line's tail are not case twins",
			source: "repeat A = 1 until a = 2\n",
		},
		{
			name:   "Boolean targets stay out",
			source: "True = 1\nTRUE = 2\n",
		},
		{
			// The value's operand names, in the scan's token order.
			name:   "operand names in a binary value count",
			source: "x = a + b\nA = 1\nB = 2\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "A", "a"), CheckCaseTwinName},
				{3, Warning, fmt.Sprintf(caseTwinMessage, "B", "b"), CheckCaseTwinName},
			},
		},
		{
			name:   "names inside an indexed read count",
			source: "x = a[b]\nA = 1\nB = 2\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "A", "a"), CheckCaseTwinName},
				{3, Warning, fmt.Sprintf(caseTwinMessage, "B", "b"), CheckCaseTwinName},
			},
		},
		{
			name:   "a name inside a group counts",
			source: "x = (a)\nA = 1\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "A", "a"), CheckCaseTwinName},
			},
		},
		{
			name:   "a name under not counts",
			source: "x = not a\nA = 1\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "A", "a"), CheckCaseTwinName},
			},
		},
		{
			// The scan never saw a dot, so the receiver and the attribute
			// read like two adjacent operands and both count.
			name:   "an uncalled attribute chain counts both names",
			source: "x = a.b\nB = 2\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "B", "b"), CheckCaseTwinName},
			},
		},
		{
			// The condition line takes the scan path: its call name stays out
			// and its operand registers for the later tree-path line.
			name:   "a call name on the scan path stays out",
			source: "if foo(aB) == 1 then\nAB = 2\nendif\n",
			want: []Finding{
				{2, Warning, fmt.Sprintf(caseTwinMessage, "AB", "aB"), CheckCaseTwinName},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, caseTwinFindings(parseSource(t, test.source)), test.want)
		})
	}
}
