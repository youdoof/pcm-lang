package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// The index-shape checks (docs/grammar.md, quirks 82 and 83). An indexed
// access is a name followed by one bracket pair. Two shapes go past that:
//
//   - A second bracket pair on one name, as in m[1][2], is no two-level
//     element: the reference splits the name at every bracket and builds a
//     key of the garbled parts (quirk 82).
//   - A bracket pair written after a call, as in max(1, 2)[1], is no index
//     into the call's result: the reference folds it into the call's last
//     argument (quirk 83).
//
// The linter's parser still builds both as index nodes, only so the
// findings can name them.

const indexAfterCallMessage = "The bracket pair after the call to %s is not an index into the call's result: only a name takes an index. Assign the result to a name first, then index that name."

const secondBracketPairMessage = "The name %s has a second bracket pair, so it is not a two-level element: a name takes one index in square brackets. Write the element with one index."

// indexShapeFindings reports quirks 82 and 83 once per statement each. An
// assignment target is written first, so a target with a second bracket
// pair is the line's quirk 82 finding.
func indexShapeFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, _ sourceLine, units []*syntax.Expr) {
		name, found := stmt.Target, len(stmt.TargetMoreIndexExprs) > 0
		if !found {
			name, found = secondBracketPairFirst(units)
		}
		if found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(secondBracketPairMessage, name), CheckSecondIndex})
		}
		if callee, found := indexAfterCallFirst(units); found {
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(indexAfterCallMessage, callee), CheckIndexAfterCall})
		}
	})
	return findings
}

// secondBracketPairFirst returns the name of the first index node, in
// written order, whose base is itself an index on a name.
func secondBracketPairFirst(units []*syntax.Expr) (string, bool) {
	for _, unit := range units {
		name := ""
		walkExprInOrder(unit, func(e *syntax.Expr) {
			if name == "" && e.Kind == syntax.IndexExpr && e.X.Kind == syntax.IndexExpr {
				if root := indexRoot(e); root.Kind == syntax.NameExpr {
					name = root.Text
				}
			}
		})
		if name != "" {
			return name, true
		}
	}
	return "", false
}

// indexAfterCallFirst returns the callee, as written, of the first index
// node in written order whose base is a call.
func indexAfterCallFirst(units []*syntax.Expr) (string, bool) {
	for _, unit := range units {
		callee := ""
		walkExprInOrder(unit, func(e *syntax.Expr) {
			if callee == "" && e.Kind == syntax.IndexExpr && e.X.Kind == syntax.CallExpr {
				callee = e.X.X.String()
			}
		})
		if callee != "" {
			return callee, true
		}
	}
	return "", false
}

// indexRoot returns the base under a chain of index nodes.
func indexRoot(e *syntax.Expr) *syntax.Expr {
	for e.Kind == syntax.IndexExpr {
		e = e.X
	}
	return e
}
