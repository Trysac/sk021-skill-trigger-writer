# Cases file

Path: `<skill-dir>/tests/triggers.yaml`. A strict YAML subset:

```yaml
cases:
  - phrase: "write release notes from the changelog"
    expect: activate
  - phrase: "fix my failing unit test"
    expect: no
```

- `expect` is `activate` (also `yes`, `true`) or `no` (also `skip`, `false`).
- Values may be quoted. Comments start with `#`.
- Aim for 4 positives and 3 negatives.
- Use real wording from users, including typos and other languages the skill should serve.
