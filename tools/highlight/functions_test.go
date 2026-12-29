package highlight

import (
	"testing"

	"pcm-lang/internal/vocabulary"
)

func TestFunctionClass(t *testing.T) {
	functions, err := vocabulary.ReadFunctions("../../docs/reference/builtins.md")
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]Class{}
	counts := map[Class]int{}
	for _, function := range functions {
		if class, ok := FunctionClass(function); ok {
			classes[function.Name] = class
			counts[class]++
		}
	}
	// The 330 names of the build's tables and getActualCurvePoint, less not,
	// which is a word operator, and defineCFAttribute, which no call can reach.
	if counts[UndocumentedFunction] != 65 || counts[BuiltInFunction] != 264 || len(counts) != 2 || len(classes) != 329 {
		t.Errorf("counts = %v over %d names, want 65 internal and 264 built-in functions", counts, len(classes))
	}
	for name, want := range map[string]Class{
		"executeCode":          UndocumentedFunction,
		"setProbeOffset":       UndocumentedFunction, // category Private
		"bitAnd":               BuiltInFunction,      // the manual documents these five
		"bitOr":                BuiltInFunction,
		"bitXor":               BuiltInFunction,
		"inquire":              BuiltInFunction,
		"rtPositionOffset":     BuiltInFunction,
		"rotateCADModel":       BuiltInFunction, // uncited, in another category
		"getActualCurvePoint":  BuiltInFunction,
		"defineFunctionStart":  BuiltInFunction,
		"executeFunctionNamed": BuiltInFunction,
		"not":                  "",
		"and":                  "",
		"for_next":             "",
		"defineCFAttribute":    "", // listed outside the function tables
		"P1":                   "", // the DMIS preprocessor's own names
		"setProbe":             "",
	} {
		if got := classes[name]; got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}
