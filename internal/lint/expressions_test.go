package lint

import (
	"reflect"
	"strings"
	"testing"
)

func TestStatementAcceptsAssignmentsIndexedWritesAndCalls(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		target string
		valid  bool
	}{
		{"plain assignment", "x = 1", "x", true},
		{"assignment with arithmetic", "x = y + z", "x", true},
		{"parenthesized expression", "x = (1 + 2) * 3", "x", true},
		{"signed literal", "x = -1 + 2", "x", true},
		{"not operator", "x = not y", "x", true},
		{"indexed write target", "a[1] = 2", "a[1]", true},
		{"named index write target", "a[i] = 2", "", true},
		{"nested index does not chain", "x = a[1][2]", "x", false},
		{"index in value", "x[1] = 2", "x[1]", true},
		{"call without arguments", "foo()", "", true},
		{"call with arguments", "foo(1, 2)", "", true},
		{"nested calls", "x = f(g(1), 2)", "x", true},
		{"trailing text after the value keeps the target", "x = 1 extra", "x", false},
		{"empty right side keeps the target", "x =", "x", false},
		{"comparison is not a statement", "x == 1", "", false},
		{"number cannot head a statement", "1 = 2", "", false},
		{"operator name cannot be an operand", "x = and + 1", "x", false},
		{"not without an operand", "x = not", "x", false},
		{"call without parentheses", "foo", "", false},
		{"trailing comma in arguments", "foo(1,)", "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			target, valid, _ := runStatement(t, test.text)
			if target != test.target || valid != test.valid {
				t.Fatalf("statement(%q) = (%q, %v), want (%q, %v)",
					test.text, target, valid, test.target, test.valid)
			}
		})
	}
}

func TestConditionProvesOnlyNumericLiteralComparisons(t *testing.T) {
	tests := []struct {
		name           string
		text           string
		guaranteedBool bool
		valid          bool
	}{
		{"name condition parses without proof", "if x then", false, true},
		{"literal comparison", "if 1 < 2 then", true, true},
		{"equality comparison", "if 1 == 1 then", true, true},
		{"parenthesized left operand", "if (1 < 2) then", true, true},
		{"signed operand in its own group", "if (-1) < 2 then", true, true},
		{"parenthesized signed right operand", "if 1 < (-2) then", true, true},
		{"parenthesized plain right operand", "if 1 < (2) then", true, true},
		{"signed left operand sharing the comparison group", "if (-1 < 2) then", false, true},
		{"signed left operand without its own group", "if -1 < 2 then", false, true},
		{"signed right operand without its own group", "if 1 < -2 then", false, true},
		{"arithmetic on the right side is not proven", "if 1 < 2 + 3 then", false, true},
		{"string literals are not numeric", "if \"a\" < \"b\" then", false, true},
		{"name comparison parses without proof", "if x == 1 then", false, true},
		{"assignment sign ends the condition expression", "if x = 1 then", false, false},
		{"unterminated right group", "if 1 < (2 then", false, false},
		{"missing then", "if 1 < 2", false, false},
		{"trailing text after then", "if 1 < 2 then extra", true, false},
		{"not a condition", "else", false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			guaranteed, valid := newExpressionParser(test.text).condition()
			if guaranteed != test.guaranteedBool || valid != test.valid {
				t.Fatalf("condition(%q) = (%v, %v), want (%v, %v)",
					test.text, guaranteed, valid, test.guaranteedBool, test.valid)
			}
		})
	}
}

