package lint

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"pcm-lang/internal/syntax"
)

const (
	// skipStatementNote reports one stop location. It never names the
	// construct that stopped the analysis; no evidence supports
	// per-construct claims.
	skipStatementNote = "External-parameter analysis did not check the statement at line %d; reads there may be missed."
	// neverRunsNote marks a for loop whose header split empties the start
	// value, so CALYPSO never runs its body.
	neverRunsNote = "External-parameter analysis did not check the body of the loop at line %d; its start value is empty and CALYPSO skips it."
)

// externalParameterFindings evaluates the external-parameter advisory over
// the parsed tree plus the shared document-level flow pass. The walk follows
// the tree's statement structure; the flow pass supplies the block pairing,
// branch attribution, and loop extents the advisory used to re-derive from
// its own per-check line scans.
//
// Four degradations are preserved verbatim until the deliberate flip changes
// them; each is a coverage claim the advisory cannot make today:
//
//  1. The whole-file goto skip (analyze.go): one goto-shaped line switches
//     the advisory off for the entire script. The flip replaces it with the
//     flow pass's pending-marker walk, whose skipped set already names the
//     statements a jump suppresses.
//  2. The selectCase stop: the whole selection degrades as one unsupported
//     statement at its opener, its test reads and body unchecked.
//  3. The expression-index stops: an indexed read whose index is an
//     expression earns one per-stop note and coverage continues past the
//     statement; a string-literal index earns none, because the
//     string-literal-as-index error already names that line's broken access.
//  4. The for-header-split fallback: a header the strict parse rejects
//     degrades the whole loop as an unsupported statement, and the
//     source-derived start-value split mirrors CALYPSO's never-runs loops.
//
// The recorded advisory model decisions carry over: a for body's assignments
// do not survive past next (the body may run zero times), a repeat body's
// assignments survive past until (the body runs at least once), indexed
// writes register their full literal-index name, and a read of an indexed
// base name without its index stays unchecked — that omission stands unless
// it is reopened deliberately.
func externalParameterFindings(tree *syntax.Tree, fl *flow) ([]Finding, []string) {
	analysis := externalParameterAnalysis{
		flow:              fl,
		stringIndexErrors: stringIndexErrorLines(tree),
	}
	analysis.follow(tree.Stmts, make(map[string]bool))
	return analysis.findings, analysis.noteMessages()
}

// stringIndexErrorLines collects the lines where the string-literal-as-index
// error already fires. The advisory stays silent with its per-stop note on
// those lines: the error names the broken access and its fix, so a note
// claiming the reads there may be missed would only restate it. The indexed
// read still goes unchecked and coverage still degrades, exactly as the note
// would have reported.
func stringIndexErrorLines(tree *syntax.Tree) map[int]bool {
	indexed := make(map[int]bool)
	for _, finding := range stringIndexFindings(tree) {
		indexed[finding.Line] = true
	}
	return indexed
}

type externalParameterAnalysis struct {
	flow              *flow // the shared pass; every block opener has its block in byOpen
	stringIndexErrors map[int]bool
	findings          []Finding
	notes             []noteAt
}

type noteAt struct {
	line int
	text string
}

// follow checks a statement list in order and returns the names assigned on
// every path that reaches its end. A nil result means no path reaches the
// end. Labels carry no reads; block closers and else separators are
// structure the block cases and the branch walks already consumed, so they
// are never checked as statements.
func (a *externalParameterAnalysis) follow(stmts []*syntax.Stmt, assigned map[string]bool) map[string]bool {
	for _, stmt := range stmts {
		switch stmt.Kind {
		case syntax.If:
			assigned = a.followIf(stmt, assigned)
		case syntax.For:
			assigned = a.followFor(stmt, assigned)
		case syntax.Repeat:
			assigned = a.followRepeat(stmt, assigned)
		case syntax.SelectCase:
			// Degradation 2: the whole selection degrades as one
			// unsupported statement at its opener. Its body is not walked,
			// and the walk resumes with the statements after the block.
			a.stop(stmt.Line)
		case syntax.Label, syntax.Else, syntax.EndIf, syntax.Next, syntax.Until, syntax.EndSelect:
			// Structure, not a statement with reads.
		default:
			// The runtime's own classifier takes a digit-led single token
			// for a numbered label line, whatever the tree made of it; such
			// a line executes nothing, so the walk skips it silently.
			if isJumpLabel(stmt.Text) {
				continue
			}
			assigned = a.followCommand(stmt, assigned)
		}
		if assigned == nil {
			return nil
		}
	}
	return assigned
}

