package lint

import "testing"

// The condition slots (an if condition, an until condition, a selectCase
// test) are parsed trees. The checks that read them judge the tree when the
// slot parses, and the findings stay those the masked line scan produced:
// each case pins one condition-slot line's full findings, -x on.
func TestConditionSlotTreesKeepFindings(t *testing.T) {
	const (
		stringIndex   = "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes."
		bareLiteral   = "This condition is a single literal, which cannot be a Boolean test. Compare it with a comparison operator, or use a Boolean expression."
		singleEquals  = "This condition uses a single = where PCM compares with ==. Replace = with ==."
		fractional15  = "The index is the fractional number 1.5; use an integer literal or a parameter with an integer value for the index."
		twinReady     = "Ready defines a separate parameter from ready; PCM names are case-sensitive."
		unknownFooBar = "fooBar is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented."
		miscasedMsg   = "Message is not a PCM function name, and PCM names are case-sensitive. Write the function as message."
	)
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"string index in an if condition", "if x[\"a\"] > 0 then\nendif\n", []Finding{{1, Error, stringIndex}}},
		{"string index in an until condition", "repeat\nuntil x[\"k\"] > b\n", []Finding{{2, Error, stringIndex}}},
		{"string index in a selectCase test", "selectCase x[\"k\"]\ncase 1\nendSelect\n", []Finding{{1, Error, stringIndex}}},
		{"fractional index in an if condition", "if x[1.5] > 0 then\nendif\n", []Finding{{1, Warning, fractional15}}},
		{"comparison mixed with +", "if a + 1 > b then\nendif\n", []Finding{{1, Warning, comparisonAdditiveMessage}}},
		{"comparison inside a group stays quiet", "if (a + 1) > b then\nendif\n", nil},
		{"and and or share a group", "if a and b or c then\nendif\n", []Finding{{1, Warning, andOrGroupingMessage}}},
		{"chained power", "repeat\nuntil 2**3**2 > a\n", []Finding{{2, Warning, powerGroupingMessage}}},
		{"case twin in a condition", "ready = 1\nif Ready then\nendif\n", []Finding{{2, Warning, twinReady}}},
		{"bare number condition", "if 3 then\nendif\n", []Finding{{1, Error, bareLiteral}}},
		{"bare text until condition", "repeat\nuntil \"a\"\n", []Finding{{2, Error, bareLiteral}}},
		{"signed number is an expression", "if -3 then\nendif\n", nil},
		{"unknown call in a selectCase test", "selectCase fooBar(x)\ncase 1\nendSelect\n", []Finding{{1, Error, unknownFooBar}}},
		{"miscased call in an if condition", "if Message(x) > 1 then\nendif\n", []Finding{{1, Error, miscasedMsg}}},
		{"logical word before a group is not a call", "if a and (b) then\nendif\n", nil},
		// The lexer reads a signed exponent as a digit-led name, its sign, and
		// a number, so the condition holds the same split as the value slot,
		// and quirk 85 names the spelling in both.
		{"signed exponent splits like the value slot", "if a < 1e-3 then\nendif\ny = a < 1e-3\n",
			[]Finding{signedExponentAt(1, "1e-3", "-", "1e", "3", "0.001"), signedExponentAt(3, "1e-3", "-", "1e", "3", "0.001")}},
		// A slot the parser rejects keeps the findings of its own text.
		{"unclosed group", "if (a > 0 then\nendif\n", []Finding{{1, Error, unbalancedParenthesesMessage}}},
		{"surplus closer", "repeat\nuntil x > 1)\n", []Finding{{2, Warning, surplusCloserMessage}}},
		{"single = fails the parse", "if a = b then\nendif\n", []Finding{{1, Error, singleEquals}}},
		{"rejected slot reads its calls from text", "if Foo(x) = 1 then\nendif\n",
			[]Finding{{1, Error, singleEquals}, {1, Error, "Foo is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented."}}},
		{"rejected slot: an attribute call is not read", "if a.Foo(x) = 1 then\nendif\n", []Finding{{1, Error, singleEquals}}},
		{"rejected slot: a digit-led name is not a call", "if 2Foo(x) = 1 then\nendif\n", []Finding{{1, Error, singleEquals}}},
		{"rejected slot: not before a group is not a call", "if not (a) = b then\nendif\n", []Finding{{1, Error, singleEquals}}},
		{"empty until condition", "repeat\nuntil\n", []Finding{{2, Error, missingConditionMessage}}},
		// An if header with text after then keeps the whole line's scan: its
		// cut is not the condition alone.
		{"bare number before text after then", "if 3 then x = 1\nendif\n", []Finding{{1, Error, textAfterThenMessage}, {1, Error, bareLiteral}}},
		{"bare text before text after then", "if \"a\" then x = 1\nendif\n", []Finding{{1, Error, textAfterThenMessage}, {1, Error, bareLiteral}}},
		{"comparison mixed before text after then", "if a + 1 > b then x = 1\nendif\n",
			[]Finding{{1, Error, textAfterThenMessage}, {1, Warning, comparisonAdditiveMessage}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, test.want)
		})
	}
}
