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

// Parse is the parse entry point: PCM script source text in, the syntax
// tree plus the parse diagnostics out. Blank and comment-only lines
// produce no statement; everything else produces exactly one.
func Parse(source string) (*Tree, []Diagnostic) {
	tree := &Tree{}
	p := &parser{tree: tree}
	for number, raw := range strings.Split(source, "\n") {
		text, _, _ := strings.Cut(raw, "//")
		text = strings.TrimSpace(text)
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
