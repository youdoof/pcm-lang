package lint

import "strings"

//go:generate go run ../../cmd/catalogen -page ../../docs/reference/builtins.md -keywords ../../docs/reference/keywords.md -attributes ../../docs/reference/attributes.md -out catalog_gen.go

// builtinFamily is the function table a catalog name belongs to. Each family
// is one section of docs/reference/builtins.md, the page the catalog is
// generated from.
type builtinFamily uint8

const (
	familyMath builtinFamily = iota + 1
	familyCompatTrig
	familyString
	familyInputOutput
	familyFile
	familyMeasurement
	familyCMM
	familyDMIS
	familySystem
	familyProtocol
	familyCAD
	familyTestPlanEdit
	familyService
	familyPrivate
	familyInternal
	familyControlFlow
)

// builtin is one name in the catalog.
type builtin struct {
	name   string
	family builtinFamily
}

// callable reports whether the name can be written as a call. The
// control-flow names are block names, never calls.
func (b builtin) callable() bool {
	return b.family != familyControlFlow
}

// listedWithoutHandler holds the callable names the function tables list
// with no handler behind them. Such a name is catalog data, not a finding:
// the name rules neither report it nor suggest it.
var listedWithoutHandler = map[string]bool{
	"deleteTechnologyPoints": true,
}

// hasHandler reports whether a call to the name reaches a handler. Block
// names never do.
func (b builtin) hasHandler() bool {
	return b.callable() && !listedWithoutHandler[b.name]
}

var builtinIndex = func() map[string]builtin {
	index := make(map[string]builtin, len(builtinCatalog))
	for _, b := range builtinCatalog {
		index[b.name] = b
	}
	return index
}()

// lookupBuiltin finds a catalog name by its exact spelling. Case is never
// folded and no blank is trimmed: the caller passes the name as the call
// writes it, edge blanks already removed.
func lookupBuiltin(name string) (builtin, bool) {
	b, ok := builtinIndex[name]
	return b, ok
}

var builtinFoldIndex = func() map[string]builtin {
	index := make(map[string]builtin, len(builtinCatalog))
	for _, b := range builtinCatalog {
		if b.hasHandler() {
			index[strings.ToLower(b.name)] = b
		}
	}
	return index
}()

// lookupBuiltinCaseVariant finds the catalog name that the given name
// spells in another case. Only a name a call reaches a handler through is
// found: the name rules never suggest any other. No two catalog names fold
// to the same spelling, which a catalog test pins.
func lookupBuiltinCaseVariant(name string) (builtin, bool) {
	b, ok := builtinFoldIndex[strings.ToLower(name)]
	return b, ok && b.name != name
}

// nearMissKind says why a name that looks like a builtin is not one.
type nearMissKind uint8

const (
	// nearMissManualSpelling: the manual spells a catalog name differently.
	nearMissManualSpelling nearMissKind = iota + 1
	// nearMissPreprocessorOnly: the name exists only in the DMIS
	// preprocessor's tables.
	nearMissPreprocessorOnly
	// nearMissOperatorWord: the name is a logical operator, not a function.
	nearMissOperatorWord
	// nearMissOutsideTables: the name is listed outside the function tables.
	nearMissOutsideTables
)

// nearMiss explains a name that is not in the catalog but is easily taken
// for one. It only improves the unknown-name message; a near miss is never
// accepted as a call.
type nearMiss struct {
	kind nearMissKind
	// suggestion is the catalog name the writer most likely meant, or "".
	suggestion string
}

// builtinNearMisses holds the names docs/reference/builtins.md records
// outside the function tables or under a spelling the build does not use.
var builtinNearMisses = map[string]nearMiss{
	"calculatePointOnHelx": {nearMissManualSpelling, "calculatePointOnHelix"},
	"error":                {nearMissPreprocessorOnly, ""},
	"P1":                   {nearMissPreprocessorOnly, ""},
	"setProbe":             {nearMissPreprocessorOnly, ""},
	"sqared":               {nearMissPreprocessorOnly, "squared"},
	"and":                  {nearMissOperatorWord, ""},
	"or":                   {nearMissOperatorWord, ""},
	"defineCFAttribute":    {nearMissOutsideTables, ""},
}

// lookupNearMiss finds a near miss by its exact spelling.
func lookupNearMiss(name string) (nearMiss, bool) {
	miss, ok := builtinNearMisses[name]
	return miss, ok
}
