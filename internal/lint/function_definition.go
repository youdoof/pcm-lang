package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

const functionDefinitionUnclosedMessage = "Missing defineFunctionEnd for this function definition; close it with defineFunctionEnd(value) on a line after the function body."

const functionEndInsideMessage = "The defineFunctionEnd at line %d is inside %s, so it never closes the function definition opened here, and the lines after it are collected into the function instead of running. Write defineFunctionEnd(value) on the definition's own level instead."

// defStep is one statement list on the way down to a statement: the block
// statement whose body holds it, and whether that body is an if's else
// branch.
type defStep struct {
	block  *syntax.Stmt
	inElse bool
}

// describe names the statement list a step stands for, the way the
// nested-end error speaks of it.
func (step defStep) describe() string {
	if step.inElse {
		return fmt.Sprintf("the else branch of the if at line %d", step.block.Line)
	}
	return fmt.Sprintf("the %s at line %d", syntax.BlockName(step.block.Kind), step.block.Line)
}

// functionDefinitionScan pairs function-definition openers with their ends
// in program order (Linter-only). A command line whose value calls
// defineFunctionStart, matched exact-case, opens a definition when none is
// open; while one is open, every later opener is part of its body. The
// first later command line whose value calls defineFunctionEnd closes it,
// but only from the opener's own statement list or one that encloses it:
// an end inside a block the definition's body holds is not its end.
type functionDefinitionScan struct {
	opener   *syntax.Stmt
	openPath []defStep
	nested   *syntax.Stmt // the first end seen inside a body block
	holder   defStep      // the outermost body block holding that end
	findings []Finding
}

func functionDefinitionFindings(tree *syntax.Tree) []Finding {
	var scan functionDefinitionScan
	scan.walk(tree.Stmts, nil)
	scan.report()
	return scan.findings
}

func (scan *functionDefinitionScan) walk(stmts []*syntax.Stmt, path []defStep) {
	for _, stmt := range stmts {
		scan.visit(stmt, path)
		scan.walk(stmt.Body, append(path[:len(path):len(path)], defStep{stmt, false}))
		scan.walk(stmt.ElseBody, append(path[:len(path):len(path)], defStep{stmt, true}))
	}
}

func (scan *functionDefinitionScan) visit(stmt *syntax.Stmt, path []defStep) {
	if stmt.Kind != syntax.Assignment && stmt.Kind != syntax.Expression {
		return
	}
	if scan.opener == nil && callsNamed(stmt.Value, "defineFunctionStart") {
		scan.opener, scan.openPath = stmt, path
	}
	if scan.opener == nil || !callsNamed(stmt.Value, "defineFunctionEnd") {
		return
	}
	if fork, enclosed := forkFrom(scan.openPath, path); !enclosed {
		if scan.nested == nil {
			scan.nested, scan.holder = stmt, path[fork]
		}
		return
	}
	scan.opener, scan.nested = nil, nil
}

// report records the open definition at the end of the script: an end
// held inside a body block names that block, and no end at all is the
// missing-end error. A paired definition reports nothing.
func (scan *functionDefinitionScan) report() {
	switch {
	case scan.opener == nil:
	case scan.nested != nil:
		scan.findings = append(scan.findings, Finding{scan.opener.Line, Error,
			fmt.Sprintf(functionEndInsideMessage, scan.nested.Line, scan.holder.describe()), CheckFunctionEndInBlock})
	default:
		scan.findings = append(scan.findings, Finding{scan.opener.Line, Error, functionDefinitionUnclosedMessage, CheckUnclosedFunction})
	}
}

// forkFrom reports whether path is the opener's statement list or one that
// encloses it, and otherwise the index of the first step where path leaves
// the opener's path.
func forkFrom(openPath, path []defStep) (int, bool) {
	for i, step := range path {
		if i >= len(openPath) || openPath[i] != step {
			return i, false
		}
	}
	return 0, true
}

// callsNamed reports whether the expression calls the named function
// anywhere, the callee matched exact-case.
func callsNamed(e *syntax.Expr, name string) bool {
	found := false
	walkExpr(e, false, func(node *syntax.Expr, _ bool) {
		if node.Kind == syntax.CallExpr && node.X.Kind == syntax.NameExpr && node.X.Text == name {
			found = true
		}
	})
	return found
}
