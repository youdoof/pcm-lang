package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"pcm-lang/internal/vocabulary"
)

// renderedCompletion returns what renderCompletion makes of the pages, decoded.
func renderedCompletion(t *testing.T, p pages) completion {
	t.Helper()
	content, err := renderCompletion(p)
	if err != nil {
		t.Fatal(err)
	}
	var got completion
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// Completion offers what the manual documents. A run alone does not vouch for a
// function.
func TestCompletionOffersTheDocumentedFunctions(t *testing.T) {
	functions := []vocabulary.Function{
		{Name: "and", Kind: vocabulary.WordOperator, Status: vocabulary.Observed},
		{Name: "for_next", Kind: vocabulary.BlockName, Status: vocabulary.Documented},
		{Name: "goHome", Kind: vocabulary.BuiltInFunction, Status: vocabulary.NeitherLabel},
		{Name: "measure", Kind: vocabulary.BuiltInFunction, Status: vocabulary.Documented, OwnFile: true,
			Calls: []string{"measure()", "measure(featureName, [loopIndex]).attribute"}, Description: "Returns a measured value."},
		{Name: "observed", Kind: vocabulary.UndocumentedFunction, Status: vocabulary.Observed, Description: "Returns 9999."},
		{Name: "unlabelled", Kind: vocabulary.UndocumentedFunction, Status: vocabulary.NeitherLabel},
	}
	want := []completionFunction{
		{"measure", []string{"measure()", "measure(featureName, [loopIndex]).attribute"}, "Returns a measured value."},
	}
	if got := renderedCompletion(t, pages{functions: functions}).Functions; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestCompletionListsEachWordOnce(t *testing.T) {
	entry := func(description string) vocabulary.Entry { return vocabulary.Entry{Description: description} }
	got := renderedCompletion(t, pages{keywords: vocabulary.Keywords{
		Words: []vocabulary.Word{
			{Text: "for", Block: "for", Entry: entry("Starts a loop.")},
			{Text: "to", Block: "for", Entry: entry("Before the end value.")},
			{Text: "to", Block: "selectCase", Entry: entry("Joins a range.")},
		},
		Operators: []vocabulary.Operator{
			{Text: "+", Group: vocabulary.Arithmetic, Entry: entry("Sum.")},
			{Text: "and", Group: vocabulary.Logical, Entry: entry("Both.")},
		},
		Values: []vocabulary.Value{{Text: "pi", Entry: entry("The number π.")}},
	}})
	want := []completionWord{
		{"for", []string{"Starts a loop."}},
		{"to", []string{"Before the end value.", "Joins a range."}},
		{"and", []string{"Both."}},
	}
	if !reflect.DeepEqual(got.Words, want) {
		t.Errorf("words: got %+v\nwant %+v", got.Words, want)
	}
	if want := []completionWord{{"pi", []string{"The number π."}}}; !reflect.DeepEqual(got.Values, want) {
		t.Errorf("values: got %+v\nwant %+v", got.Values, want)
	}
}

func TestCompletionListsEachAttributeOnce(t *testing.T) {
	got := renderedCompletion(t, pages{attributes: []vocabulary.Attribute{
		{Name: "x", Functions: []string{"getActual", "measure"}, Description: "X value."},
		{Name: "a1", Functions: []string{"getActual"}, Description: "First angle."},
		{Name: "x", Functions: []string{"getProbe"}, Description: "X offset."},
	}}).Attributes
	want := []completionAttribute{
		{"x", []attributeUse{
			{Functions: []string{"getActual", "measure"}, Description: "X value."},
			{Functions: []string{"getProbe"}, Description: "X offset."},
		}},
		{"a1", []attributeUse{{Functions: []string{"getActual"}, Description: "First angle."}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// Completion offers what the manual lacks only when it is known from use. The
// links of the page lead nowhere in an editor.
func TestCompletionOfAttributesNotInTheManual(t *testing.T) {
	got := renderedCompletion(t, pages{attributes: []vocabulary.Attribute{
		{Name: "asString", Values: "Strings", Description: "Shorter than [`qm()`](/docs/reference/functions/qm.md)."},
		{Name: "asString", Values: "Numbers", Description: "A *String*. **Not verified:** The `d`.", Unsure: true},
		{Name: "even", Values: "Numbers", Description: "**Not tested**", Unsure: true},
		{Name: "asString", Functions: []string{"selectFileDialog"}, Description: "The path."},
	}}).Attributes
	want := []completionAttribute{{"asString", []attributeUse{
		{Functions: []string{}, Values: "Strings", Description: "Shorter than `qm()`."},
		{Functions: []string{"selectFileDialog"}, Description: "The path."},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}
