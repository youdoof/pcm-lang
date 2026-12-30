package main

import (
	"regexp"

	"pcm-lang/internal/vocabulary"
)

// completion is what an editor offers while the user types and shows about it.
// A name the pages list more than once is there once. It is the VS Code
// extension's data as it stands, and Notepad++'s files are made from it. The
// types in editors/vscode/src/vocabulary.ts follow these.
type completion struct {
	Comment   string               `json:"information_for_contributors"`
	Words     []completionWord     `json:"words"` // statement words and word operators
	Values    []completionWord     `json:"values"`
	Functions []completionFunction `json:"functions"`
	// The undocumented functions with a call form. No editor offers them, and VS
	// Code shows their call hints.
	Undocumented []completionFunction  `json:"undocumented"`
	Attributes   []completionAttribute `json:"attributes"`
}

type completionWord struct {
	Name         string   `json:"name"`
	Descriptions []string `json:"descriptions"` // one for each block the word belongs to
}

type completionFunction struct {
	Name        string            `json:"name"`
	Calls       []string          `json:"calls"` // in the notation of the function files
	Description string            `json:"description"`
	Arguments   []completionValue `json:"arguments,omitempty"`
	Repeats     int               `json:"repeats,omitempty"` // how many arguments a last ... repeats together; 0 for one
	Returns     *completionValue  `json:"returns,omitempty"` // left out when it returns nothing or nobody knows
	Warning     string            `json:"warning,omitempty"`
}

// completionValue is an argument of a function, or what it returns, which has no
// name.
type completionValue struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
	Text string `json:"text"`
}

type completionAttribute struct {
	Name string         `json:"name"`
	Uses []attributeUse `json:"uses"`
}

// attributeUse is one meaning of an attribute, and the functions or the kind of
// values that have it.
type attributeUse struct {
	Functions   []string `json:"functions"`        // empty when the manual lacks it
	Values      string   `json:"values,omitempty"` // such as Strings, when the manual lacks it
	Description string   `json:"description"`
}

// offered reports whether completion offers the function: the manual must
// document it.
func offered(f vocabulary.Function) bool {
	return f.Kind == vocabulary.BuiltInFunction && f.OwnFile
}

// renderCompletion returns the completion data of the VS Code extension.
func renderCompletion(p pages) ([]byte, error) { return encodeJSON(readCompletion(p)) }

// linkRe finds a Markdown link. A link of a page leads nowhere in an editor, so
// only its text stays.
var linkRe = regexp.MustCompile(`\[([^\]]+)\]\([^()\s]+\)`)

func withoutLinks(text string) string { return linkRe.ReplaceAllString(text, "$1") }

// functionFacts returns what an editor shows of a function.
func functionFacts(f vocabulary.Function) completionFunction {
	facts := completionFunction{
		Name:        f.Name,
		Calls:       f.Calls,
		Description: withoutLinks(f.Description),
		Repeats:     f.Repeats,
		Warning:     withoutLinks(f.Warning),
	}
	for _, a := range f.Arguments {
		facts.Arguments = append(facts.Arguments, completionValue{a.Name, a.Type, withoutLinks(a.Text)})
	}
	if f.Returns != nil {
		facts.Returns = &completionValue{Type: f.Returns.Type, Text: withoutLinks(f.Returns.Text)}
	}
	return facts
}

// readCompletion returns what completion offers of the pages.
func readCompletion(p pages) completion {
	c := completion{Comment: generatedNote, Undocumented: []completionFunction{}} // never null in the JSON
	addWord := func(words *[]completionWord, name, description string) {
		for i := range *words {
			if word := &(*words)[i]; word.Name == name {
				word.Descriptions = append(word.Descriptions, description)
				return
			}
		}
		*words = append(*words, completionWord{name, []string{description}})
	}
	for _, word := range p.keywords.Words {
		addWord(&c.Words, word.Text, word.Description)
	}
	for _, operator := range p.keywords.Operators {
		if operator.Group == vocabulary.Logical {
			addWord(&c.Words, operator.Text, operator.Description)
		}
	}
	for _, value := range p.keywords.Values {
		addWord(&c.Values, value.Text, value.Description)
	}
	for _, f := range p.functions {
		switch {
		case offered(f):
			c.Functions = append(c.Functions, functionFacts(f))
		case f.Kind == vocabulary.UndocumentedFunction && len(f.Calls) > 0:
			c.Undocumented = append(c.Undocumented, functionFacts(f))
		}
	}
	at := map[string]int{}
	for _, a := range p.attributes {
		if a.Unsure {
			continue
		}
		i, ok := at[a.Name]
		if !ok {
			i = len(c.Attributes)
			at[a.Name] = i
			c.Attributes = append(c.Attributes, completionAttribute{Name: a.Name})
		}
		c.Attributes[i].Uses = append(c.Attributes[i].Uses, attributeUse{
			Functions:   append([]string{}, a.Functions...), // never null in the JSON
			Values:      a.Values,
			Description: withoutLinks(a.Description),
		})
	}
	return c
}
