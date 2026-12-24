package highlight

import "pcm-lang/internal/vocabulary"

// WordClasses returns the token class of every statement word, operator and
// built-in value of the keywords page.
func WordClasses(keywords vocabulary.Keywords) map[string]Class {
	classes := map[string]Class{}
	for _, word := range keywords.Words {
		// to has a row in two blocks; the loop's row decides.
		if word.Block == "for" || word.Block == "repeat" {
			classes[word.Text] = LoopKeyword
		} else if classes[word.Text] == "" {
			classes[word.Text] = ConditionKeyword
		}
	}
	for _, operator := range keywords.Operators {
		classes[operator.Text] = Operator
		if operator.Group == vocabulary.Logical {
			classes[operator.Text] = WordOperator
		}
	}
	for _, value := range keywords.Values {
		classes[value.Text] = BuiltInValue
	}
	return classes
}