// followCommand checks one command line: an assignment, a call, or a bare
// expression. A line the statement parse cannot read — quoting that does
// not close, or text that is not one statement — degrades to its per-stop
// note, and the walk continues with the rest of the path.
func (a *externalParameterAnalysis) followCommand(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	line, readable := statementLine(stmt)
	parser := newExpressionParser(line.text)
	var target string
	var valid bool
	if readable {
		target, valid = parser.statement()
	}
	if !valid {
		a.stop(stmt.Line)
		return assigned
	}
	a.findings = appendReadFindings(a.findings, stmt.Line, parser.reads, assigned)
	if parser.opaque {
		// An unknown effect happens before the statement completes: the
		// reads before it were checked, the path past it is not followed.
		a.stop(stmt.Line)
		return nil
	}
	a.noteIndexedReads(stmt.Line, parser)
	if target != "" {
		assigned[target] = true
	}
	return assigned
}

// followIf checks one if statement over its flow pairing. A block the pass
// never paired — no endif anywhere — keeps the shipped degradation: the
// header is the one unsupported statement, and everything the parser nested
// inside it goes unchecked behind that single note. A paired block checks
// its condition and walks its branches: branch assignments survive the join
// only when the condition is a proven numeric comparison, which the runtime
// guarantees resolves to exactly one branch.
func (a *externalParameterAnalysis) followIf(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	blk := a.flow.byOpen[stmt.Line]
	if blk.close == 0 {
		a.stop(stmt.Line)
		return assigned
	}
	parser := newExpressionParser(stmt.Text)
	guaranteedBoolean, valid := parser.condition()
	if !valid {
		a.stop(stmt.Line)
		return assigned
	}
	a.findings = appendReadFindings(a.findings, stmt.Line, parser.reads, assigned)
	if parser.opaque {
		a.stop(stmt.Line)
		return nil
	}
	a.noteIndexedReads(stmt.Line, parser)
	trueBranch := stmt.Body
	elseStmt := a.elseStatement(stmt, blk)
	if elseStmt != nil {
		trueBranch = stmt.Body[:len(stmt.Body)-1]
	}
	if elseStmt == nil {
		// Without an else no branch assignment survives.
		a.follow(trueBranch, maps.Clone(assigned))
		return assigned
	}
	if !elseSeparator(elseStmt.Text) {
		// A marker the runtime does not split on — a spelling like ELSE
		// falls through into the true branch, where the marker line runs
		// as the unsupported statement it is. The whole block therefore
		// walks as one branch: the true statements, the marker line, then
		// the would-be else body, and no branch assignment survives.
		one := maps.Clone(assigned)
		if r := a.follow(trueBranch, one); r != nil {
			if r = a.followCommand(elseStmt, r); r != nil {
				a.follow(stmt.ElseBody, r)
			}
		}
		return assigned
	}
	if !guaranteedBoolean {
		// An unproven condition may skip both bodies, and the skipping
		// path carries the incoming assignments through, so that path
		// determines the join.
		a.follow(trueBranch, maps.Clone(assigned))
		a.follow(stmt.ElseBody, maps.Clone(assigned))
		return assigned
	}
	onTrue := a.follow(trueBranch, maps.Clone(assigned))
	onFalse := a.follow(stmt.ElseBody, assigned)
	return joinAssignments(onTrue, onFalse)
}

// elseStatement returns the if's else separator statement. The flow pass
// attributes the else line, and the parser appends the separator as the
// body's last statement, so an attributed else line always finds it there.
func (a *externalParameterAnalysis) elseStatement(stmt *syntax.Stmt, blk *flowBlock) *syntax.Stmt {
	if blk.elseLine == 0 {
		return nil
	}
	return stmt.Body[len(stmt.Body)-1]
}

