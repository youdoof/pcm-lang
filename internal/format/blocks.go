package format

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// keepIndent stands for the level of a line whose indentation stays as
// written.
const keepIndent = -1

// blockCheck is the verdict on how a script's blocks nest.
//
// It fails when a block does not pair, or when CALYPSO would pair it in
// another way than the parse tree does, because it counts every line that
// starts with a block word: nextRun = 1 inside a for is a next line. The
// indentation is then unknown. A name that starts with next, until, case or
// endSelect may be such a line, so no gap in its line is neutral either.
type blockCheck struct {
	// fault names the line that fails the check. It is nil when the check
	// passes.
	fault *Note
	// levels holds the number of blocks each line sits in, or keepIndent.
	levels []int
}

func checkBlocks(script string, lines []line) blockCheck {
	r := blockReader{
		lines:    lines,
		open:     map[syntax.Kind]int{},
		levels:   make([]int, len(lines)),
		inner:    map[int]int{},
		branches: map[int]bool{},
	}
	for i := range r.levels {
		r.levels[i] = keepIndent
	}
	tree, _ := syntax.Parse(script)
	r.read(body{stmts: tree.Stmts})
	if r.fault == nil {
		r.fault = r.unclosed
	}
	if r.fault != nil {
		r.fault.Message += " The whole file keeps its indentation."
		return blockCheck{fault: r.fault}
	}
	r.placeComments()
	return blockCheck{levels: r.levels}
}

// blockReader walks a parse tree, judges its block lines and notes where the
// blocks put each line. Lines are indexed from 0.
type blockReader struct {
	lines    []line
	open     map[syntax.Kind]int // how many blocks of each kind are open
	fault    *Note               // the first line that is wrong where it stands
	unclosed *Note               // the first opener with no closer
	levels   []int
	inner    map[int]int  // the level of a line written straight after a statement
	branches map[int]bool // the case and caseElse lines
}

// body is one statement list of the tree.
type body struct {
	stmts  []*syntax.Stmt
	owner  *syntax.Stmt // the statement that holds it, nil at the top
	isElse bool
	level  int
}

func (r *blockReader) read(b body) {
	var definition *syntax.Stmt // the function definition open in this body
	sawCaseElse := false
	for _, stmt := range b.stmts {
		r.judge(stmt, b, sawCaseElse)
		sawCaseElse = sawCaseElse || stmt.Kind == syntax.CaseElse

		starts, ends := stmt.Value.Calls(syntax.FunctionStart), stmt.Value.Calls(syntax.FunctionEnd)
		if starts && definition == nil {
			definition = stmt
		}
		if ends {
			if definition == nil {
				r.fail(stmt, "This defineFunctionEnd has no defineFunctionStart before it in the same block.")
			}
			definition = nil
		}

		at := b.level
		if definition != nil && definition != stmt {
			at++
		}
		if stmt.Kind == syntax.Else || syntax.IsCloser(stmt.Kind) {
			at = b.level - 1
		}
		_, opens := syntax.CloserKind(stmt.Kind)
		inner := at
		if opens || isBranch(stmt.Kind) || stmt.Kind == syntax.Else || definition == stmt {
			inner++
		}
		i := stmt.Line - 1
		r.levels[i], r.inner[i], r.branches[i] = at, inner, isBranch(stmt.Kind)

		if opens {
			r.open[stmt.Kind]++
		}
		r.read(body{stmt.Body, stmt, false, at + 1})
		r.read(body{stmt.ElseBody, stmt, true, at + 1})
		if opens {
			r.open[stmt.Kind]--
			r.wantCloser(stmt)
		}
	}
	if definition != nil {
		r.leaveOpen(definition, "This defineFunctionStart has no defineFunctionEnd after it in the same block.")
	}
}

func isBranch(kind syntax.Kind) bool { return kind == syntax.Case || kind == syntax.CaseElse }

func (r *blockReader) fail(stmt *syntax.Stmt, format string, args ...any) {
	if r.fault == nil {
		r.fault = &Note{stmt.Line, fmt.Sprintf(format, args...)}
	}
}

func (r *blockReader) leaveOpen(stmt *syntax.Stmt, message string) {
	if r.unclosed == nil || stmt.Line < r.unclosed.Line {
		r.unclosed = &Note{stmt.Line, message}
	}
}

// wantCloser checks that a block's last statement closes it. The parser ends
// a block at any closer, and judge has refused those of another kind.
func (r *blockReader) wantCloser(opener *syntax.Stmt) {
	stmts := opener.Body
	if len(opener.ElseBody) > 0 {
		stmts = opener.ElseBody
	}
	closer, _ := syntax.CloserKind(opener.Kind)
	if len(stmts) == 0 || stmts[len(stmts)-1].Kind != closer {
		r.leaveOpen(opener, fmt.Sprintf("This %s block has no %s line.", syntax.BlockName(opener.Kind), closer))
	}
}

