package lint

import (
	"fmt"
	"slices"
	"strings"

	"pcm-lang/internal/syntax"
)

// The expression-shape and extra-warning checks, evaluated over the parsed
// expression tree. A statement the parser carried as structure — an
// assignment's target index and value, a command line's expression, or a
// condition slot (an if or until condition, a selectCase test) — is judged
// from the tree: the grouping predicates walk the Expr nodes instead of
// counting parenthesis levels over a token stream, and so is a sound for
// header's set of field trees, and a case line's match-part trees. A for
// header the verdict faulted, a case line with a part that does not parse,
// a condition slot the parser rejected, and every command line the parser
// degraded keep the masked-line scan of shape.go, which is what reproduces
// today's findings for those lines. Both paths meet in walkExprLines below.
// A goto line takes neither: its destination is label text, never
// evaluated.

const andOrGroupingMessage = "and and or share one group in this condition, so which way it groups is ambiguous. Add inner parentheses to make the grouping explicit."

const powerGroupingMessage = "Chained ** shares one group on this line; the linter reads 2**3**2 as (2**3)**2. Add parentheses to make the grouping explicit."

const caseTwinMessage = "%s defines a separate parameter from %s; PCM names are case-sensitive."

// surplusCloserMessage states the surplus-closer defect (quirk 30) and the
// fix. The manual describes no surplus-closer rule, so the message makes no
// runtime claim; the defect is the shape itself, judged against the
// linter's grouping model (docs/grammar.md, quirk 30).
const surplusCloserMessage = "A closing parenthesis or bracket on this line closes nothing. Remove it or add the opening it matches."

// comparisonAdditiveMessage states the defect and the fix. Which grouping
// the runtime applies to a comparison sharing a group with unparenthesized
// addition or subtraction is not stated by the manual; the message reports
// the linter's grouping model (docs/grammar.md, "Precedence and grouping")
// and the guide carries the runtime prose, Observed for some shapes.
const comparisonAdditiveMessage = "The comparison and the unparenthesized + or - on this line share one group, so the grouping is ambiguous. Add parentheses around the operands."

// truthGroupingMessage states the defect (quirk 76): an operator that takes a
// comparison's or a logical operator's truth value, with no parentheses
// around it. Operators in one group read left to right, so the outer operator
// tests or adds that truth value. The message names both operators and the
// fix; the guide carries the runtime prose.
const truthGroupingMessage = "The %s on this line takes the unparenthesized %s on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own."

// caseRangeBoundMessage, caseBoundSignMessage and caseIsTailMessage state
// quirk 77's three shapes: a range's upper bound with an unparenthesized
// flat-tier operator, a range's upper bound that starts with a minus, and an
// is tail whose rebuilt comparison takes a truth value on its left. The case
// compares the test with the start of the bound and applies the rest to that
// result; the guide carries the runtime prose.
const caseRangeBoundMessage = "The upper bound of this case range is not parenthesized, so the case compares the test with the start of the bound and then applies the rest to that result. Put the bound in parentheses, as in case 1 to (n - 1)."

const caseBoundSignMessage = "The minus that starts this case range's upper bound follows the comparison the case builds, so it has no operand before it. Put the bound in parentheses, as in case -10 to (-5)."

const caseIsTailMessage = "The is comparison in this case has an unparenthesized operator after its bound, so the case compares the test with the start of the bound and then applies the rest to that result. Put the bound in parentheses, as in case is > (n - 1)."

