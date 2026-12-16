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
	// neverRunsNote marks a for loop whose header the linter's split model
	// cuts before the start value can be read: the body is not checked as a
	// loop body. The second verb names the gap (forSplitGap); the note
	// records the gap the linter's own split leaves and makes no claim about
	// what CALYPSO does with such a header.
	neverRunsNote = "External-parameter analysis did not check the body of the loop at line %d; the linter's header split %s."

	splitGapStartEmpty = "leaves its start value empty"
	splitGapIndexCut   = "cuts the index name at its to, which leaves the header's = in the end value"
	splitGapStepFirst  = "finds step before to, so the header has no end value"
	splitGapQuoted     = "cuts its start value inside quoted text"
)

// externalParameterFindings evaluates the external-parameter advisory over
// the parsed tree plus the shared document-level flow pass. The walk follows
// the tree's statement structure; the flow pass supplies the block pairing,
// branch attribution, loop extents, and the pending-marker walk of the
// script's gotos: the statements a pending jump suppresses never execute, so
// the advisory does not check them, and the statements the walk executes are
// checked in order.
//
// A statement the advisory cannot read — quoting that does not close, text
// that is not one statement, a header the strict for-header reading rejects,
// a selection without a test expression — degrades to its per-stop note, and
// the walk continues with the rest of the path. A for header the strict
// reading rejects still models its loop: the body is walked with the loop
// semantics (its assignments may not survive past the closer), so only the
// header's own reads go unchecked behind the note. A selection's test
// expression and every case branch are checked, and the branch outcomes join
// the way the runtime's case dispatch joins them: exactly one branch runs.
//
// The recorded advisory model decisions carry over: a for body's assignments
// do not survive past next (the body may run zero times), a repeat body's
// assignments survive past until (the body runs at least once), indexed
// writes register their literal-index name keyed by element (elementKey:
// the index rounded down to an integer), and a read of an indexed
// base name without its index stays unchecked — that omission stands unless
// it is reopened deliberately. An indexed read whose index is an expression
// cannot be resolved to a key and is not reported; coverage continues past
// the statement, and the statement's bare reads still report.
//
// A goto that runs ends the path through its list, and each label it may
// land on joins the assignments the jump carries with the path that falls
// through to the label. A jump to an earlier label (a backward jump, a later
// loop pass) is met only after its label, so the walk repeats with the
// states the previous walk recorded at each jump until they settle; only the
// last walk's findings and notes are kept.
func externalParameterFindings(tree *syntax.Tree, fl *flow) ([]Finding, []string) {
	arrivals := map[int][]int{}
	for _, g := range fl.gotos {
		for _, line := range g.targets {
			arrivals[line] = append(arrivals[line], g.stmt.Line)
		}
	}
	var earlier map[int]map[string]bool
	var analysis externalParameterAnalysis
	// Each walk can only shrink the states at the jumps, and one more walk
	// than there are jumps settles them; the bound guards the loop.
	for range len(fl.gotos) + 2 {
		analysis = externalParameterAnalysis{
			flow:     fl,
			skipped:  fl.skipped,
			arrivals: arrivals,
			earlier:  earlier,
			jumps:    map[int]map[string]bool{},
		}
		analysis.follow(tree.Stmts, make(map[string]bool))
		if maps.EqualFunc(analysis.jumps, earlier, maps.Equal) {
			break
		}
		earlier = analysis.jumps
	}
	return analysis.findings, analysis.noteMessages()
}

type externalParameterAnalysis struct {
	flow     *flow // the shared pass; every block opener has its block in byOpen
	skipped  map[int]bool
	arrivals map[int][]int // label line -> the lines of the gotos that may land on it
	// jumps holds the assignments at each goto this walk ran, by goto line;
	// earlier holds the previous walk's, for the jumps this walk has not
	// reached yet.
	jumps    map[int]map[string]bool
	earlier  map[int]map[string]bool
	halts    int // the paths an unknown effect ended
	findings []Finding
	notes    []noteAt
}

type noteAt struct {
	line int
	text string
}

