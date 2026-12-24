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
// (Linter-only).
var closingWords = map[string]Kind{
	"else":      If,
	"endif":     If,
	"next":      For,
	"until":     Repeat,
	"case":      SelectCase,
	"caseelse":  SelectCase,
	"endselect": SelectCase,
}

// ClosingWordBlock returns the block kind a closing or branch word belongs
// to, and whether the word is one of them: else and endif in exact lower
// case, the other words case-folded (see ReadsAsKeyword).
func ClosingWordBlock(word string) (Kind, bool) {
	kind, ok := closingWords[strings.ToLower(word)]
	if !ok || !ReadsAsKeyword(word) {
		return "", false
	}
	return kind, true
}

// statementWords holds the words that begin a statement wherever they stand,
// and the unsupported elseif, in lower case.
var statementWords = map[string]bool{
	"if": true, "for": true, "repeat": true, "goto": true, "selectcase": true, "elseif": true,
}

// StartsStatement reports whether a line that starts with the word and a
// blank can be a statement of its own kind, or the unsupported elseif, and not
// a command line. The words of closingWords count only in their own block.
func StartsStatement(word string) bool {
	if statementWords[strings.ToLower(word)] {
		return true
	}
	_, closing := ClosingWordBlock(word)
	return closing
}

// The casing view every reader of a block word shares (SRC-CLS-26,
// SRC-CLS-27). The if family — if (counted for nesting and pairing), then,
// else and endif — is read only in exact lower case; for, next, repeat,
// until, selectCase, case, caseElse and endSelect fold case. An if opener
// is the one exception on the classification side: a line is an if
// statement whatever the casing of its if, but only a lower-case if pairs
// with an endif.
var ifFamily = map[string]bool{"if": true, "then": true, "else": true, "endif": true}

// ReadsAsKeyword reports whether a written word reads as the block word it
// spells: an if-family word only in exact lower case, any other word in
// any case.
func ReadsAsKeyword(word string) bool {
	return !ifFamily[strings.ToLower(word)] || ifFamily[word]
}

// MiscasedIfWord reports a word that spells an if-family word in another
// case — `IF`, `Then`, `ELSE`, `EndIf` — and returns the lower-case word it
// fails to be.
func MiscasedIfWord(word string) (keyword string, ok bool) {
	lower := strings.ToLower(word)
	if ifFamily[lower] && word != lower {
		return lower, true
	}
	return "", false
}

