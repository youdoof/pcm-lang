package main_test

import "testing"

func TestLintConditionSingleEquals(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "cond-eq", "if slotsPacked = 4 then\n    packed = true\nendif\n")
	checkRun(t, dir, []string{"cond-eq"},
		"cond-eq:1: error: This condition uses a single = where PCM compares with ==. Replace = with ==. [single-equals-in-condition]\n", "", 1)
}

func TestLintConditionUntilSingleEquals(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "cond-until", "count = 0\nrepeat\n    count = count + 1\nuntil count = 3\n")
	checkRun(t, dir, []string{"cond-until"},
		"cond-until:4: error: This condition uses a single = where PCM compares with ==. Replace = with ==. [single-equals-in-condition]\n", "", 1)
}

func TestLintConditionEqualsStaysQuiet(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "cond-ok", "if slotsPacked == 4 then\n    packed = true\nendif\n")
	checkRun(t, dir, []string{"cond-ok"}, "", "", 0)
}
