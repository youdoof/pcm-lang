package main_test

import "testing"

func TestLintStringLiteralIndices(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "indices", `offsets["4"] = 8
x = offsets["4"]
x = offsets[ "4" ]
empty = offsets[""]
offsets[4] = 8
x = offsets[i]
fractional = offsets[4.9]
x = offsets["a" + name]
counts[writeSlot + 1] = counts[readSlot]
literal = "offsets[4]"
nested = outer[inner["c"]]
`)
	checkRun(t, dir, []string{"indices"},
		"indices:1: error: The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes. [string-index]\n"+
			"indices:2: error: The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes. [string-index]\n"+
			"indices:3: error: The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes. [string-index]\n"+
			"indices:4: error: The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes. [string-index]\n"+
			"indices:7: warning: The index is the fractional number 4.9; use an integer literal or a parameter with an integer value for the index. [fractional-index]\n"+
			"indices:11: error: The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes. [string-index]\n", "", 1)
}

func TestLintUnterminatedStringLiterals(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "quotes", `label = "Trial plate
message("a//b")
assignment = "A//B"
good = "a""b"
commented = "closed" // tail
"not code"
`)
	// The comment starts at the first // even inside a quoted string, so
	// lines 2 and 3 lose their closing quote and draw the comment-in-string
	// error; a // after the closing quote is an ordinary comment.
	checkRun(t, dir, []string{"quotes"},
		"quotes:1: error: This string literal has no closing quote. [unterminated-string]\n"+
			"quotes:2: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]\n"+
			"quotes:3: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]\n", "", 1)
}
