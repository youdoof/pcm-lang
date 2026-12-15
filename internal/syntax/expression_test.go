package syntax

import "testing"

// renderValue parses one statement and renders its value expression in the
// canonical grouped form: every unary and binary node renders with its
// own parentheses, so the rendering pins the Grammar document's tiering
// without reaching into the expression node internals.
func renderValue(t *testing.T, source string) string {
	t.Helper()
	tree, diags := Parse(source)
	checkDiags(t, diags, nil)
	if len(tree.Stmts) != 1 {
		t.Fatalf("statements: got %d, want 1", len(tree.Stmts))
	}
	if tree.Stmts[0].Value == nil {
		t.Fatalf("no value expression for %q", source)
	}
	return tree.Stmts[0].Value.String()
}

func TestParseExpressionGrouping(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "multiplication before addition",
			source: "total = 1 + 2 * 3\n",
			want:   "(1 + (2 * 3))",
		},
		{
			name:   "division before subtraction",
			source: "x = 8 - 4 / 2\n",
			want:   "(8 - (4 / 2))",
		},
		{
			name:   "flat tier reads left to right",
			source: "x = 1 - 2 + 3\n",
			want:   "((1 - 2) + 3)",
		},
		{
			name:   "multiplication tier reads left to right",
			source: "x = 8 / 4 * 2\n",
			want:   "((8 / 4) * 2)",
		},
		{
			name:   "power reduces before multiplication",
			source: "x = 2 * 3**2\n",
			want:   "(2 * (3 ** 2))",
		},
		{
			name:   "power reduces before its own left operand",
			source: "x = 2**3 * 4\n",
			want:   "((2 ** 3) * 4)",
		},
		{
			name:   "power chains read left to right",
			source: "area = 2**3**2\n",
			want:   "((2 ** 3) ** 2)",
		},
		{
			name:   "arithmetic and comparison share the flat tier",
			source: "x = 1 + 2 < 4\n",
			want:   "((1 + 2) < 4)",
		},
		{
			name:   "comparisons chain left to right",
			source: "x = 1 < 2 < 3\n",
			want:   "((1 < 2) < 3)",
		},
		{
			name:   "and and or share the flat tier",
			source: "flag = a or b and c\n",
			want:   "((a or b) and c)",
		},
		{
			name:   "parentheses override the tiers",
			source: "x = (1 + 2) * 3\n",
			want:   "((1 + 2) * 3)",
		},
		{
			name:   "parentheses group a logical operand",
			source: "flag = a and (b or c)\n",
			want:   "(a and (b or c))",
		},
		{
			name:   "parentheses around a plain operand",
			source: "x = (a) + b\n",
			want:   "((a) + b)",
		},
		{
			name:   "equality merges into one token",
			source: "flag = a == b\n",
			want:   "(a == b)",
		},
		{
			name:   "less-or-equal merges into one token",
			source: "flag = a <= b\n",
			want:   "(a <= b)",
		},
		{
			name:   "greater-or-equal merges into one token",
			source: "flag = a >= b\n",
			want:   "(a >= b)",
		},
		{
			name:   "not-equal merges into one token",
			source: "flag = a <> b\n",
			want:   "(a <> b)",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := renderValue(t, test.source); got != test.want {
				t.Fatalf("grouping\n got: %s\nwant: %s", got, test.want)
			}
		})
	}
}

func TestParseExpressionUnary(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "not applies to the operand that follows",
			source: "flag = not a == b\n",
			want:   "((not a) == b)",
		},
		{
			name:   "not stacks",
			source: "flag = not not a\n",
			want:   "(not (not a))",
		},
		{
			name:   "not before a parenthesized comparison",
			source: "flag = not (a == b)\n",
			want:   "(not (a == b))",
		},
		{
			name:   "not is recognized case-folded",
			source: "flag = NOT a\n",
			want:   "(NOT a)",
		},
		{
			name:   "not after and",
			source: "flag = a and not b\n",
			want:   "(a and (not b))",
		},
		{
			name:   "signed number literal",
			source: "x = -0.125\n",
			want:   "(-0.125)",
		},
		{
			name:   "unary minus inside arithmetic",
			source: "x = -a + b\n",
			want:   "((-a) + b)",
		},
		{
			name:   "a leading minus is subtraction from zero in the flat tier, after power",
			source: "x = -2**2\n",
			want:   "(-(2 ** 2))",
		},
		{
			name:   "a leading minus takes the whole multiplication",
			source: "x = -a * b\n",
			want:   "(-(a * b))",
		},
		{
			name:   "a sign after an operator stays a unary node for the grouping checks",
			source: "x = 2 * -3\n",
			want:   "(2 * (-3))",
		},
		{
			name:   "power takes a negative exponent",
			source: "x = 2**-3\n",
			want:   "(2 ** (-3))",
		},
		{
			name:   "unary minus before a call",
			source: "x = -sin(0)\n",
			want:   "(-sin(0))",
		},
		{
			name:   "spaced double minus stacks",
			source: "x = - - 3\n",
			want:   "(-(-3))",
		},
		{
			name:   "not before a call",
			source: "flag = not f(1)\n",
			want:   "(not f(1))",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := renderValue(t, test.source); got != test.want {
				t.Fatalf("unary shape\n got: %s\nwant: %s", got, test.want)
			}
		})
	}
}

