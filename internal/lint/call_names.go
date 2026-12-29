package lint

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"pcm-lang/internal/syntax"
)

// The call-name checks (docs/grammar.md, quirks 52 and 53). The manual says
// a call uses each function's documented spelling, and that PCM names are
// case-sensitive ("PCM syntax," p. 1-60). A call's name is looked up in the
// builtin catalog by its exact spelling; a name the catalog does not hold is
// not a function name. The messages state the shape and the fix and make no
// runtime claim.

const unknownCallMessage = "%s is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented."

// scriptFunctionMessage: the manual calls a script-defined function with
// executeFunctionNamed ("PCM functions: Measurement-specific and measurement
// plan-specific functions," pp. 1-85–1-87).
const scriptFunctionMessage = "%s is a function this script defines with defineFunctionStart, not a PCM function name. Call it with executeFunctionNamed(%s)."

const miscasedCallMessage = "%s is not a PCM function name, and PCM names are case-sensitive. Write the function as %s."

// callNameMessage returns the finding message for a call to the name, or
// false when the catalog holds the name as written.
func callNameMessage(name string, defined map[string]string) (string, Check, bool) {
	if _, ok := lookupBuiltin(name); ok {
		return "", "", false
	}
	if literal, ok := defined[name]; ok {
		return fmt.Sprintf(scriptFunctionMessage, name, literal), CheckUnknownFunction, true
	}
	if message, ok := nearMissMessage(name); ok {
		return message, CheckUnknownFunction, true
	}
	if b, ok := lookupBuiltinCaseVariant(name); ok {
		return fmt.Sprintf(miscasedCallMessage, name, b.name), CheckMiscasedFunction, true
	}
	return fmt.Sprintf(unknownCallMessage, name), CheckUnknownFunction, true
}

const (
	manualSpellingMessage = "%s is the manual's spelling, not a PCM function name. Write the function as %s."
	preprocessorMessage   = "%s is a DMIS preprocessor name, not a PCM function name."
	operatorWordMessage   = "%s is a logical operator, not a PCM function name. Write it between two operands, as in a %s b."
	outsideTablesMessage  = "%s is listed outside the PCM function tables, so it is not a PCM function name."
	callCatalogFix        = " Call a function from the documented catalog, spelled exactly as documented."
	writeFunctionAsFix    = " Write the function as %s."
)

// nearMissMessage explains a name that is not in the catalog but is easily taken
// for a function. The logical operators are words the parser reads in any
// case, so they match in any case; every other near miss matches exactly.
func nearMissMessage(name string) (string, bool) {
	lower := strings.ToLower(name)
	if miss, ok := lookupNearMiss(lower); ok && miss.kind == nearMissOperatorWord {
		return fmt.Sprintf(operatorWordMessage, name, lower), true
	}
	miss, ok := lookupNearMiss(name)
	if !ok {
		return "", false
	}
	fix := callCatalogFix
	if miss.suggestion != "" {
		fix = fmt.Sprintf(writeFunctionAsFix, miss.suggestion)
	}
	switch miss.kind {
	case nearMissManualSpelling:
		return fmt.Sprintf(manualSpellingMessage, name, miss.suggestion), true
	case nearMissPreprocessorOnly:
		return fmt.Sprintf(preprocessorMessage, name) + fix, true
	default:
		return fmt.Sprintf(outsideTablesMessage, name) + fix, true
	}
}

// callNameFindings reports every call on a line whose name the catalog does
// not hold, in the order the calls are written.
func callNameFindings(tree *syntax.Tree) []Finding {
	defined := scriptFunctionNames(tree)
	var findings []Finding
	walkExprLines(tree, func(stmt *syntax.Stmt, line sourceLine, units []*syntax.Expr) {
		for _, name := range stmtCalledNames(stmt, line, units) {
			if message, check, ok := callNameMessage(name, defined); ok {
				findings = append(findings, Finding{stmt.Line, Error, message, check})
			}
		}
	})
	return findings
}

