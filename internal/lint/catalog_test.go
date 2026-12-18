package lint

import (
	"strings"
	"testing"
)

func TestCatalogFamilySizes(t *testing.T) {
	want := map[builtinFamily]int{
		familyFile:         30,
		familyInputOutput:  11,
		familySystem:       18,
		familyMath:         28,
		familyString:       14,
		familyCompatTrig:   8,
		familyCMM:          36,
		familyMeasurement:  58,
		familyDMIS:         4,
		familyInternal:     68,
		familyProtocol:     12,
		familyControlFlow:  5,
		familyCAD:          18,
		familyPrivate:      2,
		familyTestPlanEdit: 14,
		familyService:      9,
	}
	got := map[builtinFamily]int{}
	for _, b := range builtinCatalog {
		got[b.family]++
	}
	for family, n := range want {
		if got[family] != n {
			t.Errorf("family %v holds %d names, want %d", family, got[family], n)
		}
	}
	if len(got) != len(want) {
		t.Errorf("catalog spans %d families, want %d", len(got), len(want))
	}
}

func TestCatalogCallableSplit(t *testing.T) {
	callable, statement := 0, 0
	for _, b := range builtinCatalog {
		if b.callable() {
			callable++
		} else {
			statement++
		}
	}
	if callable != 330 || statement != 5 {
		t.Errorf("catalog holds %d callable and %d statement names, want 330 and 5", callable, statement)
	}
}

func TestCatalogLookup(t *testing.T) {
	tests := []struct {
		name  string
		found bool
	}{
		{"sin", true},
		{"SIN", false},
		{"SiN", false},
		{"si n", false},
		{" sin", false},
		{"serviceTemperaturelement", true},
		{"serviceTemperatureProtElement", false},
		{"getActualCurvePoint", true},
		{"defineCFAttribute", false},
		{"calculatePointOnHelix", true},
		{"calculatePointOnHelx", false},
		{"and", false},
		{"or", false},
		{"not", true},
		{"error", false},
		{"P1", false},
		{"setProbe", false},
		{"sqared", false},
		{"squared", true},
		{"for_next", true},
		{"", false},
	}
	for _, tt := range tests {
		b, ok := lookupBuiltin(tt.name)
		if ok != tt.found {
			t.Errorf("lookupBuiltin(%q) found = %v, want %v", tt.name, ok, tt.found)
		}
		if ok && b.name != tt.name {
			t.Errorf("lookupBuiltin(%q) returned %q", tt.name, b.name)
		}
	}
}

func TestCatalogNamesWithNoHandler(t *testing.T) {
	want := map[string]bool{
		"deleteTechnologyPoints": true,
		"for_next":               true,
		"if_endif":               true,
		"if_else_endif":          true,
		"repeat_until":           true,
		"selectCase_endSelect":   true,
	}
	got := map[string]bool{}
	for _, b := range builtinCatalog {
		if !b.hasHandler() {
			got[b.name] = true
		}
	}
	for name := range want {
		if !got[name] {
			t.Errorf("%q has a handler, want none", name)
		}
	}
	for name := range got {
		if !want[name] {
			t.Errorf("%q has no handler, want one", name)
		}
	}
}

func TestCatalogNearMisses(t *testing.T) {
	tests := []struct {
		name string
		want nearMiss
		ok   bool
	}{
		{"calculatePointOnHelx", nearMiss{nearMissManualSpelling, "calculatePointOnHelix"}, true},
		{"sqared", nearMiss{nearMissPreprocessorOnly, "squared"}, true},
		{"error", nearMiss{nearMissPreprocessorOnly, ""}, true},
		{"P1", nearMiss{nearMissPreprocessorOnly, ""}, true},
		{"setProbe", nearMiss{nearMissPreprocessorOnly, ""}, true},
		{"and", nearMiss{nearMissOperatorWord, ""}, true},
		{"or", nearMiss{nearMissOperatorWord, ""}, true},
		{"defineCFAttribute", nearMiss{nearMissOutsideTables, ""}, true},
		{"sin", nearMiss{}, false},
		{"SIN", nearMiss{}, false},
		{"nosuch", nearMiss{}, false},
		{"AND", nearMiss{}, false},
	}
	for _, tt := range tests {
		got, ok := lookupNearMiss(tt.name)
		if ok != tt.ok || got != tt.want {
			t.Errorf("lookupNearMiss(%q) = %+v, %v; want %+v, %v", tt.name, got, ok, tt.want, tt.ok)
		}
	}
}

func TestCatalogNearMissesStayOutsideTheCatalog(t *testing.T) {
	for name, miss := range builtinNearMisses {
		if _, ok := lookupBuiltin(name); ok {
			t.Errorf("near miss %q is a catalog name", name)
		}
		if miss.suggestion == "" {
			continue
		}
		if b, ok := lookupBuiltin(miss.suggestion); !ok || !b.hasHandler() {
			t.Errorf("near miss %q suggests %q, which is no callable catalog name", name, miss.suggestion)
		}
	}
}

func TestCatalogPageNamesOutsideTheTablesAreNearMisses(t *testing.T) {
	if len(builtinOutsideTables) != 7 {
		t.Errorf("the page lists %d names outside the function tables, want 7", len(builtinOutsideTables))
	}
	for _, name := range builtinOutsideTables {
		if _, ok := lookupNearMiss(name); !ok {
			t.Errorf("the page lists %q outside the function tables, but it has no near-miss entry", name)
		}
	}
}

// The case-variant lookup suggests one catalog name per folded spelling, so
// no two catalog names may fold together, and no near miss may fold to a
// catalog name the case-variant message would suggest in its place.
func TestCatalogNamesFoldApart(t *testing.T) {
	folded := map[string]string{}
	for _, b := range builtinCatalog {
		key := strings.ToLower(b.name)
		if other, ok := folded[key]; ok {
			t.Errorf("catalog names %q and %q fold to the same spelling", other, b.name)
		}
		folded[key] = b.name
	}
	for name := range builtinNearMisses {
		if other, ok := folded[strings.ToLower(name)]; ok {
			t.Errorf("near miss %q folds to catalog name %q", name, other)
		}
	}
}
