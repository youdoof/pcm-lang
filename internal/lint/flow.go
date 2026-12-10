package lint

import "pcm-lang/internal/syntax"

// The shared document-level flow pass. It walks the parsed tree once and
// computes the relations every context-hungry check otherwise re-implements
// over the lines: block pairing, branch attribution, loop extents, and the
// goto pending-marker semantics. Rules consume the pass instead of scanning
// lines; the per-check block scans go away as the rules port.

// flowBlock is one block of the tree with its computed pairing. close is
// the closer's line, 0 when the block never closes; closer is the statement
// that closed the block — for a mis-nested closer, the block kind it
// actually closed with, not the one it was written for. paired reports
// whether that closer is the block's own kind. An inline repeat (the
// one-line form) is its own extent: close equals open and there is no
// closer statement.
type flowBlock struct {
	stmt     *syntax.Stmt // the block's opener
	open     int          // the opener's line
	close    int          // the closer's line, 0 when the block never closes
	elseLine int          // an if's else line, 0 when there is none
	closer   *syntax.Stmt // the statement that closed the block, nil when unclosed
	paired   bool         // the closer is the block's own closer kind
	inline   bool         // a one-line repeat spans its opener line alone
}

// flowLabel is one top-level label. Labels live only at the top level of
// the statement list: a label inside a branch or loop is never seen by a
// pending jump, so it resolves nothing and is not listed here.
type flowLabel struct {
	stmt *syntax.Stmt
	name string
	line int
}

// flowGoto is one goto statement with its resolution against the top-level
// labels. target is the line of the label the jump lands on, 0 when no
// top-level label matches — a dangling jump whose pending marker never
// clears. A forward jump resolves to the first matching label after it; a
// jump with no matching label ahead resolves backward to the first
// occurrence in document order, the pass the runtime restarts from. dest is
// empty for a degraded goto line, which resolves nothing.
type flowGoto struct {
	stmt   *syntax.Stmt
	line   int
	dest   string
	target int
}

// flow is the computed pass. blocks holds every block in document order,
// nested ones included; byOpen indexes it by opener line. skipped holds the
// top-level statements the pending-marker walk never executes.
type flow struct {
	blocks  []*flowBlock
	byOpen  map[int]*flowBlock
	labels  []flowLabel
	gotos   []flowGoto
	skipped map[int]bool
}

// newFlow runs the pass over a parsed tree.
func newFlow(tree *syntax.Tree) *flow {
	f := &flow{byOpen: map[int]*flowBlock{}}
	f.collect(tree.Stmts, true)
	f.resolveGotos()
	f.walkGotos(tree.Stmts)
	return f
}

// collect walks the tree in document order, recording the blocks with
// their pairing, and the labels and gotos. Only the top level of the
// statement list carries labels a pending jump can reach; gotos are
// recorded wherever they appear.
func (f *flow) collect(stmts []*syntax.Stmt, top bool) {
	for _, stmt := range stmts {
		switch stmt.Kind {
		case syntax.If, syntax.For, syntax.Repeat, syntax.SelectCase:
			f.addBlock(stmt)
		case syntax.Label:
			if top {
				f.labels = append(f.labels, flowLabel{stmt: stmt, name: stmt.Label, line: stmt.Line})
			}
		case syntax.Goto:
			f.gotos = append(f.gotos, flowGoto{stmt: stmt, line: stmt.Line, dest: stmt.Label})
		}
		f.collect(stmt.Body, false)
		f.collect(stmt.ElseBody, false)
	}
}

// resolveGotos resolves every recorded goto against the top-level labels.
func (f *flow) resolveGotos() {
	for i := range f.gotos {
		g := &f.gotos[i]
		if g.dest == "" {
			continue
		}
		first := -1
		for _, label := range f.labels {
			if label.name != g.dest {
				continue
			}
			if first < 0 {
				first = label.line
			}
			if label.line > g.line {
				g.target = label.line
				break
			}
		}
		// No label ahead: the jump is backward, and the pass the runtime
		// restarts begins at the destination's first occurrence.
		if g.target == 0 {
			g.target = max(first, 0)
		}
	}
}

