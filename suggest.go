package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type template struct {
	Name        string    `json:"name"`
	Text        string    `json:"text"`
	Chars       int       `json:"chars"`
	Findings    []finding `json:"findings"`
	Placeholder bool      `json:"has_placeholders"`
}

var skipHeadings = map[string]bool{"when to use": true, "limits": true, "output": true, "flow": true, "accuracy": true, "how to run": true, "running the script": true, "usage": true, "output format": true}

func bodyInfo(body string) (caps, triggers []string) {
	inWhen := false
	for _, l := range strings.Split(body, "\n") {
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "#"):
			h := strings.ToLower(strings.TrimSpace(strings.TrimLeft(t, "#")))
			inWhen = strings.Contains(h, "when to use") || strings.Contains(h, "triggers")
			if strings.HasPrefix(t, "##") && !strings.HasPrefix(t, "###") && !skipHeadings[h] && !inWhen && len(caps) < 3 {
				caps = append(caps, strings.ToLower(strings.TrimSpace(strings.TrimLeft(t, "#"))))
			}
		case inWhen && strings.HasPrefix(t, "- "):
			s := strings.Trim(strings.TrimSpace(t[2:]), "\"'.?")
			if s != "" && len(triggers) < 3 {
				triggers = append(triggers, strings.ToLower(s[:1])+s[1:])
			}
		}
	}
	return
}

func suggestTemplates(d *skillDoc, c config) []template {
	caps, trig := bodyInfo(d.Body)
	verb := firstWord(d.Description)
	if !isActionVerb(verb) {
		verb = "Handle"
	}
	verb = strings.ToUpper(verb[:1]) + strings.ToLower(verb[1:])
	obj := strings.ReplaceAll(d.Name, "-", " ")
	if obj == "" {
		obj = "<object>"
	}
	ph := false
	pick := func(xs []string, i int, def string) string {
		if i < len(xs) {
			return xs[i]
		}
		ph = true
		return def
	}
	mk := func(name, text string) template {
		t := template{Name: name, Text: text, Placeholder: ph}
		if utf8.RuneCountInString(text) > c.descMax {
			r := []rune(text)
			t.Text = string(r[:c.descMax])
		}
		t.Chars = utf8.RuneCountInString(t.Text)
		t.Findings = descriptionFindings(t.Text, c)
		sortFindings(t.Findings)
		if t.Findings == nil {
			t.Findings = []finding{}
		}
		ph = false
		return t
	}
	var out []template
	out = append(out, mk("verb-object-triggers", fmt.Sprintf("%s %s: %s, %s and %s. Use when %s or %s.", verb, obj,
		pick(caps, 0, "<capability 1>"), pick(caps, 1, "<capability 2>"), pick(caps, 2, "<capability 3>"),
		pick(trig, 0, "<user phrase 1>"), pick(trig, 1, "<user phrase 2>"))))
	out = append(out, mk("verb-object-user-asks", fmt.Sprintf("%s %s and check the result. Use when the user asks to %s, %s, or before publishing.", verb, obj,
		pick(trig, 0, "<user phrase 1>"), pick(trig, 1, "<user phrase 2>"))))
	out = append(out, mk("verb-object-boundary", fmt.Sprintf("%s %s. Use when %s. Not for %s.", verb, obj,
		pick(trig, 0, "<user phrase 1>"), pick(nil, 0, "<nearby task that must not trigger>"))))
	return out
}
