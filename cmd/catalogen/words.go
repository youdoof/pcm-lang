package main

import (
	"slices"

	"pcm-lang/tools/highlight"
)

// wordsByClass returns the words the vocabulary pages list for each token
// class, sorted, each once.
func wordsByClass(p pages) map[highlight.Class][]string {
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
	for class := range words {
		slices.Sort(words[class])
		words[class] = slices.Compact(words[class])
	}
	return words
}
