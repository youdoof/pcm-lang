package lint

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// The merged-operator check (docs/grammar.md, quirk 44). The lexer merges
// two adjacent operator characters into one token and never a third, so a
// run of operator characters reads as pairs from the left ([Lexing]): 2*-3
// holds the token *-, and 2***3 holds ** and then *. Only five pairs spell a
// PCM operator; any other pair is a token no operator table names
// (Linter-only). The assignment = is not part of an expression: the first-=
// split cuts it out of a command line, and the for header's start field is
// cut at its = the same way, so a character next to that = merges with
// nothing. The check names the two shapes glued to it instead: a compound
// assignment such as +=, and a value that starts with an operator glued to
// the =, such as =*.
//
// The messages make no runtime claim: that PCM has no such operator is the
// manual's operator table, and the cut at the = is the linter's split. What
// CALYPSO computes or stores for the line stays guide prose, Observed for
// some shapes.

const (
	mergedOperatorMessage = "The operator characters %s are written together, and PCM has no %s operator. %s"
	compoundAssignMessage = "PCM has no %s= assignment: the linter splits the line at the =, so %s is left at the end of the target. Write the full form, such as total = total %s %s."
	gluedValueMessage     = "The linter splits this line at its first =, so the value starts with %s, an operator with no operand before it. Write the value as one expression."
)

// pcmOperatorPairs are the two-character operators PCM documents
// ("Arithmetic and comparative operators in PCM," p. 1-61).
var pcmOperatorPairs = map[string]bool{"**": true, "==": true, "<=": true, ">=": true, "<>": true}

func isOperatorChar(c byte) bool {
	return strings.IndexByte("+-*/<>=", c) >= 0
}

// mergedPairFix names the rewrite for one pair that spells no operator: a
// reversed comparison gets its documented spelling, a minus after another
// operator gets the parenthesized operand, a plus after one is dropped, and
// every other pair gets the general fix.
func mergedPairFix(pair string) string {
	switch {
	case pair == "><":
		return "To test that two values differ, write <>."
	case pair == "=<":
		return "To compare, write <=."
	case pair == "=>":
		return "To compare, write >=."
	case pair == "=-":
		return "To compare, write ==, and put a signed operand in parentheses, as in a == (-1)."
	case pair == "=+":
		return "To compare, write ==, and drop the plus, as in a == 1."
	case pair[1] == '-':
		return "Put the signed operand in parentheses, as in a * (-1)."
	case pair[1] == '+':
		return "Drop the plus, as in a * 1."
	}
	return "Write one operator between two operands."
}

// firstInvalidPair reads masked code the way the lexer merges operator
// characters, from the left in pairs of at most two, and returns the first
// pair that spells no PCM operator. With bracketsOnly it reports only a pair
// inside a [ ] index, for a target whose text outside the brackets the
// target checks own.
func firstInvalidPair(masked string, bracketsOnly bool) (string, bool) {
	depth := 0
	for i := 0; i < len(masked); i++ {
		c := masked[i]
		switch {
		case c == '[':
			depth++
		case c == ']':
			if depth > 0 {
				depth--
			}
		case isOperatorChar(c) && i+1 < len(masked) && isOperatorChar(masked[i+1]):
			pair := masked[i : i+2]
			if !pcmOperatorPairs[pair] && (!bracketsOnly || depth > 0) {
				return pair, true
			}
			i++ // the pair is one token; the next character starts fresh
		}
	}
	return "", false
}

// mergedPairFinding builds the finding for one pair that spells no
// operator.
func mergedPairFinding(line int, pair string) Finding {
	return Finding{line, Error, fmt.Sprintf(mergedOperatorMessage, pair, pair, mergedPairFix(pair)), CheckMergedOperator}
}

// operatorRunAt returns the operator characters starting at i, at most two:
// the token the lexer would read there.
func operatorRunAt(masked string, i int) string {
	j := i
	for j < len(masked) && j < i+2 && isOperatorChar(masked[j]) {
		j++
	}
	return masked[i:j]
}

