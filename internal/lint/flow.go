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
// whether that closer is the block's own kind.
type flowBlock struct {
	stmt     *syntax.Stmt // the block's opener
	open     int          // the opener's line
	close    int          // the closer's line, 0 when the block never closes
	elseLine int          // an if's else line, 0 when there is none
	closer   *syntax.Stmt // the statement that closed the block, nil when unclosed
	paired   bool         // the closer is the block's own closer kind
}

// flowLabel is one label, at any depth. A pending jump sees only the labels
// of the lists that are running, so which labels a jump can reach depends on
// where the jump runs (flowGoto). The label's name and line are the
// statement's own.
type flowLabel struct {
	stmt *syntax.Stmt
}

// flowGoto is one goto statement with the lines of the labels its pending
// destination may land on. The runtime skips the rest of the running list
// and of each enclosing list until a label with the destination's exact text,
// without entering a block it skips, so the first such label later in the
// goto's own list or in an enclosing list catches it. A loop body whose pass
// ends with the destination pending may run again with its statements
// skipped, so a matching label earlier in that body may catch it on a later
// pass; such labels come first, because the destination escapes the loop only
// when no pass is left. A destination still pending at the end of the script
// restarts it, and the first matching top-level label catches it, the
// backward jump. targets is empty when no label can catch the destination, a
// dangling jump whose marker never clears; the destination is empty for a
// degraded goto line, which sets no marker.
type flowGoto struct {
	stmt    *syntax.Stmt
	targets []int
}

// flow is the computed pass. blocks holds every block in document order,
// nested ones included; byOpen indexes it by opener line. skipped holds the
// statements, at any depth, that never run: the jump model leaves no path to
// them. Labels and block structure (else, case and closer lines) are never
// listed.
type flow struct {
	blocks  []*flowBlock
	byOpen  map[int]*flowBlock
	labels  []flowLabel
	gotos   []flowGoto
	skipped map[int]bool
	// labelAt indexes the labels by line, for the walk.
	labelAt map[int]*syntax.Stmt
}

// place locates a statement: the list it sits in, its index there, and the
// statement whose body the list is (nil at the top level).
type place struct {
	list  []*syntax.Stmt
	index int
	owner *syntax.Stmt
}

// newFlow runs the pass over a parsed tree.
func newFlow(tree *syntax.Tree) *flow {
	f := &flow{byOpen: map[int]*flowBlock{}, labelAt: map[int]*syntax.Stmt{}}
	f.collect(tree.Stmts, nil, nil)
	f.walk(tree.Stmts)
	return f
}

// collect walks the tree in document order, recording the blocks with
// their pairing, the labels, and the gotos with the labels each may land on.
// path holds the places of the statement's enclosing statements.
func (f *flow) collect(stmts []*syntax.Stmt, owner *syntax.Stmt, path []place) {
	for i, stmt := range stmts {
		here := append(path[:len(path):len(path)], place{list: stmts, index: i, owner: owner})
		switch stmt.Kind {
		case syntax.If, syntax.For, syntax.Repeat, syntax.SelectCase:
			f.addBlock(stmt)
		case syntax.Label:
			f.labels = append(f.labels, flowLabel{stmt: stmt})
			f.labelAt[stmt.Line] = stmt
		case syntax.Goto:
			f.gotos = append(f.gotos, flowGoto{stmt: stmt, targets: jumpTargets(stmt.Label, here)})
		}
		f.collect(stmt.Body, stmt, here)
		f.collect(stmt.ElseBody, stmt, here)
	}
}

// jumpTargets resolves a destination from the goto's place outward, as
// flowGoto describes. A case branch that ends hands control to the statement
// after its selection, never to the other branches, so the selection's own
// list is not searched.
func jumpTargets(destination string, path []place) []int {
	if destination == "" {
		return nil
	}
	var targets []int
	for depth := len(path) - 1; depth >= 0; depth-- {
		p := path[depth]
		if p.owner != nil && p.owner.Kind == syntax.SelectCase {
			continue
		}
		if label := firstLabel(p.list[p.index+1:], destination); label != nil {
			return append(targets, label.Line)
		}
		if p.owner != nil && (p.owner.Kind == syntax.For || p.owner.Kind == syntax.Repeat) {
			if label := firstLabel(p.list[:p.index], destination); label != nil {
				targets = append(targets, label.Line)
			}
		}
	}
	if label := firstLabel(path[0].list, destination); label != nil {
		targets = append(targets, label.Line)
	}
	return targets
}