// walkGotos models the pending-marker walk over the top-level statements:
// while a destination is pending, only label lines dispatch, so every
// non-label statement between a jump and its label is skipped; nested block
// openers are not entered, so a suppressed opener keeps its whole body from
// running. A destination still pending at the end of a pass restarts
// execution at the destination label's first occurrence, the backward jump;
// a pass that starts at an already-visited label repeats the same
// execution, so the walk stops there — the self-referential jump's
// termination. A destination with no top-level label never clears and the
// walk runs off the end, silently, as the runtime does. A degraded goto
// carries no destination text and sets no marker.
func (f *flow) walkGotos(stmts []*syntax.Stmt) {
	firstLabel := make(map[string]int)
	for i, stmt := range stmts {
		if stmt.Kind == syntax.Label {
			if _, seen := firstLabel[stmt.Label]; !seen {
				firstLabel[stmt.Label] = i
			}
		}
	}
	executed := map[int]bool{}
	seenStart := map[int]bool{}
	for start := 0; ; {
		if seenStart[start] {
			break
		}
		seenStart[start] = true
		pending := ""
		for i := start; i < len(stmts); i++ {
			stmt := stmts[i]
			if stmt.Kind == syntax.Label {
				if pending != "" && stmt.Label == pending {
					pending = ""
				}
				continue
			}
			if pending != "" {
				continue
			}
			executed[stmt.Line] = true
			if stmt.Kind == syntax.Goto && stmt.Label != "" {
				pending = stmt.Label
			}
		}
		if pending == "" {
			break
		}
		index, ok := firstLabel[pending]
		if !ok {
			break
		}
		start = index
	}
	f.skipped = map[int]bool{}
	for _, stmt := range stmts {
		if stmt.Kind != syntax.Label && !executed[stmt.Line] {
			f.skipped[stmt.Line] = true
		}
	}
}

// addBlock computes one block's pairing from its own subtree: the closer is
// the last statement of the block's final branch segment, because the
// parser appends a closer to the block it pops — including a closer of the
// wrong kind. A segment that does not end in a closer means the block never
// closed.
func (f *flow) addBlock(stmt *syntax.Stmt) {
	blk := &flowBlock{stmt: stmt, open: stmt.Line}
	if stmt.Kind == syntax.Repeat && stmt.Condition != "" {
		// The one-line form carries its until condition in the header and
		// its body inline; it opens and closes on its own line.
		blk.inline = true
		blk.close = stmt.Line
		blk.paired = true
		f.record(blk)
		return
	}
	if stmt.Kind == syntax.If {
		for _, child := range stmt.Body {
			if child.Kind == syntax.Else {
				blk.elseLine = child.Line
				break
			}
		}
	}
	tail := stmt.Body
	if blk.elseLine != 0 {
		tail = stmt.ElseBody
	}
	if n := len(tail); n > 0 && isCloserKind(tail[n-1].Kind) {
		blk.closer = tail[n-1]
		blk.close = tail[n-1].Line
		blk.paired = tail[n-1].Kind == closerKindFor(stmt.Kind)
	}
	f.record(blk)
}

func (f *flow) record(blk *flowBlock) {
	f.blocks = append(f.blocks, blk)
	f.byOpen[blk.open] = blk
}

// isCloserKind reports whether the kind terminates a block.
func isCloserKind(kind syntax.Kind) bool {
	switch kind {
	case syntax.EndIf, syntax.Next, syntax.Until, syntax.EndSelect:
		return true
	}
	return false
}

// closerKindFor names the closer kind that pairs with a block kind.
func closerKindFor(open syntax.Kind) syntax.Kind {
	switch open {
	case syntax.If:
		return syntax.EndIf
	case syntax.For:
		return syntax.Next
	case syntax.Repeat:
		return syntax.Until
	case syntax.SelectCase:
		return syntax.EndSelect
	}
	return ""
}
