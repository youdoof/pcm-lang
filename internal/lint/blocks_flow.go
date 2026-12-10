package lint

import (
	"strings"

	"pcm-lang/internal/syntax"
)

// The block-terminator and malformed-header checks evaluate over the parsed
// tree. The malformed-header check reads the parser's statement kinds
// directly; the terminator checks pair boundary events derived from the
// tree's statements in document order (see scanTreeBlocks below).

// inlineStatements collects the statements that belong to a one-line
// repeat's own line: the flow pass marks the block inline, and its body
// statements share the opener's physical line. The boundary walk below
// reads one boundary event per statement, so without the exclusion the
// inline body would add boundary events the physical line does not carry.
func inlineStatements(f *flow) map[*syntax.Stmt]bool {
	skip := map[*syntax.Stmt]bool{}
	var add func(stmts []*syntax.Stmt)
	add = func(stmts []*syntax.Stmt) {
		for _, stmt := range stmts {
			skip[stmt] = true
			add(stmt.Body)
			add(stmt.ElseBody)
		}
	}
	for _, blk := range f.blocks {
		if blk.inline {
			add(blk.stmt.Body)
			add(blk.stmt.ElseBody)
		}
	}
	return skip
}

// treeBoundaryLines walks the tree in document order and returns the
// masked-line view of every statement outside the inline bodies: the
// boundary-event sequence, one line per statement, that blockBoundary
// consumes below.
func treeBoundaryLines(tree *syntax.Tree, f *flow) []sourceLine {
	skip := inlineStatements(f)
	var lines []sourceLine
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if skip[stmt] {
			return
		}
		line, _ := statementLine(stmt)
		lines = append(lines, line)
	})
	return lines
}

// scanTreeBlocks walks the tree's statements as block boundary events and
// pairs them through the shipped open-block stack: the reliably paired
// blocks the terminator checks judge, and the malformed-closer findings.
// It also returns the discard counter the coverage notes report — the
// openings pushed minus the blocks returned, so every discarded opening
// counts exactly once. It is the one block walk the checks and the
// coverage notes consume. The pairing keeps the shipped open-block stack
// semantics — crossed closers poison, malformed closers consume — because
// the CLI contract pins them; the flow pass's own pairing (flowBlock.paired)
// names mis-nested closers precisely, and activating that precision is the
// deliberate flip's content.
func scanTreeBlocks(tree *syntax.Tree, f *flow) (blocks []block, malformed []Finding, dropped int) {
	var stack openBlockStack
	pushed := 0
	for _, line := range treeBoundaryLines(tree, f) {
		kind, closes, valid := blockBoundary(line)
		if kind == (blockKind{}) {
			continue
		}
		if !closes {
			stack.open(kind, line, valid)
			pushed++
			continue
		}
		match := stack.matchCloser(kind)
		if match < 0 {
			continue
		}
		if kind == forBlock && line.wellQuoted {
			switch suffix := nextIndex(line.maskedCode); {
			case suffix == "":
				malformed = append(malformed, Finding{line.number, Error, bareNextCloserMessage})
			case !forIndexName.MatchString(suffix):
				malformed = append(malformed, Finding{line.number, Error, gluedNextCloserMessage})
			}
		}
		if match != len(stack.entries)-1 || !valid {
			// A crossed or malformed close makes these openings unreliable. A
			// later closer for one of their kinds might belong to a discarded
			// opening, so don't assume it matches a surviving ancestor.
			stack.poison(match)
		} else if !stack.entries[match].uncertain {
			stack.entries[match].closing = line
			blocks = append(blocks, stack.entries[match].block)
		}
		stack.close(match)
	}
	for _, candidate := range stack.entries {
		if !candidate.uncertain {
			blocks = append(blocks, candidate.block)
		}
	}
	return blocks, malformed, pushed - len(blocks)
}

// malformedHeaderFindings reports the documented malformed header forms
// over the parsed tree's statements: an if header without then, an if
// header whose first-then cut leaves no condition at all (quirk 4), a bare
// selectCase, and a bare until. The parser's statement kinds recognize
// the headers — the leading keyword and the quote state come from the
// lexer, so the check no longer scans for line-initial keywords itself —
// while the if form's exact-case gate and the then shape stay the shipped
// text judgments the messages were written against. Every other way a
// header can look malformed stays ambiguous and silent, as shipped.
func malformedHeaderFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		switch stmt.Kind {
		case syntax.If:
			// The shipped check required a lowercase `if` first word — other
			// casings stayed ambiguous — so the kind alone is too wide a net
			// and the exact-case gate stays textual until the flip.
			line, wellQuoted := statementLine(stmt)
			if !wellQuoted {
				return
			}
			fields := strings.Fields(line.maskedCode)
			if fields[0] != ifBlock.opening {
				return
			}
			if missingThen(fields[1:], line.maskedCode) {
				findings = append(findings, Finding{stmt.Line, Error, missingThenMessage})
				return
			}
			if stmt.Condition == "" {
				// Quirk 4: the cut at the first `then` left no condition
				// between if and then — `if then`, or a then-led spelling
				// such as `if thenX == 1 then`, which cuts at the first
				// character. The dial (docs/grammar.md, quirk 4) reports the
				// empty condition here; a cut that leaves a truncated
				// condition draws no separate finding.
				findings = append(findings, Finding{stmt.Line, Error, missingIfConditionMessage})
			}
		case syntax.SelectCase:
			if stmt.Condition == "" {
				findings = append(findings, Finding{stmt.Line, Error, missingTestMessage})
			}
		case syntax.Until:
			if stmt.Condition == "" {
				findings = append(findings, Finding{stmt.Line, Error, missingConditionMessage})
			}
		}
	})
	return findings
}

// missingThen mirrors blockBoundary's then shape: the header must end with
// then, allowing the compact )then form. A then in other casing keeps the
// header's validity ambiguous, so it does not count as missing.
func missingThen(tail []string, maskedCode string) bool {
	if len(tail) >= 2 && tail[len(tail)-1] == "then" {
		return false
	}
	if strings.HasSuffix(maskedCode, ")then") {
		return false
	}
	if len(tail) >= 1 && strings.EqualFold(tail[len(tail)-1], "then") {
		return false
	}
	return !strings.HasSuffix(strings.ToLower(maskedCode), ")then")
}
