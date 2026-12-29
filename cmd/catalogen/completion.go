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
	Comment    string                `json:"information_for_contributors"`
	Words      []completionWord      `json:"words"` // statement words and word operators
	Values     []completionWord      `json:"values"`
	Functions  []completionFunction  `json:"functions"`
	Attributes []completionAttribute `json:"attributes"`
}

type completionWord struct {
	Name         string   `json:"name"`
	Descriptions []string `json:"descriptions"` // one for each block the word belongs to
}

type completionFunction struct {
	Name        string   `json:"name"`
	Calls       []string `json:"calls"` // in the notation of the function files
	Description string   `json:"description"`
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

// readCompletion returns what completion offers of the pages.
func readCompletion(p pages) completion {
	c := completion{Comment: generatedNote}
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
		if offered(f) {
			c.Functions = append(c.Functions, completionFunction{f.Name, f.Calls, f.Description})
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
			Description: linkRe.ReplaceAllString(a.Description, "$1"),
		})
	}
	return c
}
