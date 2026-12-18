package lint

import (
	"fmt"
	"strconv"
	"strings"

	"pcm-lang/internal/syntax"
)

// The structural Quirk findings: the shapes the Grammar document's Quirk
// table gives a decided severity, read from the parsed tree and the shared
// flow pass. Each shape's dial (docs/grammar.md, "The Quirk table") decides
// the finding kind here; a recorded silence — a bare next with no open
// block, and any next closer with no open block (docs/lint.md, "Malformed
// next closer") — stays silent.

const (
	elseifMessage               = "PCM has no elseif; nest an if inside else to test another condition in the alternative branch."
	caseAfterCaseElseMessage    = "This branch follows caseElse, so it never runs as a branch; caseElse runs when no case matched. Move it before caseElse."
	caseElseTrailingTextMessage = "This caseElse carries text after it; the documented form is caseElse alone. Remove the text."
	caseNoMatchMessage          = "This case line has no match list. Write at least one value, range, or is-comparison to match."
	reversedRangeMessage        = "This case range %s runs from the higher value to the lower one; ranges are written from lower to higher. Swap the two values."
	caseMissingIsMessage        = "This case match %s starts with a comparison operator but has no is, so it is not written as a comparison. Write it as %s."
	caseQuotedCommaMessage      = "The quoted text %s in this case's match list holds a comma, which separates two matches when quoted characters are counted. Put the text in a parameter before the selectCase, as in text = %s, and match the parameter."
	duplicateCaseMessage        = "The case value %s is already matched by an earlier case in this selection, and only the first match runs. Remove the duplicate."
	selectNoCaseMessage         = "This selection has no case branch, so only its caseElse can run. Add at least one case."
	outsideCaseMessage          = "This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch."
	secondElseMessage           = "The if at line %d already has an else. Remove the second else."
	noOpenIfMessage             = "This else has no open if. Remove it or add the if it belongs to."
	noOpenSelectionMessage      = "This %s has no open selectCase. Remove it or add the selectCase it belongs to."
	strayCloserMessage          = "This %s closes no open block. Remove it or add the block it should close."
	strayNextMessage            = "This next closes no open for loop. Remove it or add the loop it should close."
	wrongCloserMessage          = "This %s closes the %s block opened at line %d. Close each block with its own closing keyword."
	gotoTargetMessage           = "A goto needs exactly one destination: a label name or a number. Write the destination after goto."
	valueNotExpressionMessage   = "The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression."
	valueMissingMessage         = "This assignment has no value after the =, so nothing is assigned. Write the value to assign."
	commandNotExpressionMessage = "This command line does not form one expression. Write one expression, such as a call like message(\"ready\")."
)

// quirkFindings reports the structural quirks the parser and the flow pass
// record as tree shape:
//
//   - quirk 3, an elseif line (error): the documented alternative branch
//     nests an if inside else, so elseif is not a documented form.
//   - quirk 11, a case or caseElse branch after the selection's caseElse
//     (error); quirk 14, a caseElse with trailing text or a case with no
//     match list (error); quirk 15, a selection that closed with no case
//     (error); quirk 16, a statement directly under a selection (error) —
//     all read from the selection's real case structure.
//   - quirk 17, a closer or branch with no open block or of the wrong kind
//     (error): the flow pass knows which closer consumed which block, so a
//     crossed closer is named instead of guessed by prefix. A next closer
//     with no open block stays silent, per the recorded silences.
//   - quirk 21, a goto without exactly one destination (warning).
//   - quirks 50 and 51, a case match written as a comparison without is
//     (error) and quoted text holding a comma in a match list (warning).
//   - quirk 37, a value slot the parser could not read as one expression —
//     an assignment's value or a command line's expression (error).
//   - quirk 49, text after an else that splits its if, an endif that closes
//     its if, or a repeat opener (error); a stray or wrong-kind closer keeps
//     quirk 17 alone.
func quirkFindings(tree *syntax.Tree, fl *flow) []Finding {
	// closed maps each closer that consumed a block to whether the block
	// was its own kind.
	closed := make(map[*syntax.Stmt]bool, len(fl.blocks))
	var findings []Finding
	add := func(f Finding) {
		findings = append(findings, f)
	}
	for _, blk := range fl.blocks {
		if blk.closer == nil {
			continue
		}
		closed[blk.closer] = blk.paired
		if !blk.paired {
			// Quirk 17: the closer consumed a block of another kind.
			add(Finding{blk.closer.Line, Error, fmt.Sprintf(wrongCloserMessage,
				syntax.BlockName(blk.closer.Kind), syntax.BlockName(blk.stmt.Kind), blk.stmt.Line), CheckStrayCloser})
		}
	}
	walkQuirks(tree.Stmts, quirkScope{closed: closed}, add)
	return findings
}