// stmtExprUnits returns the expressions of one statement the parser carried
// as tree nodes, in the order the line scan read them: a condition slot's
// tree, a sound for header's start, end and step trees, or an indexed
// assignment's target index first, then the value. A
// condition slot's tree is whole even when the block it opens or closes is
// broken, so the statement's Degraded mark does not drop it. A degraded
// command line's expressions are incomplete, and the statement kinds whose
// slots are still text carry no expressions at all — both take the scan
// path (nil here). A non-degraded Value belongs to a command line, so what
// remains after the guards is either an assignment or an expression.
func stmtExprUnits(stmt *syntax.Stmt) []*syntax.Expr {
	if stmt.CondExpr != nil {
		return []*syntax.Expr{stmt.CondExpr}
	}
	if stmt.Kind == syntax.For {
		// A sound header's field trees are whole even when its loop's
		// closer is broken, like a condition slot's.
		return forHeaderUnits(stmt)
	}
	if stmt.Kind == syntax.Case {
		return casePartUnits(stmt)
	}
	if stmt.Degraded || stmt.Value == nil {
		return nil
	}
	if stmt.Kind == syntax.Assignment {
		var units []*syntax.Expr
		if stmt.TargetIndexExpr != nil {
			units = append(units, stmt.TargetIndexExpr)
		}
		for _, index := range stmt.TargetMoreIndexExprs {
			if index != nil {
				units = append(units, index)
			}
		}
		return append(units, stmt.Value)
	}
	return []*syntax.Expr{stmt.Value}
}

// walkExprLines visits one input per physical line, in document order: the
// statement's tree-carried expression units when the parser carried them,
// and the masked line view either way (units nil means the scan path). The
// parser makes one statement per physical line. A line whose quoting does
// not close is visited by no check, as everywhere in the shipped machinery,
// and neither is a block-word line carrying a dropped tail: quirk 49 reports
// the tail as dropped, and the tail is never judged as an expression. A for
// header quirk 5 flags is not visited either: its fields are not the ones
// written. A jump label runs nothing, so its line is visited by no check.
func walkExprLines(tree *syntax.Tree, visit func(stmt *syntax.Stmt, line sourceLine, units []*syntax.Expr)) {
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		line, ok := statementLine(stmt)
		if !ok || isGotoLine(stmt) || stmt.Kind == syntax.Label || hasDroppedTail(stmt) || forHeaderShifted(stmt) {
			// A shifted for header is quirk 5's alone.
			return
		}
		visit(stmt, line, stmtExprUnits(stmt))
	})
}

// expressionShapeFindings reports the line-level expression checks: unbalanced
// parentheses and comparisons mixed with unparenthesized addition or
// subtraction. Lines whose quoting is unreliable stay silent. The
// parenthesis check reports one finding per line and only for the direction
// with evidence: a line that ends with unclosed `(` groups. A `)` that
// closes nothing is ignored by the evaluator, so it stays silent; such a
// line closes nothing cleanly either, so the grouping checks skip it like
// any other unbalanced line. On the tree path no parenthesis check is
// needed: a parsed expression's groups close, and a line whose expression
// failed to parse takes the scan path.
func expressionShapeFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, line sourceLine, units []*syntax.Expr) {
		if units == nil {
			scan := scanShape(line.maskedCode)
			if !scan.balanced {
				if scan.unclosed > 0 || scan.unclosedIndex > 0 {
					findings = append(findings, Finding{
						Line:    line.number,
						Kind:    Error,
						Message: unbalancedParenthesesMessage,
						Check:   CheckUnbalancedGroup,
					})
				}
				return
			}
			// A line the first-= split reads otherwise than it is spelled
			// has no comparison to group: quirk 42 names its defect. A line
			// holding merged operator characters has none either: the scan
			// splits a pair such as -- that the lexer reads as one token,
			// and quirk 44 names that pair.
			if _, merged := mergedOperatorFinding(stmt); merged {
				return
			}
			if stmt.Split == syntax.SplitPlain && mixesComparisonAndAdditive(scan.tokens) {
				findings = append(findings, Finding{
					Line:    line.number,
					Kind:    Warning,
					Message: comparisonAdditiveMessage,
					Check:   CheckArithmeticInComparison,
				})
			}
			return
		}
		// Case parts are not checked by the truth-grouping error yet
		// (docs/lint.md, quirk 76): the other statements are.
		if stmt.Kind != syntax.Case {
			if outer, inner, found := truthGroupingFirst(units); found {
				findings = append(findings, Finding{
					Line:    line.number,
					Kind:    Error,
					Message: fmt.Sprintf(truthGroupingMessage, outer, inner),
					Check:   CheckOperatorAfterComparison,
				})
				return
			}
		}
		// A case line whose bound or is tail the case's rebuilt comparison
		// misgroups is quirk 77's alone: quirk 31's warning gives way to it.
		if stmt.Kind == syntax.Case {
			if message, found := caseBoundMessage(stmt); found {
				findings = append(findings, Finding{
					Line:    line.number,
					Kind:    Error,
					Message: message,
					Check:   CheckCaseBoundOperator,
				})
				return
			}
		}
		if exprMixesComparisonAndAdditive(units) {
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Warning,
				Message: comparisonAdditiveMessage,
				Check:   CheckArithmeticInComparison,
			})
		}
	})
	return findings
}

