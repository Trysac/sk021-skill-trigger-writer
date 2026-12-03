# Usage

## Commands

```
stw check <skill-dir> [--cases FILE] [--format json|md] [--desc-max N] [--min-score N] [--max-neg-score N]
stw suggest <skill-dir> [--format json|md]
stw --version | --help
```

`<skill-dir>` is a folder with a SKILL.md. Cases are read from `--cases`, or from `<skill-dir>/tests/triggers.yaml` when it exists. Without cases only the description rules run. An explicit `--cases` file that is missing is an input error (exit 2).

## Flags

| Flag | Default | Rule |
|---|---|---|
| `--desc-max N` | 250 | R01, characters |
| `--min-score N` | 30 | R04, positive phrases below this fail |
| `--max-neg-score N` | 50 | R05, negative phrases at or above this fail |
| `--format` | md | json or md |

## Cases file

```yaml
cases:
  - phrase: "write release notes from the changelog"
    expect: activate      # activate | yes | true
  - phrase: "fix my failing unit test"
    expect: no            # no | skip | false
```

Strict subset: a `cases:` header, `- phrase:` items, an `expect:` per item, quoted or bare values, `#` comments. Anything else exits 2 with the line number.

## JSON (check)

Fields: `skill`, `description`, `chars`, `method`, `disclaimer`, `score` (percent of cases passed, null without cases), `cases_passed`, `cases_total`, `cases[]` (`phrase`, `expect`, `score`, `unigram_pct`, `bigram_pct`, `ok`, `reason`, `missing_terms`), `findings[]` (`rule`, `case`, `severity`, `message`), `suggestions[]`.

## Suggest

`stw suggest` builds three description templates from the skill name, its H2 headings and its "When to use" bullets. They are starting points with placeholders, checked against R01 to R06. It never rewrites your file.

## Determinism

Same input gives the same bytes: findings are sorted by rule then case, no timestamps, no network, no environment reads.

## Related

- sk019-skill-context-budget measures what descriptions cost per turn.