// quirkScope carries what the walk needs to judge a statement against its
// enclosing block: the parent statement, whether the walk is inside the
// parent's else body, the closers the flow pass saw consume a block (and
// whether each closed its own kind), and the case values the enclosing
// selection has already matched (nil outside a selection).
type quirkScope struct {
	parent     *syntax.Stmt
	inElse     bool
	closed     map[*syntax.Stmt]bool
	caseValues map[string]bool
}

func walkQuirks(stmts []*syntax.Stmt, scope quirkScope, add func(Finding)) {
	for _, stmt := range stmts {
		quirkStatementFindings(stmt, scope, add)
		walkQuirks(stmt.Body, quirkScope{parent: stmt, closed: scope.closed, caseValues: scope.caseValues}, add)
		walkQuirks(stmt.ElseBody, quirkScope{parent: stmt, inElse: true, closed: scope.closed, caseValues: scope.caseValues}, add)
	}
}

// quirkStatementFindings judges one statement against its scope.
func quirkStatementFindings(stmt *syntax.Stmt, scope quirkScope, add func(Finding)) {
	switch stmt.Kind {
	case syntax.Expression:
		if fields := strings.Fields(stmt.Text); len(fields) > 0 && strings.EqualFold(fields[0], "elseif") {
			add(Finding{stmt.Line, Error, elseifMessage, CheckElseifLine}) // quirk 3
		}
		if finding, ok := valueSlotFinding(stmt); ok {
			add(finding) // quirk 37
		}
	case syntax.Assignment:
		if finding, ok := valueSlotFinding(stmt); ok {
			add(finding) // quirk 37
		}
	case syntax.For:
		if finding, ok := forHeaderFinding(stmt); ok {
			add(finding) // quirk 20
		}
	case syntax.If:
		if finding, ok := conditionVerdictFinding(stmt); ok {
			add(finding) // quirk 67
		}
	case syntax.Goto:
		if stmt.Label == "" {
			add(Finding{stmt.Line, Warning, gotoTargetMessage, CheckMalformedGoto}) // quirk 21
		}
	case syntax.Else:
		switch {
		case scope.parent == nil || scope.parent.Kind != syntax.If:
			add(Finding{stmt.Line, Error, noOpenIfMessage, CheckStrayCloser}) // quirk 17
		case scope.inElse:
			add(Finding{stmt.Line, Error, fmt.Sprintf(secondElseMessage, scope.parent.Line), CheckStrayCloser}) // quirk 17
		case hasDroppedTail(stmt):
			add(Finding{stmt.Line, Error, elseTailMessage, CheckTextAfterBlockWord}) // quirk 49
		}
	case syntax.Case, syntax.CaseElse:
		if scope.parent == nil || scope.parent.Kind != syntax.SelectCase {
			add(Finding{stmt.Line, Error, fmt.Sprintf(noOpenSelectionMessage, syntax.BlockName(stmt.Kind)), CheckStrayCloser}) // quirk 17
		}
	case syntax.EndIf, syntax.Until, syntax.EndSelect:
		paired, consumed := scope.closed[stmt]
		switch {
		case !consumed:
			add(Finding{stmt.Line, Error, fmt.Sprintf(strayCloserMessage, syntax.BlockName(stmt.Kind)), CheckStrayCloser}) // quirk 17
		case paired && hasDroppedTail(stmt):
			add(Finding{stmt.Line, Error, endifTailMessage, CheckTextAfterBlockWord}) // quirk 49
		}
		if consumed {
			if finding, ok := conditionVerdictFinding(stmt); ok {
				add(finding) // quirk 67
			}
		}
	case syntax.Next:
		if _, consumed := scope.closed[stmt]; !consumed {
			add(Finding{stmt.Line, Error, strayNextMessage, CheckNextWithoutFor}) // quirk 10
		}
	case syntax.Repeat:
		if hasDroppedTail(stmt) {
			add(Finding{stmt.Line, Error, repeatTailMessage, CheckTextAfterBlockWord}) // quirk 49
		}
	case syntax.SelectCase:
		if finding, ok := conditionVerdictFinding(stmt); ok {
			add(finding) // quirk 67
		}
		selectionQuirkFindings(stmt, add)
	}
}