func TestReadsStopAtTheFirstOpaqueCall(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		reads  []string
		opaque bool
	}{
		{"plain reads", "x = y + z", []string{"y", "z"}, false},
		{"target is not a read", "x = 1", nil, false},
		{"read after an unknown call is unreached", "x = foo(y) + z", []string{"y"}, true},
		{"reads before an unknown call are kept", "x = y + foo(z)", []string{"y", "z"}, true},
		{"argument reads are kept", "x = f(y, z)", []string{"y", "z"}, true},
		{"an inner opaque call hides later argument reads", "x = f(g(y), z)", []string{"y"}, true},
		{"message is not opaque", "x = message(y) + z", []string{"y", "z"}, false},
		{"message statement", "message(x)", []string{"x"}, false},
		{"unknown call statement", "foo(x)", []string{"x"}, true},
		{"opaque call inside a known call", "x = message(foo())", nil, true},
		{"two unknown calls", "x = f(y) + g(z)", []string{"y"}, true},
		{"call without arguments reads nothing", "x = foo()", nil, true},
		{"assignment right side only", "y = x", []string{"x"}, false},
		{
			// The indexed base a is recorded as an indexed access: a literal
			// index becomes a read key, an expression index lands in
			// indexedReads, and the index read i stays among the reads.
			name:   "indexed base records the index read only",
			text:   "x = a[i]",
			reads:  []string{"i"},
			opaque: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, parser := runStatement(t, test.text)
			if !reflect.DeepEqual(parser.reads, test.reads) || parser.opaque != test.opaque {
				t.Fatalf("statement(%q) reads %q opaque %v, want reads %q opaque %v",
					test.text, parser.reads, parser.opaque, test.reads, test.opaque)
			}
		})
	}
}

func TestParserRecordsIndexedAccessPerIndexedExpression(t *testing.T) {
	// A literal-index read records its full indexed text as the read key, the
	// same key a literal-index write registers; an expression-index read is
	// recorded separately because its value cannot be resolved to a key.
	tests := []struct {
		name         string
		text         string
		reads        []string
		indexedReads []string
	}{
		{"literal index read records its key", "x = PX[9]", []string{"PX[9]"}, nil},
		{"expression index read records the index read only", "x = PX[i]", []string{"i"}, []string{"PX[i]"}},
		{"arithmetic index stays an expression index", "x = PX[i + 1]", []string{"i"}, []string{"PX[i + 1]"}},
		{"the literal key joins the other reads in order", "x = PX[9] + c", []string{"PX[9]", "c"}, nil},
		{"an opaque call in the index hides the indexed read", "x = PX[foo()]", nil, nil},
		{"a read after an opaque call is unreached", "x = foo() + PX[9]", nil, nil},
		{"a negated literal is a literal key", "x = PX[-1]", []string{"PX[-1]"}, nil},
		{"plus-signed and quoted indexes are not literal keys", `x = PX[+1] + PY["k"]`, nil, []string{"PX[+1]", `PY["k"]`}},
		{"surrounding whitespace is trimmed from the key", "x = PX[ 2 ]", []string{"PX[2]"}, nil},
		{"a float index is a literal key", "x = PX[2.5]", []string{"PX[2.5]"}, nil},
		{"an unterminated index records nothing", "x = PX[9", nil, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, parser := runStatement(t, test.text)
			if !reflect.DeepEqual(parser.reads, test.reads) || !reflect.DeepEqual(parser.indexedReads, test.indexedReads) {
				t.Fatalf("statement(%q) reads %q indexedReads %q, want reads %q indexedReads %q",
					test.text, parser.reads, parser.indexedReads, test.reads, test.indexedReads)
			}
		})
	}
}

func TestExpressionDepthIsBounded(t *testing.T) {
	deep := "x = " + strings.Repeat("(", 511) + "1" + strings.Repeat(")", 511)
	if _, valid, _ := runStatement(t, deep); !valid {
		t.Fatal("511 nested groups should still parse")
	}
	deeper := "x = " + strings.Repeat("(", 512) + "1" + strings.Repeat(")", 512)
	if _, valid, _ := runStatement(t, deeper); valid {
		t.Fatal("512 nested groups should hit the depth bound")
	}
}

func TestIsBinaryOperatorCoversArithmeticLogicAndComparison(t *testing.T) {
	for _, op := range []string{"+", "-", "*", "/", "**", "and", "AND", "or", "<", ">", "<>", "==", ">=", "<="} {
		if !isBinaryOperator(op) {
			t.Fatalf("isBinaryOperator(%q) = false, want true", op)
		}
	}
	for _, op := range []string{"=", "then", "not", "mod", "<>="} {
		if isBinaryOperator(op) {
			t.Fatalf("isBinaryOperator(%q) = true, want false", op)
		}
	}
}
