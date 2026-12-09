package lint

import "testing"

func TestScanShapeTagsKindsLevelsAndSigns(t *testing.T) {
	tests := []struct {
		name     string
		masked   string
		want     []shapeToken
		unclosed int
		balanced bool
	}{
		{
			name:   "call with index and binary plus",
			masked: "f(a, b[1]) + 2",
			want: []shapeToken{
				kindToken(shapeName, "f", 0),
				kindToken(shapeOpen, "(", 0),
				kindToken(shapeName, "a", 1),
				kindToken(shapeComma, ",", 1),
				kindToken(shapeName, "b", 1),
				kindToken(shapeIndexOpen, "[", 1),
				kindToken(shapeLiteral, "1", 1),
				kindToken(shapeIndexClose, "]", 1),
				{kind: shapeClose, text: ")", level: 0},
				{kind: shapeOperator, text: "+", level: 0},
				kindToken(shapeLiteral, "2", 0),
			},
			balanced: true,
		},
		{
			name:   "leading sign is unary, sign after an operand is binary",
			masked: "-x + y",
			want: []shapeToken{
				{kind: shapeOperator, text: "-", level: 0, unary: true},
				kindToken(shapeName, "x", 0),
				{kind: shapeOperator, text: "+", level: 0},
				kindToken(shapeName, "y", 0),
			},
			balanced: true,
		},
		{
			name:   "sign inside a group is unary",
			masked: "(- x)",
			want: []shapeToken{
				kindToken(shapeOpen, "(", 0),
				{kind: shapeOperator, text: "-", level: 1, unary: true},
				kindToken(shapeName, "x", 1),
				{kind: shapeClose, text: ")", level: 0},
			},
			balanced: true,
		},
		{
			name:   "logical words group like operators",
			masked: "a and b or not c",
			want: []shapeToken{
				kindToken(shapeName, "a", 0),
				kindToken(shapeOperator, "and", 0),
				kindToken(shapeName, "b", 0),
				kindToken(shapeOperator, "or", 0),
				kindToken(shapeOperator, "not", 0),
				kindToken(shapeName, "c", 0),
			},
			balanced: true,
		},
		{
			name:     "close at level zero is unbalanced but leaves nothing unclosed",
			masked:   ")x",
			want:     []shapeToken{kindToken(shapeClose, ")", 0), kindToken(shapeName, "x", 0)},
			balanced: false,
		},
		{
			name:     "unclosed group is unbalanced",
			masked:   "(x",
			want:     []shapeToken{kindToken(shapeOpen, "(", 0), kindToken(shapeName, "x", 1)},
			unclosed: 1,
			balanced: false,
		},
		{
			name:   "surplus closer after a closed group leaves nothing unclosed",
			masked: "count + 3)",
			want: []shapeToken{
				kindToken(shapeName, "count", 0),
				{kind: shapeOperator, text: "+", level: 0},
				kindToken(shapeLiteral, "3", 0),
				{kind: shapeClose, text: ")", level: 0},
			},
			balanced: false,
		},
		{
			name:   "a surplus closer before a later open leaves that open unclosed",
			masked: ") (x",
			want: []shapeToken{
				{kind: shapeClose, text: ")", level: 0},
				{kind: shapeOpen, text: "(", level: 0},
				kindToken(shapeName, "x", 1),
			},
			unclosed: 1,
			balanced: false,
		},
		{
			name:     "unrecognized bytes are skipped",
			masked:   `a@"b"`,
			want:     []shapeToken{kindToken(shapeName, "a", 0), kindToken(shapeLiteral, `"b"`, 0)},
			balanced: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scan := scanShape(test.masked)
			if !scan.balanced != !test.balanced {
				t.Fatalf("scanShape(%q) balanced = %v, want %v", test.masked, scan.balanced, test.balanced)
			}
			if scan.unclosed != test.unclosed {
				t.Fatalf("scanShape(%q) unclosed = %d, want %d", test.masked, scan.unclosed, test.unclosed)
			}
			if len(scan.tokens) != len(test.want) {
				t.Fatalf("scanShape(%q) tokens = %+v, want %+v", test.masked, scan.tokens, test.want)
			}
			for i, got := range scan.tokens {
				w := test.want[i]
				if got.kind != w.kind || got.text != w.text || got.level != w.level || got.unary != w.unary {
					t.Fatalf("scanShape(%q) token %d = %+v, want %+v", test.masked, i, got, w)
				}
			}
		})
	}
}