// elseSeparator reports whether an else statement's text is the documented
// branch separator: exact-case `else`, alone or followed by text. The
// runtime splits branches only on that spelling.
func elseSeparator(text string) bool {
	return text == "else" || strings.HasPrefix(text, "else ")
}

// followFor analyzes one for loop with the recorded semantics: the header
// assigns the index from its line onward, and the body may run zero times,
// so its assignments do not survive past next. The index that survives comes
// from the closer statement, the line the grammar makes authoritative for
// the binding; a block that never closed has no next line, so no index
// survives past it.
func (a *externalParameterAnalysis) followFor(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	blk := a.flow.byOpen[stmt.Line]
	line, _ := statementLine(stmt)
	parser, strict := parseForHeader(forHeaderText(stmt.Text))
	if !strict {
		if line.wellQuoted && forHeaderIndex(line.maskedCode) != "" {
			// Degradation 4a: no documented CALYPSO behavior covers a
			// header the strict parse rejects — trailing text after the
			// range, a doubled step, or a blank start value. The advisory
			// asserts nothing beyond the gap: it degrades the whole loop
			// as an unsupported statement, so the header's reads go
			// unchecked and the body is not analyzed.
			a.stop(stmt.Line)
			return assigned
		}
		// A header the header-shape check does not even recognize never
		// opened a loop the scan could pair, so nothing here is a loop:
		// the header degrades as one unsupported statement, and the
		// block's own lines — body and closer — are checked as the
		// ordinary statements they run as.
		a.stop(stmt.Line)
		seg := stmt.Body
		if blk.closer != nil && len(seg) > 0 && seg[len(seg)-1] == blk.closer {
			seg = seg[:len(seg)-1]
		}
		if r := a.follow(seg, assigned); r == nil {
			return nil
		}
		if blk.closer != nil {
			return a.followCommand(blk.closer, assigned)
		}
		return assigned
	}
	if startValueEmpty(stmt.Text) {
		// Degradation 4b, the never-runs mirror: CALYPSO evaluates the
		// header expressions, warns about the empty start, and skips the
		// loop. The split behind startValueEmpty is source-derived, not
		// yet verified on an installed 2021 build; its evidence caveats
		// live on that function. Only a header that parses as a usable
		// `index = start to end [step increment]` header reaches this
		// path.
		a.findings = appendReadFindings(a.findings, stmt.Line, parser.reads, assigned)
		a.noteIndexedReads(stmt.Line, parser)
		a.notes = append(a.notes, noteAt{stmt.Line, fmt.Sprintf(neverRunsNote, stmt.Line)})
		return assigned
	}
	a.findings = appendReadFindings(a.findings, stmt.Line, parser.reads, assigned)
	if parser.opaque {
		a.stop(stmt.Line)
		return nil
	}
	a.noteIndexedReads(stmt.Line, parser)
	after := maps.Clone(assigned)
	if blk.closer != nil && forIndexName.MatchString(blk.closer.Index) {
		after[blk.closer.Index] = true
	}
	a.follow(stmt.Body, maps.Clone(after))
	return after
}

// followRepeat analyzes one repeat loop. The body runs at least once, so its
// assignments survive past until; the until condition's reads are checked
// against the state after one body pass. A loop that never closed has no
// until line, so nothing is checked there; an inline repeat keeps its
// condition in the header.
func (a *externalParameterAnalysis) followRepeat(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	blk := a.flow.byOpen[stmt.Line]
	assigned = a.follow(stmt.Body, assigned)
	if assigned == nil {
		return nil
	}
	var condition string
	var line int
	switch {
	case blk.closer != nil:
		condition, line = blk.closer.Condition, blk.closer.Line
	case blk.inline:
		condition, line = stmt.Condition, stmt.Line
	default:
		return assigned
	}
	parser := newExpressionParser(condition)
	if parser.expression() && parser.token == "" {
		a.findings = appendReadFindings(a.findings, line, parser.reads, assigned)
		if parser.opaque {
			a.stop(line)
			return nil
		}
		a.noteIndexedReads(line, parser)
	} else {
		a.stop(line)
	}
	return assigned
}