// valueSlotFinding reports quirk 37's error for a statement whose value
// slot the parser could not read as one expression. The parser records the
// slot's verdict as ValueFailed — the empty slot of a malformed assignment,
// or a value expression the parse rejected — so the check judges the
// verdict and not diagnostic text. The message follows the slot's own
// shape: an assignment attempt with nothing after the =, an assignment
// value that is not one expression, or a command line that forms no
// expression at all.
//
// Composition with the checks that already speak for a degraded line:
//
//   - An unbalanced line keeps the group findings — the unbalanced error
//     for unclosed groups, quirk 30's surplus-closer warning for a closer
//     that closes nothing — because a slot failure on such a line is that
//     group shape or arrives with it, and the value-slot finding would
//     restate it. The line's masked groups decide, over the same scan the
//     line-level checks run.
//   - An elseif line keeps quirk 3's error and an unterminated line the
//     unterminated-string error: the parse routes both around the value
//     slot, so neither carries the ValueFailed verdict.
//   - An assignment the parser rejected at the target keeps the
//     target findings and stays silent here: the parse stopped at the
//     target and never judged the value, so the failure is the target's.
//
// The masked line is taken without the quoting guard statementLine hosts:
// a value-slot failure's line always closes its quotes, because the parse
// routes every quote-broken line to the unterminated-string path before
// any value slot is classified, and the mask reads quoting by the same
// rule the lexer does.
func valueSlotFinding(stmt *syntax.Stmt) (Finding, bool) {
	if !stmt.ValueFailed || stmt.Split != syntax.SplitPlain {
		// A comparison or chained split fails its value slot by
		// construction; quirk 42 names that line's defect.
		return Finding{}, false
	}
	if stmt.Miscased != "" {
		// A miscased else or endif is a command line only because of its
		// casing; quirk 68 names that line.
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
	masked, _ := maskStrings(stmt.Text)
	if scan := scanShape(masked); !scan.balanced {
		return Finding{}, false
	}
	switch {
	case stmt.Kind == syntax.Assignment:
		return Finding{stmt.Line, Error, valueNotExpressionMessage, CheckMalformedValue}, true
	case stmt.AssignmentShaped:
		// An assignment-shaped command line carries the verdict only when
		// its value slot is empty: a rejected target stops the parse before
		// the slot, so it never sets the verdict.
		return Finding{stmt.Line, Error, valueMissingMessage, CheckMalformedValue}, true
	default:
		return Finding{stmt.Line, Error, commandNotExpressionMessage, CheckMalformedValue}, true
	}
}

// selectionQuirkFindings judges one selection's real case structure: the
// branch order (quirk 11), the branch shapes (quirk 14), a statement
// outside a case branch (quirk 16), and — when the selection reached its
// endSelect — the no-case selection (quirk 15).
func selectionQuirkFindings(stmt *syntax.Stmt, add func(Finding)) {
	seenCaseElse := false
	hasCase := false
	seenValues := map[string]bool{}
	for _, child := range stmt.Body {
		switch child.Kind {
		case syntax.Case, syntax.CaseElse:
			if seenCaseElse {
				add(Finding{child.Line, Error, caseAfterCaseElseMessage, CheckCaseStructure}) // quirk 11
			}
			if child.Kind == syntax.Case {
				hasCase = true
				if len(child.Matches) == 0 {
					add(Finding{child.Line, Error, caseNoMatchMessage, CheckCaseStructure}) // quirk 14
				} else {
					matchListFindings(child, seenValues, add) // quirks 12 and 13
				}
			} else {
				seenCaseElse = true
				if caseElseTail(child.Text) != "" {
					add(Finding{child.Line, Error, caseElseTrailingTextMessage, CheckCaseStructure}) // quirk 14
				}
			}
		case syntax.EndSelect, syntax.EndIf, syntax.Next, syntax.Until:
			// A closer appended to the selection's body is the crossed-closer
			// shape the flow pass reports (quirk 17); it is not a statement
			// outside a case branch.
		default:
			add(Finding{child.Line, Error, outsideCaseMessage, CheckCaseStructure}) // quirk 16
		}
	}
	if !hasCase && len(stmt.Body) > 0 && stmt.Body[len(stmt.Body)-1].Kind == syntax.EndSelect {
		add(Finding{stmt.Line, Error, selectNoCaseMessage, CheckCaseStructure}) // quirk 15
	}
}

// matchListFindings judges one case line's match list against the literal
// values the selection's earlier cases already matched: a range written
// from the higher value to the lower one is quirk 12's error, and a literal
// value an earlier case already matches is quirk 13's warning — the cases
// are tried in order and only the first match runs, so a later duplicate
// can never match (Documented, pp. 1-128–1-129). A part that starts with a
// comparison operator but has no is is quirk 50's error: the documented
// comparison is written with is (pp. 1-128–1-129), and a merged pair in the
// part keeps quirk 44 instead. Quoted text holding a comma is quirk 51's
// warning: the linter's split skips quoted commas, and that is the only
// reading under which the list is well formed (Linter-only). Each shape
// reports at most once per case line, on the first offending part, and the
// comma warning comes after the line's errors.
func matchListFindings(stmt *syntax.Stmt, seenValues map[string]bool, add func(Finding)) {
	reversed, duplicate, missingIs := false, false, false
	comma := ""
	for _, part := range stmt.Matches {
		if literal, found := commaLiteral(part); found && comma == "" {
			comma = literal
		}
		if !missingIs && strings.ContainsAny(part[:1], "<>=") && !hasMergedPair(part) {
			add(Finding{stmt.Line, Error, fmt.Sprintf(caseMissingIsMessage, part, caseComparisonFix(part)), CheckCaseComparisonWithoutIs}) // quirk 50
			missingIs = true
		}
		if !reversed && reversedCaseRange(part) {
			add(Finding{stmt.Line, Error, fmt.Sprintf(reversedRangeMessage, part), CheckReversedCaseRange}) // quirk 12
			reversed = true
		}
		if !duplicate && literalCaseValue(part) != "" {
			if seenValues[part] {
				add(Finding{stmt.Line, Warning, fmt.Sprintf(duplicateCaseMessage, part), CheckDuplicateCaseValue}) // quirk 13
				duplicate = true
			}
			seenValues[part] = true
		}
	}
	if comma != "" {
		add(Finding{stmt.Line, Warning, fmt.Sprintf(caseQuotedCommaMessage, comma, comma), CheckQuotedCommaInCase}) // quirk 51
	}
}

// reversedCaseRange reports whether one match part is a range written with
// to whose two ends are plain decimal numbers and whose left end is the
// higher one. A signed end is an expression, not a plain literal, and stays
// silent like any part the check cannot read as a range of two literals.
func reversedCaseRange(part string) bool {
	fields := strings.Fields(part)
	if len(fields) != 3 || !strings.EqualFold(fields[1], "to") {
		return false
	}
	left, leftOk := newDecimal(fields[0])
	right, rightOk := newDecimal(fields[2])
	return leftOk && rightOk && left > right
}

// hasMergedPair reports whether a match part holds two operator characters
// that spell no PCM operator; the merged-operator check (quirk 44) owns
// that part, since no is in front of it makes a comparison.
func hasMergedPair(part string) bool {
	masked, _ := maskStrings(part)
	_, found := firstInvalidPair(masked, false)
	return found
}

// commaLiteral returns the first quoted literal in a match part that holds
// a comma.
func commaLiteral(part string) (string, bool) {
	for _, span := range quotedSpans(part) {
		if literal := part[span[0] : span[1]+1]; strings.Contains(literal, ",") {
			return literal, true
		}
	}
	return "", false
}

// caseComparisonFix writes a match part that starts with a comparison
// operator as the is-comparison the documented form takes. A lone = becomes
// ==, the equality operator, since a comparison never takes a single =.
func caseComparisonFix(part string) string {
	if part[0] == '=' && !strings.HasPrefix(part, "==") {
		part = "=" + part
	}
	return "is " + part
}

// newDecimal parses one plain decimal number, or reports failure.
func newDecimal(text string) (float64, bool) {
	value, err := strconv.ParseFloat(text, 64)
	return value, err == nil && decimalLiteral.MatchString(text)
}

// literalCaseValue returns the match part's text when the part is one plain
// literal — a decimal number or one quoted string — the shape the duplicate
// check compares exactly as written.
func literalCaseValue(part string) string {
	trimmed := strings.TrimSpace(part)
	if decimalLiteral.MatchString(trimmed) {
		return trimmed
	}
	if masked, ok := maskStrings(trimmed); ok && isQuotedLiteral(masked) {
		return trimmed
	}
	return ""
}

// caseElseTail returns the text after a caseElse statement's leading
// keyword, when the line carries any.
func caseElseTail(text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "caseElse") {
		return ""
	}
	return strings.TrimSpace(text[len(fields[0]):])
}

