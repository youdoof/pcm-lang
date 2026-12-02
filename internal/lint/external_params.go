package lint

import (
	"fmt"
	"maps"
	"sort"
	"strings"
)

const incompleteCoverage = "External-parameter analysis was incomplete; some reads may not have been checked."

func externalParameterFindings(lines []sourceLine, blocks []block) ([]Finding, string) {
	analysis := externalParameterAnalysis{lines: lines, branches: findIfBranches(lines, blocks)}
	analysis.follow(0, len(lines), make(map[string]bool))
	return analysis.findings, analysis.coverage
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
	findings []Finding
	coverage string
}

// follow checks a sequence of statements and returns the names assigned on
// every path that reaches its end. A nil result means no path reaches the end.
func (a *externalParameterAnalysis) follow(start, end int, assigned map[string]bool) map[string]bool {
	for i := start; i < end; i++ {
		line := a.lines[i]
		if isJumpLabel(line.text) {
			continue
		}
		if !line.wellQuoted {
			a.coverage = incompleteCoverage
			return nil
		}
		parser := newExpressionParser(line.text)
		branch, isIf := a.branches[i]
		var target string
		var guaranteedBoolean, valid bool
		if isIf {
			guaranteedBoolean, valid = parser.condition()
		} else {
			target, valid = parser.statement()
		}
		if !valid {
			a.coverage = incompleteCoverage
			return nil
		}
		a.findings = appendReadFindings(a.findings, line.number, parser.reads, assigned)
		if parser.opaque {
			a.coverage = incompleteCoverage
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
