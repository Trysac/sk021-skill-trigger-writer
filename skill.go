package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type skillDoc struct {
	Name, Description, Body string
}

func loadSkill(dir string) (*skillDoc, error) {
	p := filepath.Join(dir, "SKILL.md")
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", filepath.ToSlash(p), err)
	}
	src := strings.ReplaceAll(strings.TrimPrefix(string(data), "\xef\xbb\xbf"), "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		return nil, fmt.Errorf("%s has no frontmatter (missing opening ---)", filepath.ToSlash(p))
	}
	rest := src[4:]
	var lines []string
	body, closed := "", false
	pos := 0
	for _, l := range strings.SplitAfter(rest, "\n") {
		if strings.TrimRight(l, "\n") == "---" {
			body, closed = rest[pos+len(l):], true
			break
		}
		lines = append(lines, strings.TrimRight(l, "\n"))
		pos += len(l)
	}
	if !closed {
		return nil, fmt.Errorf("%s frontmatter is not closed (missing ---)", filepath.ToSlash(p))
	}
	d := &skillDoc{Body: body}
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		k := strings.Index(l, ":")
		if k <= 0 || l[0] == ' ' || l[0] == '\t' {
			continue
		}
		key, val := l[:k], strings.TrimSpace(l[k+1:])
		if key != "name" && key != "description" {
			continue
		}
		switch {
		case val == ">" || val == "|" || val == ">-" || val == "|-":
			var parts []string
			for i+1 < len(lines) && (lines[i+1] == "" || lines[i+1][0] == ' ' || lines[i+1][0] == '\t') {
				i++
				parts = append(parts, strings.TrimSpace(lines[i]))
			}
			val = strings.TrimSpace(strings.Join(parts, " "))
		case len(val) >= 1 && (val[0] == '"' || val[0] == '\''):
			if len(val) < 2 || val[len(val)-1] != val[0] {
				return nil, fmt.Errorf("%s: unterminated quote in %s", filepath.ToSlash(p), key)
			}
			val = val[1 : len(val)-1]
		}
		if key == "name" {
			d.Name = val
		} else {
			d.Description = val
		}
	}
	if d.Description == "" {
		return nil, fmt.Errorf("%s has no description in its frontmatter", filepath.ToSlash(p))
	}
	return d, nil
}
