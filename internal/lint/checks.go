package lint

// Check is the stable name a finding prints after its message (ADR 0003). There
// is one per check section of the linter guide (docs/lint.md), named by hand.
// A name holds neither the finding's kind nor its tier, and it stays the same
// when the section is reworded, changes severity, or moves between tiers.
type Check string

// The check names, in guide order. Adding a check means adding its name here,
// to Checks, and a name line to its guide section; make check-docs fails
// unless the two match one-to-one.
const (
	// Line ends.
	CheckBareLineFeed Check = "bare-line-feed"

	// Control flow.
	CheckUnclosedBlock           Check = "unclosed-block"
	CheckNextIndexMismatch       Check = "next-index-mismatch"
	CheckMalformedNext           Check = "malformed-next"
	CheckZeroStep                Check = "zero-step"
	CheckReversedForRange        Check = "reversed-for-range"
	CheckNextWithoutFor          Check = "next-without-for"
	CheckLoopIndexReassigned     Check = "loop-index-reassigned"
	CheckForHeaderSplit          Check = "for-header-split"
	CheckMalformedForHeader      Check = "malformed-for-header"
	CheckMalformedCondition      Check = "malformed-condition"
	CheckMalformedBlockHeader    Check = "malformed-block-header"
	CheckTextAfterBlockWord      Check = "text-after-block-word"
	CheckCaseElseWithoutCase     Check = "case-else-without-case"
	CheckCaseStructure           Check = "case-structure"
	CheckReversedCaseRange       Check = "reversed-case-range"
	CheckDuplicateCaseValue      Check = "duplicate-case-value"
	CheckCaseComparisonWithoutIs Check = "case-comparison-without-is"
	CheckQuotedCommaInCase       Check = "quoted-comma-in-case"
	CheckStrayCloser             Check = "stray-closer"
	CheckElseifLine              Check = "elseif-line"
	CheckMiscasedIfWord          Check = "miscased-if-word"
	CheckMalformedGoto           Check = "malformed-goto"
	CheckUnknownLabel            Check = "unknown-label"
	CheckAssignmentShapedLabel   Check = "assignment-shaped-label"
	CheckGotoIntoBlock           Check = "goto-into-block"
	CheckGotoRepeatedLabel       Check = "goto-repeated-label"
	CheckGotoBackWithoutExit     Check = "goto-back-without-exit"
	CheckGotoOutOfRepeat         Check = "goto-out-of-repeat"
	CheckGotoBackInLoopBody      Check = "goto-back-in-loop-body"
	CheckUnclosedFunction        Check = "unclosed-function"
	CheckFunctionEndInBlock      Check = "function-end-in-block"

	// Assignments and names.
	CheckDigitLedTarget     Check = "digit-led-target"
	CheckDigitLedOperand    Check = "digit-led-operand"
	CheckTwoNameTarget      Check = "two-name-target"
	CheckMultiTokenTarget   Check = "multi-token-target"
	CheckSignedTarget       Check = "signed-target"
	CheckFirstEqualsSplit   Check = "first-equals-split"
	CheckUnterminatedString Check = "unterminated-string"
	CheckQuotedBoolean      Check = "quoted-boolean"

	// Expressions.
	CheckSingleEqualsInCondition Check = "single-equals-in-condition"
	CheckNonBooleanCondition     Check = "non-boolean-condition"
	CheckStringIndex             Check = "string-index"
	CheckFractionalIndex         Check = "fractional-index"
	CheckMalformedValue          Check = "malformed-value"
	CheckMergedOperator          Check = "merged-operator"
	CheckSignAfterOperator       Check = "sign-after-operator"
	CheckDecimalComma            Check = "decimal-comma"
	CheckUnbalancedGroup         Check = "unbalanced-group"
	CheckQuotedOpenParenthesis   Check = "quoted-open-parenthesis"
	CheckQuotedBracketInGroup    Check = "quoted-bracket-in-group"
	CheckSurplusCloser           Check = "surplus-closer"
	CheckArithmeticInComparison  Check = "arithmetic-in-comparison"
	CheckOperatorAfterComparison Check = "operator-after-comparison"
	CheckCaseBoundOperator       Check = "case-bound-operator"
	CheckNotAfterOperator        Check = "not-after-operator"
	CheckNotBeforeOperator       Check = "not-before-operator"
	CheckNotBeforeComparison     Check = "not-before-comparison"
	CheckGluedLogicalWord        Check = "glued-logical-word"
	CheckSecondIndex             Check = "second-index"
	CheckIndexAfterCall          Check = "index-after-call"
	CheckTextInArithmetic        Check = "text-in-arithmetic"
	CheckNumberSpelling          Check = "number-spelling"
	CheckUnknownFunction         Check = "unknown-function"
	CheckMiscasedFunction        Check = "miscased-function"

	// Extra warnings (--extra-warnings).
	CheckCaseTwinName      Check = "case-twin-name"
	CheckMixedAndOr        Check = "mixed-and-or"
	CheckChainedPower      Check = "chained-power"
	CheckKeywordPrefixName Check = "keyword-prefix-name"
	CheckKeywordAsName     Check = "keyword-as-name"

	// The external-parameter advisory (--external-params).
	CheckExternalParameterRead Check = "external-parameter-read"
)

// Checks lists every check name in guide order: the one table the guide's name
// lines are gated against.
var Checks = []Check{
	CheckBareLineFeed,

	CheckUnclosedBlock, CheckNextIndexMismatch, CheckMalformedNext, CheckZeroStep,
	CheckReversedForRange, CheckNextWithoutFor, CheckLoopIndexReassigned,
	CheckForHeaderSplit, CheckMalformedForHeader, CheckMalformedCondition,
	CheckMalformedBlockHeader, CheckTextAfterBlockWord, CheckCaseElseWithoutCase,
	CheckCaseStructure, CheckReversedCaseRange, CheckDuplicateCaseValue,
	CheckCaseComparisonWithoutIs, CheckQuotedCommaInCase, CheckStrayCloser,
	CheckElseifLine, CheckMiscasedIfWord, CheckMalformedGoto, CheckUnknownLabel,
	CheckAssignmentShapedLabel, CheckGotoIntoBlock, CheckGotoRepeatedLabel, CheckGotoBackWithoutExit,
	CheckGotoOutOfRepeat, CheckGotoBackInLoopBody, CheckUnclosedFunction,
	CheckFunctionEndInBlock,

	CheckDigitLedTarget, CheckDigitLedOperand, CheckTwoNameTarget, CheckMultiTokenTarget,
	CheckSignedTarget, CheckFirstEqualsSplit, CheckUnterminatedString,
	CheckQuotedBoolean,

	CheckSingleEqualsInCondition, CheckNonBooleanCondition, CheckStringIndex,
	CheckFractionalIndex, CheckMalformedValue, CheckMergedOperator,
	CheckSignAfterOperator, CheckDecimalComma, CheckUnbalancedGroup,
	CheckQuotedOpenParenthesis, CheckQuotedBracketInGroup, CheckSurplusCloser,
	CheckArithmeticInComparison, CheckOperatorAfterComparison,
	CheckCaseBoundOperator, CheckNotAfterOperator, CheckNotBeforeOperator,
	CheckNotBeforeComparison, CheckGluedLogicalWord, CheckSecondIndex,
	CheckIndexAfterCall, CheckTextInArithmetic, CheckNumberSpelling,
	CheckUnknownFunction, CheckMiscasedFunction,

	CheckCaseTwinName, CheckMixedAndOr, CheckChainedPower, CheckKeywordPrefixName,
	CheckKeywordAsName,

	CheckExternalParameterRead,
}
