package lint

import "pcm-lang/internal/syntax"

const (
	textAfterThenMessage      = "This if line has text after then. Move it to its own line inside the block."
	missingIfConditionMessage = "The if statement is missing its condition."
	missingTestMessage        = "The selectCase statement is missing its test expression."
	missingConditionMessage   = "The until statement is missing its condition."
	noCaseMessage             = "No case precedes this caseElse, so only the default can run. Add at least one case before caseElse."
)

// caseElseFindings reports caseElse statements with no case before them in
// the selection they belong to, evaluated over the flow pass's pairing and
// the parsed tree's real case structure. Each selection the tree paired with
// its own endSelect walks its subtree in document order: a case sets the
// seen marker, a caseElse with the marker unset reports. A nested block the
// pairing vouches for keeps its case lines to itself; every other nested
// block — degraded, unpaired, or closed by the wrong kind — keeps its
// statements in the selection's walk, the way the shipped line scan treated
// the pairings it could not vouch for. A selection that never reached its
// endSelect, a degraded one, and one with a degraded closer stay silent.
func caseElseFindings(fl *flow) []Finding {
	var findings []Finding
	for _, blk := range fl.blocks {
		if blk.stmt.Kind != syntax.SelectCase || !selectionPaired(blk) {
			continue
		}
		seenCase := false
		findings = append(findings, selectionFindings(fl, blk.stmt.Body, &seenCase)...)
	}
	return findings
}

// selectionPaired reports whether a selection's pairing is one the case
// checks can rely on: the tree closed it with its own endSelect, the opener
// and closer carry no malformed-header diagnostic, and no selection without
// a test expression inside it marks the pairing unreliable. The shipped scan
// dropped the pairings it could not vouch for; a malformed selectCase opener
// marked every selection open around it, and in the tree the selections open
// around a statement are exactly its ancestors, so one inside the subtree
// gates the block that holds it.
func selectionPaired(blk *flowBlock) bool {
	return blk.paired && openerIntact(blk) && !blk.closer.Degraded &&
		!hasDegradedSelection(blk.stmt.Body)
}

// openerIntact reports whether the block's opener is the shape the shipped
// scan called valid. A selectCase opener also carries the selection's own
// no-case diagnostic, so the test expression the boundary check required is
// read from the slot itself.
func openerIntact(blk *flowBlock) bool {
	if blk.stmt.Kind == syntax.SelectCase {
		return blk.stmt.Condition != ""
	}
	return !blk.stmt.Degraded
}

// hasDegradedSelection reports whether a selectCase without a test
// expression sits anywhere in the subtree.
func hasDegradedSelection(stmts []*syntax.Stmt) bool {
	for _, stmt := range stmts {
		if stmt.Kind == syntax.SelectCase && stmt.Condition == "" {
			return true
		}
		if hasDegradedSelection(stmt.Body) || hasDegradedSelection(stmt.ElseBody) {
			return true
		}
	}
	return false
}

// selectionFindings walks one selection's subtree in document order, judging
// each caseElse against the case lines that came before it. The walk
// descends into every nested block the pairing does not vouch for, so a case
// line sitting in an unreliable nested block still counts and a stray
// caseElse is still judged against the selection that contains it.
func selectionFindings(fl *flow, stmts []*syntax.Stmt, seenCase *bool) []Finding {
	var findings []Finding
	for _, stmt := range stmts {
		switch stmt.Kind {
		case syntax.Case:
			*seenCase = true
		case syntax.CaseElse:
			if !*seenCase {
				findings = append(findings, Finding{stmt.Line, Error, noCaseMessage, CheckCaseElseWithoutCase})
			}
		case syntax.If, syntax.For, syntax.Repeat, syntax.SelectCase:
			if !blockShelters(fl, stmt) {
				findings = append(findings, selectionFindings(fl, stmt.Body, seenCase)...)
				if stmt.Kind == syntax.If {
					findings = append(findings, selectionFindings(fl, stmt.ElseBody, seenCase)...)
				}
			}
		}
	}
	return findings
}

// blockShelters reports whether the block opened at stmt keeps its case
// lines to itself: the flow pass paired it with its own closer, the opener
// and closer carry no malformed-header diagnostic. Everything else keeps its
// statements in the outer selection's walk.
func blockShelters(fl *flow, stmt *syntax.Stmt) bool {
	blk := fl.byOpen[stmt.Line]
	if blk == nil || !blk.paired {
		return false
	}
	if blk.closer != nil && blk.closer.Degraded {
		return false
	}
	return openerIntact(blk)
}