// Messages for the extra-warning quirks. Each shape is legal PCM, so the
// warnings stay behind --extra-warnings (the choice is about noise, never
// about truth), and each message stays neutral about intent the way the
// case-twin message does.
const (
	keywordPrefixMessage   = "The name %s starts with the spelling of the keyword %s. Rename it if the overlap was not intended."
	keywordNameMessage     = "This line is read as the %s statement, not an assignment to a name. Use a name that is not spelled like a keyword."
	closingWordNameMessage = "The name %s is spelled like the keyword %s; inside an open %s block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword."
)

// extraQuirkFindings reports the quirks whose dial puts them behind
// --extra-warnings because each can fire on a correct script:
//
//   - quirk 8, an assignment target whose name starts with a statement
//     keyword's spelling.
//   - quirk 25, a line that leads with a keyword followed by =: either the
//     parser reads it as that keyword's statement, not an assignment, or —
//     a closing word with no block of its kind open — it is an assignment
//     whose name would turn into the keyword inside that block.
func extraQuirkFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		switch {
		case stmt.Kind == syntax.For && stmt.HeaderFailed:
			// A header that failed its own split is quirk 5's and quirk 20's
			// to judge (forHeaderSplitFindings), not a keyword-as-name line.
		default:
			// Quirk 25 first: a line that leads with a statement keyword
			// followed by = is the keyword's statement, so there is no
			// assignment target to judge for quirk 8.
			if finding, ok := keywordAsNameFinding(stmt); ok {
				findings = append(findings, finding)
				return
			}
			if stmt.Kind == syntax.Assignment || stmt.AssignmentShaped {
				if finding, ok := keywordPrefixFinding(stmt); ok {
					findings = append(findings, finding)
				}
			}
		}
	})
	return findings
}