func TestEndsOperand(t *testing.T) {
	tests := []struct {
		name   string
		tokens []shapeToken
		want   bool
	}{
		{"literal ends an operand", []shapeToken{kindToken(shapeLiteral, "1", 0)}, true},
		{"close ends an operand", []shapeToken{kindToken(shapeClose, ")", 0)}, true},
		{"index close ends an operand", []shapeToken{kindToken(shapeIndexClose, "]", 0)}, true},
		{"a plain name ends an operand", []shapeToken{kindToken(shapeName, "x", 0)}, true},
		{"a keyword name does not", []shapeToken{kindToken(shapeName, "then", 0)}, false},
		{"an operator does not", []shapeToken{kindToken(shapeOperator, "+", 0)}, false},
		{"nothing does not", nil, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := endsOperand(test.tokens); got != test.want {
				t.Fatalf("endsOperand(%+v) = %v, want %v", test.tokens, got, test.want)
			}
		})
	}
}

func TestIsPCMKeyword(t *testing.T) {
	for _, name := range []string{"if", "THEN", "elseif", "to", "step", "and", "Or", "not", "selectcase", "caseelse"} {
		if !isPCMKeyword(name) {
			t.Fatalf("isPCMKeyword(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"x", "true", "iff", "notx"} {
		if isPCMKeyword(name) {
			t.Fatalf("isPCMKeyword(%q) = true, want false", name)
		}
	}
}

func TestMixesComparisonAndAdditive(t *testing.T) {
	tests := []struct {
		name   string
		masked string
		want   bool
	}{
		{"comparison and additive in one group", "x < y + 1", true},
		{"inner parentheses separate them", "x < (y + 1)", false},
		{"one mixing argument is enough", "f(x < y + 1, a)", true},
		{"separate arguments stay separate", "f(x < y, a + b)", false},
		{"a unary sign is not the additive operator", "x < -y + 1", true},
		{"comparison alone", "x < y", false},
		{"additive alone", "x + y", false},
		{"leading unary sign alone", "-x < y", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scan := scanShape(test.masked)
			if got := mixesComparisonAndAdditive(scan.tokens); got != test.want {
				t.Fatalf("mixesComparisonAndAdditive(%q) = %v, want %v", test.masked, got, test.want)
			}
		})
	}
}

func TestMixesLogicalOperators(t *testing.T) {
	tests := []struct {
		name   string
		masked string
		want   bool
	}{
		{"and and or in one group", "a and b or c", true},
		{"folded spellings mix too", "a AND b OR c", true},
		{"inner parentheses separate them", "(a and b) or c", false},
		{"comma boundaries separate arguments", "f(a and b, c or d)", false},
		{"one operator alone", "a and b", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scan := scanShape(test.masked)
			if got := mixesLogicalOperators(scan.tokens); got != test.want {
				t.Fatalf("mixesLogicalOperators(%q) = %v, want %v", test.masked, got, test.want)
			}
		})
	}
}

func TestChainsPower(t *testing.T) {
	tests := []struct {
		name   string
		masked string
		want   bool
	}{
		{"two chained powers", "2**3**2", true},
		{"three chained powers", "2**3**2**4", true},
		{"parenthesized power is one power per level", "(2**3)**2", false},
		{"a binary operator separates the powers", "2**3 + 2**2", false},
		{"a comma boundary separates the powers", "f(2**3, 2**2)", false},
		{"a unary sign does not separate the powers", "2**-3**2", true},
		{"a single power", "2**3", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scan := scanShape(test.masked)
			if got := chainsPower(scan.tokens); got != test.want {
				t.Fatalf("chainsPower(%q) = %v, want %v", test.masked, got, test.want)
			}
		})
	}
}

func TestExpressionShapeFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a line ending with an unclosed group",
			source: "x = (1 + 2\n",
			want: []Finding{
				{1, Error, unbalancedParenthesesMessage},
			},
		},
		{
			name:   "an unclosed line is not also checked for mixing",
			source: "x = (1 < 2 + 3\n",
			want: []Finding{
				{1, Error, unbalancedParenthesesMessage},
			},
		},
		{
			name:   "a surplus closer stays silent",
			source: "total = count + 3)\n",
		},
		{
			name:   "a surplus-closer line is not checked for mixing either",
			source: "x = 1 < 2) + 3\n",
		},
		{
			name:   "mixed grouping",
			source: "x = 1 < 2 + 3\n",
			want: []Finding{
				{1, Warning, "PCM groups the comparison and the unparenthesized + or - on this line at one left-to-right level. Add parentheses around the operands."},
			},
		},
		{
			name:   "parenthesized mixing stays quiet",
			source: "x = (1 < 2) + 3\n",
		},
		{
			name:   "an unreliable line stays silent",
			source: "next \"i\"\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, expressionShapeFindings(sourceLines(test.source)), test.want)
		})
	}
}
