package main_test

import "testing"

func TestLintUnterminatedStringLiterals(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quotes", `label = "Trial plate
message("a//b")
assignment = "A//B"
good = "a""b"
commented = "closed" // tail
"not code"
`)
	checkRun(t, dir, []string{"quotes"},
		"quotes:1: error: This string literal has no closing quote.\n"+
			"quotes:2: error: This string literal has no closing quote.\n"+
			"quotes:3: error: This string literal has no closing quote.\n", "", 1)
}
