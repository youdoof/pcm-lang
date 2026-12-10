package lint

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sort"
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

func externalParameterFindings(lines []sourceLine, blocks []block, tree *syntax.Tree) ([]Finding, []string) {
	analysis := externalParameterAnalysis{
		lines:             lines,
		branches:          findIfBranches(lines, blocks),
		blocks:            blocksByOpening(blocks),
		stringIndexErrors: stringIndexErrorLines(tree),
	}
	analysis.follow(0, len(lines), make(map[string]bool))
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

// blocksByOpening maps the opening line of every recognized block to the
// block itself; the closing line number is zero when the block never closes.
func blocksByOpening(blocks []block) map[int]block {
	byOpening := make(map[int]block)
	for _, blk := range blocks {
		byOpening[blk.opening.number] = blk
	}
	return byOpening
}

type ifBranches struct {
	elseAt int // index of else, or end if there is no else
	end    int // index of endif
}

func findIfBranches(lines []sourceLine, blocks []block) map[int]ifBranches {
	branches := make(map[int]ifBranches)
	indexOf := func(number int) int {
		return sort.Search(len(lines), func(i int) bool { return lines[i].number >= number })
	}
	for _, block := range blocks {
		if block.kind != ifBlock || block.closing.number == 0 {
			continue
		}
		end := indexOf(block.closing.number)
		elseAt := end
		if block.elseLine != 0 {
			elseAt = indexOf(block.elseLine)
		}
		branches[indexOf(block.opening.number)] = ifBranches{elseAt, end}
	}
	return branches
}

type externalParameterAnalysis struct {
	lines             []sourceLine
	branches          map[int]ifBranches
	blocks            map[int]block // statement's opening line -> block, closing 0 when unclosed
	stringIndexErrors map[int]bool  // lines where the string-literal-as-index error already fires
	findings          []Finding
	notes             []noteAt
}

type noteAt struct {
	line int
	text string
}

// follow checks a sequence of statements and returns the names assigned on
// every path that reaches its end. A nil result means no path reaches the end.
func (a *externalParameterAnalysis) follow(start, end int, assigned map[string]bool) map[string]bool {
	for i := start; i < end; i++ {
		line := a.lines[i]
		if isJumpLabel(line.text) {
			continue
		}
		blk, opens := a.blocks[line.number]
		if opens && blk.kind == forBlock {
			var resume int
			assigned, resume = a.followFor(i, blk, end, assigned)
			if assigned == nil {
				return nil
			}
			i = resume - 1
			continue
		}
		if opens && blk.kind == repeatBlock {
			var resume int
			assigned, resume = a.followRepeat(i, blk, end, assigned)
			if assigned == nil {
				return nil
			}
			i = resume - 1
			continue
		}
		branch, isIf := a.branches[i]
		parser := newExpressionParser(line.text)
		var target string
		var guaranteedBoolean, valid bool
		if line.wellQuoted {
			if isIf {
				guaranteedBoolean, valid = parser.condition()
			} else {
				target, valid = parser.statement()
			}
		}
		if !valid {
			// Degradation: skip the unsupported statement and continue with
			// the rest of the path. Its reads go unchecked and its writes are
			// not treated as assignments.
			i = a.skipStatement(i, end) - 1
			continue
		}
		a.findings = appendReadFindings(a.findings, line.number, parser.reads, assigned)
		if parser.opaque {
			// An unknown effect happens before the statement completes: the
			// reads before it were checked, the path past it is not followed.
			a.stop(line.number)
			return nil
		}
		a.noteIndexedReads(line.number, parser)
		if isIf {
			assigned = a.followBranches(i, branch, assigned, guaranteedBoolean)
			if assigned == nil {
				return nil
			}
			i = branch.end
		} else if target != "" {
			assigned[target] = true
		}
	}
	return assigned
}

// skipStatement records the stop at the line and returns the index after the
// skipped statement. A recognized block runs to its closing line, or to the
// end of the walked range when it never closes; any other statement is one
// line.
func (a *externalParameterAnalysis) skipStatement(i, end int) int {
	line := a.lines[i]
	a.stop(line.number)
	if blk, opens := a.blocks[line.number]; opens {
		if blk.closing.number == 0 {
			return end
		}
		if at := a.indexOf(blk.closing.number); at > i {
			return min(at+1, end)
		}
		return end
	}
	return i + 1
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

// blockRange returns the index where analysis resumes after the block's
// closer, clamped to the walked range; the body runs from the line after the
// opener to that closer, or to the end of the walked range when it never
// closes.
func (a *externalParameterAnalysis) blockRange(i int, blk block, end int) (bodyEnd, resume int) {
	bodyEnd, resume = end, end
	if blk.closing.number != 0 {
		if closer := a.indexOf(blk.closing.number); closer > i {
			bodyEnd = min(closer, end)
			resume = min(closer+1, end)
		}
	}
	return bodyEnd, resume
}

// followFor analyzes one for loop with the documented semantics: the header
// assigns the index from its line onward, and the body may run zero times, so
// its assignments do not survive past next.
func (a *externalParameterAnalysis) followFor(i int, blk block, end int, assigned map[string]bool) (map[string]bool, int) {
	line := a.lines[i]
	bodyEnd, resume := a.blockRange(i, blk, end)
	parser, strict := parseForHeader(forHeaderText(line))
	if !strict {
		// No documented CALYPSO behavior covers a header the block scan
		// recognizes but the strict parse rejects — trailing text after
		// the range, a doubled step, or a blank start value. The advisory
		// asserts nothing beyond the gap: it degrades the whole loop as
		// an unsupported statement, so the header's reads go unchecked
		// and the body is not analyzed.
		return assigned, a.skipStatement(i, end)
	}
	if startValueEmpty(line.text) {
		// Never-runs mirror: CALYPSO evaluates the header expressions,
		// warns about the empty start, and skips the loop. The split behind
		// startValueEmpty is source-derived, not yet verified on an
		// installed 2021 build; its evidence caveats live on that function.
		// Only a header that parses as a usable `index = start to end
		// [step increment]` header reaches this path.
		a.findings = appendReadFindings(a.findings, line.number, parser.reads, assigned)
		a.noteIndexedReads(line.number, parser)
		a.notes = append(a.notes, noteAt{line.number, fmt.Sprintf(neverRunsNote, line.number)})
		return assigned, resume
	}
	a.findings = appendReadFindings(a.findings, line.number, parser.reads, assigned)
	if parser.opaque {
		a.stop(line.number)
		return nil, resume
	}
	a.noteIndexedReads(line.number, parser)
	// The index comes from the next line, which is authoritative; the state
	// after the loop is the incoming state plus that index. A block that
	// never closes has no next line, so no index survives past it.
	after := maps.Clone(assigned)
	if blk.closing.number != 0 {
		if index := nextIndex(blk.closing.maskedCode); forIndexName.MatchString(index) {
			after[index] = true
		}
	}
	a.follow(i+1, bodyEnd, maps.Clone(after))
	return after, resume
}

// followRepeat analyzes one repeat loop. The body runs at least once, so its
// assignments survive past until; the until condition's reads are checked
// against the state after one body pass.
func (a *externalParameterAnalysis) followRepeat(i int, blk block, end int, assigned map[string]bool) (map[string]bool, int) {
	bodyEnd, resume := a.blockRange(i, blk, end)
	assigned = a.follow(i+1, bodyEnd, assigned)
	if assigned == nil {
		return nil, resume
	}
	if bodyEnd < end {
		until := a.lines[bodyEnd]
		parser := newExpressionParser(untilCondition(until))
		if parser.expression() && parser.token == "" {
			a.findings = appendReadFindings(a.findings, until.number, parser.reads, assigned)
			if parser.opaque {
				a.stop(until.number)
				return nil, resume
			}
			a.noteIndexedReads(until.number, parser)
		} else {
			a.stop(until.number)
		}
	}
	return assigned, resume
}

// forHeaderText strips the leading for keyword the block scan recognized.
func forHeaderText(line sourceLine) string {
	fields := strings.Fields(line.text)
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimSpace(line.text[len(fields[0]):])
}

// untilCondition extracts the condition text from an until closer.
func untilCondition(line sourceLine) string {
	return strings.TrimSpace(line.text[len(repeatBlock.closing):])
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

func (a *externalParameterAnalysis) indexOf(number int) int {
	return sort.Search(len(a.lines), func(i int) bool { return a.lines[i].number >= number })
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

func (a *externalParameterAnalysis) followBranches(start int, branch ifBranches, assigned map[string]bool, guaranteedBoolean bool) map[string]bool {
	onTrue := a.follow(start+1, branch.elseAt, maps.Clone(assigned))
	// A path that skips the bodies carries the incoming assignments through.
	// Supported statements only add assignments, so that path determines the join.
	if branch.elseAt == branch.end {
		return assigned
	}
	if !guaranteedBoolean {
		a.follow(branch.elseAt+1, branch.end, maps.Clone(assigned))
		return assigned
	}
	onFalse := a.follow(branch.elseAt+1, branch.end, assigned)
	return joinAssignments(onTrue, onFalse)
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