// extraExpressionFindings reports the extra-warning line-level expression
// checks. Like the default expression checks, lines whose quoting is
// unreliable stay silent. A line whose parentheses do not close cleanly in
// either direction splits by direction: a line that ends with unclosed
// groups carries the unbalanced-parentheses error instead of an unreliable
// grouping warning, and a line with a closing parenthesis or bracket that
// closes nothing is quirk 30's extra warning — the Grammar document
// upgrades the guide's recorded silence to this opt-in warning at the flip.
func extraExpressionFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkExprLines(tree, func(_ *syntax.Stmt, line sourceLine, units []*syntax.Expr) {
		var andOr, power bool
		if units == nil {
			scan := scanShape(line.maskedCode)
			if !scan.balanced {
				// The warning names a closer with nothing open, so a line
				// with either kind of unclosed group keeps the unbalanced
				// error alone: the paren and bracket forms obey the same
				// documented skip (docs/lint.md, "Surplus closer").
				if scan.unclosed == 0 && scan.unclosedIndex == 0 {
					findings = append(findings, Finding{line.number, Warning, surplusCloserMessage, CheckSurplusCloser}) // quirk 30
				}
				return
			}
			andOr = mixesLogicalOperators(scan.tokens)
			power = chainsPower(scan.tokens)
		} else {
			andOr = exprMixesLogicalOperators(units)
			for _, unit := range units {
				power = power || exprChainsPower(unit)
			}
		}
		if andOr {
			findings = append(findings, Finding{line.number, Warning, andOrGroupingMessage, CheckMixedAndOr})
		}
		if power {
			findings = append(findings, Finding{line.number, Warning, powerGroupingMessage, CheckChainedPower})
		}
	})
	return findings
}

// caseTwinFindings reports a name that differs only in case from an earlier
// one: PCM names are case-sensitive, so the two spellings define separate
// parameters. The names counted are the advisory's exact-case name notion —
// operand names and assignment targets, not call names or jump labels —
// reporting each new spelling once, at the later occurrence's line, against
// the first spelling of that name. Boolean literals stay out like the
// advisory's read exemptions. The message is deliberately neutral:
// case-distinct twins are legal, so it neither says error nor demands a fix.
func caseTwinFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	spellings := make(map[string][]string) // folded name -> distinct spellings in order
	add := func(line int, text string) {
		folded := strings.ToLower(text)
		switch folded {
		case "true", "false", "pi":
			return
		}
		if isPCMKeyword(text) {
			return
		}
		seen := spellings[folded]
		if len(seen) > 0 && seen[0] != text && !slices.Contains(seen, text) {
			findings = append(findings, Finding{
				Line:    line,
				Kind:    Warning,
				Message: fmt.Sprintf(caseTwinMessage, text, seen[0]),
				Check:   CheckCaseTwinName,
			})
		}
		if !slices.Contains(seen, text) {
			spellings[folded] = append(seen, text)
		}
	}
	walkExprLines(tree, func(stmt *syntax.Stmt, line sourceLine, units []*syntax.Expr) {
		if units == nil {
			scanCaseTwinNames(line, func(text string) { add(line.number, text) })
			return
		}
		// The line's names in token order: the assignment target or the
		// for index first, then the index and value expressions or the
		// header fields.
		if stmt.Kind == syntax.Assignment {
			add(line.number, stmt.Target)
		}
		if stmt.Kind == syntax.For {
			add(line.number, stmt.Index)
		}
		for _, unit := range units {
			collectExprNames(unit, func(text string) { add(line.number, text) })
		}
	})
	return findings
}

