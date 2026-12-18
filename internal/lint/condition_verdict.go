package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// conditionVerdictMessage words quirk 67's error for an if condition that
// is not one expression. The documented header form writes one condition
// between if and then, so the message states the defect and the fix; the
// runtime outcome, Observed for some shapes, stays in the guide.
const (
	conditionVerdictMessage = "The condition of this %s, %s, is not one expression. Write the condition as one expression, such as count > 0."
	testVerdictMessage      = "The test of this selectCase line, %s, is not one expression. Write the test as one expression, such as a name or a call."
	// untilCloserHint is added to quirk 67's message for an until whose
	// condition starts with a lone =. It describes how the line is read and
	// makes no claim about what a run does.
	untilCloserHint = " Inside a repeat this line closes the loop; to assign a value, use a name other than until."
)

// conditionVerdictFinding reports quirk 67's error for a statement whose
// condition slot the parser could not read as one expression (CondFailed).
func conditionVerdictFinding(stmt *syntax.Stmt) (Finding, bool) {
	if !stmt.CondFailed {
		return Finding{}, false
	}
	if _, miscased := syntax.MiscasedThen(stmt.Condition); stmt.Kind == syntax.If && miscased {
		// The condition swallowed a then spelled in another case; quirk 68
		// names that line.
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
		return Finding{stmt.Line, Error, fmt.Sprintf(testVerdictMessage, stmt.Condition), CheckMalformedCondition}, true
	}
	message := fmt.Sprintf(conditionVerdictMessage, where, stmt.Condition)
	if stmt.Kind == syntax.Until && startsWithLoneEquals(stmt.Condition) {
		// An until that starts with a lone = is the loop's closer with = in
		// its condition: say the line closes the loop, not that it assigns.
		message += untilCloserHint
	}
	return Finding{stmt.Line, Error, message, CheckMalformedCondition}, true
}

// startsWithLoneEquals reports whether a condition starts with = and not ==.
func startsWithLoneEquals(condition string) bool {
	trimmed := strings.TrimSpace(condition)
	return strings.HasPrefix(trimmed, "=") && !strings.HasPrefix(trimmed, "==")
}
