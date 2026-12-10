package syntax

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMeasureDir(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("clean.para", "a = 1\nb = a + 1\n")
	write("broken.para", "a = 1\ngoto \nif b = 1 then\nx = 2\n")
	write("notes.md", "not a script\n")
	write("ignored.para.tmp", "wrong suffix\n")
	if err := os.Mkdir(filepath.Join(dir, "subdir.para"), 0o755); err != nil {
		t.Fatal(err)
	}

	report, err := MeasureDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Files) != 2 {
		t.Fatalf("files: got %d, want 2", len(report.Files))
	}
	first := report.Files[0]
	if first.Name != "broken.para" || first.Total != 4 || first.Clean != 2 || first.Degraded != 2 {
		t.Fatalf("broken.para: got %+v", first)
	}
	if len(first.Lines) != 2 || first.Lines[0].Line != 2 || first.Lines[0].Message != "goto without a target" {
		t.Fatalf("broken.para degraded lines: got %+v", first.Lines)
	}
	second := report.Files[1]
	if second.Name != "clean.para" || second.Total != 2 || second.Clean != 2 || second.Degraded != 0 {
		t.Fatalf("clean.para: got %+v", second)
	}
	if report.Total != 6 || report.Clean != 4 || report.Degraded != 2 {
		t.Fatalf("aggregate: got total %d clean %d degraded %d, want 6 4 2", report.Total, report.Clean, report.Degraded)
	}
}

func TestMeasureDirMissing(t *testing.T) {
	if _, err := MeasureDir(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("missing directory: got no error, want one")
	}
}
