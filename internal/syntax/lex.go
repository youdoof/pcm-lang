package syntax

import "strings"

type tokenKind int

const (
	tkName tokenKind = iota
	tkNumber
	tkString
	tkOp
	tkPunct
	tkOther
	tkCaseTest // placeholder for a selection's test in a rebuilt is comparison; never lexed
)

type token struct {
	kind tokenKind
	text string
	// before is the character written right before a name token, or 0 at
	// the start of the lexed text. A logical word is an operator in the
	// reference only after a space or at the start (quirk 81).
	before byte
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isNameStart(c byte) bool {
	return c == '_' || c >= 0x80 || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isNameChar(c byte) bool { return isNameStart(c) || isDigit(c) }

func isOpChar(c byte) bool {
	switch c {
	case '+', '-', '*', '/', '>', '<', '=':
		return true
	}
	return false
}

// lexLine tokenizes one code line (the comment is already cut). An
// unterminated string literal consumes the rest of the line and is
// reported; everything after it is not tokenized.
func lexLine(text string) (tokens []token, unterminated bool) {
	for i := 0; i < len(text); {
		c := text[i]
		switch {
		case c == ' ' || c == '\t':
			i++
		case c == '"':
			start := i
			i++
			closed := false
			for i < len(text) {
				if text[i] == '"' {
					if i+1 < len(text) && text[i+1] == '"' {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return tokens, true
			}
			tokens = append(tokens, token{kind: tkString, text: text[start:i]})
		case isNameStart(c):
			j := i + 1
			for j < len(text) && isNameChar(text[j]) {
				j++
			}
			var before byte
			if i > 0 {
				before = text[i-1]
			}
			tokens = append(tokens, token{kind: tkName, text: text[i:j], before: before})
			i = j
		case isDigit(c):
			j := i
			for j < len(text) && (isNameChar(text[j]) || text[j] == '.') {
				j++
			}
			kind := tkNumber
			if !isNumericRun(text[i:j]) {
				kind = tkName // a digit-led name, rejected as a target later
			}
			tokens = append(tokens, token{kind: kind, text: text[i:j]})
			i = j
		case isOpChar(c):
			j := i + 1
			if j < len(text) && isOpChar(text[j]) {
				// Adjacent operator characters merge one step (Grammar
				// document): **, ==, <=, >=, <>.
				j++
			}
			tokens = append(tokens, token{kind: tkOp, text: text[i:j]})
			i = j
		case strings.ContainsRune("()[]:,.", rune(c)):
			tokens = append(tokens, token{kind: tkPunct, text: text[i : i+1]})
			i++
		default:
			tokens = append(tokens, token{kind: tkOther, text: text[i : i+1]})
			i++
		}
	}
	return tokens, false
}

// isNumericRun reports whether the run is a plain number: digits with an
// optional single fractional part after one period.
func isNumericRun(run string) bool {
	digits := 0
	periods := 0
	for i := 0; i < len(run); i++ {
		c := run[i]
		switch {
		case isDigit(c):
			digits++
		case c == '.':
			periods++
			if periods > 1 {
				return false
			}
		default:
			return false
		}
	}
	return digits > 0
}
