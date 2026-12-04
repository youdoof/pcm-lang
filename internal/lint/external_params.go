package lint

import (
	"fmt"
	"maps"
	"sort"
	"strings"
)

// skipStatementNote reports one stop location. It never names the construct
// that stopped the analysis; no evidence supports per-construct claims.
const skipStatementNote = "External-parameter analysis did not check the statement at line %d; reads there may be missed."

func externalParameterFindings(lines []sourceLine, blocks []block) ([]Finding, []string) {
	analysis := externalParameterAnalysis{
		lines:    lines,
		branches: findIfBranches(lines, blocks),
		blockEnd: blockEndings(blocks),
	}
	analysis.follow(0, len(lines), make(map[string]bool))
	return analysis.findings, analysis.noteMessages()
}

// blockEndings maps the opening line of every recognized block to its closing
// line, or zero when the block never closes.
func blockEndings(blocks []block) map[int]int {
	endings := make(map[int]int)
	for _, block := range blocks {
		endings[block.opening.number] = block.closing.number
	}
	return endings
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
	lines    []sourceLine
	branches map[int]ifBranches
	blockEnd map[int]int // statement's opening line -> closing line, 0 when unclosed
	findings []Finding
	notes    []noteAt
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
	if closer, opens := a.blockEnd[line.number]; opens {
		if closer == 0 {
			return end
		}
		if at := a.indexOf(closer); at > i {
			return min(at+1, end)
		}
		return end
	}
	return i + 1
}

// stop records one note naming the line where coverage stopped.
func (a *externalParameterAnalysis) stop(line int) {
	a.notes = append(a.notes, noteAt{line, fmt.Sprintf(skipStatementNote, line)})
}

func (a *externalParameterAnalysis) indexOf(number int) int {
	return sort.Search(len(a.lines), func(i int) bool { return a.lines[i].number >= number })
}

// noteMessages returns the notes in line order, one per stop location.
func (a *externalParameterAnalysis) noteMessages() []string {
	sort.SliceStable(a.notes, func(i, j int) bool { return a.notes[i].line < a.notes[j].line })
	messages := make([]string, len(a.notes))
	for i, note := range a.notes {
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
			findings = append(findings, Finding{line, Advisory, message})
		}
	}
	return findings
}
