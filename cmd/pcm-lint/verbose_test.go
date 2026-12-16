package main_test

import "testing"

func TestLintVerboseCleanFile(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "clean.para", "if ready then\nmessage(ready)\nendif\n")
	want := "clean.para: note: Coverage: read 3 lines; skipped 0 with unclosed quoting.\n" +
		"clean.para: note: Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.\n"
	checkRun(t, dir, []string{"-v", "clean.para"}, want, "", 0)
	checkRun(t, dir, []string{"--verbose", "clean.para"}, want, "", 0)
	// Default mode stays byte-identical silent.
	checkRun(t, dir, []string{"clean.para"}, "", "", 0)
}

func TestLintVerboseRejectsTheVeSpelling(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "job", "message(\"ready\")\n")
	checkRun(t, dir, []string{"-ve", "job"}, "",
		"Unknown option \"-ve\".\nUsage: pcm-lint [--external-params] [--extra-warnings] [--verbose] [--help] [--version] [--] FILE...\n", 2)
}

func TestLintVerboseAfterEndOfOptionsIsAFileName(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "-v", "if ready then\n")
	checkRun(t, dir, []string{"--", "-v"}, "-v:1: error: Missing endif for this if block. [unclosed-block]\n", "", 1)
}

func TestLintVerboseSkippedAndDroppedAndNonPCMAndEmpty(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "skipped.para", "if ready then\nmessage(\"unclosed\nendif\n")
	writeScript(t, dir, "dropped.para", "if a then\nfor b = 1 to 2\nendif\nnext b\n")
	writeScript(t, dir, "not-pcm.txt", "Dear colleague,\nPlease review the attached report.\n")
	writeScript(t, dir, "empty.txt", "")
	checkRun(t, dir, []string{"-v", "skipped.para"},
		"skipped.para:2: error: This string literal has no closing quote. [unterminated-string]\n"+
			"skipped.para: note: Coverage: read 3 lines; skipped 1 with unclosed quoting.\n"+
			"skipped.para: note: Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.\n", "", 1)
	checkRun(t, dir, []string{"-v", "dropped.para"},
		"dropped.para:3: error: This endif closes the for block opened at line 2. Close each block with its own closing keyword. [stray-closer]\n"+
			"dropped.para:4: error: This next closes the if block opened at line 1. Close each block with its own closing keyword. [stray-closer]\n"+
			"dropped.para: note: Coverage: read 4 lines; skipped 0 with unclosed quoting.\n"+
			"dropped.para: note: Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.\n"+
			"dropped.para: note: Coverage: dropped 2 blocks as uncertain.\n", "", 1)
	checkRun(t, dir, []string{"-v", "not-pcm.txt"},
		// The prose lines form no expression, so quirk 37's value-slot
		// error reports each; the notes still name the file unrecognized.
		"not-pcm.txt:1: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"+
			"not-pcm.txt:2: error: This command line does not form one expression. Write one expression, such as a call like message(\"ready\"). [malformed-value]\n"+
			"not-pcm.txt: note: Coverage: read 2 lines; skipped 0 with unclosed quoting.\n"+
			"not-pcm.txt: note: Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.\n"+
			"not-pcm.txt: note: No PCM block keywords or assignments recognized in this file.\n", "", 1)
	checkRun(t, dir, []string{"-v", "empty.txt"},
		"empty.txt: note: Coverage: read 0 lines; skipped 0 with unclosed quoting.\n", "", 0)
}

func TestLintVerboseCombinesWithOtherFlags(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "adv.para", "x = y\ngoto done\ndone:\n")
	// The advisory's own note precedes the coverage notes; the jump at line
	// 2 suppresses nothing here, so the only notes are the coverage ones.
	checkRun(t, dir, []string{"-e", "-v", "adv.para"},
		"adv.para:1: advisory: This script may read y before assigning it. Check that a value is available when this line runs. [external-parameter-read]\n"+
			"adv.para: note: Coverage: read 3 lines; skipped 0 with unclosed quoting.\n"+
			"adv.para: note: Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.\n", "", 0)
	writeScript(t, dir, "warn.para", "mode = \"true\"\n")
	// The finding comes first; -x findings and their order are unchanged.
	checkRun(t, dir, []string{"-x", "-v", "warn.para"},
		"warn.para:1: warning: The parameter holds the text \"true\", not a Boolean. Use true or false without quotes. [quoted-boolean]\n"+
			"warn.para: note: Coverage: read 1 line; skipped 0 with unclosed quoting.\n"+
			"warn.para: note: Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.\n", "", 0)
}