func TestParseExpressionOperands(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "call without arguments keeps the empty parentheses",
			source: "message(\"ready\")\n",
			want:   `message("ready")`,
		},
		{
			name:   "call with comma-separated arguments",
			source: "x = mod(7, 3)\n",
			want:   "mod(7, 3)",
		},
		{
			name:   "nested calls and a string containing a comma",
			source: "x = f(\"a,b\", g(1, 2))\n",
			want:   `f("a,b", g(1, 2))`,
		},
		{
			name:   "call arguments are full expressions",
			source: "x = f(a + 1, b * 2)\n",
			want:   "f((a + 1), (b * 2))",
		},
		{
			name:   "dotted attribute chain",
			source: "x = plan.size\n",
			want:   "plan.size",
		},
		{
			name:   "longer dotted attribute chain",
			source: "x = a.b.c\n",
			want:   "a.b.c",
		},
		{
			name:   "attribute on a call result",
			source: "protTyp = getParameterNamed(dict, pType.asSymbol).asString\n",
			want:   "getParameterNamed(dict, pType.asSymbol).asString",
		},
		{
			name:   "call on an attribute chain",
			source: "x = plan.asArray()\n",
			want:   "plan.asArray()",
		},
		{
			name:   "indexed read",
			source: "x = counts[slot]\n",
			want:   "counts[slot]",
		},
		{
			name:   "indexed read with an expression index",
			source: "x = offsets[i + 1]\n",
			want:   "offsets[(i + 1)]",
		},
		{
			name:   "string literal keeps its doubled quotes as written",
			source: "label = \"Plate \"\"A\"\"\"\n",
			want:   `"Plate ""A"""`,
		},
		{
			name:   "Boolean literals are operands",
			source: "flag = true\n",
			want:   "true",
		},
		{
			name:   "a digit-led run with a second period lexes as a name",
			source: "x = 1.2.3\n",
			want:   "1.2.3",
		},
		{
			name:   "a digit-led run with letters lexes as a name",
			source: "x = 2offset\n",
			want:   "2offset",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := renderValue(t, test.source); got != test.want {
				t.Fatalf("operand shape\n got: %s\nwant: %s", got, test.want)
			}
		})
	}
}

// TestParseExpressionLiteralKinds pins the literal classes the rule layer
// reads off a parsed expression: a quoted true is text, and only the
// unquoted spelled-out values are Booleans.
func TestParseExpressionLiteralKinds(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   ExprKind
	}{
		{name: "number", source: "x = 0.125\n", want: NumberExpr},
		{name: "string", source: `x = "ready"` + "\n", want: StringExpr},
		{name: "quoted Boolean is a string", source: `done = "true"` + "\n", want: StringExpr},
		{name: "true", source: "flag = true\n", want: BooleanExpr},
		{name: "false", source: "flag = false\n", want: BooleanExpr},
		{name: "name", source: "x = pi\n", want: NameExpr},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			checkDiags(t, diags, nil)
			value := tree.Stmts[0].Value
			if value == nil || value.Kind != test.want {
				t.Fatalf("literal kind\n got: %v\nwant: %v", value, test.want)
			}
		})
	}
}

// TestParseExpressionIndexShapes pins the indexed-assignment target
// shapes the rule layer reads off the parsed index: a string literal as
// index and a fractional literal index parse cleanly and carry their
// literal kinds.
func TestParseExpressionIndexShapes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   ExprKind
	}{
		{name: "fractional literal index", source: "PX[4.9] = 1\n", want: NumberExpr},
		{name: "name index", source: "counts[slot] = 1\n", want: NameExpr},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			checkDiags(t, diags, nil)
			index := tree.Stmts[0].TargetIndexExpr
			if index == nil || index.Kind != test.want {
				t.Fatalf("index kind\n got: %v\nwant: %v", index, test.want)
			}
		})
	}
}

func TestParseExpressionDegraded(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "unclosed parenthesis",
			source: "total = (count + 2 * 3\n",
			want:   []Diagnostic{{1, "unclosed group"}},
		},
		{
			name:   "unclosed bracket",
			source: "x = counts[slot\n",
			want:   []Diagnostic{{1, "unclosed group"}},
		},
		{
			name:   "unclosed call parentheses",
			source: "x = f(1\n",
			want:   []Diagnostic{{1, "unclosed group"}},
		},
		{
			name:   "surplus parenthesis",
			source: "total = count + 3)\n",
			want:   []Diagnostic{{1, "surplus closer"}},
		},
		{
			name:   "surplus bracket",
			source: "x = counts[slot]]\n",
			want:   []Diagnostic{{1, "surplus closer"}},
		},
		{
			name:   "malformed index degrades",
			source: "counts[a +] = 1\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "digit-leading target degrades as an invalid target",
			source: "2offset = 4\n",
			want:   []Diagnostic{{1, "invalid assignment target"}},
		},
		{
			name:   "empty bracket target degrades as a malformed assignment",
			source: "counts[] = 1\n",
			want:   []Diagnostic{{1, "malformed assignment"}},
		},
		{
			name:   "dangling operator",
			source: "x = a +\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "dangling multiply",
			source: "x = a *\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "dangling power",
			source: "x = a **\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "attribute dot with no name",
			source: "x = a.\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "empty index",
			source: "x = a[]\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "empty group",
			source: "x = ()\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "call cut before its argument",
			source: "x = f(\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "two operands inside a call",
			source: "x = f(1 2)\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "junk after an operand",
			source: "x = a !\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "operator with no left operand",
			source: "x = * a\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "two operands with no operator",
			source: "x = a b\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "glued double minus is one token outside the inventory",
			source: "x = --3\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "not-equal is not in the inventory",
			source: "x = a != b\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "reversed merge order is two tokens outside the inventory",
			source: "flag = a =< b\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "mid-word and is a name, not an operator",
			source: "x = a band b\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "trailing comma in a call",
			source: "x = f(1,)\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "bare not with no operand",
			source: "x = not\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "a lone = inside a value is not an operator",
			source: "x = a = b\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}