// stmtCalledNames returns the names a statement calls, in written order. A
// command line, condition slot or sound for header the parser carried as
// trees is read from the trees. A condition slot the parser rejected, and
// the fields of a for header the verdict faulted, are still scanned as
// text. A case line is read from its match-part trees when every part
// parses. A degraded command line and a case line with a part that does
// not parse are not read, and a goto line is never walked.
func stmtCalledNames(stmt *syntax.Stmt, line sourceLine, units []*syntax.Expr) []string {
	switch stmt.Kind {
	case syntax.If, syntax.Until, syntax.SelectCase:
		if units == nil {
			return slotCalledNames(stmt.Condition)
		}
	case syntax.For:
		if units == nil {
			return slotCalledNames(stmt.Start, stmt.End, stmt.Step)
		}
	default:
		if startsWithLoopCloser(line) {
			return nil
		}
	}
	var names []string
	for _, unit := range units {
		names = append(names, calledNames(unit)...)
	}
	return names
}

var slotName = regexp.MustCompile(`[\pL_][\pL\pN_]*`)

// slotCalledNames scans header slot text for names written as calls: a
// name that follows no name character, digit, or period, with only blanks
// between it and an opening parenthesis. The logical words and, or, and
// not before a group are operators, never calls. Quoted text is masked
// first, so a call spelled inside a string is not read.
func slotCalledNames(texts ...string) []string {
	var names []string
	for _, text := range texts {
		masked, ok := maskStrings(text)
		if !ok {
			return nil
		}
		for _, loc := range slotName.FindAllStringIndex(masked, -1) {
			name := masked[loc[0]:loc[1]]
			if loc[0] > 0 {
				prev, _ := utf8.DecodeLastRuneInString(masked[:loc[0]])
				if prev == '.' || unicode.IsDigit(prev) {
					continue
				}
			}
			if !strings.HasPrefix(strings.TrimLeft(masked[loc[1]:], " \t"), "(") {
				continue
			}
			switch strings.ToLower(name) {
			case "and", "or", "not":
				continue
			}
			names = append(names, name)
		}
	}
	return names
}

// scriptFunctionNames maps each name the script defines with a quoted
// literal, defineFunctionStart("SUM"), to that literal as written. A name
// computed at run time defines nothing the linter can see.
func scriptFunctionNames(tree *syntax.Tree) map[string]string {
	defined := map[string]string{}
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		for _, unit := range stmtExprUnits(stmt) {
			walkExpr(unit, false, func(e *syntax.Expr, _ bool) {
				if e.Kind != syntax.CallExpr || e.X.Kind != syntax.NameExpr || e.X.Text != syntax.FunctionStart ||
					len(e.Args) == 0 || e.Args[0].Kind != syntax.StringExpr {
					return
				}
				literal := e.Args[0].Text
				name := strings.ReplaceAll(literal[1:len(literal)-1], `""`, `"`)
				defined[name] = literal
			})
		}
	})
	return defined
}

// calledNames returns the names of the calls in an expression whose callee
// is a plain name, in written order: a call before the calls in its
// arguments.
func calledNames(e *syntax.Expr) []string {
	var names []string
	var walk func(e *syntax.Expr)
	walk = func(e *syntax.Expr) {
		if e == nil {
			return
		}
		if e.Kind == syntax.CallExpr && e.X.Kind == syntax.NameExpr {
			names = append(names, e.X.Text)
		} else {
			walk(e.X)
		}
		walk(e.Y)
		for _, arg := range e.Args {
			walk(arg)
		}
	}
	walk(e)
	return names
}

// startsWithLoopCloser reports a line the loop scans read as a closer: one
// that starts with next or until in any case, no space needed. Its text is
// a closer's tail, so it holds no call (docs/lint.md, "Missing block
// terminator").
func startsWithLoopCloser(line sourceLine) bool {
	_, ok := loopCloserPrefix(line.maskedCode)
	return ok
}
