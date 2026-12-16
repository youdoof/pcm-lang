package main_test

import (
	"fmt"
	"testing"
)

func TestLintExternalParametersForNextState(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "loop", `message(start)
for bin = 1 to 3
    total = bin
    message(total)
next bin
message(total)
`)
	checkRun(t, dir, []string{"loop"}, "", "", 0)
	checkRun(t, dir, []string{"--external-params", "loop"},
		advisory("loop", 1, "start")+advisory("loop", 6, "total"), "", 0)
}

func TestLintExternalParametersForHeaderReads(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "header", `for i = i to 10
next i
message(i)
`)
	checkRun(t, dir, []string{"--external-params", "header"},
		advisory("header", 1, "i"), "", 0)
}

func TestLintExternalParametersNestedLoops(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "nested", `outer = 1
for row = 1 to 2
    inner = row
    for bin = 1 to 3
        deep = bin
        message(deep, inner, row, bin)
    next bin
    message(bin, inner, deep)
    onlyBody = 1
next row
message(row, bin, deep, inner, onlyBody)
`)
	checkRun(t, dir, []string{"--external-params", "nested"},
		advisory("nested", 8, "deep")+
			advisory("nested", 11, "bin")+advisory("nested", 11, "deep")+
			advisory("nested", 11, "inner")+advisory("nested", 11, "onlyBody"), "", 0)
}

func TestLintExternalParametersMismatchedNext(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "mismatch", `for bin = 1 to 3
    message(other)
next other
message(other)
message(bin)
`)
	defaultFinding := "mismatch:3: error: Expected index bin after next to match this for block. [next-index-mismatch]\n"
	checkRun(t, dir, []string{"mismatch"}, defaultFinding, "", 1)
	checkRun(t, dir, []string{"--external-params", "mismatch"},
		defaultFinding+advisory("mismatch", 5, "bin"), "", 1)
}

func TestLintExternalParametersIndexCaseSensitive(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "casing", `for INDEX = 1 to 3
    message(value)
next INDEX
message(INDEX)
message(index)
`)
	checkRun(t, dir, []string{"--external-params", "casing"},
		advisory("casing", 2, "value")+advisory("casing", 5, "index"), "", 0)
}

func TestLintExternalParametersRepeatUntil(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "repeat", `message(first)
repeat
    carried = input
    message(carried)
until ready
message(carried)
`)
	checkRun(t, dir, []string{"--external-params", "repeat"},
		advisory("repeat", 1, "first")+advisory("repeat", 3, "input")+
			advisory("repeat", 5, "ready"), "", 0)
}

func TestLintExternalParametersNeverRunsLoop(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "never-runs", `message(before)
for tool = lowLimit to 8
    message(inLoop)
next tool
message(after, tool)
`)
	neverRuns := func(path string, line int, gap string) string {
		return fmt.Sprintf("%s: note: External-parameter analysis did not check the body of the loop at line %d; the linter's header split %s.\n", path, line, gap)
	}
	split := func(path string, line int) string {
		return fmt.Sprintf("%s:%d: warning: This for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written. Rename the name or text that holds the keyword's spelling. [for-header-split]\n", path, line)
	}
	checkRun(t, dir, []string{"--external-params", "never-runs"},
		advisory("never-runs", 1, "before")+split("never-runs", 2)+
			advisory("never-runs", 5, "after")+advisory("never-runs", 5, "tool")+
			neverRuns("never-runs", 2, "leaves its start value empty"), "", 0)

	writeScript(t, dir, "quoted", `for bin = "total" to 8
    message(inLoop)
next bin
`)
	checkRun(t, dir, []string{"--external-params", "quoted"},
		split("quoted", 1)+neverRuns("quoted", 1, "cuts its start value inside quoted text"), "", 0)

	writeScript(t, dir, "step-index", `for stepCount = 1 to 3
    message(inLoop)
next stepCount
`)
	checkRun(t, dir, []string{"--external-params", "step-index"},
		split("step-index", 1)+neverRuns("step-index", 1, "finds step before to, so the header has no end value"), "", 0)

	writeScript(t, dir, "live", `for bin = 2 to 8
    message(inLoop)
next bin
`)
	checkRun(t, dir, []string{"--external-params", "live"},
		advisory("live", 2, "inLoop"), "", 0)

	// A header the strict parse rejects draws the header verdict, and the
	// advisory degrades it as an unsupported statement: one per-stop note
	// at the header, and the body walked with the loop semantics.
	verdict := func(path string, line int, message string) string {
		return fmt.Sprintf("%s:%d: error: %s"+" Write the header as for index = start to end, with an optional step increment. [malformed-for-header]\n", path, line, message)
	}
	writeScript(t, dir, "trailing-junk", `for bin = low to 8 junk
    message(inLoop)
next bin
`)
	checkRun(t, dir, []string{"--external-params", "trailing-junk"},
		verdict("trailing-junk", 1, "The end value of this for header, 8 junk, is not one expression.")+
			advisory("trailing-junk", 2, "inLoop")+stopNote("trailing-junk", 1), "", 1)

	writeScript(t, dir, "double-step", `for bin = low to 8 step 2 step 1
    message(inLoop)
next bin
`)
	checkRun(t, dir, []string{"--external-params", "double-step"},
		verdict("double-step", 1, "The step value of this for header, 2 step 1, is not one expression.")+
			advisory("double-step", 2, "inLoop")+stopNote("double-step", 1), "", 1)

	// A blank start field also leaves the header without a usable parse:
	// the verdict names it, and the advisory degrades the header as an
	// unsupported statement.
	writeScript(t, dir, "blank-start", `for bin = to 3 to 5
    message(inLoop)
next bin
`)
	checkRun(t, dir, []string{"--external-params", "blank-start"},
		verdict("blank-start", 1, "This for header has no start value.")+
			advisory("blank-start", 2, "inLoop")+stopNote("blank-start", 1), "", 1)

	// A for header with no usable structure at all is not recognized by the
	// block scan, so it degrades as an unsupported statement instead.
	writeScript(t, dir, "no-structure", `for bin = to 3
next bin
`)
	checkRun(t, dir, []string{"--external-params", "no-structure"},
		verdict("no-structure", 1, "This for header has no start value.")+stopNote("no-structure", 1), "", 1)
}