// keywordAsNameFinding reports quirk 25's warning for a line that leads
// with a keyword followed by =. The parser's verdict picks the message: a
// line it read as the keyword's statement draws the statement reading; a
// closing word it left a command line — no block of the word's kind was
// open — is a name, and the warning names the block in which the same line
// would read as the keyword instead.
func keywordAsNameFinding(stmt *syntax.Stmt) (Finding, bool) {
	fields := strings.Fields(stmt.Text)
	if len(fields) < 2 {
		return Finding{}, false
	}
	keyword := statementKeyword(fields[0])
	if !syntax.ReadsAsKeyword(fields[0]) {
		// A miscased if-family word is read as the keyword nowhere
		// (quirk 68), so the name claims nothing.
		return Finding{}, false
	}
	if keyword == "" || !strings.HasPrefix(strings.TrimSpace(stmt.Text[len(fields[0]):]), "=") {
		return Finding{}, false
	}
	if block, closing := syntax.ClosingWordBlock(fields[0]); closing &&
		(stmt.Kind == syntax.Assignment || stmt.Kind == syntax.Expression) {
		return Finding{stmt.Line, Warning, fmt.Sprintf(closingWordNameMessage, fields[0], keyword, syntax.BlockName(block)), CheckKeywordAsName}, true
	}
	return Finding{stmt.Line, Warning, fmt.Sprintf(keywordNameMessage, keyword), CheckKeywordAsName}, true
}

// keywordPrefixFinding reports quirk 8's warning for an assignment-shaped
// statement whose target starts with a statement keyword's spelling.
func keywordPrefixFinding(stmt *syntax.Stmt) (Finding, bool) {
	target := ""
	if stmt.Kind == syntax.Assignment {
		target = stmt.Target
	} else if line, ok := statementLine(stmt); ok {
		target, _ = assignmentTarget(line.maskedCode)
	}
	if base, ok := indexedTargetBase(target); ok {
		target = base
	}
	if keyword := keywordPrefixOf(target); keyword != "" {
		return Finding{stmt.Line, Warning, fmt.Sprintf(keywordPrefixMessage, target, keyword), CheckKeywordPrefixName}, true
	}
	return Finding{}, false
}

// statementKeyword returns the canonical spelling of the statement keyword
// the word matches, or "".
func statementKeyword(word string) string {
	for _, keyword := range statementKeywords {
		if strings.EqualFold(word, keyword) {
			return keyword
		}
	}
	return ""
}

// keywordPrefixOf returns the longest statement keyword whose spelling the
// name starts with, or "". The name is expected to already be one plain
// name; the longest match keeps the message honest for a name that
// overlaps two keywords, such as one starting with caseElse.
func keywordPrefixOf(name string) string {
	if !plainName.MatchString(name) {
		return ""
	}
	best := ""
	for _, keyword := range statementKeywords {
		if len(keyword) > len(best) && strings.HasPrefix(strings.ToLower(name), strings.ToLower(keyword)) {
			best = keyword
		}
	}
	return best
}
