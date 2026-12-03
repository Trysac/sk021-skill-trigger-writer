package main

import (
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"
)

type checkReport struct {
	Skill       string       `json:"skill"`
	Description string       `json:"description"`
	Chars       int          `json:"chars"`
	Method      string       `json:"method"`
	Disclaimer  string       `json:"disclaimer"`
	Score       *int         `json:"score"`
	Passed      int          `json:"cases_passed"`
	Total       int          `json:"cases_total"`
	Cases       []caseResult `json:"cases"`
	Findings    []finding    `json:"findings"`
	Suggestions []string     `json:"suggestions"`
}

func buildReport(d *skillDoc, cases []triggerCase, c config) *checkReport {
	r := &checkReport{Skill: d.Name, Description: d.Description, Chars: utf8.RuneCountInString(d.Description),
		Method: "lexical overlap: unigram 70%, bigram 30%", Disclaimer: disclaimer, Cases: []caseResult{}}
	fs := descriptionFindings(d.Description, c)
	res, cf := scoreCases(d.Description, cases, c)
	fs = append(fs, cf...)
	sortFindings(fs)
	r.Cases = append(r.Cases, res...)
	r.Total = len(res)
	for _, x := range res {
		if x.OK {
			r.Passed++
		}
	}
	if r.Total > 0 {
		s := r.Passed * 100 / r.Total
		r.Score = &s
	}
	r.Findings = append([]finding{}, fs...)
	r.Suggestions = []string{}
	seen := map[string]bool{}
	for _, f := range r.Findings {
		if s := fix[f.Rule]; s != "" && !seen[f.Rule] {
			seen[f.Rule] = true
			r.Suggestions = append(r.Suggestions, f.Rule+": "+s)
		}
	}
	return r
}

var fix = map[string]string{
	"SK021-R01": "cut examples and synonyms; keep verb, object and the Use when clause within the limit",
	"SK021-R02": "start the description with an action verb (Write, Review, Measure, Generate)",
	"SK021-R03": "add a clause starting with Use when that names the situations that should trigger the skill",
	"SK021-R04": "add the missing words from the positive phrase to the description, or drop an unrealistic case",
	"SK021-R05": "make the description more specific, or add a boundary so the negative phrase scores lower",
	"SK021-R06": "replace generic wording with the concrete object, actions and triggers",
}

func writeJSON(w io.Writer, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	w.Write(append(b, '\n'))
}

func writeCheck(w io.Writer, r *checkReport, format string) {
	if format == "json" {
		writeJSON(w, r)
		return
	}
	fmt.Fprintf(w, "# Trigger check: %s\n\n> %s\n\n", r.Skill, r.Disclaimer)
	fmt.Fprintf(w, "Description (%d chars): %s\n\n", r.Chars, r.Description)
	if r.Score != nil {
		fmt.Fprintf(w, "Cases passed: %d/%d (score %d)\n\n", r.Passed, r.Total, *r.Score)
		fmt.Fprintln(w, "| result | expect | score | case | reason |")
		fmt.Fprintln(w, "|---|---|---:|---|---|")
		for _, c := range r.Cases {
			res := "FAIL"
			if c.OK {
				res = "ok"
			}
			fmt.Fprintf(w, "| %s | %s | %d | %s | %s |\n", res, c.Expect, c.Score, c.Phrase, c.Reason)
		}
		fmt.Fprintln(w)
	} else {
		fmt.Fprint(w, "No cases file found; only description rules were checked.\n\n")
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No findings.")
		return
	}
	fmt.Fprintln(w, "## Findings")
	for _, f := range r.Findings {
		fmt.Fprintf(w, "- %s [%s] %s\n", f.Rule, f.Case, f.Message)
	}
	fmt.Fprintln(w, "\n## Suggestions")
	for _, s := range r.Suggestions {
		fmt.Fprintf(w, "- %s\n", s)
	}
}

func writeSuggest(w io.Writer, d *skillDoc, ts []template, format string) {
	if format == "json" {
		writeJSON(w, map[string]any{"skill": d.Name, "disclaimer": disclaimer, "templates": ts})
		return
	}
	fmt.Fprintf(w, "# Description templates: %s\n\n> %s\n\nFill the <placeholders>, then run `stw check` with your cases.\n\n", d.Name, disclaimer)
	for i, t := range ts {
		fmt.Fprintf(w, "%d. %s (%d chars)\n\n   %s\n\n", i+1, t.Name, t.Chars, t.Text)
		for _, f := range t.Findings {
			fmt.Fprintf(w, "   - %s %s\n", f.Rule, f.Message)
		}
	}
}
