# Architecture

## Overview

`skill-trigger-writer` (`sk021`) is a zero-dependency Go command-line tool. Write and test skill descriptions that trigger. `stw` checks a SKILL.md description against rules and scores positive and negative activation phrases by lexical overlap. Deterministic, offline, stdlib-only Go.

## Components

| Path | Role |
|---|---|
| `*.go` (root) | Package `main`: `main.go`, `report.go`, `skill.go`, `suggest.go`, `trigger.go`, `yaml.go`. |
| `testdata/` | Fixtures for unit and end-to-end tests. |
| `skill/` | Agent skill (`SKILL.md` and helper scripts) that wraps the CLI. |

Rules are identified as `SK021-Rnn`; [rules.md](rules.md) lists them and [usage.md](usage.md) shows
the commands, flags and exit codes.
