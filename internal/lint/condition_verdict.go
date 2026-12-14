package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// conditionVerdictMessage words quirk 67's error for an if condition that
// is not one expression. The documented header form writes one condition
// between if and then, so the message states the defect and the fix; the
// runtime outcome is not verified and stays in the guide.
const (
	conditionVerdictMessage = "The condition of this %s, %s, is not one expression. Write the condition as one expression, such as count > 0."
	testVerdictMessage      = "The test of this selectCase line, %s, is not one expression. Write the test as one expression, such as a name or a call."
)

// conditionVerdictFinding reports quirk 67's error for a statement whose
// condition slot the parser could not read as one expression (CondFailed).
func conditionVerdictFinding(stmt *syntax.Stmt) (Finding, bool) {
	if !stmt.CondFailed {
		return Finding{}, false
	}
	if stmt.Kind == syntax.Until && strings.HasPrefix(stmt.Condition, "=") {
		// until = 3 is a closing word followed by a lone =: whether it
		// assigns to a name inside its own block is an open question
		// (the closing-word tickets), and the line stays silent until
		// that is decided.
		return Finding{}, false
	}
	if stmt.Kind == syntax.If && holdsMiscasedThen(stmt.Condition) {
		// The condition swallowed a then spelled in another case; the
		// miscased-word rule (CLS-R8) names that line.
		return Finding{}, false
	}
	if _, merged := mergedOperatorFinding(stmt); merged {
		// Quirk 44 names the merged operator characters the slot holds.
		return Finding{}, false
	}
	if _, comma := decimalCommaFinding(stmt); comma {
		// Quirk 45 names the number written with a comma.
		return Finding{}, false
	}
	if conditionHasBareEquals(stmt.Condition) {
		// The single-= check names the lone = the parse rejects.
		return Finding{}, false
	}
	masked, _ := maskStrings(stmt.Text)
	if scan := scanShape(masked); !scan.balanced {
		// An unbalanced slot keeps the group findings: the slot failure
		// is that group shape or arrives with it.
		return Finding{}, false
	}
	where := "if header"
	switch stmt.Kind {
	case syntax.Until:
		where = "until line"
	case syntax.SelectCase:
		return Finding{stmt.Line, Error, fmt.Sprintf(testVerdictMessage, stmt.Condition)}, true
	}
	return Finding{stmt.Line, Error, fmt.Sprintf(conditionVerdictMessage, where, stmt.Condition)}, true
}

// holdsMiscasedThen reports whether a condition holds, outside quoted
// text, a whole word that spells then in another case: the exact-case cut
// passed it by, so the condition runs on to the end of the header.
func holdsMiscasedThen(condition string) bool {
	masked, ok := maskStrings(condition)
	if !ok {
		return false
	}
	for _, token := range scanShape(masked).tokens {
		if token.kind == shapeName && token.text != "then" && strings.EqualFold(token.text, "then") {
			return true
		}
	}
	return false
}