// mergedOperatorFinding reports quirk 44 for one statement, at most once:
// the first merged shape its expression slots hold. The slots are the
// texts the reference evaluates: a command line's target index and value
// (the whole line when a quote or ( before the = makes it one expression),
// an if, until, or selectCase condition, the for header's three fields, and
// each part of a case match list. A goto destination, a label, and the
// text after repeat are never evaluated; a line the first-= split reads as
// something else keeps quirk 42's finding alone, and an elseif line keeps
// quirk 3's.
func mergedOperatorFinding(stmt *syntax.Stmt) (Finding, bool) {
	if stmt.Unterminated {
		return Finding{}, false
	}
	pairFinding := func(texts ...string) (Finding, bool) {
		for _, text := range texts {
			masked, ok := maskStrings(text)
			if !ok {
				return Finding{}, false
			}
			if pair, found := firstInvalidPair(masked, false); found {
				return mergedPairFinding(stmt.Line, pair), true
			}
		}
		return Finding{}, false
	}
	switch stmt.Kind {
	case syntax.Assignment, syntax.Expression:
		if stmt.Split != syntax.SplitPlain || isElseifLine(stmt) {
			return Finding{}, false
		}
		return commandMergedFinding(stmt)
	case syntax.If, syntax.Until, syntax.SelectCase:
		return pairFinding(stmt.Condition)
	case syntax.For:
		if forHeaderShifted(stmt) {
			return Finding{}, false // quirk 5's alone
		}
		return pairFinding(stmt.Start, stmt.End, stmt.Step)
	case syntax.Case:
		return pairFinding(stmt.Matches...)
	}
	return Finding{}, false
}

// commandMergedFinding judges one command line. The cut is the first =
// character, unless a quote or ( comes before it, which makes the whole
// line one expression (docs/grammar.md, quirk 42). The checks run in the
// order the characters are written around the cut: an operator glued
// before the = (a compound assignment), one glued after it (a value that
// starts with an operator), then a pair inside the target's index or in
// the value. A sign glued after the = is not reported: =-1 is a plain
// negative value, and =+1 keeps the value-slot finding.
func commandMergedFinding(stmt *syntax.Stmt) (Finding, bool) {
	// The statement's own line closes its quotes: an unterminated line
	// never reaches here, and the mask reads quoting by the lexer's rule.
	masked, _ := maskStrings(stmt.Text)
	eq := strings.IndexByte(masked, '=')
	if eq < 0 || strings.ContainsAny(masked[:eq], `"(`) {
		if pair, found := firstInvalidPair(masked, false); found {
			return mergedPairFinding(stmt.Line, pair), true
		}
		return Finding{}, false
	}
	target, value := masked[:eq], masked[eq+1:]
	if eq > 0 {
		if op := target[eq-1]; strings.IndexByte("+-*/", op) >= 0 {
			opText := string(op)
			if eq > 1 && target[eq-2] == '*' && op == '*' {
				opText = "**"
			}
			operand := "2"
			if op == '+' || op == '-' {
				operand = "1"
			}
			return Finding{stmt.Line, Error, fmt.Sprintf(compoundAssignMessage, opText, opText, opText, operand), CheckMergedOperator}, true
		}
	}
	if run := operatorRunAt(value, 0); run != "" && strings.IndexByte("*/<>", run[0]) >= 0 {
		return Finding{stmt.Line, Error, fmt.Sprintf(gluedValueMessage, run), CheckMergedOperator}, true
	}
	if pair, found := firstInvalidPair(target, true); found {
		return mergedPairFinding(stmt.Line, pair), true
	}
	if pair, found := firstInvalidPair(value, false); found {
		return mergedPairFinding(stmt.Line, pair), true
	}
	return Finding{}, false
}

// isElseifLine reports a command line that leads with elseif, which keeps
// quirk 3's error alone.
func isElseifLine(stmt *syntax.Stmt) bool {
	fields := strings.Fields(stmt.Text)
	return len(fields) > 0 && strings.EqualFold(fields[0], "elseif")
}

// mergedOperatorFindings reports quirk 44 over every statement.
func mergedOperatorFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if finding, ok := mergedOperatorFinding(stmt); ok {
			findings = append(findings, finding)
		}
	})
	return findings
}