// scanCaseTwinNames walks one masked line's tokens with the shipped
// positional rules: the token right after a leading goto is a jump label,
// and a name directly before `(` is a call name, which the advisory does
// not count as a read. Kept for the lines whose expressions the parser does
// not carry as tree nodes: a for header the verdict faulted, a case line
// with a part that does not parse, a condition slot the parser rejected,
// and a degraded command line. A goto line is never walked: its
// destination is label text.
func scanCaseTwinNames(line sourceLine, add func(text string)) {
	scan := scanShape(line.maskedCode)
	for i, token := range scan.tokens {
		if token.kind != shapeName {
			continue
		}
		if i+1 < len(scan.tokens) && scan.tokens[i+1].kind == shapeOpen {
			continue // a call name, which the advisory does not count as a read
		}
		add(token.text)
	}
}

// collectExprNames reports the operand names an expression reads, in the
// order the line scan saw them. A name standing directly at a call's opening
// parenthesis is the call's name, which the scan did not count as a read; in
// the tree that is the callee the call applies to — the name or attribute
// its X side ends in (tail). The scan never saw a `.` (it is not an
// expression token), so an attribute's receiver and its name read like two
// adjacent operands and both count unless the attribute is called.
func collectExprNames(e *syntax.Expr, add func(string)) {
	walkExpr(e, false, func(e *syntax.Expr, tail bool) {
		switch e.Kind {
		case syntax.NameExpr:
			if !tail {
				add(e.Text)
			}
		case syntax.AttrExpr:
			if !tail {
				add(e.Text)
			}
		}
	})
}

// exprMixesComparisonAndAdditive reports whether a comparison operator and a
// binary + or - share one parenthesis group between commas anywhere in the
// units. That is the shape the documented one-level left-to-right grouping
// leaves ambiguous; comma-separated call arguments are separate expressions
// and never mix.
func exprMixesComparisonAndAdditive(units []*syntax.Expr) bool {
	return exprMixesKinds(units, isComparisonExpr, isAdditiveExpr)
}

// exprMixesLogicalOperators reports whether and and or share one parenthesis
// group between commas anywhere in the units. The documented precedence
// gives the two operators the same weight, so that shape groups left to
// right; inner parentheses or a comma boundary make the grouping explicit
// and stay quiet.
func exprMixesLogicalOperators(units []*syntax.Expr) bool {
	return exprMixesKinds(units, isAndExpr, isOrExpr)
}

// exprMixesKinds evaluates the two-kind mixing shape over the units. Within
// a unit the contexts — the expression itself, a group's inner expression, a
// call argument — are judged separately, as the scan's per-level flags were;
// across units the level flags combine, because the line scan carried them
// through the whole line and the tree splits an assignment's index from its
// value that the scan read as one level.
func exprMixesKinds(units []*syntax.Expr, isA, isB func(*syntax.Expr) bool) bool {
	sawA, sawB := false, false
	for _, unit := range units {
		scan := &exprLevelScan{isA: isA, isB: isB}
		scan.walk(unit)
		if scan.mixed {
			return true
		}
		sawA, sawB = sawA || scan.a, sawB || scan.b
	}
	return sawA && sawB
}

