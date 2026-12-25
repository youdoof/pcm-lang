package main

import (
	"bytes"
	"fmt"

	"pcm-lang/tools/highlight"
)

// pygmentsTuples names the tuple of each token class that has a word list, in
// the order of the file. The lexer in lexers/pygments/ imports them.
var pygmentsTuples = []struct {
	name  string
	class highlight.Class
}{
	{"LOOP_KEYWORDS", highlight.LoopKeyword},
	{"CONDITION_KEYWORDS", highlight.ConditionKeyword},
	{"WORD_OPERATORS", highlight.WordOperator},
	{"OPERATORS", highlight.Operator},
	{"BUILT_IN_VALUES", highlight.BuiltInValue},
	{"BUILT_IN_FUNCTIONS", highlight.BuiltInFunction},
	{"INTERNAL_FUNCTIONS", highlight.InternalFunction},
	{"ATTRIBUTES", highlight.Attribute},
}

// renderPygmentsWords returns the word table of the Pygments lexer.
func renderPygmentsWords(p pages) ([]byte, error) {
	words := wordsByClass(p)
	var b bytes.Buffer
	b.WriteString("# " + generatedNote + "\n")
	b.WriteString("\"\"\"The words of each token class of the PCM highlighting model.\"\"\"\n")
	for _, tuple := range pygmentsTuples {
		fmt.Fprintf(&b, "\n%s = (\n", tuple.name)
		for _, word := range words[tuple.class] {
			// The pages hold plain names and symbols, which Go and Python
			// quote alike.
			fmt.Fprintf(&b, "    %q,\n", word)
		}
		b.WriteString(")\n")
	}
	return b.Bytes(), nil
}
