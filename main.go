// Command stw drafts and tests skill descriptions with a deterministic
// lexical-overlap heuristic. No network, no LLM.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const version = "1.0.0"

const usage = `stw - write and test skill descriptions that trigger

Usage:
  stw check <skill-dir> [--cases tests/triggers.yaml] [--format json|md]
  stw suggest <skill-dir> [--format json|md]
  stw --version | --help

Options:
  --cases F           trigger cases (YAML subset); default <skill-dir>/tests/triggers.yaml if present
  --desc-max N        description character limit (default 250)
  --min-score N       positives below this score fail, R04 (default 30)
  --max-neg-score N   negatives at or above this score fail, R05 (default 50)
  --format json|md    output format (default md)

Cases file:
  cases:
    - phrase: "write release notes from the changelog"
      expect: activate        # activate | no

The score is a lexical-overlap heuristic. It does not predict real model activation.
Exit codes: 0 everything covered, 1 findings or failed cases, 2 usage or input error.
`

type options struct {
	format, cases        string
	descMax, minS, maxNg int
	pos                  []string
}

func parseArgs(args []string) (options, error) {
	o := options{format: "md", descMax: 250, minS: 30, maxNg: 50}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			o.pos = append(o.pos, a)
			continue
		}
		name, val, has := a, "", false
		if k := strings.Index(a, "="); k > 0 {
			name, val, has = a[:k], a[k+1:], true
		}
		switch name {
		case "--cases", "--format", "--desc-max", "--min-score", "--max-neg-score":
		default:
			return o, fmt.Errorf("unknown flag %s", name)
		}
		if !has {
			if i+1 >= len(args) {
				return o, fmt.Errorf("%s needs a value", name)
			}
			i++
			val = args[i]
		}
		num := func(dst *int) error {
			n, err := strconv.Atoi(val)
			if err != nil || n < 0 {
				return fmt.Errorf("%s needs a non-negative integer, got %q", name, val)
			}
			*dst = n
			return nil
		}
		var err error
		switch name {
		case "--cases":
			o.cases = val
		case "--format":
			if val != "json" && val != "md" {
				err = fmt.Errorf("--format must be json or md, got %q", val)
			}
			o.format = val
		case "--desc-max":
			err = num(&o.descMax)
		case "--min-score":
			err = num(&o.minS)
		case "--max-neg-score":
			err = num(&o.maxNg)
		}
		if err != nil {
			return o, err
		}
	}
	return o, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "--version":
		fmt.Fprintln(stdout, "stw "+version)
		return 0
	}
	cmd := args[0]
	o, err := parseArgs(args[1:])
	if err != nil {
		fmt.Fprintln(stderr, "stw: "+err.Error())
		return 2
	}
	if cmd != "check" && cmd != "suggest" {
		fmt.Fprintf(stderr, "stw: unknown command %q\n%s", cmd, usage)
		return 2
	}
	if len(o.pos) != 1 {
		fmt.Fprintf(stderr, "stw: %s needs exactly one skill directory\n", cmd)
		return 2
	}
	d, err := loadSkill(o.pos[0])
	if err != nil {
		fmt.Fprintln(stderr, "stw: "+err.Error())
		return 2
	}
	cfg := config{descMax: o.descMax, minScore: o.minS, maxNeg: o.maxNg, dupJac: 0.6}
	if cmd == "suggest" {
		writeSuggest(stdout, d, suggestTemplates(d, cfg), o.format)
		return 0
	}
	cases, err := loadCases(o)
	if err != nil {
		fmt.Fprintln(stderr, "stw: "+err.Error())
		return 2
	}
	rep := buildReport(d, cases, cfg)
	writeCheck(stdout, rep, o.format)
	if len(rep.Findings) > 0 {
		return 1
	}
	return 0
}

func loadCases(o options) ([]triggerCase, error) {
	path := o.cases
	explicit := path != ""
	if !explicit {
		path = o.pos[0] + "/tests/triggers.yaml"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !explicit && os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("cannot read cases file %s: %v", path, err)
	}
	cs, err := parseCases(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %v", strings.ReplaceAll(path, "\\", "/"), err)
	}
	return cs, nil
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
