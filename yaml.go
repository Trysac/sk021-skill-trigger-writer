package main

import (
	"fmt"
	"strings"
)

type triggerCase struct {
	Phrase string
	Expect bool // true = must activate
	Line   int
	hasExp bool
}

// parseCases reads the small YAML subset used for trigger cases:
//
//	cases:
//	  - phrase: "write my commit message"
//	    expect: activate     # activate | no
//
// Anything else is an error, reported with its line number.
func parseCases(src string) ([]triggerCase, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	var cases []triggerCase
	var cur *triggerCase
	seenHeader := false
	flush := func(line int) error {
		if cur == nil {
			return nil
		}
		if cur.Phrase == "" {
			return fmt.Errorf("line %d: case without a phrase", cur.Line)
		}
		if !cur.hasExp {
			return fmt.Errorf("line %d: case %q has no expect", cur.Line, cur.Phrase)
		}
		cases = append(cases, *cur)
		cur = nil
		return nil
	}
	for i, raw := range strings.Split(src, "\n") {
		ln := i + 1
		line := stripComment(raw)
		if strings.TrimSpace(line) == "" {
			continue
		}
		t := strings.TrimSpace(line)
		switch {
		case t == "cases:" && !strings.HasPrefix(line, " "):
			seenHeader = true
		case !seenHeader:
			return nil, fmt.Errorf("line %d: expected \"cases:\" at the top, got %q", ln, t)
		case strings.HasPrefix(t, "- "):
			if err := flush(ln); err != nil {
				return nil, err
			}
			cur = &triggerCase{Line: ln}
			if err := setField(cur, strings.TrimSpace(t[2:]), ln); err != nil {
				return nil, err
			}
		default:
			if cur == nil {
				return nil, fmt.Errorf("line %d: field outside a case: %q", ln, t)
			}
			if err := setField(cur, t, ln); err != nil {
				return nil, err
			}
		}
	}
	if !seenHeader {
		return nil, fmt.Errorf("no \"cases:\" key found")
	}
	if err := flush(0); err != nil {
		return nil, err
	}
	return cases, nil
}

func setField(c *triggerCase, kv string, ln int) error {
	k := strings.Index(kv, ":")
	if k <= 0 {
		return fmt.Errorf("line %d: expected key: value, got %q", ln, kv)
	}
	key, val := strings.TrimSpace(kv[:k]), strings.TrimSpace(kv[k+1:])
	val, err := unquote(val, ln)
	if err != nil {
		return err
	}
	switch key {
	case "phrase":
		c.Phrase = val
	case "expect":
		switch strings.ToLower(val) {
		case "activate", "yes", "true":
			c.Expect = true
		case "no", "skip", "false":
			c.Expect = false
		default:
			return fmt.Errorf("line %d: expect must be activate or no, got %q", ln, val)
		}
		c.hasExp = true
	default:
		return fmt.Errorf("line %d: unknown field %q (use phrase and expect)", ln, key)
	}
	return nil
}

func unquote(v string, ln int) (string, error) {
	if v == "" {
		return "", nil
	}
	if v[0] == '"' || v[0] == '\'' {
		if len(v) < 2 || v[len(v)-1] != v[0] {
			return "", fmt.Errorf("line %d: unterminated quote in %s", ln, v)
		}
		return v[1 : len(v)-1], nil
	}
	return v, nil
}

func stripComment(l string) string {
	inQ := byte(0)
	for i := 0; i < len(l); i++ {
		c := l[i]
		switch {
		case inQ != 0:
			if c == inQ {
				inQ = 0
			}
		case c == '"' || c == '\'':
			inQ = c
		case c == '#' && (i == 0 || l[i-1] == ' '):
			return l[:i]
		}
	}
	return l
}