// MiscasedThen returns the first whole word of an if condition, outside
// quoted text, that spells then in another case: the then cut matches only
// the exact word, so the condition swallows it and runs on to the end of
// the line.
func MiscasedThen(condition string) (string, bool) {
	tokens, _ := lexLine(condition)
	for _, token := range tokens {
		if keyword, ok := MiscasedIfWord(token.text); ok && token.kind == tkName && keyword == "then" {
			return token.text, true
		}
	}
	return "", false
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

	Condition   string     // if and until conditions, and the selectCase test
	Target      string     // assignment target base name
	TargetIndex string     // assignment bracket index text, empty when not indexed
	Index       string     // for-loop index: the header's start field before its first =
	Start       string     // for header start field after its first =, as the split cuts it
	End         string     // for header end field, as the split cuts it
	Step        string     // for header step field, as the split cuts it; empty when absent
	Matches     []string   // case match list parts
	Parts       []CasePart // case match list parts, split and parsed; see CasePart
	Label       string     // label name (colon dropped) or goto destination
	HasStep     bool

	Value           *Expr // parsed expression: a command line's expression or an assignment's value
	TargetIndexExpr *Expr // parsed target index of an indexed assignment, nil when not indexed

	// TargetMoreIndexExprs holds the parsed index of each bracket pair the
	// target writes after its first, as in m[1][2] = 5: no second dimension
	// (quirk 82). An entry is nil when its text is not one expression.
	TargetMoreIndexExprs []*Expr

	// StartExpr, EndExpr and StepExpr are the for header's fields, parsed
	// from the split's text (Start, End, Step). Each is nil when its field
	// is not one well-formed expression; StepExpr is nil too when the header
	// has no step.
	StartExpr, EndExpr, StepExpr *Expr

	// CondExpr is the parsed condition slot: an if condition, an until
	// condition, or a selectCase test. It is nil when the slot's text is not
	// one well-formed expression, and for an if header whose first-then cut
	// leaves anything but that then behind it: such a header's slot is not
	// the condition that was written, and its text stays in Condition.
	CondExpr *Expr

	// CondFailed reports that a condition slot holds text that is not one
	// expression: the slot is not empty, it is the condition that was
	// written (an if header's cut leaves nothing after its then), and the
	// expression parse rejected it, even with $, : or a comma allowed inside
	// a name (see readsWithWideNames). It is the slot's structured verdict, as
	// ValueFailed is the value slot's; an empty slot carries its own
	// missing-condition diagnostic instead.
	CondFailed bool

	// ClosesNothing reports a next line read with no for open (quirk 10):
	// the parser appends it to the open body without popping a block, so
	// it is no block's closer even when it ends that body.
	ClosesNothing bool

	// Miscased holds the written spelling of an if-family word that leads
	// the line in another case (see MiscasedIfWord): an if opener that
	// never pairs, or an else or endif line read as a command line. It is
	// empty otherwise, and for a closing word assigned with a lone =.
	Miscased string

	// Tokens holds every token of the line in written order, cut the way the
	// statement was: x=-12 has an = and a sign, and 1then is a number and a
	// then. It is nil when a part of the line has no tree, when a gap around
	// the tokens holds anything but spaces and tabs, and for a case line with
	// no open selectCase, whose parts are not parsed.
	Tokens []Token

	// FullyParsed reports that the parser read the whole line as it is
	// written: Tokens is set, and a for header was split at the keywords it
	// writes (see ForSplitShifted). It is no opposite of Degraded, which
	// a block problem sets on a good line and some slots without a tree do
	// not set.
	FullyParsed bool

	tokens []token // the tokens read so far, with offsets into Text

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
	// expression parse rejected its tokens, even with $, : or a comma allowed
	// inside a name. A slot only such a name keeps from parsing has no tree
	// and leaves the statement Degraded, but is no failure. It is the
	// structured verdict of the slot's own parse, so the checks read the
	// verdict instead of matching diagnostic text; the slot's message still
	// rides in Diags.
	// The failure shapes the line-level group checks own — an unclosed or
	// surplus group in the slot — are among them, and the lint side yields
	// those lines to the group findings.
	ValueFailed bool

	// Split records how the first = character decided a command line,
	// when that = is not the one plain assignment separator the line
	// appears to hold (Linter-only; see SplitKind). SplitText carries the
	// text the finding names: the target text before the first = for a
	// comparison or ordering split, the value text for a chained split,
	// and nothing for a guarded line.
	Split     SplitKind
	SplitText string

	// ForFault is a for statement's header verdict: ForSound, the first
	// fault the split leaves, or ForWideName (see ForFault).
	ForFault ForFault

	// HeaderFailed reports that a for statement's own header did not give a
	// tree for every field: its ForFault is not ForSound. That is a fault in
	// the header, or ForWideName, which is none and draws no finding. It is
	// distinct from Degraded, which a broken closer also sets through the
	// missing-closer diagnostic: a clean header above a missing or glued
	// next is Degraded but not HeaderFailed. The checks read the verdict
	// instead of matching diagnostic text; the header's message still rides
	// in Diags.
	HeaderFailed bool

	// Unterminated reports that the statement's own line ends inside a
	// string literal, as the lexer's string-token scan decided.
	Unterminated bool

	// CommentInString reports an Unterminated line whose comment cut fell
	// inside a string literal the author closed: read with quotes
	// protecting their content, the line's quoting closes, but the cut at
	// the first // leaves the literal open. The line will not mean what it
	// says.
	CommentInString bool
}

// ForFault is the verdict of a for header's split. The header is cut the
// way the reference cuts it: at the first to and the first step anywhere in
// the header, case folded, with no word boundaries and quoted text included;
// the start field is cut again at its first =, the index name before it and
// the start value after it. The verdict names the first fault, in the
// order the documented form for index = start to end [step increment]
// reads.
//
// ForWideName is the one verdict that is neither sound nor a fault: every
// field is one expression, but one holds a name with $, : or a comma, so it
// has no tree. The checks read such a header as they read a faulted one, by
// the masked line scan; only the malformed-header error tells them apart.
type ForFault int