// judge checks one statement against its place in the tree and against what
// CALYPSO counts it as. The blocks around it have passed so far.
func (r *blockReader) judge(stmt *syntax.Stmt, b body, afterCaseElse bool) {
	kind := blockLineKind(stmt)
	counted, whole := r.countedAs(stmt.Line - 1)
	name := syntax.BlockName(kind)
	switch {
	case r.followsBareLineFeed(stmt.Line-1) && (kind != "" || stmt.Value.Calls(syntax.FunctionStart) || stmt.Value.Calls(syntax.FunctionEnd)):
		r.fail(stmt, "This block line follows a line feed with no carriage return before it, so it does not start a line of its own.")
	case kind == "" && counted != "":
		r.fail(stmt, "CALYPSO may count this line as a block line, because it starts with %s.", syntax.BlockName(counted))
	case kind == "":
	case !fits(kind, b, afterCaseElse):
		r.fail(stmt, "This %s line does not fit the blocks around it.", name)
	case kind != counted || !whole:
		r.fail(stmt, "CALYPSO may not read this line as the %s it looks like, because of what comes before or after the word.", name)
	case stmt.Miscased != "":
		r.fail(stmt, "This if is not in lower case, so no endif closes it.")
	}
}

// blockLineKind returns the statement's kind when it opens, closes or
// branches a block, and "" for any other statement.
func blockLineKind(stmt *syntax.Stmt) syntax.Kind {
	_, opens := syntax.CloserKind(stmt.Kind)
	if opens || syntax.IsCloser(stmt.Kind) || isBranch(stmt.Kind) || stmt.Kind == syntax.Else {
		return stmt.Kind
	}
	return ""
}

// fits reports whether a block line of the kind belongs in the body. An
// opener fits everywhere.
func fits(kind syntax.Kind, b body, afterCaseElse bool) bool {
	if _, opens := syntax.CloserKind(kind); opens {
		return true
	}
	if b.owner == nil {
		return false
	}
	switch {
	case kind == syntax.Else:
		return b.owner.Kind == syntax.If && !b.isElse
	case isBranch(kind):
		return b.owner.Kind == syntax.SelectCase && !afterCaseElse
	}
	closer, _ := syntax.CloserKind(b.owner.Kind)
	return kind == closer
}

// countedAs returns the kind of block line CALYPSO counts a line as, by the
// letters it starts with. No space is needed after most of the words. A
// block looks only for its own words, in the lines it holds. whole is false
// for a line an open if or for counts as a nested opener that opens nothing,
// because no space follows the word.
func (r *blockReader) countedAs(i int) (kind syntax.Kind, whole bool) {
	code, _, _ := strings.Cut(r.lines[i].text, "//")
	code = strings.Trim(code, gapBytes)
	folded := strings.ToLower(code)
	starts := func(word string) bool { return strings.HasPrefix(folded, word) }
	inIf, inFor := r.open[syntax.If] > 0, r.open[syntax.For] > 0
	inRepeat, inSelect := r.open[syntax.Repeat] > 0, r.open[syntax.SelectCase] > 0
	switch {
	case starts("repeat"):
		return syntax.Repeat, true
	case starts("selectcase"):
		return syntax.SelectCase, true
	case starts("if "):
		return syntax.If, true
	case starts("for "):
		return syntax.For, true
	case inIf && strings.HasPrefix(code, "if"):
		return syntax.If, false
	case inFor && starts("for"):
		return syntax.For, false
	case inIf && strings.HasPrefix(code, "endif"):
		return syntax.EndIf, true
	case inIf && (code == "else" || strings.HasPrefix(code, "else ")):
		return syntax.Else, true
	case inFor && starts("next"):
		return syntax.Next, true
	case inRepeat && starts("until"):
		return syntax.Until, true
	case inSelect && starts("endselect"):
		return syntax.EndSelect, true
	case inSelect && starts("caseelse"):
		return syntax.CaseElse, true
	case inSelect && starts("case"):
		return syntax.Case, true
	}
	return "", false
}

// followsBareLineFeed reports whether line i comes after a line feed that
// ends no line, so that CALYPSO reads the two as one.
func (r *blockReader) followsBareLineFeed(i int) bool {
	return i > 0 && r.lines[i-1].end == "\n"
}

// placeComments gives each comment-only line the level of the body it sits
// in. Comments directly above a case or caseElse line up with it instead.
func (r *blockReader) placeComments() {
	level := 0
	for i, l := range r.lines {
		if inner, ok := r.inner[i]; ok {
			level = inner
		} else if isComment(l.text) {
			r.levels[i] = level
		}
	}
	for i := len(r.lines) - 2; i >= 0; i-- {
		if isComment(r.lines[i].text) && r.branches[i+1] {
			r.levels[i], r.branches[i] = r.levels[i+1], true
		}
	}
}

func isComment(text string) bool {
	return strings.HasPrefix(strings.TrimLeft(text, gapBytes), "//")
}
