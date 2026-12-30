package vocabulary

import (
	"fmt"
	"maps"
	"slices"
)

// Everything in this file is temporary. The facts moved from one table into the
// function files before the docs site was rewritten, and the table had neither
// all the facts a file must give, nor a better place for its notes. The rewrite
// completes the files and then deletes this file, the fields old_notes and
// old_citation, and the parameter exemptions of ReadFunctionSet.

// Exemption is something a function file may lack or hold until its page is
// rewritten, although a check refuses it.
type Exemption string

const (
	MissingCard     Exemption = "missing card"          // everything on how to call an undocumented function
	MissingTypes    Exemption = "missing types"         // of an argument or the result
	MissingTexts    Exemption = "missing texts"         // of an argument
	MissingTask     Exemption = "missing task"          //
	MissingWarning  Exemption = "missing warning"       // of a function in Warned
	MissingEvidence Exemption = "missing evidence file" // behind the label Observed in CALYPSO
	OldNotes        Exemption = "old_notes"             // the notes of the function's row in the old table
	OldCitation     Exemption = "old_citation"          // the row's citation, with the section's title
)

// Exemptions holds the exemptions that are in force. Each comes with the names
// of the functions that it no longer covers. So a check is switched on for one
// file by adding the function's name to its exemption, and for all files by
// removing the exemption. No exemptions means that every check is on.
type Exemptions map[Exemption][]string

// UntilTheRewriteEnds is what the generator allows for now. This is the one
// place where a check is switched on.
var UntilTheRewriteEnds = Exemptions{
	MissingCard:     {},
	MissingTypes:    {},
	MissingTexts:    {},
	MissingWarning:  {},
	MissingEvidence: {},
	OldNotes:        {},
	OldCitation:     {},
}

// covers reports whether an exemption is in force for a function.
func (e Exemptions) covers(exemption Exemption, function string) bool {
	rewritten, ok := e[exemption]
	return ok && !slices.Contains(rewritten, function)
}

// check refuses a name that no function file has: a misspelled one would leave
// the exemption in force.
func (e Exemptions) check(files []FunctionFile) error {
	for _, exemption := range slices.Sorted(maps.Keys(e)) {
		for _, name := range e[exemption] {
			if !slices.ContainsFunc(files, func(f FunctionFile) bool { return f.Name.Text == name }) {
				return fmt.Errorf("the exemption %q names %q, which has no function file", exemption, name)
			}
		}
	}
	return nil
}

// checkComplete refuses what an exemption allows in a function file, unless the
// exemption covers the function. The functions in warned need a warning, and
// hasEvidence says whether there is an evidence file for this one.
func (e Exemptions) checkComplete(f FunctionFile, warned []string, hasEvidence bool) error {
	name := f.Name.Text
	if !e.covers(MissingCard, name) && !f.HasCard() {
		return f.Errorf(f.Name.Line, "the file does not say how to call the function: description, calls and labels are missing")
	}
	if !e.covers(MissingTask, name) && f.Task.Missing() {
		return f.Errorf(f.Name.Line, "the field task is missing")
	}
	for _, a := range f.Arguments {
		if !e.covers(MissingTypes, name) && a.Type.Missing() {
			return f.Errorf(a.Name.Line, "the argument %q has no type", a.Name.Text)
		}
		if !e.covers(MissingTexts, name) && a.Text.Missing() {
			return f.Errorf(a.Name.Line, "the argument %q has no text", a.Name.Text)
		}
	}
	switch {
	case !e.covers(MissingTypes, name) && f.Returns != nil && f.Returns.Type.Missing():
		return f.Errorf(f.Returns.Line, "returns has no type")
	case !e.covers(MissingWarning, name) && slices.Contains(warned, name) && f.Warning.Missing():
		return f.Errorf(f.Name.Line, "%q needs a warning", name)
	case !e.covers(MissingEvidence, name) && slices.Contains(f.Labels, LabelObserved) && !hasEvidence:
		return f.Errorf(f.LabelsLine, "the label %s needs the evidence file docs/%s", LabelObserved, evidencePath(name))
	case !e.covers(OldNotes, name) && !f.OldNotes.Missing():
		return f.Errorf(f.OldNotes.Line, "old_notes is allowed only until the page is rewritten")
	case !e.covers(OldCitation, name) && !f.OldCitation.Missing():
		return f.Errorf(f.OldCitation.Line, "old_citation is allowed only until the page is rewritten")
	}
	return nil
}
