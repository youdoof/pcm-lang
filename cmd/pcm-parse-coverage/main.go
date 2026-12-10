// pcm-parse-coverage measures parse coverage over a corpus directory of
// PCM scripts: it parses every .para file and reports cleanly parsed vs.
// degraded statements, per file and in aggregate.
//
// The corpus directory is an argument, never a built-in default: the
// real-world corpus is maintainer-local material.
package main

import (
	"flag"
	"fmt"
	"os"

	"pcm-lang/internal/syntax"
)

func main() {
	dir := flag.String("dir", ".", "corpus directory holding the .para files")
	flag.Parse()

	report, err := syntax.MeasureDir(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, file := range report.Files {
		fmt.Printf("%s: %d statements, %d clean, %d degraded", file.Name, file.Total, file.Clean, file.Degraded)
		if file.Total > 0 {
			fmt.Printf(" (%.1f%% clean)", 100*float64(file.Clean)/float64(file.Total))
		}
		fmt.Println()
		for _, line := range file.Lines {
			fmt.Printf("    line %d: %s\n", line.Line, line.Message)
		}
	}
	fmt.Printf("total: %d statements, %d clean, %d degraded", report.Total, report.Clean, report.Degraded)
	if report.Total > 0 {
		fmt.Printf(" (%.1f%% clean)", 100*float64(report.Clean)/float64(report.Total))
	}
	fmt.Println()
}
