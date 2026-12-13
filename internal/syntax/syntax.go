package syntax

import "strings"

// Kind names the recognized statement forms of a parsed PCM script.
type Kind string

const (
	Assignment Kind = "assignment"
	Expression Kind = "expression"
	If         Kind = "if"
	For        Kind = "for"
	Repeat     Kind = "repeat"
	SelectCase Kind = "selectCase"
	Case       Kind = "case"
	CaseElse   Kind = "caseElse"
	Else       Kind = "else"
	EndIf      Kind = "endif"
	Next       Kind = "next"
	Until      Kind = "until"
	EndSelect  Kind = "endSelect"
	Goto       Kind = "goto"
	Label      Kind = "label"
)

// BlockForm describes one block form of the grammar: the name diagnostics
// call the block by, and the statement kind that closes it. The closer's
// keyword spelling is the closer kind's own — the Kind constants carry the
// spellings the guide writes ("endif", "next", "until", "endSelect") — so
// the keyword belongs to the grammar package and every consumer reads the
// pairing from here instead of keeping a parallel kind-to-word switch
// (Linter-only).
type BlockForm struct {
	Name   string
	Closer Kind
}

// BlockForms tables the grammar's block forms by opener kind.
var BlockForms = map[Kind]BlockForm{
	If:         {Name: "if", Closer: EndIf},
	For:        {Name: "for", Closer: Next},
	Repeat:     {Name: "repeat", Closer: Until},
	SelectCase: {Name: "selectCase", Closer: EndSelect},
}

// BlockName names a statement kind the way diagnostics speak of it: a block
// form by its table name, anything else — a case branch, a closer, a jump —
// by its own spelling.
func BlockName(kind Kind) string {
	if form, ok := BlockForms[kind]; ok {
		return form.Name
	}
	return string(kind)
}

// CloserKind returns the closer kind that pairs with a block opener, and
// whether the kind opens a block at all.
func CloserKind(opener Kind) (Kind, bool) {
	form, ok := BlockForms[opener]
	return form.Closer, ok
}

// closingWords tables the closing and branch words that are not statement
// words by the block whose extent gives them their keyword reading. Only
// if, for, repeat, goto and selectCase begin a statement; each word here
// closes or branches a block only while a block of its kind is open
// (Linter-only). next is absent: its top-level reading is a separate open
// decision, and it keeps its keyword reading everywhere for now.
var closingWords = map[string]Kind{
	"else":      If,
	"endif":     If,
	"until":     Repeat,
	"case":      SelectCase,
	"caseelse":  SelectCase,
	"endselect": SelectCase,
}

// ClosingWordBlock returns the block kind a closing or branch word belongs
// to, matched case-folded, and whether the word is one of them.
func ClosingWordBlock(word string) (Kind, bool) {
	kind, ok := closingWords[strings.ToLower(word)]
	return kind, ok
}

// IsCloser reports whether the kind closes a block.
func IsCloser(kind Kind) bool {
	for _, form := range BlockForms {
		if form.Closer == kind {
			return true
		}
	}
	return false
}

// Diagnostic reports one degraded input at its source line.
type Diagnostic struct {
	Line    int
	Message string
}