// firstLabel returns the first label in the list, not inside a nested block,
// whose text is exactly the destination.
func firstLabel(stmts []*syntax.Stmt, destination string) *syntax.Stmt {
	for _, stmt := range stmts {
		if stmt.Kind == syntax.Label && stmt.Label == destination {
			return stmt
		}
	}
	return nil
}

// flowWalk is the reachability walk over the jump model.
type flowWalk struct {
	f        *flow
	targets  map[*syntax.Stmt][]int // each goto's landing labels
	landed   map[int]bool           // label lines some running goto lands on
	executed map[*syntax.Stmt]bool
}

// walk marks the statements no path reaches. A goto that runs ends the path
// through its list, and the labels it may land on start one; a label later in
// the document than the goto that lands on it is found in the same pass, an
// earlier one (a backward jump, a later loop pass) in the next, so the walk
// repeats until nothing new runs. Conditions are not evaluated: every branch
// may run, an if or a selection may run none of its branches, and a for body
// may run zero times, so only a repeat body that ends every path in a jump
// stops the path past its until.
func (f *flow) walk(stmts []*syntax.Stmt) {
	w := &flowWalk{f: f, targets: map[*syntax.Stmt][]int{}, landed: map[int]bool{}, executed: map[*syntax.Stmt]bool{}}
	for _, g := range f.gotos {
		w.targets[g.stmt] = g.targets
	}
	for {
		before := len(w.landed) + len(w.executed)
		w.run(stmts, true)
		if len(w.landed)+len(w.executed) == before {
			break
		}
	}
	f.skipped = map[int]bool{}
	w.markSkipped(stmts)
}

// run walks one list and reports whether a path reaches its end.
func (w *flowWalk) run(stmts []*syntax.Stmt, live bool) bool {
	for _, stmt := range stmts {
		switch stmt.Kind {
		case syntax.Label:
			if w.landed[stmt.Line] {
				live = true
			}
			continue
		case syntax.Case, syntax.CaseElse:
			// A selection's branches each start their own path when the
			// selection runs; the list holding them runs only then.
			w.run(stmt.Body, true)
			continue
		}
		if !live {
			continue
		}
		w.executed[stmt] = true
		switch stmt.Kind {
		case syntax.Goto:
			if stmt.Label != "" {
				for _, line := range w.targets[stmt] {
					w.landed[line] = true
				}
				live = false
			}
		case syntax.If:
			w.run(stmt.Body, true)
			w.run(stmt.ElseBody, true)
		case syntax.For, syntax.SelectCase:
			w.run(stmt.Body, true)
		case syntax.Repeat:
			live = w.run(stmt.Body, true)
		}
	}
	return live
}

// markSkipped records every statement the walk never ran, labels and block
// structure aside.
func (w *flowWalk) markSkipped(stmts []*syntax.Stmt) {
	for _, stmt := range stmts {
		if !flowStructure(stmt.Kind) && !w.executed[stmt] {
			w.f.skipped[stmt.Line] = true
		}
		w.markSkipped(stmt.Body)
		w.markSkipped(stmt.ElseBody)
	}
}

// flowStructure reports the kinds that carry no statement of their own:
// labels, else separators, case lines and closers.
func flowStructure(kind syntax.Kind) bool {
	switch kind {
	case syntax.Label, syntax.Else, syntax.Case, syntax.CaseElse:
		return true
	}
	return syntax.IsCloser(kind)
}

// addBlock computes one block's pairing from its own subtree: the closer is
// the last statement of the block's final branch segment, because the
// parser appends a closer to the block it pops — including a closer of the
// wrong kind. A segment that does not end in a closer means the block never
// closed. A next the parser appended with no for open (quirk 10) closes
// nothing, so it is never the closer even when it ends the body.
func (f *flow) addBlock(stmt *syntax.Stmt) {
	blk := &flowBlock{stmt: stmt, open: stmt.Line}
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
	if n := len(tail); n > 0 && syntax.IsCloser(tail[n-1].Kind) && !tail[n-1].ClosesNothing {
		blk.closer = tail[n-1]
		blk.close = tail[n-1].Line
		closer, _ := syntax.CloserKind(stmt.Kind)
		blk.paired = tail[n-1].Kind == closer
	}
	f.record(blk)
}

func (f *flow) record(blk *flowBlock) {
	f.blocks = append(f.blocks, blk)
	f.byOpen[blk.open] = blk
}
