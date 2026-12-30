package highlight

import (
	"slices"
	"strings"
	"testing"

	"pcm-lang/internal/todo"
	"pcm-lang/internal/vocabulary"
)

// undocumentedNames is every function that CALYPSO 2021 recognizes and its
// manual does not document, in byte order. The DMIS names are not among them.
const undocumentedNames = `
	activateProtocolling activateRTsquareCaaCorr activateTracing addCircularPath
	addToFileUtf8 alignBSWithRt calculateCharacteristicList calculateRotosAngles
	changeStylusNo changeStylusSystem checkTimes closeAllPlotts cmmInquire
	cmmosCommand computeId convert deactivateRTsquareCaaCorr defineCFAttribute
	defineFunction deleteCharacteristic deleteFeature deleteSTLPoints
	deleteTechnology deleteTechnologyPoints displayGrafics
	displayGraficsWhileSelections executeCode executeFunctionAtProbing
	executeFunctionBeforeProbing executeWS exportFrequencyParameters
	extractCADPoints getActualCurveMaxSegDev getActualCurveMinSegDev
	getActualCurvePoint getActualProfilePointCoord getActualProfilePointDev
	getCFNames getCheckNumber getComment getFeatureElement getGroupNames
	getRackPorts getRecordHeadUnchanged getRotosAngles getRotosID
	getSensProperty getTechnology getTechnologySegment halt importResultFile
	isRTsquareCaaCorrLoaded minimumLengthOfNumber moveCADModel phillipsCL
	phillipsCR positionBS readProtHeadPara readSTLFile recall reflectCADModel
	renameFeature reorderBanner ret return rotateAbsolute rotateCADModel
	rotateReference rotateWithDriveFree rtIsActive saveView sdoInfo
	serviceCoeffizient serviceEnd serviceEndTemperatureProtElement
	serviceEndTemperatureProtocol serviceHeader serviceSingleMeasurement
	serviceStartTemperatureProtElement serviceStartTemperatureProtocol
	serviceTemperaturelement setArrowLength setBaseSystem setCoordSysVisible
	setCurveJump setFit setGeometryToCircle setGeometryToCone
	setGeometryToCylinder setGroupRecordHead setLineProfileDefault
	setLineProfileDevBased setLineProfileTolBased setLineScanGlobalSetting
	setNewGeoStatToActualProbe setNewRadiusToActualProbe setNumberOfPoints
	setOpticalOffset setProbeOffset setRecordHeadForGroup setRotation
	setRotosAngles setSensProperty setStep setTarget setViewDirection settingGet
	settingPut showBanner squareRtCor stitchingCAD switchToDeviation
	transformActualsToBaseSystem translate unzipFile viewElements
	writeNominalCurve zipDir
`

func functionClasses(t *testing.T) map[string]Class {
	t.Helper()
	keywords, err := vocabulary.ReadKeywords("../../docs/reference/keywords.md")
	if err != nil {
		t.Fatal(err)
	}
	unfinished, err := todo.Read("../..")
	if err != nil {
		t.Fatal(err)
	}
	set, err := vocabulary.ReadFunctionSet("../../docs", keywords, vocabulary.Warned, unfinished.Functions())
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]Class{}
	for _, function := range set.Functions() {
		if class, ok := FunctionClass(function); ok {
			classes[function.Name] = class
		}
	}
	return classes
}

func TestUndocumentedFunctionsAreExactlyThese(t *testing.T) {
	want := strings.Fields(undocumentedNames)
	if len(want) != 118 {
		t.Fatalf("the list holds %d names, want 118", len(want))
	}
	var got []string
	for name, class := range functionClasses(t) {
		if class == UndocumentedFunction {
			got = append(got, name)
		}
	}
	for _, name := range got {
		if !slices.Contains(want, name) {
			t.Errorf("%s has the class, but is not one of the 118", name)
		}
	}
	for _, name := range want {
		if !slices.Contains(got, name) {
			t.Errorf("%s does not have the class", name)
		}
	}
}

func TestFunctionClassOfOtherNames(t *testing.T) {
	classes := functionClasses(t)
	// The 330 names of the build's tables, getActualCurvePoint and
	// defineCFAttribute, less not, which is a word operator.
	if len(classes) != 330 {
		t.Errorf("%d names have a function class, want 330", len(classes))
	}
	for name, want := range map[string]Class{
		"abs":                  BuiltInFunction,
		"bitAnd":               BuiltInFunction, // the manual documents these five
		"bitOr":                BuiltInFunction,
		"bitXor":               BuiltInFunction,
		"inquire":              BuiltInFunction,
		"rtPositionOffset":     BuiltInFunction,
		"defineFunctionStart":  BuiltInFunction,
		"executeFunctionNamed": BuiltInFunction,
		"DMIS":                 BuiltInFunction, // DMIS names, whose class says nothing about the manual
		"dmisoutput":           BuiltInFunction,
		"goHome":               BuiltInFunction,
		"inquireTextDMIS":      BuiltInFunction,
		"error":                "", // the DMIS preprocessor's own names
		"P1":                   "",
		"setProbe":             "",
		"sqared":               "",
		"and":                  "",
		"not":                  "",
		"or":                   "",
		"for_next":             "",
		"if_endif":             "",
		"if_else_endif":        "",
		"repeat_until":         "",
		"selectCase_endSelect": "",
	} {
		if got := classes[name]; got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}
