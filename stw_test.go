package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exec(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func checkJSON(t *testing.T, dir string, extra ...string) (int, checkReport) {
	t.Helper()
	args := append([]string{"check", dir, "--format", "json"}, extra...)
	code, out, errs := exec(t, args...)
	var r checkReport
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("bad json (%v): %q stderr=%q", err, out, errs)
	}
	return code, r
}

func hasRule(r checkReport, rule string) bool {
	for _, f := range r.Findings {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

// --- unit tests

func TestStemAndTerms(t *testing.T) {
	got := strings.Join(terms("Writing the release notes"), " ")
	if !strings.Contains(got, "release") || strings.Contains(got, " the ") {
		t.Fatalf("terms: %q", got)
	}
	if stem("notes") != stem("note") {
		t.Fatalf("stem mismatch %q %q", stem("notes"), stem("note"))
	}
}

func TestBigrams(t *testing.T) {
	if b := bigrams([]string{"a", "b", "c"}); len(b) != 2 {
		t.Fatalf("%v", b)
	}
	if b := bigrams([]string{"a"}); len(b) != 0 {
		t.Fatalf("%v", b)
	}
}

func TestParseCasesOK(t *testing.T) {
	cs, err := parseCases("# c\ncases:\n  - phrase: \"a b\"\n    expect: activate\n  - phrase: 'c d'\n    expect: no # inline\n")
	if err != nil || len(cs) != 2 || !cs[0].Expect || cs[1].Expect || cs[1].Phrase != "c d" {
		t.Fatalf("%+v %v", cs, err)
	}
}

func TestParseCasesErrors(t *testing.T) {
	bad := []string{
		"cases:\n  - phrase: \"open\n    expect: no\n",
		"cases:\n  - phrase: x\n    expect: maybe\n",
		"cases:\n  - expect: no\n",
		"nothing: here\n",
		"cases:\n  - phrase: x\n",
	}
	for _, b := range bad {
		if _, err := parseCases(b); err == nil {
			t.Errorf("expected error for %q", b)
		}
	}
}

func TestParseArgsErrors(t *testing.T) {
	for _, a := range [][]string{{"--bogus"}, {"--format", "xml"}, {"--desc-max", "x"}, {"--cases"}, {"--min-score", "-1"}} {
		if _, err := parseArgs(a); err == nil {
			t.Errorf("expected error for %v", a)
		}
	}
	o, err := parseArgs([]string{"d", "--desc-max=100", "--min-score", "40"})
	if err != nil || o.descMax != 100 || o.minS != 40 || len(o.pos) != 1 {
		t.Fatalf("%+v %v", o, err)
	}
}

func TestOverlapScoring(t *testing.T) {
	cfg := config{descMax: 250, minScore: 30, maxNeg: 50, dupJac: 0.6}
	res, fs := scoreCases("Write release notes from a changelog. Use when the user asks for release notes.",
		[]triggerCase{{Phrase: "write release notes", Expect: true, Line: 1}}, cfg)
	if len(res) != 1 || !res[0].OK || len(fs) != 0 {
		t.Fatalf("%+v %+v", res, fs)
	}
}

func TestDescriptionRulesUnit(t *testing.T) {
	cfg := config{descMax: 250, minScore: 30, maxNeg: 50, dupJac: 0.6}
	fs := descriptionFindings("Helps with code.", cfg)
	rules := map[string]bool{}
	for _, f := range fs {
		rules[f.Rule] = true
	}
	for _, r := range []string{"SK021-R02", "SK021-R03", "SK021-R06"} {
		if !rules[r] {
			t.Errorf("missing %s in %+v", r, fs)
		}
	}
	if fs := descriptionFindings("Write release notes from a changelog. Use when the user asks for release notes.", cfg); hasR(fs, "SK021-R01") {
		t.Error("unexpected R01")
	}
}

func hasR(fs []finding, rule string) bool {
	for _, f := range fs {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

func TestLoadSkillErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := loadSkill(dir); err == nil {
		t.Fatal("missing SKILL.md must error")
	}
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: a\n---\nbody"), 0o644)
	if _, err := loadSkill(dir); err == nil {
		t.Fatal("missing description must error")
	}
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: a\ndescription: \"open\n---\n"), 0o644)
	if _, err := loadSkill(dir); err == nil {
		t.Fatal("unterminated quote must error")
	}
}

func TestSuggestTemplatesUnit(t *testing.T) {
	d, err := loadSkill("testdata/good")
	if err != nil {
		t.Fatal(err)
	}
	ts := suggestTemplates(d, config{descMax: 250, minScore: 30, maxNeg: 50, dupJac: 0.6})
	if len(ts) != 3 {
		t.Fatalf("templates: %d", len(ts))
	}
	for _, x := range ts {
		if !strings.Contains(strings.ToLower(x.Text), "use when") {
			t.Errorf("template without use when: %q", x.Text)
		}
	}
}

func TestSortFindingsStable(t *testing.T) {
	fs := []finding{{Rule: "SK021-R05", Case: "b"}, {Rule: "SK021-R01", Case: "z"}, {Rule: "SK021-R05", Case: "a"}}
	sortFindings(fs)
	if fs[0].Rule != "SK021-R01" || fs[1].Case != "a" {
		t.Fatalf("%+v", fs)
	}
}

// --- rule fixtures: positive and negative per rule (spec cases)

func TestR01Positive(t *testing.T) { // 300+ chars
	code, r := checkJSON(t, "testdata/long")
	if code != 1 || !hasRule(r, "SK021-R01") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
}

func TestR01Negative(t *testing.T) {
	_, r := checkJSON(t, "testdata/good")
	if hasRule(r, "SK021-R01") {
		t.Fatal("unexpected R01")
	}
}

func TestR02Positive(t *testing.T) {
	_, r := checkJSON(t, "testdata/generic")
	if !hasRule(r, "SK021-R02") {
		t.Fatalf("%+v", r.Findings)
	}
}

func TestR03PositiveNegative(t *testing.T) { // no "Use when"
	code, r := checkJSON(t, "testdata/no-usewhen")
	if code != 1 || !hasRule(r, "SK021-R03") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
	_, r = checkJSON(t, "testdata/good")
	if hasRule(r, "SK021-R03") {
		t.Fatal("unexpected R03")
	}
}

func TestR04PositiveNegative(t *testing.T) { // positive with no shared terms
	code, r := checkJSON(t, "testdata/pos-no-overlap")
	if code != 1 || !hasRule(r, "SK021-R04") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
	_, r = checkJSON(t, "testdata/good")
	if hasRule(r, "SK021-R04") {
		t.Fatal("unexpected R04")
	}
}

func TestR05PositiveNegative(t *testing.T) { // near-identical negative
	code, r := checkJSON(t, "testdata/neg-dup")
	if code != 1 || !hasRule(r, "SK021-R05") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
	_, r = checkJSON(t, "testdata/good")
	if hasRule(r, "SK021-R05") {
		t.Fatal("unexpected R05")
	}
}

func TestR06Positive(t *testing.T) {
	_, r := checkJSON(t, "testdata/generic")
	if !hasRule(r, "SK021-R06") {
		t.Fatalf("%+v", r.Findings)
	}
}

// --- e2e

func TestE2EGoodExitZero(t *testing.T) {
	code, r := checkJSON(t, "testdata/good")
	if code != 0 || len(r.Findings) != 0 || r.Total != 7 || r.Passed != 7 {
		t.Fatalf("code=%d %+v", code, r)
	}
}

func TestE2EMalformedYAMLExit2(t *testing.T) {
	code, _, errs := exec(t, "check", "testdata/bad-yaml")
	if code != 2 || !strings.Contains(errs, "line 2") {
		t.Fatalf("code=%d err=%s", code, errs)
	}
}

func TestE2ENoCasesFileOnlyDescription(t *testing.T) {
	code, out, _ := exec(t, "check", "testdata/nocases")
	if code != 0 || !strings.Contains(out, "only description rules") {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestE2EExplicitMissingCasesExit2(t *testing.T) {
	code, _, _ := exec(t, "check", "testdata/good", "--cases", "testdata/nope.yaml")
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
}

func TestE2EExplicitCases(t *testing.T) {
	code, r := checkJSON(t, "testdata/nocases", "--cases", "testdata/neg-dup/tests/triggers.yaml")
	if code != 1 || !hasRule(r, "SK021-R05") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
}

func TestE2EDeterminism(t *testing.T) {
	for _, d := range []string{"testdata/good", "testdata/neg-dup", "testdata/generic"} {
		_, a, _ := exec(t, "check", d, "--format", "json")
		_, b, _ := exec(t, "check", d, "--format", "json")
		if a != b || a == "" {
			t.Fatalf("%s: outputs differ", d)
		}
	}
}

func TestE2EDisclaimerAndMarkdown(t *testing.T) {
	_, out, _ := exec(t, "check", "testdata/neg-dup")
	if !strings.Contains(out, "does not predict") || !strings.Contains(out, "SK021-R05") || !strings.Contains(out, "## Suggestions") {
		t.Fatal(out)
	}
	_, js, _ := exec(t, "check", "testdata/good", "--format", "json")
	if !strings.Contains(js, "disclaimer") {
		t.Fatal(js)
	}
}

func TestE2ESuggest(t *testing.T) {
	code, out, _ := exec(t, "suggest", "testdata/good")
	if code != 0 || !strings.Contains(out, "Use when") {
		t.Fatalf("code=%d %s", code, out)
	}
	code, out, _ = exec(t, "suggest", "testdata/good", "--format", "json")
	var v map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &v) != nil || v["templates"] == nil {
		t.Fatalf("code=%d %s", code, out)
	}
}

func TestE2EUsageErrors(t *testing.T) {
	cases := [][]string{{}, {"check"}, {"check", "nope-missing"}, {"check", "--bogus", "x"}, {"frobnicate", "x"},
		{"check", "testdata/good", "--format", "xml"}, {"check", "a", "b"}}
	for _, c := range cases {
		if code, _, _ := exec(t, c...); code != 2 {
			t.Errorf("%v: code %d want 2", c, code)
		}
	}
}

func TestE2EVersionHelp(t *testing.T) {
	if c, out, _ := exec(t, "--version"); c != 0 || !strings.HasPrefix(out, "stw ") {
		t.Fatal(out)
	}
	if c, out, _ := exec(t, "--help"); c != 0 || !strings.Contains(out, "stw check") {
		t.Fatal(out)
	}
}

func TestE2EThresholdFlags(t *testing.T) {
	code, r := checkJSON(t, "testdata/long", "--desc-max", "500")
	if code != 0 || hasRule(r, "SK021-R01") {
		t.Fatalf("code=%d %+v", code, r.Findings)
	}
}
