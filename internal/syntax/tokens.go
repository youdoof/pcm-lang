package syntax

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// Role names what a token does in its line. The parser records it as it
// consumes the token, so no caller has to work it out from the tree. A token
// with no role is a name, a literal, a dot, a jump label's text, or the colon
// after it.
type Role string

const (
	KeywordRole    Role = "keyword"    // a statement word, then, to, step, is
	AssignmentRole Role = "assignment" // the = that assigns, or that starts a for loop's value
	OperatorRole   Role = "operator"   // joins two operands
	SignRole       Role = "sign"       // a - or + with no operand to its left
	// ExponentSignRole is the sign inside a number such as 1e-5, which the
	// tree reads as an operator (quirk 85).
	ExponentSignRole Role = "exponent sign"
	LogicalWordRole  Role = "logical word" // and, or
	NotRole          Role = "not"
	CallOpenRole     Role = "call open"
	CallCommaRole    Role = "call comma"
	CallCloseRole    Role = "call close"
	GroupOpenRole    Role = "group open"
	GroupCloseRole   Role = "group close"
	IndexOpenRole    Role = "index open" // of an operand or an assignment target
	IndexCloseRole   Role = "index close"
	MatchCommaRole   Role = "match comma" // between the parts of a case line
)

// Token is one token of a line. Pos is its byte offset in the physical line,
// indentation included, as Lines returns that line.
type Token struct {
	Text string
	Pos  int
	Role Role
}

// placeTokens sets Tokens and FullyParsed from what the parse read, where raw
// is the statement's physical line. Text the statement drops, such as the x
// of endif x, is in no token, so it fails the line as a gap that is not blank.
func (stmt *Stmt) placeTokens(raw string) {
	if !stmt.hasTrees() {
		return
	}
	code, _, _ := strings.Cut(raw, "//")
	slices.SortFunc(stmt.tokens, func(a, b token) int { return cmp.Compare(a.pos, b.pos) })
	start := strings.Index(raw, stmt.Text)
	placed := make([]Token, len(stmt.tokens))
	end := 0
	for i, tok := range stmt.tokens {
		pos := start + tok.pos
		if tok.text == "" || pos < end || !isGap(code[end:pos]) {
			return
		}
		placed[i] = Token{tok.text, pos, tok.role}
		end = pos + len(tok.text)
	}
	if !isGap(code[end:]) {
		return
	}
	stmt.Tokens = placed
	_, header, _ := leadingWord(stmt.Text)
	stmt.FullyParsed = stmt.Kind != For || !ForSplitShifted(header)
}

// isGap reports whether text holds nothing but spaces and tabs.
func isGap(text string) bool {
	return strings.Trim(text, " \t") == ""
}

// hasTrees reports whether every slot the statement needs is there and has a
// tree.
func (stmt *Stmt) hasTrees() bool {
	switch stmt.Kind {
	case Assignment:
		return stmt.Value != nil && (stmt.TargetIndex == "" || stmt.TargetIndexExpr != nil) &&
			!slices.Contains(stmt.TargetMoreIndexExprs, nil)
	case Expression:
		return stmt.Value != nil
	case If, Until, SelectCase:
		return stmt.CondExpr != nil
	case For:
		return stmt.ForFault == ForSound
	case Case:
		// A match list with n commas has n+1 matches; an empty one has no part.
		commas := 0
		for _, tok := range stmt.tokens {
			if tok.role == MatchCommaRole {
				commas++
			}
		}
		return len(stmt.Parts) == commas+1 &&
			!slices.ContainsFunc(stmt.Parts, func(part CasePart) bool { return !part.Parsed() })
	case Goto:
		return stmt.Label != ""
	}
	return true
}

// slot is a part of a statement's text and its byte offset there.
type slot struct {
	text string
	pos  int
}

// cut returns the slot written from from up to to.
func (s slot) cut(from, to int) slot {
	return slot{s.text[from:to], s.pos + from}
}

// part is cut with the white space around the text trimmed off.
func (s slot) part(from, to int) slot {
	cut := s.cut(from, to)
	blank := len(cut.text) - len(strings.TrimLeftFunc(cut.text, unicode.IsSpace))
	return slot{strings.TrimSpace(cut.text), cut.pos + blank}
}

// lex tokenizes the slot, with the tokens' offsets counted as the slot's is.
func (s slot) lex() (tokens []token, unterminated bool) {
	tokens, unterminated = lexLine(s.text)
	for i := range tokens {
		tokens[i].pos += s.pos
	}
	return tokens, unterminated
}

// token returns the slot from from up to to as one token.
func (s slot) token(from, to int, role Role) token {
	return token{text: s.text[from:to], pos: s.pos + from, role: role}
}

// keyword returns the to or step a cut lands on, at offset at. The cuts search
// lower-cased text, whose offsets are off after a letter such as ẞ that gets
// shorter in lower case. A cut that misses its word gives an empty token,
// which placeTokens rejects.
func (s slot) keyword(at int, word string) token {
	if !strings.EqualFold(s.text[at:at+len(word)], word) {
		return token{}
	}
	return s.token(at, at+len(word), KeywordRole)
}

func (stmt *Stmt) addTokens(tokens ...token) {
	stmt.tokens = append(stmt.tokens, tokens...)
}

// addWord adds a word that is no expression, a jump label's text or a closing
// index name, as one token.
func (stmt *Stmt) addWord(s slot, word string) {
	at := strings.Index(s.text, word)
	stmt.addTokens(s.token(at, at+len(word), ""))
}
