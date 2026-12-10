package lint

import (
	"strings"

	"pcm-lang/internal/syntax"
)

// conditionEqualsMessage states the defect and the fix. The runtime outcome
// of the shape is not supported by the manual or an observed build, so the
// message makes no runtime claim; the guide carries the unverified prose
// instead (docs/lint.md, "Single = in a condition").
const conditionEqualsMessage = "This condition uses a single = where PCM compares with ==. Replace = with ==."

// conditionShapeFindings reports conditions written with a single = where the
// comparison operators require ==. The until condition and an inline repeat's
// until condition travel in the tree as parsed structure, and this check
// reads them from the statement slots. Every other line keeps the
// masked-token scan the check shipped with: the parser cuts an if condition
// at the first then substring (docs/grammar.md, quirk 4) and carries no
// record of whether a then token closed the header, so the if path — and the
// glued-keyword lines the parser reads as commands — still scans the masked
// line. Narrowing the scanned region to the parsed condition slots, and the
// bare non-Boolean operands those slots make visible, are the deliberate
// flip's content. As everywhere in the shipped machinery, lines whose
// quoting is unreliable stay silent, and one line reports at most once.
func conditionShapeFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	fired := map[int]bool{}
	report := func(line int) {
		if fired[line] {
			return
		}
		fired[line] = true
		findings = append(findings, Finding{Line: line, Kind: Error, Message: conditionEqualsMessage})
	}
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		// An until closer and a one-line repeat's until carry the condition
		// the parser extracted from after the until word; the masked line
		// still gates the check on reliable quoting.
		if stmt.Kind == syntax.Until || (stmt.Kind == syntax.Repeat && stmt.Condition != "") {
			if _, ok := statementLine(stmt); ok && conditionHasBareEquals(stmt.Condition) {
				report(stmt.Line)
			}
			return
		}
		line, ok := statementLine(stmt)
		if !ok {
			return
		}
		scan := scanShape(line.maskedCode)
		for _, start := range conditionStarts(scan.tokens) {
			if hasBareEquals(scan.tokens[start:]) {
				report(line.number)
				break // one report per line, like the other line-level checks
			}
		}
	})
	return findings
}

// conditionHasBareEquals reports whether a parsed condition slot holds a
// lone = operator with an operand before it. Masking keeps the quoted
// strings from contributing operators, and a condition whose quoting the
// mask cannot close stays silent.
func conditionHasBareEquals(condition string) bool {
	masked, ok := maskStrings(condition)
	if !ok {
		return false
	}
	return hasBareEquals(scanShape(masked).tokens)
}

// conditionStarts reports the token indexes where a condition begins: after
// the leading keyword when the line leads with if (whose condition the then
// keyword must close), until, or repeat (whose condition the until keyword
// must open).
func conditionStarts(tokens []shapeToken) []int {
	if len(tokens) == 0 || tokens[0].kind != shapeName {
		return nil
	}
	var starts []int
	switch strings.ToLower(tokens[0].text) {
	case "if":
		for i := 1; i < len(tokens); i++ {
			if tokens[i].kind == shapeName && strings.EqualFold(tokens[i].text, "then") {
				starts = append(starts, 1)
				break
			}
		}
	case "until":
		starts = append(starts, 1)
	case "repeat":
		for i := 1; i < len(tokens); i++ {
			if tokens[i].kind == shapeName && strings.EqualFold(tokens[i].text, "until") {
				starts = append(starts, i+1)
				break
			}
		}
	}
	return starts
}

// hasBareEquals reports whether the tokens hold a lone = operator with an
// operand before it. The tokenizer merges == into one token, so a lone = is
// exactly the shape the comparison operators do not include. A lone = that
// starts the condition has no left operand at all; the malformed-header
// checks own that shape, so the scan starts after the first token.
func hasBareEquals(tokens []shapeToken) bool {
	for i := 1; i < len(tokens); i++ {
		token := tokens[i]
		if token.kind == shapeOperator && token.text == "=" {
			return true
		}
	}
	return false
}