// follow checks a statement list in order and returns the names assigned on
// every path that reaches its end. A nil result means no path reaches the
// end. Labels carry no reads: a label joins the paths that land on it.
// Block closers, else separators and case lines are structure the block cases
// and the branch walks already consumed, so they are never checked as
// statements. A statement the flow pass's walk never runs is skipped without
// a note: it does not run, so its reads do not happen.
func (a *externalParameterAnalysis) follow(stmts []*syntax.Stmt, assigned map[string]bool) map[string]bool {
	for _, stmt := range stmts {
		if a.skipped[stmt.Line] {
			continue
		}
		if stmt.Kind == syntax.Label {
			assigned = a.arrive(stmt, assigned)
			continue
		}
		if assigned == nil {
			continue
		}
		assigned = a.step(stmt, assigned)
	}
	return assigned
}

// arrive joins the path that falls through to a label with the assignments
// of every jump that may land on it. A jump this walk has not reached yet
// contributes what the previous walk recorded there, and nothing on the
// first walk.
func (a *externalParameterAnalysis) arrive(label *syntax.Stmt, assigned map[string]bool) map[string]bool {
	for _, line := range a.arrivals[label.Line] {
		state, ok := a.jumps[line]
		if !ok {
			state, ok = a.earlier[line]
		}
		if ok {
			assigned = joinAssignments(assigned, maps.Clone(state))
		}
	}
	return assigned
}

// step advances one statement along a path and returns the assignments after
// it, or nil when no path continues past the statement.
func (a *externalParameterAnalysis) step(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	switch stmt.Kind {
	case syntax.If:
		return a.followIf(stmt, assigned)
	case syntax.For:
		return a.followFor(stmt, assigned)
	case syntax.Repeat:
		return a.followRepeat(stmt, assigned)
	case syntax.SelectCase:
		return a.followSelect(stmt, assigned)
	case syntax.Goto:
		// A degraded goto sets no pending marker, and its malformed shape
		// is quirk 21's warning, not an advisory stop.
		if stmt.Label == "" {
			return assigned
		}
		a.jumps[stmt.Line] = maps.Clone(assigned)
		return nil
	case syntax.Label, syntax.Else, syntax.EndIf, syntax.Next, syntax.Until, syntax.EndSelect,
		syntax.Case, syntax.CaseElse:
		// Structure, not a statement with reads.
		return assigned
	}
	// The runtime's own classifier takes a digit-led single token for a
	// numbered label line, whatever the tree made of it; such a line
	// executes nothing, so the walk skips it silently.
	if isJumpLabel(stmt.Text) {
		return assigned
	}
	return a.followCommand(stmt, assigned)
}

// followCommand checks one command line from its trees: an assignment,
// whose index and value are read and whose target, a name or an element
// with a literal index, is assigned; or a call statement. A line with no
// tree to read — quoting that does not close, a value or index the parser
// rejects, a target with a second index, an expression line that is not a
// call, or a tree with a shape the advisory has no reading for — degrades
// to its per-stop note, and the walk continues with the rest of the path.
func (a *externalParameterAnalysis) followCommand(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	var trees []*syntax.Expr
	var target string
	switch {
	case stmt.Kind == syntax.Assignment && stmt.Value != nil && len(stmt.TargetMoreIndexExprs) == 0 &&
		(stmt.TargetIndex == "" || stmt.TargetIndexExpr != nil):
		target = stmt.Target
		if stmt.TargetIndexExpr != nil {
			// An expression index cannot be resolved to a key, so the write
			// registers no assignment; its index reads are still checked.
			index, literal := literalIndex(stmt.TargetIndexExpr)
			target = ""
			if literal {
				target = stmt.Target + "[" + index + "]"
			}
			trees = append(trees, stmt.TargetIndexExpr)
		}
		trees = append(trees, stmt.Value)
	case stmt.Kind == syntax.Expression && stmt.Value != nil && stmt.Value.Kind == syntax.CallExpr:
		trees = append(trees, stmt.Value)
	}
	reads, ok := readTrees(trees...)
	if len(trees) == 0 || !ok {
		a.stop(stmt.Line)
		return assigned
	}
	a.findings = appendReadFindings(a.findings, stmt.Line, reads.names, assigned)
	if reads.opaque {
		// An unknown effect happens before the statement completes: the
		// reads before it were checked, the path past it is not followed.
		return a.halt(stmt.Line)
	}
	if target != "" {
		assigned[elementKey(target)] = true
	}
	return assigned
}

