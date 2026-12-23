package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pcm-lang/internal/format"
)

type result struct {
	status         int
	stdout, stderr string
}

// fmtRun runs the command in a fresh directory that holds the files, and
// returns what it printed and what the files hold afterwards.
func fmtRun(t *testing.T, files map[string]string, stdin string, args ...string) (result, map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, data := range files {
		if err := os.WriteFile(name, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr strings.Builder
	status := run(args, strings.NewReader(stdin), &stdout, &stderr, format.Format)
	after := map[string]string{}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		data, err := os.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		after[entry.Name()] = string(data)
	}
	return result{status, stdout.String(), stderr.String()}, after
}

const (
	untidy = "x = 1  \r\n"
	tidy   = "x = 1\r\n"
	// lineFeeds draws the one note there is so far.
	lineFeeds = "a = 1 \nb = 2\n"
	feedNote  = ":1: note: A line feed with no carriage return before it does not end a line, so the text around each one is left as written. Save the file with CR LF line ends.\n"
)

func TestRun(t *testing.T) {
	files := map[string]string{"untidy": untidy, "tidy": tidy, "feeds": lineFeeds, "-dash": untidy, "bad": "\x81 \r\n",
		"legacy": "\xef\xbb\xbf// \xe4 \r\n"}
	const notFound = "gone: error: Cannot read file: file not found.\n"
	usageFailure := func(message string) result { return result{2, "", message + "\n" + usageLine + "\n"} }
	for name, tc := range map[string]struct {
		args  []string
		stdin string
		want  result
		wrote map[string]string
	}{
		"prints one file":                  {args: []string{"untidy"}, want: result{0, tidy, ""}},
		"formats stdin":                    {args: []string{"-"}, stdin: untidy, want: result{0, tidy, ""}},
		"a note leaves the status alone":   {args: []string{"feeds"}, want: result{0, lineFeeds, "feeds" + feedNote}},
		"keeps the file's encoding":        {args: []string{"legacy"}, want: result{0, "\xef\xbb\xbf// \xe4\r\n", ""}},
		"a name that starts with a dash":   {args: []string{"--", "-dash"}, want: result{0, tidy, ""}},
		"writes only what changes":         {args: []string{"--write", "untidy", "tidy"}, wrote: map[string]string{"untidy": tidy}},
		"write carries on after a failure": {args: []string{"--write", "gone", "untidy"}, want: result{2, "", notFound}, wrote: map[string]string{"untidy": tidy}},
		"check lists what would change":    {args: []string{"--check", "untidy", "tidy", "-dash", "--"}, want: usageFailure(`Unknown option "-dash".`)},
		"check after the option end":       {args: []string{"--check", "--", "untidy", "tidy", "-dash"}, want: result{1, "untidy\n-dash\n", ""}},
		"check passes tidy files":          {args: []string{"--check", "tidy"}},
		"check reads stdin":                {args: []string{"--check", "-"}, stdin: untidy, want: result{1, "-\n", ""}},
		"a failure outranks a change":      {args: []string{"--check", "untidy", "gone"}, want: result{2, "untidy\n", notFound}},
		"undecodable file":                 {args: []string{"bad"}, want: result{2, "", "bad: error: Cannot decode file: byte 0x81 is unmapped in Windows-1252.\n"}},
		"undecodable stdin":                {args: []string{"-"}, stdin: "\x81", want: result{2, "", "-: error: Cannot decode file: byte 0x81 is unmapped in Windows-1252.\n"}},
		"no file":                          {want: usageFailure("No input files supplied.")},
		"two files to stdout":              {args: []string{"tidy", "untidy"}, want: usageFailure("Only one file can be printed. Use --write or --check for more than one.")},
		"write and check together":         {args: []string{"--write", "--check", "tidy"}, want: usageFailure("--write and --check cannot be used together.")},
		"write to stdin":                   {args: []string{"--write", "-"}, want: usageFailure("--write needs a file to write to, and - is standard input.")},
		"unknown option":                   {args: []string{"--fix"}, want: usageFailure(`Unknown option "--fix".`)},
		"indents by four spaces":           {args: []string{"-"}, stdin: "if a then\r\nb = 1\r\nendif", want: result{0, "if a then\r\n    b = 1\r\nendif", ""}},
		"another indent width":             {args: []string{"--indent", "2", "-"}, stdin: "if a then\r\nb = 1\r\nendif", want: result{0, "if a then\r\n  b = 1\r\nendif", ""}},
		"indent with no width":             {args: []string{"tidy", "--indent"}, want: usageFailure("--indent needs a whole number from 1 to 100.")},
		"an indent of zero":                {args: []string{"--indent", "0", "tidy"}, want: usageFailure("--indent needs a whole number from 1 to 100.")},
		"an indent too wide":               {args: []string{"--indent", "101", "tidy"}, want: usageFailure("--indent needs a whole number from 1 to 100.")},
		"the widest indent":                {args: []string{"--indent", "100", "tidy"}, want: result{0, tidy, ""}},
		"an indent out of range":           {args: []string{"--indent", "99999999999999999999", "tidy"}, want: usageFailure("--indent needs a whole number from 1 to 100.")},
		"an indent that is no number":      {args: []string{"--indent", "tab", "tidy"}, want: usageFailure("--indent needs a whole number from 1 to 100.")},
		"help":                             {args: []string{"--help"}, want: result{0, usage + "\n", ""}},
		"version":                          {args: []string{"--version"}, want: result{0, "pcm-fmt dev\n", ""}},
	} {
		t.Run(name, func(t *testing.T) {
			got, after := fmtRun(t, files, tc.stdin, tc.args...)
			if got != tc.want {
				t.Errorf("run %q\n got %+v\nwant %+v", tc.args, got, tc.want)
			}
			for name, data := range files {
				if wrote, ok := tc.wrote[name]; ok {
					data = wrote
				}
				if after[name] != data {
					t.Errorf("%s holds %q afterwards, want %q", name, after[name], data)
				}
			}
			if len(after) != len(files) {
				t.Errorf("run %q left other files behind: %v", tc.args, after)
			}
		})
	}
}

func TestAFailedGuaranteeWritesNothing(t *testing.T) {
	const message = "job: error: Formatting line 1 could change what the script does, so nothing was written. This is a fault in pcm-fmt, not in the script.\n"
	broken := func(string, int) (string, []format.Note, error) { return "", nil, &format.GuaranteeError{Line: 1} }
	for _, args := range [][]string{{"job"}, {"--write", "job"}, {"--check", "job"}} {
		path := filepath.Join(t.TempDir(), "job")
		t.Chdir(filepath.Dir(path))
		if err := os.WriteFile(path, []byte(untidy), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr strings.Builder
		if status := run(args, strings.NewReader(""), &stdout, &stderr, broken); status != 2 || stdout.String() != "" || stderr.String() != message {
			t.Errorf("run %q = %d, %q, %q", args, status, stdout.String(), stderr.String())
		}
		if data, _ := os.ReadFile(path); string(data) != untidy {
			t.Errorf("run %q left %q", args, data)
		}
	}
}

func TestWriteReportsAFileItCannotWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "job")
	if err := os.WriteFile(path, []byte(untidy), 0o444); err != nil {
		t.Fatal(err)
	}
	if file, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		file.Close()
		t.Skip("this user can write read-only files")
	}
	var stdout, stderr strings.Builder
	status := run([]string{"--write", path}, nil, &stdout, &stderr, format.Format)
	if status != 2 || !strings.HasPrefix(stderr.String(), path+": error: Cannot write file: ") {
		t.Errorf("run = %d, %q", status, stderr.String())
	}
	if data, _ := os.ReadFile(path); string(data) != untidy {
		t.Errorf("the file holds %q", data)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("a backup was left behind: %v", entries)
	}
}
