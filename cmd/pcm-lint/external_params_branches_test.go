package main_test

import "testing"

func TestLintExternalParametersNestedBranches(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "nested", `if mode then
    primary = 1
    if preset then
        adjustment = initialAdjustment
    endif
    message(primary, adjustment)
else
    message(primary, fallback)
endif
message(primary)
`)

	checkRun(t, dir, []string{"--external-params", "nested"},
		advisory("nested", 1, "mode")+advisory("nested", 3, "preset")+
			advisory("nested", 4, "initialAdjustment")+advisory("nested", 6, "adjustment")+
			advisory("nested", 8, "primary")+advisory("nested", 8, "fallback")+
			advisory("nested", 10, "primary"), "", 0)
}

func TestLintExternalParametersBranchJoin(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "join", `if (1.0 <= 2) then
    shared = 1
    leftOnly = 1
else
    shared = 2
    rightOnly = 2
endif
message(shared, leftOnly, rightOnly)
if mode then
    maybe = 1
else
    maybe = 2
endif
if TRUE then
    builtInCondition = 1
else
    builtInCondition = 2
endif
message(maybe, builtInCondition)
`)

	checkRun(t, dir, []string{"--external-params", "join"},
		advisory("join", 8, "leftOnly")+advisory("join", 8, "rightOnly")+
			advisory("join", 9, "mode")+advisory("join", 19, "maybe")+
			advisory("join", 19, "builtInCondition"), "", 0)
}

func TestLintExternalParametersBooleanProofWithGroupedSigns(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "signed", `if (-1) < 2 then
    shared = 1
else
    shared = 2
endif
if ((1) > (-2)) then
    alsoShared = 1
else
    alsoShared = 2
endif
if 1 < -2 then
    uncertain = 1
else
    uncertain = 2
endif
message(shared, alsoShared, uncertain)
`)
	// The spaced sign after < is quirk 74's error; the advisory still reads
	// the comparison as unknown, so the proof's uncertain branch stays.
	checkRun(t, dir, []string{"--external-params", "signed"},
		"signed:11: error: The minus after the operator < is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a < (-1). [sign-after-operator]\n"+
			advisory("signed", 16, "uncertain"), "", 1)
}

func TestLintExternalParametersContinueSupportedBranches(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "stopped", `if 1 < 2 then
    message(beforeLoop)
    for index = low to high
        message(inLoop)
    next otherIndex
else
    message(onOtherBranch)
    covered = 1
endif
if 2 < 3 then
    selected = 1
else
    selectCase mode
        case 1
            message(inSelection)
    endSelect
endif
if 1 < 2 then
    message(unchecked,)
    message(afterMalformed)
else
    message(beforeJoin)
endif
if 1 < 2 then
    message(beforeOpaque, clearParameter(arg), afterOpaque)
else
    last = 1
endif
message(covered, selected, last, afterJoin)
`)

	defaultFinding := "stopped:5: error: Expected index index after next to match this for block. [next-index-mismatch]\n" +
		// Line 19's call carries an empty argument, so the line forms no
		// expression: quirk 37's value-slot error reports it.
		"stopped:19: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"
	checkRun(t, dir, []string{"stopped"}, defaultFinding, "", 1)
	checkRun(t, dir, []string{"--external-params", "stopped"},
		advisory("stopped", 2, "beforeLoop")+advisory("stopped", 3, "low")+
			advisory("stopped", 3, "high")+advisory("stopped", 4, "inLoop")+
			"stopped:5: error: Expected index index after next to match this for block. [next-index-mismatch]\n"+
			advisory("stopped", 7, "onOtherBranch")+
			advisory("stopped", 13, "mode")+advisory("stopped", 15, "inSelection")+
			"stopped:19: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"+
			advisory("stopped", 20, "afterMalformed")+
			advisory("stopped", 22, "beforeJoin")+
			advisory("stopped", 25, "beforeOpaque")+advisory("stopped", 25, "arg")+
			advisory("stopped", 29, "covered")+advisory("stopped", 29, "selected")+
			advisory("stopped", 29, "afterJoin")+
			stopNote("stopped", 19)+
			stopNote("stopped", 25), "", 1)
}

func TestLintExternalParametersBranchMarkersAreCaseSensitive(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "upper", `if 1 == 2 then
    message(beforeMarker)
ELSE
    message(unsupportedBody)
endif
message(afterBranch)
`)
	checkRun(t, dir, []string{"--external-params", "upper"},
		advisory("upper", 2, "beforeMarker")+
			"upper:3: warning: This ELSE is not read as else: if, then, else and endif are recognized only in lower case, so it starts no else branch. Write else. [miscased-if-word]\n"+
			advisory("upper", 4, "unsupportedBody")+
			advisory("upper", 6, "afterBranch")+stopNote("upper", 3), "", 0)
}

func TestLintExternalParametersElseWithTrailingText(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "else-detail", `if 1 < 2 then
    shared = left
else detail
    shared = right
endif
message(shared)
`)
	checkRun(t, dir, []string{"--external-params", "else-detail"},
		advisory("else-detail", 2, "left")+
			"else-detail:3: error: This else line has text after else. Move it to its own line inside the else branch. [text-after-block-word]\n"+
			advisory("else-detail", 4, "right"), "", 1)
}

func TestLintExternalParametersBranchJoinWithoutSurvivors(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "no-survivors", `if mode then
    clearParameter(trueRead)
else
    clearParameter(falseRead)
endif
message(afterBypass)
if 1 == 1 then
    if clearParameter(conditionRead) then
        message(afterOpaqueCondition)
    endif
else
    clearParameter(otherRead)
endif
message(unreachable)
`)

	checkRun(t, dir, []string{"--external-params", "no-survivors"},
		advisory("no-survivors", 1, "mode")+advisory("no-survivors", 2, "trueRead")+
			advisory("no-survivors", 4, "falseRead")+advisory("no-survivors", 6, "afterBypass")+
			advisory("no-survivors", 8, "conditionRead")+advisory("no-survivors", 12, "otherRead")+
			stopNote("no-survivors", 2)+stopNote("no-survivors", 4)+
			stopNote("no-survivors", 8)+stopNote("no-survivors", 12), "", 0)
}
