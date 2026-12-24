package main

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strings"

	"pcm-lang/tools/highlight"
)

// The parts of a TextMate grammar that ours uses.
type grammar struct {
	Comment   string `json:"information_for_contributors"`
	Name      string `json:"name"`
	ScopeName string `json:"scopeName"`
	Patterns  []rule `json:"patterns"`
}

type rule struct {
	Comment  string             `json:"comment"`
	Name     string             `json:"name,omitempty"`
	Match    string             `json:"match"`
	Captures map[string]capture `json:"captures,omitempty"`
}

type capture struct {
	Name string `json:"name"`
}

// scopes holds the TextMate scopes of each token class. Plain text has none.
// The extension's sample check maps them back to the classes, and the docs
// site's themes select them, so two classes never share one.
var scopes = map[highlight.Class]string{
	highlight.Comment:          "comment.line.double-slash.pcm",
	highlight.String:           "string.quoted.double.pcm",
	highlight.Number:           "constant.numeric.pcm",
	highlight.LoopKeyword:      "keyword.control.loop.pcm",
	highlight.ConditionKeyword: "keyword.control.conditional.pcm",
	highlight.WordOperator:     "keyword.operator.wordlike.pcm",
	highlight.Operator:         "keyword.operator.pcm",
	highlight.BuiltInValue:     "constant.language.pcm",
	highlight.BuiltInFunction:  "support.function.pcm",
	// Two scopes: a theme that styles deprecated names marks these, and any
	// other falls back to its function colour.
	highlight.InternalFunction: "support.function.internal.pcm invalid.deprecated.pcm",
	highlight.Attribute:        "variable.other.property.pcm",
	highlight.Parameter:        "variable.other.readwrite.pcm",
	highlight.JumpLabel:        "entity.name.label.pcm",
}

// The characters of a name, as the linter's lexer reads them: every character
// outside ASCII belongs to one.
const (
	nameStart = `[A-Za-z_\x{80}-\x{10FFFF}]`
	nameChar  = `[0-9A-Za-z_\x{80}-\x{10FFFF}]`
	name      = nameStart + nameChar + `*`
	nameEnd   = `(?!` + nameChar + `)`
)

// renderGrammar returns the TextMate grammar of the VS Code extension. At one
// position the first rule that matches wins, and every name and number is
// matched whole, so no rule starts in the middle of one.
func renderGrammar(p pages) ([]byte, error) {
	words := map[highlight.Class][]string{}
	for text, class := range highlight.WordClasses(p.keywords) {
		words[class] = append(words[class], text)
	}
	for _, function := range p.functions {
		if class, ok := highlight.FunctionClass(function); ok {
			words[class] = append(words[class], function.Name)
		}
	}
	for _, attribute := range p.attributes {
		words[highlight.Attribute] = append(words[highlight.Attribute], attribute.Name)
	}
	// Words that keep their class where a jump label could stand.
	reserved := slices.Concat(words[highlight.LoopKeyword], words[highlight.ConditionKeyword],
		words[highlight.WordOperator], words[highlight.BuiltInValue])
	label := `(?!` + anyOf(reserved) + nameEnd + `)(` + name + `)`

	listed := func(comment string, class highlight.Class, before, after string) rule {
		return rule{Comment: comment, Name: scopes[class], Match: before + anyOf(words[class]) + after}
	}
	g := grammar{
		Comment:   generatedNote,
		Name:      "PCM",
		ScopeName: "source.pcm",
		Patterns: []rule{
			{Comment: "Comment, even inside quotes", Name: scopes[highlight.Comment], Match: `//.*$`},
			{Comment: "String, up to a comment or the line end when unclosed", Name: scopes[highlight.String], Match: `"(?:[^"/]|""|/(?!/))*"?`},
			listed("Attribute", highlight.Attribute, `(?<=\.)`, nameEnd),
			{Comment: "Any other name after a dot: plain", Match: `(?<=\.)` + name},
			{Comment: "Number", Name: scopes[highlight.Number], Match: `[0-9]+(?:\.[0-9]*)?(?![.0-9A-Za-z_\x{80}-\x{10FFFF}])`},
			{Comment: "Name that starts with a digit: plain", Match: `[0-9][.0-9A-Za-z_\x{80}-\x{10FFFF}]*`},
			{Comment: "Jump label on its own line", Match: `^[ \t]*` + label + `(?=:[ \t]*(?://|$))`,
				Captures: map[string]capture{"1": {scopes[highlight.JumpLabel]}}},
			{Comment: "goto and its jump label", Match: `(goto)[ \t]+` + label,
				Captures: map[string]capture{"1": {scopes[highlight.ConditionKeyword]}, "2": {scopes[highlight.JumpLabel]}}},
			listed("Loop keyword", highlight.LoopKeyword, "", nameEnd),
			listed("Condition keyword", highlight.ConditionKeyword, "", nameEnd),
			listed("Word operator", highlight.WordOperator, "", nameEnd),
			listed("Built-in value", highlight.BuiltInValue, "", nameEnd),
			listed("Built-in function, only directly before a parenthesis", highlight.BuiltInFunction, "", `(?=\()`),
			listed("Internal function, only directly before a parenthesis", highlight.InternalFunction, "", `(?=\()`),
			{Comment: "Parameter: every other name", Name: scopes[highlight.Parameter], Match: name},
			listed("Operator", highlight.Operator, "", ""),
		},
	}
	return encodeJSON(g)
}

// anyOf returns a pattern for one of the words, a longer one before any it
// starts with.
func anyOf(words []string) string {
	unique := map[string]bool{}
	for _, word := range words {
		unique[regexp.QuoteMeta(word)] = true
	}
	sorted := slices.SortedFunc(maps.Keys(unique), func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
	})
	return `(?:` + strings.Join(sorted, "|") + `)`
}
