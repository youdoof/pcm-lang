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

func TestCompletionOffersTheFunctionsWithALabel(t *testing.T) {
	functions, err := vocabulary.ParseFunctions("## Measurement plan\n\n" + header +
		citedRow("measure", "`measure()`<br>`measure(featureName, [loopIndex]).attribute`", "Returns a measured value.") +
		row("unlabelled") +
		"| `observed` | — | Returns 9999. | A category | — | Observed in CALYPSO | — |\n" +
		"\n## Private functions\n\n" + header +
		row("internal") +
		citedRow("documentedPrivate", "`documentedPrivate(name)`", "Does it.") +
		"\n## Control-flow keywords\n\n" + header +
		citedRow("for_next", "—", "—") +
		"\n## Logical operators without function-table rows\n\n" + header +
		citedRow("and", "—", "—"))
	if err != nil {
		t.Fatal(err)
	}
	want := []completionFunction{
		{"measure", []string{"measure()", "measure(featureName, [loopIndex]).attribute"}, "Returns a measured value."},
		{"observed", []string{}, "Returns 9999."},
		{"documentedPrivate", []string{"documentedPrivate(name)"}, "Does it."},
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
			{[]string{"getActual", "measure"}, "X value."},
			{[]string{"getProbe"}, "X offset."},
		}},
		{"a1", []attributeUse{{[]string{"getActual"}, "First angle."}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}
