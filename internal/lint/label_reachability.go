package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// The label-reachability checks (docs/grammar.md, quirks 69–72) read the
// flow pass's jump model: each goto's destination, the labels it may land
// on, and the labels at every depth. A label matches a destination by exact
// text, case and leading zeros included.

const jumpNoLabelMessage = "This goto names %s, but no label in the script has that text. Add the label at the top level, or correct the destination."

const jumpCaseOnlyMessage = "This goto names %s, but the label at line %d is %s, and a jump matches label text exactly, case included. Write goto %s, or rename the label."

const jumpLabelInBlockMessage = "The label %s at line %d is inside %s, so this goto cannot reach it: a jump finds a label after it in its own block or an enclosing one, or at the top level. Move the label to the top level, or put the jump before it in the same block."

func labelReachabilityFindings(tree *syntax.Tree, f *flow) []Finding {
	paths := map[*syntax.Stmt][]defStep{}
	collectPaths(tree.Stmts, nil, paths)
	var findings []Finding
	for _, g := range f.gotos {
		destination := g.stmt.Label
		if destination == "" {
			continue
		}
		label := f.firstLabelNamed(destination)
		switch {
		case label == nil:
			findings = append(findings, noLabelFinding(f, g.stmt))
		case len(g.targets) == 0:
			if finding, ok := labelInBlockFinding(f, g.stmt, label, paths); ok {
				findings = append(findings, finding)
			}
		default:
			if finding, ok := misreadByDuplicateFinding(f, g, paths); ok {
				findings = append(findings, finding)
			}
			if finding, ok := noWayOutFinding(f, g, paths); ok {
				findings = append(findings, finding)
			}
			if finding, ok := jumpOutOfRepeatFinding(f, g, paths); ok {
				findings = append(findings, finding)
			} else if finding, ok := jumpBackInsideLoopFinding(f, g, paths); ok {
				findings = append(findings, finding)
			}
		}
	}
	return findings
}

// collectPaths records, for every statement, the blocks whose bodies hold
// it, outermost first.
func collectPaths(stmts []*syntax.Stmt, path []defStep, paths map[*syntax.Stmt][]defStep) {
	for _, stmt := range stmts {
		paths[stmt] = path
		collectPaths(stmt.Body, append(path[:len(path):len(path)], defStep{stmt, false}), paths)
		collectPaths(stmt.ElseBody, append(path[:len(path):len(path)], defStep{stmt, true}), paths)
	}
}

// labelInBlockFinding reports quirk 70 for a goto no label can catch while
// a label with its text exists: the first such label is named, with the
// outermost block holding it that the goto is not inside. A label held by a
// block that never closes, or closes with another kind's closer, yields to
// the block findings, since the nesting is not what the author wrote.
func labelInBlockFinding(f *flow, jump, label *syntax.Stmt, paths map[*syntax.Stmt][]defStep) (Finding, bool) {
	labelPath := paths[label]
	for _, step := range labelPath {
		if blk, ok := f.byOpen[step.block.Line]; ok && !blk.paired {
			return Finding{}, false
		}
	}
	fork, _ := forkFrom(paths[jump], labelPath)
	holder := labelPath[fork]
	return Finding{jump.Line, Warning, fmt.Sprintf(jumpLabelInBlockMessage, label.Label, label.Line, holder.describe()), CheckGotoIntoBlock}, true
}

const jumpMisreadByDuplicateMessage = "This goto lands on the label %s at line %d, not the nearer one at line %d: a jump back finds the first label with that text. Give the two labels different names."

// restartLanding returns the top-level label a goto lands on by starting
// the script again, or nil. The flow pass lists that target last, and it is
// the only top-level target before the goto: a top-level label after the
// goto is caught going forward. The goto has at least one target.
func restartLanding(f *flow, g flowGoto, paths map[*syntax.Stmt][]defStep) *syntax.Stmt {
	label := f.labelAt[g.targets[len(g.targets)-1]]
	if len(paths[label]) != 0 || label.Line > g.stmt.Line {
		return nil
	}
	return label
}

// misreadByDuplicateFinding reports quirk 71: a goto that lands on the first
// top-level copy of its label by starting again, while a later top-level
// copy sits between that copy and the goto. The copy nearest the goto is
// named.
func misreadByDuplicateFinding(f *flow, g flowGoto, paths map[*syntax.Stmt][]defStep) (Finding, bool) {
	landing := restartLanding(f, g, paths)
	if landing == nil {
		return Finding{}, false
	}
	var nearer *syntax.Stmt
	for _, l := range f.labels {
		if l.stmt.Label == landing.Label && l.stmt.Line > landing.Line && l.stmt.Line < g.stmt.Line && len(paths[l.stmt]) == 0 {
			nearer = l.stmt
		}
	}
	if nearer == nil {
		return Finding{}, false
	}
	return Finding{g.stmt.Line, Warning, fmt.Sprintf(jumpMisreadByDuplicateMessage, landing.Label, landing.Line, nearer.Line), CheckGotoRepeatedLabel}, true
}

const jumpNoWayOutMessage = "This goto jumps back to the label %s at line %d with no other goto between them, so nothing can leave the lines between them. Add a conditional goto between them that leaves the loop, or remove the jump."

// noWayOutFinding reports quirk 72: a top-level goto that some path runs
// and that lands on an earlier top-level label by starting again, with no
// goto carrying a destination at any depth between the label and the jump.
// Conditions are not evaluated, so any such goto counts as a way out.
func noWayOutFinding(f *flow, g flowGoto, paths map[*syntax.Stmt][]defStep) (Finding, bool) {
	if len(paths[g.stmt]) != 0 || f.skipped[g.stmt.Line] {
		return Finding{}, false
	}
	landing := restartLanding(f, g, paths)
	if landing == nil {
		return Finding{}, false
	}
	for _, other := range f.gotos {
		if other.stmt.Label != "" && other.stmt.Line > landing.Line && other.stmt.Line < g.stmt.Line {
			return Finding{}, false
		}
	}
	return Finding{g.stmt.Line, Warning, fmt.Sprintf(jumpNoWayOutMessage, landing.Label, landing.Line), CheckGotoBackWithoutExit}, true
}

// noLabelFinding reports quirk 69: the first label whose text differs only
// in case is named, when there is one.
func noLabelFinding(f *flow, jump *syntax.Stmt) Finding {
	for _, l := range f.labels {
		if strings.EqualFold(l.stmt.Label, jump.Label) {
			return Finding{jump.Line, Error, fmt.Sprintf(jumpCaseOnlyMessage, jump.Label, l.stmt.Line, l.stmt.Label, l.stmt.Label), CheckUnknownLabel}
		}
	}
	return Finding{jump.Line, Error, fmt.Sprintf(jumpNoLabelMessage, jump.Label), CheckUnknownLabel}
}

// firstLabelNamed returns the first label, at any depth, whose text is
// exactly the destination.
func (f *flow) firstLabelNamed(destination string) *syntax.Stmt {
	for _, l := range f.labels {
		if l.stmt.Label == destination {
			return l.stmt
		}
	}
	return nil
}