const (
	ForSound       ForFault = iota // every field is one expression
	ForNoTo                        // the header holds no to anywhere
	ForNoIndex                     // the start field has no =, or no valid name before it
	ForStartFailed                 // the start value is empty or not one expression
	ForEndFailed                   // the end value is empty or not one expression
	ForStepFailed                  // a step is written and its value is empty or not one expression
	ForWideName                    // no fault, but a field has no tree: it holds a name such as a$b
)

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
// first // on the line, trimmed. The cut has no exception for a quoted
// string, so `label = "A//B"` keeps `label = "A`. The manual's comment rule
// — a comment starts at // and runs to the end of the line ("PCM syntax,"
// p. 1-60) — states no exception either (Linter-only).
func CutComment(raw string) string {
	if before, _, found := strings.Cut(raw, "//"); found {
		raw = before
	}
	return strings.TrimSpace(raw)
}

// quoteAwareCut is the author's reading of a line: the text before the
// first // outside a quoted string literal, trimmed. A doubled quote inside
// a literal is content, per the lexer's escape rule. It never decides
// where a comment starts; it tells whether CutComment's cut broke a
// literal the author closed.
func quoteAwareCut(raw string) string {
	inString := false
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; {
		case c == '"':
			if inString && i+1 < len(raw) && raw[i+1] == '"' {
				i++
				continue
			}
			inString = !inString
		case c == '/' && !inString && i+1 < len(raw) && raw[i+1] == '/':
			return strings.TrimSpace(raw[:i])
		}
	}
	return strings.TrimSpace(raw)
}

// Lines splits source into physical lines at a CR, a CRLF, or an LF. CALYPSO
// ends a line at a CR (SRC-CLS-03; a CR LF LF file ran as two statements on
// build 7.2.20), so the linter never merges lines CALYPSO keeps apart. An LF
// also ends a line and a CRLF is one line end, so line numbers are the ones
// an editor shows. Like strings.Split, a final line end leaves an empty last
// line.
func Lines(source string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(source); i++ {
		switch source[i] {
		case '\r':
			lines = append(lines, source[start:i])
			if i+1 < len(source) && source[i+1] == '\n' {
				i++
			}
			start = i + 1
		case '\n':
			lines = append(lines, source[start:i])
			start = i + 1
		}
	}
	return append(lines, source[start:])
}

// Parse is the parse entry point: PCM script source text in, the syntax
// tree plus the parse diagnostics out. Blank and comment-only lines
// produce no statement; everything else produces exactly one.
func Parse(source string) (*Tree, []Diagnostic) {
	tree := &Tree{}
	p := &parser{tree: tree}
	for number, raw := range Lines(source) {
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
			if _, authorOpen := lexLine(quoteAwareCut(raw)); !authorOpen {
				stmt.CommentInString = true
			}
			stmt.addDiag("unterminated string literal")
			p.append(stmt)
			continue
		}
		p.line(stmt, tokens, text)
		stmt.placeTokens(raw)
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

// SplitKind names how a command line's first = character split it, for
// the shapes where that split is not the plain assignment the line seems to
// spell. The parser cuts a command line at its first = character, not at
// an operator token, unless a quoted literal or an opening parenthesis
// comes first, in which case the whole line is one expression
// (Linter-only).
type SplitKind int

const (
	// SplitPlain: no = at all, or one plain assignment separator.
	SplitPlain SplitKind = iota
	// SplitComparison: the first = opens ==, so the text before it is the
	// assignment target and the value starts with the second =.
	SplitComparison
	// SplitOrdering: the first = closes >= or <=, so the target text ends
	// with > or <, which no parameter name contains.
	SplitOrdering
	// SplitChained: a plain assignment whose value holds another lone =.
	SplitChained
	// SplitGuarded: a quoted literal or an opening parenthesis comes before
	// a lone =, so the line is one expression and assigns nothing.
	SplitGuarded
)