// truthGroupingFirst returns the operator and the operand it takes, for the
// first node in the units' written order that takes an unparenthesized
// comparison or and/or truth value on its left. Only a comparison or a binary
// + or - takes such a value wrongly: `a > 0 and b` groups as written, and an
// and or or after a comparison is the logical chain quirk 32 reads.
func truthGroupingFirst(units []*syntax.Expr) (string, string, bool) {
	for _, unit := range units {
		outer, inner, found := "", "", false
		walkExpr(unit, false, func(e *syntax.Expr, _ bool) {
			if !found && e.Kind == syntax.BinaryExpr && takesTruthValue(e) && isTruthValued(e.X) {
				outer, inner, found = e.Text, e.X.Text, true
			}
		})
		if found {
			return outer, inner, true
		}
	}
	return "", "", false
}

// takesTruthValue reports a binary operator that misreads a truth value on
// its left: a comparison, or a + or -. The sign of an exponent spelling
// such as 1e-5 is quirk 85's: the author wrote no operator there.
func takesTruthValue(e *syntax.Expr) bool {
	return isComparisonOperator(e.Text) || (e.Text == "+" || e.Text == "-") && e.Exponent == ""
}

// isTruthValued reports an unparenthesized comparison or logical binary node.
// A group is its own node, so a parenthesized operand never matches.
func isTruthValued(e *syntax.Expr) bool {
	return e != nil && e.Kind == syntax.BinaryExpr && (isComparisonOperator(e.Text) || isAndExpr(e) || isOrExpr(e))
}

// isComparisonExpr, isAdditiveExpr, isAndExpr, and isOrExpr classify the
// binary operator nodes the mixing predicates look for. Unary signs are
// their own nodes and never match.
func isComparisonExpr(e *syntax.Expr) bool {
	return e.Kind == syntax.BinaryExpr && isComparisonOperator(e.Text)
}

// The sign of an exponent spelling such as 1e-5 is no addition the author
// wrote: quirk 85 names it.
func isAdditiveExpr(e *syntax.Expr) bool {
	return e.Kind == syntax.BinaryExpr && (e.Text == "+" || e.Text == "-") && e.Exponent == ""
}

func isAndExpr(e *syntax.Expr) bool {
	return e.Kind == syntax.BinaryExpr && strings.EqualFold(e.Text, "and")
}

func isOrExpr(e *syntax.Expr) bool {
	return e.Kind == syntax.BinaryExpr && strings.EqualFold(e.Text, "or")
}

// exprLevelScan walks one expression unit tracking whether the operator
// kinds it looks for co-occur. mixed reports a context — the unit itself, a
// group's inner expression, or a call argument — that saw both kinds. a and
// b are the unit's own level flags: the kinds seen at the level the unit's
// root context spans. The descent follows the edges the line scan read at
// one parenthesis level — binary and unary operands, indexed access (the
// scan's brackets never opened a level), attribute receivers, and a call's
// callee chain — and stops at the edges that opened a level or reset the
// flags in the scan: a group's inner expression and a call's argument list
// are contexts of their own.
type exprLevelScan struct {
	isA, isB func(*syntax.Expr) bool
	a, b     bool
	mixed    bool
}

func (s *exprLevelScan) context(e *syntax.Expr) {
	inner := &exprLevelScan{isA: s.isA, isB: s.isB}
	inner.walk(e)
	if inner.mixed {
		s.mixed = true
	}
}

func (s *exprLevelScan) walk(e *syntax.Expr) {
	if s.mixed {
		return
	}
	switch e.Kind {
	case syntax.GroupExpr:
		s.context(e.X)
	case syntax.CallExpr:
		s.walk(e.X)
		for _, arg := range e.Args {
			s.context(arg)
		}
	case syntax.BinaryExpr:
		if s.isA(e) {
			s.a = true
		} else if s.isB(e) {
			s.b = true
		}
		s.walk(e.X)
		s.walk(e.Y)
	case syntax.UnaryExpr:
		s.walk(e.X)
	case syntax.IndexExpr:
		s.walk(e.X)
		s.walk(e.Y)
	case syntax.AttrExpr:
		s.walk(e.X)
	}
	if s.a && s.b {
		s.mixed = true
	}
}