// checkSlot checks the reads of one slot's tree at a line. A slot with no
// tree, or with a shape the advisory has no reading for, degrades to its
// per-stop note. It reports false when an unknown call ends the path there.
func (a *externalParameterAnalysis) checkSlot(line int, assigned map[string]bool, trees ...*syntax.Expr) bool {
	reads, ok := readTrees(trees...)
	if !ok {
		a.stop(line)
		return true
	}
	a.findings = appendReadFindings(a.findings, line, reads.names, assigned)
	if reads.opaque {
		a.halt(line)
		return false
	}
	return true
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
	if stmt.CondExpr == nil {
		a.stop(stmt.Line)
		return assigned
	}
	if !a.checkSlot(stmt.Line, assigned, stmt.CondExpr) {
		return nil
	}
	guaranteedBoolean := provenComparison(stmt.CondExpr)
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
		// A marker the runtime does not split on — else followed by a tab
		// rather than a space (a miscased ELSE never reaches here: the
		// parser reads it as a command line) — falls through into the true
		// branch, where the marker line runs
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

// followSelect analyzes one selection over the parsed case structure. The
// test expression's reads are checked against the incoming state. Each case
// line's match parts are read against that state too: the reference
// evaluates every part as an expression (SRC-EXP-33) before the branch it
// guards runs, so no branch's assignment covers a later part. A case line
// with a part that does not parse degrades to its per-stop note. Each case
// branch and the caseElse branch are walked with a clone of the incoming
// state, because the cases are tried in order and only the first match runs:
// exactly one branch executes, and the join keeps only the names every
// branch that reaches its end leaves assigned. A statement the parser filed
// directly under the selection (the misplaced-statement shape quirk 16
// reports) runs where it stands, before the branches.
func (a *externalParameterAnalysis) followSelect(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	if !a.checkSlot(stmt.Line, assigned, stmt.CondExpr) {
		return nil
	}
	var joined map[string]bool
	for _, child := range stmt.Body {
		switch child.Kind {
		case syntax.Case:
			if !a.checkSlot(child.Line, assigned, caseTrees(child)...) {
				return nil
			}
			joined = joinAssignments(joined, a.follow(child.Body, maps.Clone(assigned)))
		case syntax.CaseElse:
			joined = joinAssignments(joined, a.follow(child.Body, maps.Clone(assigned)))
		default:
			assigned = a.step(child, assigned)
			if assigned == nil {
				return nil
			}
		}
	}
	return joined
}

// followFor analyzes one for loop with the recorded semantics: the header
// assigns the index from its line onward, and the body may run zero times,
// so its assignments do not survive past next. The index that survives comes
// from the closer statement, the line the grammar makes authoritative for
// the binding; a block that never closed has no next line, so no index
// survives past it.
func (a *externalParameterAnalysis) followFor(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	blk := a.flow.byOpen[stmt.Line]
	_, _, strict := syntax.ForKeywords(forHeaderText(stmt.Text))
	if !strict {
		// No documented CALYPSO behavior covers a header the strict parse
		// rejects — trailing text after the range, a doubled step, or a
		// blank start value. The header's own reads go unchecked behind the
		// per-stop note, and the loop is still modeled the way every loop
		// is: the body is walked (its assignments accumulate within it and
		// do not survive past the closer, because the body may run zero
		// times), and the closer's index survives when it names one.
		a.stop(stmt.Line)
		after := maps.Clone(assigned)
		seg := stmt.Body
		if blk.closer != nil && len(seg) > 0 && seg[len(seg)-1] == blk.closer {
			seg = seg[:len(seg)-1]
		}
		// An unknown effect in the body ends the walk past the loop; a
		// jump out of the body leaves the zero-pass path running.
		halts := a.halts
		if a.follow(seg, maps.Clone(after)) == nil && a.halts > halts {
			return nil
		}
		if blk.closer != nil {
			if forIndexName.MatchString(blk.closer.Index) {
				after[blk.closer.Index] = true
			}
			return after
		}
		return assigned
	}
	shifted := forHeaderShifted(stmt)
	if gap := forSplitGap(forHeaderText(stmt.Text)); gap != "" {
		// The guide's split model: a header the split cuts before its start
		// value can be read is not checked as a loop body. The note records the gap
		// the linter's own split leaves; it makes no claim about what
		// CALYPSO does with such a header. Only a header that parses as a
		// usable `index = start to end [step increment]` header reaches
		// this path. Its reads as written are not the fields the split
		// evaluates, so quirk 5 speaks for them and none is checked.
		a.notes = append(a.notes, noteAt{stmt.Line, fmt.Sprintf(neverRunsNote, stmt.Line, gap)})
		return assigned
	}
	if shifted {
		// The split leaves a loop that runs, but its fields are not the
		// ones written: the header's reads go unchecked behind the
		// per-stop note, and the body is walked like any loop's.
		a.stop(stmt.Line)
	} else if !a.checkSlot(stmt.Line, assigned, forHeaderUnits(stmt)...) {
		return nil
	}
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
// until line, so nothing is checked there.
func (a *externalParameterAnalysis) followRepeat(stmt *syntax.Stmt, assigned map[string]bool) map[string]bool {
	blk := a.flow.byOpen[stmt.Line]
	assigned = a.follow(stmt.Body, assigned)
	if assigned == nil {
		return nil
	}
	if blk.closer == nil {
		return assigned
	}
	if !a.checkSlot(blk.closer.Line, assigned, blk.closer.CondExpr) {
		return nil
	}
	return assigned
}

// forHeaderText strips the leading for keyword from a for statement's text,
// which always carries the keyword the parser classified it by.
func forHeaderText(text string) string {
	fields := strings.Fields(text)
	return strings.TrimSpace(text[len(fields[0]):])
}

// caseTrees returns a case line's match part trees in written order, with
// a nil tree standing for a part that does not parse.
func caseTrees(stmt *syntax.Stmt) []*syntax.Expr {
	var trees []*syntax.Expr
	for _, part := range stmt.Parts {
		if !part.Parsed() {
			return []*syntax.Expr{nil}
		}
		trees = append(trees, part.Exprs()...)
	}
	return trees
}

// forSplitGap mirrors CALYPSO's header split, a source-derived behavior
// that has not been verified on an installed 2021 build: the header is cut at
// the first to and the first step anywhere in it, case folded, with no word
// boundaries and quoted text included. It returns the reason, worded for the
// never-runs note, when the cut lands before the start value can be read, and
// "" when the split leaves a start value to read:
//
//   - a step before the first to leaves no end value;
//   - a to at the start of the index name, or straight after the =, leaves
//     the start value empty;
//   - a to later in the index name leaves the header's = in the end value;
//   - a to inside a quoted start value cuts the quotes.
//
// The CALYPSO 2021 PCM guide documents only the loop syntax itself ("PCM
// functions: Conditions/Loops," `for index=start to end [step]`,
// pp. 1-125–1-126), not the split, so the note speaks for the linter's split
// model only.
func forSplitGap(header string) string {
	equals := strings.Index(header, "=")
	if equals < 0 {
		return ""
	}
	to, step := indexFold(header, "to"), indexFold(header, "step")
	if step >= 0 && (to < 0 || step < to) {
		return splitGapStepFirst
	}
	switch {
	case to < 0:
		return ""
	case to <= equals && strings.TrimSpace(header[:to]) == "":
		return splitGapStartEmpty
	case to <= equals:
		return splitGapIndexCut
	}
	value := strings.TrimSpace(header[equals+1 : to])
	if value == "" {
		return splitGapStartEmpty
	}
	if strings.Count(value, "\"")%2 == 1 {
		return splitGapQuoted
	}
	return ""
}

// halt records the stop note for an unknown effect, which ends the path: the
// reads before it were checked, the path past it is not followed.
func (a *externalParameterAnalysis) halt(line int) map[string]bool {
	a.stop(line)
	a.halts++
	return nil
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
		if !assigned[elementKey(name)] {
			message := fmt.Sprintf("This script may read %s before assigning it. Check that a value is available when this line runs.", name)
			findings = append(findings, Finding{
				Line:    line,
				Kind:    Advisory,
				Message: message,
				Check:   CheckExternalParameterRead,
			})
		}
	}
	return findings
}
