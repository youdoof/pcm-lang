package lint

import (
	"fmt"
	"testing"
)

// The condition verdict (quirk 67): an if condition, an until condition
// and a selectCase test that is not one expression is a default error. Each
// case pins its line's full findings, -x on.
func TestConditionVerdict(t *testing.T) {
	const (
		ifFix    = " is not one expression. Write the condition as one expression, such as count > 0."
		untilFix = ifFix
	)
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a dangling operator in an if condition", "a = 1\nif a > then\nendif\n",
			[]Finding{{2, Error, "The condition of this if header, a >," + ifFix, CheckMalformedCondition}}},
		{"two operands in an until condition", "a = 1\nrepeat\na = a + 1\nuntil a a\n",
			[]Finding{{4, Error, "The condition of this until line, a a," + untilFix, CheckMalformedCondition}}},
		{"two operands in a selectCase test", "a = 1\nselectCase a a\ncase 1\na = 2\nendSelect\n",
			[]Finding{{2, Error, "The test of this selectCase line, a a, is not one expression. Write the test as one expression, such as a name or a call.", CheckMalformedCondition}}},
		// A header written with a lone = and no left operand reads as the
		// if statement, so its condition is judged; -x adds quirk 25.
		{"an if header written as an assignment", "if = 1 then\nendif\n",
			[]Finding{
				{1, Error, "The condition of this if header, = 1," + ifFix, CheckMalformedCondition},
				{1, Warning, fmt.Sprintf(keywordNameMessage, "if"), CheckKeywordAsName},
			}},
		// Inside its repeat an until that starts with = closes the loop with a
		// condition that is not one expression: quirk 67 reports it, with the
		// sentence that says the line closes the loop. -x adds quirk 25 beside.
		{"until = inside its repeat is quirk 67 with the closer hint", "repeat\nuntil = 3\n",
			[]Finding{
				{2, Error, "The condition of this until line, = 3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until.", CheckMalformedCondition},
				{2, Warning, fmt.Sprintf(keywordNameMessage, "until"), CheckKeywordAsName},
			}},
		{"until =3 inside its repeat is quirk 67 with the closer hint", "repeat\nuntil =3\n",
			[]Finding{
				{2, Error, "The condition of this until line, =3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until.", CheckMalformedCondition},
				{2, Warning, fmt.Sprintf(keywordNameMessage, "until"), CheckKeywordAsName},
			}},
		{"until == inside its repeat is quirk 67 without the hint", "repeat\nuntil == 3\n",
			[]Finding{
				{2, Error, "The condition of this until line, == 3, is not one expression. Write the condition as one expression, such as count > 0.", CheckMalformedCondition},
				{2, Warning, fmt.Sprintf(keywordNameMessage, "until"), CheckKeywordAsName},
			}},
		{"UNTIL = inside its repeat is quirk 67 in any case", "repeat\nUNTIL = 3\n",
			[]Finding{
				{2, Error, "The condition of this until line, = 3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until.", CheckMalformedCondition},
				{2, Warning, fmt.Sprintf(keywordNameMessage, "until"), CheckKeywordAsName},
			}},
		// A top-level until = is an assignment, not a closer: no verdict, and
		// -x adds only quirk 25's name warning.
		{"a top-level until = gets no verdict", "until = 3\n",
			[]Finding{{1, Warning, "The name until is spelled like the keyword until; inside an open repeat block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword.", CheckKeywordAsName}}},
		{"an until with one-expression condition inside its repeat stays silent", "repeat\nuntil x == 3\n", nil},
		{"glued =< inside its repeat keeps quirk 44", "repeat\nuntil =< 3\n",
			[]Finding{
				{2, Error, "The operator characters =< are written together, and PCM has no =< operator. To compare, write <=.", CheckMergedOperator},
				{2, Warning, fmt.Sprintf(keywordNameMessage, "until"), CheckKeywordAsName},
			}},
		// A miscased then is swallowed by the condition. Naming it is the
		// miscased-word rule's (CLS-R8), so the verdict stays silent.
		{"a miscased then stays with the miscased-word rule", "x = 1\nif x THEN\nendif\n",
			[]Finding{{2, Warning, "This THEN is not read as then: if, then, else and endif are recognized only in lower case, so the condition runs on to the end of the line. Write then.", CheckMiscasedIfWord}}},
		{"a miscased then inside quotes is not a then", "x = 1\nif x \"THEN\" then\nendif\n",
			[]Finding{{2, Error, "The condition of this if header, x \"THEN\"," + ifFix, CheckMalformedCondition}}},
		{"a sound condition", "a = 1\nif a > 0 then\nendif\n", nil},
		// The verdict yields to the findings that already speak for the
		// slot's text, as quirks 37 and 20 do.
		{"an unclosed group keeps the unbalanced error", "a = 1\nif (a > 0 then\nendif\n",
			[]Finding{{2, Error, unbalancedParenthesesMessage, CheckUnbalancedGroup}}},
		{"a lone surplus closer keeps quirk 30", "if ))) then\nendif\n",
			[]Finding{{1, Warning, surplusCloserMessage, CheckSurplusCloser}}},
		{"a surplus closer in an until keeps quirk 30", "repeat\nuntil )))\n",
			[]Finding{{2, Warning, surplusCloserMessage, CheckSurplusCloser}}},
		{"a lone = keeps the single-= error", "a = 1\nif a = 1 then\nendif\n",
			[]Finding{{2, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}}},
		{"a lone = in an until keeps the single-= error", "a = 1\nrepeat\nuntil a = 1\n",
			[]Finding{{3, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}}},
		{"merged operator characters keep quirk 44", "a = 1\nif a >< 1 then\nendif\n",
			[]Finding{{2, Error, "The operator characters >< are written together, and PCM has no >< operator. To test that two values differ, write <>.", CheckMergedOperator}}},
		{"a decimal comma keeps quirk 45", "a = 1\nif a == 2,5 then\nendif\n",
			[]Finding{{2, Error, "The number 2,5 is written with a comma, and a PCM number takes a period as its decimal separator. Write the decimal point as a period, as in 12.5, and leave out any thousands separator.", CheckDecimalComma}}},
		// A header whose first-then cut leaves text behind is quirk 39's
		// or quirk 4's: the cut is not the condition that was written.
		{"text after then keeps quirk 39", "a = 1\nif a > then a = 0\nendif\n",
			[]Finding{{2, Error, "This if line has text after then. Move it to its own line inside the block.", CheckMalformedBlockHeader}}},
		{"a cut inside a name keeps quirk 4", "if thenX > then\nendif\n",
			[]Finding{{1, Error, "The if statement is missing its condition.", CheckMalformedBlockHeader}}},
		{"an empty until keeps its missing-condition error", "repeat\nuntil\n",
			[]Finding{{2, Error, "The until statement is missing its condition.", CheckMalformedBlockHeader}}},
		// A stray until is quirk 17's: no repeat reads its condition.
		{"a stray until keeps quirk 17", "until a a\n",
			[]Finding{{1, Error, "This until closes no open block. Remove it or add the block it should close.", CheckStrayCloser}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, test.want)
		})
	}
}
