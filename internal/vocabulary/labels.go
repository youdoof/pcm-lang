package vocabulary

// Label is an evidence label: it says where a statement about CALYPSO comes
// from. docs/reference/README.md defines each one.
type Label string

const (
	Documented   Label = "Documented"
	Observed     Label = "Observed in CALYPSO"
	KnownFromUse Label = "Known from use"
	NotTested    Label = "Not tested" // nothing is known of the name but that it exists
	LinterOnly   Label = "Linter-only"
)

// NotVerified starts a statement that has no label, because nothing backs it.
const NotVerified = "Not verified"