// Stmt is one statement of the syntax tree. Block statements carry their
// nested statements in Body (and ElseBody for an if); every other kind has
// empty bodies. Header fields hold the extracted text of the construct's
// parts, as written, after the comment cut and trimming. Value holds the
// parsed expression of a command line or assignment; TargetIndexExpr
// holds the parsed index of an indexed assignment target.
type Stmt struct {
	Kind Kind
	Line int
	Text string

	Condition   string   // if and until conditions, and the selectCase test
	Target      string   // assignment target base name
	TargetIndex string   // assignment bracket index text, empty when not indexed
	Index       string   // for-loop index from the header
	Start       string   // for header start value
	End         string   // for header end value
	Step        string   // for header step value, empty when absent
	Matches     []string // case match list parts
	Label       string   // label name (colon dropped) or goto destination
	HasStep     bool

	Value           *Expr // parsed expression: a command line's expression or an assignment's value
	TargetIndexExpr *Expr // parsed target index of an indexed assignment, nil when not indexed

	Body     []*Stmt
	ElseBody []*Stmt

	Degraded bool
	Diags    []Diagnostic

	// AssignmentShaped reports that a command line's classification matched
	// the assignment form — a target, or any operand before a lone =,
	// followed by = — even when the parser then rejected a part of the
	// assignment (an invalid target, an empty value, a broken index). Such
	// a line is an assignment attempt the parser recognized, distinct from
	// a command line that matched no PCM form at all.
	AssignmentShaped bool

	// ValueFailed reports that the statement's value slot — a command
	// line's expression or an assignment's value — did not parse into one
	// expression: the slot is empty (a malformed assignment), or the
	// expression parse rejected its tokens. It is the structured verdict of
	// the slot's own parse, so the checks read the verdict instead of
	// matching diagnostic text; the slot's message still rides in Diags.
	// The failure shapes the line-level group checks own — an unclosed or
	// surplus group in the slot — are among them, and the lint side yields
	// those lines to the group findings.
	ValueFailed bool

	// HeaderFailed reports that a for statement's own header failed the
	// parser's split — no to, no =, or a part that is not a well-formed
	// expression. It is the structured verdict of the header's own parse,
	// distinct from Degraded, which a broken closer also sets through the
	// missing-closer diagnostic: a clean header above a missing or glued
	// next is Degraded but not HeaderFailed. The checks read the verdict
	// instead of matching diagnostic text; the header's message still rides
	// in Diags.
	HeaderFailed bool

	// Unterminated reports that the statement's own line ends inside a
	// string literal, as the lexer's string-token scan decided. Inline
	// statements split out of a header do not set it: the header split is
	// quote-blind, so its fragment can look unterminated on a line whose
	// quotes close.
	Unterminated bool
}

func (stmt *Stmt) addDiag(message string) {
	stmt.Degraded = true
	stmt.Diags = append(stmt.Diags, Diagnostic{stmt.Line, message})
}

// Tree is the parsed syntax tree of a whole script: its top-level
// statements in source order.
type Tree struct {
	Stmts []*Stmt
}

// CutComment cuts the comment off one physical line: the text before the
// first // outside a quoted string literal, trimmed. The quote state is the
// lexer's own: a doubled quote inside a literal is content, so `"a//b"`
// keeps its closing quote and the manual's comment rule — a comment starts
// at // and runs to the end of the line, with no exception for a // inside
// a quoted string ("PCM syntax," p. 1-60) — cuts only where a comment can
// actually start (Linter-only).
func CutComment(raw string) string {
	inString := false
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; {
		case c == '"':
			if inString && i+1 < len(raw) && raw[i+1] == '"' {
				i++ // a doubled quote is content, per the observed escape rule
				continue
			}
			inString = !inString
		case c == '/' && !inString && i+1 < len(raw) && raw[i+1] == '/':
			return strings.TrimSpace(raw[:i])
		}
	}
	return strings.TrimSpace(raw)
}

// Parse is the parse entry point: PCM script source text in, the syntax
// tree plus the parse diagnostics out. Blank and comment-only lines
// produce no statement; everything else produces exactly one.
func Parse(source string) (*Tree, []Diagnostic) {
	tree := &Tree{}
	p := &parser{tree: tree}
	for number, raw := range strings.Split(source, "\n") {
		text := CutComment(raw)
		if text == "" {
			continue
		}
		stmt := &Stmt{Line: number + 1, Text: text}
		tokens, unterminated := lexLine(text)
		if unterminated {
			// The rest of the line is string content; the one diagnostic
			// stands for the whole line.
			stmt.Kind = Expression
			stmt.Unterminated = true
			stmt.addDiag("unterminated string literal")
			p.append(stmt)
			continue
		}
		p.line(stmt, tokens, text)
	}
	p.finish()
	return tree, collectDiags(tree.Stmts)
}

// collectDiags gathers every statement's diagnostics in document order.
func collectDiags(stmts []*Stmt) []Diagnostic {
	var diags []Diagnostic
	for _, stmt := range stmts {
		diags = append(diags, stmt.Diags...)
		diags = append(diags, collectDiags(stmt.Body)...)
		diags = append(diags, collectDiags(stmt.ElseBody)...)
	}
	return diags
}
