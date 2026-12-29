// Package vocabulary reads the PCM vocabulary from the reference pages that
// hold it. ParseTables reads the tables of any page; each page has its own
// file that says which tables and cells it accepts.
package vocabulary

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// None is what a page writes in a cell that has nothing to say.
const None = "—"

// readPage reads the page at path with its parser and names the path in an
// error.
func readPage[T any](path string, parse func(page string) (T, error)) (T, error) {
	var none T
	page, err := os.ReadFile(path)
	if err != nil {
		return none, err
	}
	parsed, err := parse(string(page))
	if err != nil {
		return none, fmt.Errorf("%s: %w", path, err)
	}
	return parsed, nil
}

// Table is one Markdown table of a page.
type Table struct {
	Section string // the nearest ## or ### heading above it, or "" before the first
	Line    int    // the line of its header
	Columns []string
	Rows    []Row
}

// Row is one row of a table. Its cells are read by column name, so a page can
// gain or reorder columns.
type Row struct {
	Line  int
	cells map[string]string
}

var (
	headingRe   = regexp.MustCompile(`^###? (.+)$`)
	separatorRe = regexp.MustCompile(`^:?-{3,}:?$`)
	codeRe      = regexp.MustCompile("^`([^`]+)`$")
	citationRe  = regexp.MustCompile(`^“[^“”]+” \((p\. 1-\d+|pp\. 1-\d+–1-\d+)\)$`)
	linkRe      = regexp.MustCompile(`^\[[^\]]+\]\([^()\s]+\)$`)
)

// ParseTables returns the tables of a page, in page order. A table starts at
// a line that starts with | and runs to the next blank line or heading. CRLF
// line endings read like LF.
func ParseTables(page string) ([]Table, error) {
	var tables []Table
	section := ""
	lines := strings.Split(strings.ReplaceAll(page, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		if m := headingRe.FindStringSubmatch(lines[i]); m != nil {
			section = m[1]
		}
		if !strings.HasPrefix(lines[i], "|") {
			continue
		}
		table := Table{Section: section, Line: i + 1}
		for start := i; i < len(lines) && strings.TrimSpace(lines[i]) != "" && !strings.HasPrefix(lines[i], "#"); i++ {
			cells, err := splitRow(lines[i], i+1)
			if err != nil {
				return nil, err
			}
			switch {
			case i == start:
				table.Columns = cells
				continue
			case i == start+1:
				for _, cell := range cells {
					if !separatorRe.MatchString(cell) {
						return nil, fmt.Errorf("line %d: want the | --- | line under the table header", i+1)
					}
				}
			}
			if len(cells) != len(table.Columns) {
				return nil, fmt.Errorf("line %d: %d cells, want %d", i+1, len(cells), len(table.Columns))
			}
			if i == start+1 {
				continue
			}
			row := Row{Line: i + 1, cells: map[string]string{}}
			for c, column := range table.Columns {
				row.cells[column] = cells[c]
			}
			table.Rows = append(table.Rows, row)
		}
		i-- // the line that ends the table may be a heading
		tables = append(tables, table)
	}
	return tables, nil
}

// splitRow returns the trimmed cells of one table line. The pages write no |
// inside a cell.
func splitRow(line string, number int) ([]string, error) {
	line = strings.TrimSpace(line)
	if len(line) < 2 || line[0] != '|' || line[len(line)-1] != '|' {
		return nil, fmt.Errorf("line %d: a table row must start and end with |", number)
	}
	cells := strings.Split(line[1:len(line)-1], "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells, nil
}

// Cell returns the text of the named column, "" when the table has none.
func (r Row) Cell(column string) string { return r.cells[column] }

// Code returns the text of a cell that holds one code span and nothing else.
func (r Row) Code(column string) (string, error) {
	m := codeRe.FindStringSubmatch(r.Cell(column))
	if m == nil {
		return "", r.errorf("%s: want one code span, got %q", column, r.Cell(column))
	}
	return m[1], nil
}

func (r Row) errorf(format string, args ...any) error {
	return fmt.Errorf("line %d: %s", r.Line, fmt.Sprintf(format, args...))
}

// Status is a row's evidence status.
type Status string

const (
	Documented   Status = "Documented"
	Observed     Status = "Observed in CALYPSO"
	KnownFromUse Status = "Known from use"
	NotTested    Status = "Not tested"
	NeitherLabel Status = "Neither label" // the old form of NotTested
)

// Untested reports whether nothing is known of the name but that it exists.
func (s Status) Untested() bool { return s == NotTested || s == NeitherLabel }

// entryColumns are the columns Entry reads, in page order.
var entryColumns = []string{"Description", "Manual citation", "Evidence status", "See"}

// Entry holds what every keyword row says about its word or symbol.
type Entry struct {
	Description string
	Citation    string // "" when the manual does not describe it
	Status      Status
	See         string // a Markdown link, relative to the page
}

// Entry reads and checks the cells of entryColumns.
func (r Row) Entry() (Entry, error) {
	entry := Entry{Description: r.Cell("Description"), See: r.Cell("See")}
	if entry.Description == None || !strings.HasSuffix(entry.Description, ".") {
		return Entry{}, r.errorf("Description: want one sentence, got %q", entry.Description)
	}
	var err error
	if entry.Citation, entry.Status, err = r.Evidence(); err != nil {
		return Entry{}, err
	}
	if !linkRe.MatchString(entry.See) {
		return Entry{}, r.errorf("See: want one link, got %q", entry.See)
	}
	return entry, nil
}

// Evidence reads and checks a row's citation and status, which go together: a
// Documented row has a citation, and an untested row has none. The
// citation is "" when the cell holds a dash.
func (r Row) Evidence() (citation string, status Status, err error) {
	if cell := r.Cell("Manual citation"); cell != None {
		if !citationRe.MatchString(cell) {
			return "", "", r.errorf("Manual citation: want “Section” (p. 1-N) or (pp. 1-N–1-M), got %q", cell)
		}
		citation = cell
	}
	status = Status(r.Cell("Evidence status"))
	switch {
	case status != Documented && status != Observed && status != KnownFromUse && !status.Untested():
		return "", "", r.errorf("unknown evidence status %q", status)
	case status == Documented && citation == "":
		return "", "", r.errorf("a Documented row needs a manual citation")
	case status.Untested() && citation != "":
		return "", "", r.errorf("a row with a manual citation is not %q", status)
	}
	return citation, status, nil
}