// exprChainsPower reports whether two ** operators are separated only by
// operands — the chain the documented left-associative grouping evaluates
// as (2**3)**2. The parser builds that chain as a left spine, so the shape
// is a ** node whose left operand is another ** node, within one context:
// a group's inner expression or a call argument is judged on its own, and a
// binary operator between the powers puts them in separate branches.
func exprChainsPower(e *syntax.Expr) bool {
	switch e.Kind {
	case syntax.GroupExpr:
		return exprChainsPower(e.X)
	case syntax.CallExpr:
		if exprChainsPower(e.X) {
			return true
		}
		for _, arg := range e.Args {
			if exprChainsPower(arg) {
				return true
			}
		}
		return false
	case syntax.BinaryExpr:
		if e.Text == "**" && e.X.Kind == syntax.BinaryExpr && e.X.Text == "**" {
			return true
		}
		return exprChainsPower(e.X) || exprChainsPower(e.Y)
	case syntax.UnaryExpr:
		return exprChainsPower(e.X)
	case syntax.IndexExpr:
		return exprChainsPower(e.X) || exprChainsPower(e.Y)
	case syntax.AttrExpr:
		return exprChainsPower(e.X)
	}
	return false
}

// casePartUnits returns a case line's part trees in written order, or nil
// when any part does not parse: such a line keeps the masked line scan,
// as a rejected condition slot does. A part's quoted text cut by a comma
// the reference splits on is quirk 51's; the linter's split is the one
// read here.
func casePartUnits(stmt *syntax.Stmt) []*syntax.Expr {
	var units []*syntax.Expr
	for _, part := range stmt.Parts {
		if !part.Parsed() {
			return nil
		}
		units = append(units, part.Exprs()...)
	}
	return units
}

// caseBoundMessage returns quirk 77's message for the first part of a case
// line whose bound the case's rebuilt comparison misgroups, in written order.
// A range's upper bound is inserted after the comparison, so a leading minus
// there follows an operator, and an unparenthesized flat-tier operator in it
// groups with the comparison from left to right. A lower bound is inserted
// before the test, so it reads in written order and stays silent; an exact
// value is parenthesized and stays silent too. An is tail misgroups when its
// comparison takes a truth value on its left, which the rebuilt tree shows
// as a truth-grouping shape, and the test placeholder never does. The caller
// passes only lines whose every part parsed.
func caseBoundMessage(stmt *syntax.Stmt) (string, bool) {
	for _, part := range stmt.Parts {
		switch part.Kind {
		case syntax.CaseRange:
			if part.Hi.Kind == syntax.UnaryExpr && part.Hi.Text == "-" {
				return caseBoundSignMessage, true
			}
			if flatTierOutside(part.Hi) {
				return caseRangeBoundMessage, true
			}
		case syntax.CaseIs:
			if _, _, found := truthGroupingFirst([]*syntax.Expr{part.Value}); found {
				return caseIsTailMessage, true
			}
		}
	}
	return "", false
}

// flatTierOutside reports whether an unparenthesized flat-tier operator, a
// comparison, +, -, and, or, sits in the expression outside every group. The
// parser reads those operators left to right with the comparison they are
// inserted beside, so the flat tier inside a case bound misgroups; a power or
// product does not. A group, call, or index holds its own operators, so the
// descent stops at any node that is not a binary operator.
func flatTierOutside(e *syntax.Expr) bool {
	if e.Kind != syntax.BinaryExpr {
		return false
	}
	if isComparisonOperator(e.Text) || e.Text == "+" || e.Text == "-" || isAndExpr(e) || isOrExpr(e) {
		return true
	}
	return flatTierOutside(e.X) || flatTierOutside(e.Y)
}
