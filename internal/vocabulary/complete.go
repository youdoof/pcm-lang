package vocabulary

import "slices"

// checkComplete refuses a function file that lacks a fact its page needs, or
// still holds one of the two fields from the old table of functions. The
// functions in warned need a warning, and hasEvidence says whether there is an
// evidence file for this one.
func (f FunctionFile) checkComplete(warned []string, hasEvidence bool) error {
	name := f.Name.Text
	if !f.HasCard() {
		return f.Errorf(f.Name.Line, "the file does not say how to call the function: description, calls and labels are missing")
	}
	for _, a := range f.Arguments {
		if a.Type.Missing() {
			return f.Errorf(a.Name.Line, "the argument %q has no type", a.Name.Text)
		}
		if a.Text.Missing() {
			return f.Errorf(a.Name.Line, "the argument %q has no text", a.Name.Text)
		}
	}
	switch {
	case f.Returns != nil && f.Returns.Type.Missing():
		return f.Errorf(f.Returns.Line, "returns has no type")
	case slices.Contains(warned, name) && f.Warning.Missing():
		return f.Errorf(f.Name.Line, "%q needs a warning", name)
	case slices.Contains(f.Labels, LabelObserved) && !hasEvidence:
		return f.Errorf(f.LabelsLine, "the label %s needs the evidence file docs/%s", LabelObserved, evidencePath(name))
	case !f.OldNotes.Missing():
		return f.Errorf(f.OldNotes.Line, "old_notes is allowed only until the page is rewritten")
	case !f.OldCitation.Missing():
		return f.Errorf(f.OldCitation.Line, "old_citation is allowed only until the page is rewritten")
	}
	return nil
}
