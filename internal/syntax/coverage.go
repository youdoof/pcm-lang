package syntax

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DegradedLine names one degraded statement of a measured file.
type DegradedLine struct {
	Line    int
	Message string
}

// FileReport is the parse coverage of one corpus file.
type FileReport struct {
	Name     string // base name of the file
	Total    int    // statements recognized
	Clean    int    // statements parsed without degradation
	Degraded int    // statements the parse degraded
	Lines    []DegradedLine
}

// Report is the parse coverage of a corpus directory.
type Report struct {
	Files    []FileReport
	Total    int
	Clean    int
	Degraded int
}

// MeasureDir parses every .para file in dir, sorted by name, and reports
// parse coverage: cleanly parsed vs. degraded statements, per file and in
// aggregate. Directories and other suffixes are ignored.
func MeasureDir(dir string) (Report, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Report{}, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".para") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	var report Report
	for _, name := range names {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return Report{}, err
		}
		file := FileReport{Name: name}
		tree, _ := Parse(string(content))
		count(&file, tree.Stmts)
		report.Files = append(report.Files, file)
		report.Total += file.Total
		report.Clean += file.Clean
		report.Degraded += file.Degraded
	}
	return report, nil
}

// count adds one file's statements to its report, flattened in document
// order.
func count(file *FileReport, stmts []*Stmt) {
	for _, stmt := range stmts {
		file.Total++
		if stmt.Degraded {
			file.Degraded++
			message := "degraded"
			if len(stmt.Diags) > 0 {
				message = stmt.Diags[0].Message
			}
			file.Lines = append(file.Lines, DegradedLine{stmt.Line, message})
		} else {
			file.Clean++
		}
		count(file, stmt.Body)
		count(file, stmt.ElseBody)
	}
}
