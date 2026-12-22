package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// The decimal-comma check (docs/grammar.md, quirk 45). The manual writes a
// number with a period as its decimal separator ("PCM syntax," p. 1-60). An
// expression is cut into operands only at operator characters and at the
// logical words and, or, and not; quotes and groups are skipped whole, so a
// comma is no cut. A comma therefore belongs to the operand it sits in,
// unless it separates the arguments of a call. An operand that starts with
// a digit is a number, so one that also holds a comma is a number written
// with a comma: 12,5, 1,000, or the spaced 1, 5. A name-led operand with a
// comma, such as offset,5, reads as one parameter name (quirk 97) and draws
// nothing here.
//
// The message makes no runtime claim: what CALYPSO does with the line is
// guide prose (docs/lint.md).

const decimalCommaMessage = "The number %s is written with a comma, and a PCM number takes a period as its decimal separator. Write the decimal point as a period, as in 12.5, and leave out any thousands separator."

// firstCommaNumber returns the first operand in masked code that starts
// with a digit and holds a comma. Each ( or [ opens a frame; a ( right
// after operand text opens a call, whose commas separate arguments, and
// any other ( opens a group, whose text is one expression.
func firstCommaNumber(masked string) (string, bool) {
	type frame struct {
		call  bool
		start int // where the frame's current operand starts
	}
	frames := []frame{{false, 0}}
	for i := 0; i < len(masked); i++ {
		top := &frames[len(frames)-1]
		switch c := masked[i]; {
		case c == '(':
			call := strings.TrimSpace(masked[top.start:i]) != ""
			frames = append(frames, frame{call, i + 1})
		case c == '[':
			frames = append(frames, frame{false, i + 1})
		case c == ')' || c == ']':
			if len(frames) > 1 {
				frames = frames[:len(frames)-1]
			}
		case isOperatorChar(c):
			top.start = i + 1
		case c == ',':
			if top.call {
				top.start = i + 1
				continue
			}
			operand := operandAround(masked, top.start, i)
			if operand != "" && operand[0] >= '0' && operand[0] <= '9' {
				return operand, true
			}
		}
	}
	return "", false
}

// operandAround returns the trimmed operand that holds position at: the
// text from start up to the next operator character or frame closer at the
// same depth, cut again at the logical words.
func operandAround(masked string, start, at int) string {
	end, depth := len(masked), 0
scan:
	for j := at; j < len(masked); j++ {
		switch c := masked[j]; {
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			if depth == 0 {
				end = j
				break scan
			}
			depth--
		case depth == 0 && isOperatorChar(c):
			end = j
			break scan
		}
	}
	for j := start; j < end; j++ {
		if word := logicalWordAt(masked, j); word > 0 {
			if j < at {
				start = j + word
			} else {
				end = j
				break
			}
		}
	}
	return strings.TrimSpace(masked[start:end])
}

// logicalWordAt returns the length of the logical word and, or, or not
// that starts at j, at the start of the text or after a space, or 0.
func logicalWordAt(text string, j int) int {
	if j > 0 && text[j-1] != ' ' {
		return 0
	}
	for _, word := range []string{"and", "or", "not"} {
		end := j + len(word)
		if end <= len(text) && strings.EqualFold(text[j:end], word) &&
			(end == len(text) || !isNameByte(text[end])) {
			return len(word)
		}
	}
	return 0
}

// decimalCommaFinding reports quirk 45 for one statement, at most once:
// the first comma number its expression slots hold.
func decimalCommaFinding(stmt *syntax.Stmt) (Finding, bool) {
	if stmt.Unterminated {
		return Finding{}, false
	}
	switch stmt.Kind {
	case syntax.Assignment, syntax.Expression:
		if stmt.Split != syntax.SplitPlain || isElseifLine(stmt) {
			return Finding{}, false
		}
		masked, _ := maskStrings(stmt.Text)
		if number, found := firstCommaNumber(targetIndexOnly(masked)); found {
			return Finding{stmt.Line, Error, fmt.Sprintf(decimalCommaMessage, number), CheckDecimalComma}, true
		}
	case syntax.If, syntax.Until, syntax.SelectCase:
		return slotCommaFinding(stmt.Line, stmt.Condition)
	case syntax.For:
		if forHeaderShifted(stmt) {
			return Finding{}, false // quirk 5's alone
		}
		return slotCommaFinding(stmt.Line, stmt.Start, stmt.End, stmt.Step)
	}
	return Finding{}, false
}

// slotCommaFinding reports the first comma number in a header's slots. A
// case match list is not read: it splits at its commas before any part is
// evaluated.
func slotCommaFinding(line int, texts ...string) (Finding, bool) {
	for _, text := range texts {
		masked, ok := maskStrings(text)
		if !ok {
			return Finding{}, false
		}
		if number, found := firstCommaNumber(masked); found {
			return Finding{line, Error, fmt.Sprintf(decimalCommaMessage, number), CheckDecimalComma}, true
		}
	}
	return Finding{}, false
}

// targetIndexOnly blanks a command line's target outside its [ ] index:
// the reference evaluates the index and the value, never the target's
// name. The cut is the first =, unless a quote or ( comes before it, which
// makes the whole line one expression (docs/grammar.md, quirk 42).
func targetIndexOnly(masked string) string {
	eq := strings.IndexByte(masked, '=')
	if eq < 0 || strings.ContainsAny(masked[:eq], `"(`) {
		return masked
	}
	blanked := []byte(masked)
	depth := 0
	for i := 0; i < eq; i++ {
		switch c := masked[i]; {
		case c == '[':
			depth++
		case c == ']':
			if depth > 0 {
				depth--
			}
		case depth == 0:
			blanked[i] = ' '
		}
	}
	return string(blanked)
}

// decimalCommaFindings reports quirk 45 over every statement.
func decimalCommaFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if finding, ok := decimalCommaFinding(stmt); ok {
			findings = append(findings, finding)
		}
	})
	return findings
}
