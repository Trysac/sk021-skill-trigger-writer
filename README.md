# sk021-skill-trigger-writer

Write and test skill descriptions that trigger. `stw` checks a SKILL.md description against rules and scores positive and negative activation phrases by lexical overlap. Deterministic, offline, stdlib-only Go.

The score is a heuristic: it does not predict whether a real model will activate your skill. Confirm in the real agent. Every report says so.

## Install

```
go build -o stw .      # Go 1.22+, no dependencies
```

Lite skill without compiling anything: copy `skill/skill-trigger-writer/` into your skills folder and run `sh scripts/check.sh <skill-dir>`.

## Usage

```
stw check my-skill/                      # reads my-skill/tests/triggers.yaml if present
stw check my-skill/ --cases cases.yaml --format json
stw suggest my-skill/                    # three description templates to fill in
```

Cases file (a strict YAML subset):

```yaml
cases:
  - phrase: "write release notes from the changelog"
    expect: activate
  - phrase: "fix my failing unit test"
    expect: no
```

Example finding:

```
- SK021-R05 [write the release notes from my changelog file] negative case overlaps the description too much: score 78 is at or above 50 (false-trigger risk)
```

## Rules

R01 description over 250 characters, R02 no leading action verb, R03 no "Use when" clause, R04 positive phrase with too little overlap, R05 negative phrase with too much overlap, R06 generic wording. Details in [docs/rules.md](docs/rules.md).

## Exit codes

0 clean, 1 findings or failed cases, 2 usage or input error (bad flag, missing skill, malformed cases file).

## More

- [docs/usage.md](docs/usage.md) CLI reference and JSON output
- [docs/rules.md](docs/rules.md) rules with examples and the scoring method
- [docs/process-log.md](docs/process-log.md) how this was built
- [skill/](skill/skill-trigger-writer/) the free lite skill

MIT licensed. Reads only the files you name; no network, no environment reads.