// forHeaderText strips the leading for keyword from a for statement's text,
// which always carries the keyword the parser classified it by.
func forHeaderText(text string) string {
	fields := strings.Fields(text)
	return strings.TrimSpace(text[len(fields[0]):])
}

// parseForHeader parses the text after the for keyword as
// `index = start to end [step increment]`. It returns the parser that read
// the header — its reads, indexed reads, and opaque-call flag carry the
// names the header reaches — and reports whether the whole header matched
// that structure.
func parseForHeader(header string) (parser *expressionParser, strict bool) {
	p := newExpressionParser(header)
	if !p.isName {
		return p, false
	}
	p.advance()
	if !p.take("=") {
		return p, false
	}
	if !p.expression() {
		return p, false
	}
	if !strings.EqualFold(p.token, "to") {
		return p, false
	}
	p.advance()
	if !p.expression() {
		return p, false
	}
	if strings.EqualFold(p.token, "step") {
		p.advance()
		if !p.expression() {
			return p, false
		}
	}
	return p, p.token == ""
}

// startValueEmpty mirrors CALYPSO's header split, a source-derived behavior
// that has not been verified on an installed 2021 build: the lowercased line
// is cut at the first `to` or `step` substring — no word boundaries, quoted
// strings included. The start value is the text between the `=` and that cut;
// when the cut lands inside the index name or inside a quoted start
// expression, the value is empty and CALYPSO skips the loop with a warning.
// The CALYPSO 2021 PCM guide documents only the loop syntax itself ("PCM
// functions: Conditions/Loops," `for index=start to end [step]`,
// pp. 1-125–1-126), not the split. Evidence caveats: for an index name
// containing `step` the source-derived failure lands on the end value rather
// than the start, and the outcome for a `to` buried mid-name is not fully
// pinned down.
func startValueEmpty(header string) bool {
	lower := strings.ToLower(header)
	equals := strings.Index(lower, "=")
	if equals < 0 {
		return false
	}
	cut := strings.Index(lower, "to")
	if step := strings.Index(lower, "step"); step >= 0 && (cut < 0 || step < cut) {
		cut = step
	}
	if cut < 0 {
		return false
	}
	if cut <= equals {
		return true
	}
	value := strings.TrimSpace(lower[equals+1 : cut])
	return value == "" || strings.Count(value, "\"")%2 == 1
}

// noteIndexedReads records one stop for a checked statement whose reads
// include an indexed read with an expression index: the indexed value cannot
// be resolved to a key, so that read goes unchecked while coverage continues
// past the statement. A line where the string-literal-as-index error already
// fires stays silent — the error names that line's broken access, so the
// note would restate it.
func (a *externalParameterAnalysis) noteIndexedReads(line int, parser *expressionParser) {
	if len(parser.indexedReads) == 0 || a.stringIndexErrors[line] {
		return
	}
	a.stop(line)
}

// stop records one note naming the line where coverage stopped.
func (a *externalParameterAnalysis) stop(line int) {
	a.notes = append(a.notes, noteAt{line, fmt.Sprintf(skipStatementNote, line)})
}

// noteMessages returns the notes in line order, one per stop location, and
// leaves the notes the analysis collected untouched.
func (a *externalParameterAnalysis) noteMessages() []string {
	notes := slices.Clone(a.notes)
	slices.SortStableFunc(notes, func(x, y noteAt) int { return cmp.Compare(x.line, y.line) })
	messages := make([]string, len(notes))
	for i, note := range notes {
		messages[i] = note.text
	}
	return messages
}

func joinAssignments(left, right map[string]bool) map[string]bool {
	if left == nil {
		return right
	}
	if right != nil {
		for name := range left {
			if !right[name] {
				delete(left, name)
			}
		}
	}
	return left
}

func appendReadFindings(findings []Finding, line int, reads []string, assigned map[string]bool) []Finding {
	for _, name := range reads {
		switch strings.ToLower(name) {
		case "true", "false", "pi":
			continue
		}
		if !assigned[name] {
			message := fmt.Sprintf("This script may read %s before assigning it. Check that a value is available when this line runs.", name)
			findings = append(findings, Finding{
				Line:    line,
				Kind:    Advisory,
				Message: message,
			})
		}
	}
	return findings
}
