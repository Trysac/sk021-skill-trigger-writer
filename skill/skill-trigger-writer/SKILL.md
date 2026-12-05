---
name: skill-trigger-writer
description: "Write and test skill descriptions that actually trigger: draft the frontmatter description, build positive and negative activation cases, and score them. Use when a skill is not invoked or before publishing."
metadata:
  version: "1.0.0"
---

# Skill Trigger Writer

A skill only helps if the agent picks it. The pick is made from the `name` and `description` alone, so the description is the part to get right.

## When to use

- "My skill never gets invoked."
- "Write a description for this skill."
- "Is this description too vague or too long?"
- "Test whether these phrases would trigger my skill."

## When NOT to use

- Measuring whether a skill produces correct results once triggered: use skill-evals.
- Two skills firing on the same request: use skill-overlap-detector to find the collision first.
- Shortening the body of a long SKILL.md: use agent-docs-compressor; this skill works on the description.
- Guaranteed activation: the checks score descriptions heuristically and never call a model.
- Publishing one skill to several agents: use skill-portability for paths and frontmatter fields.

## Flow

1. Read the skill's SKILL.md frontmatter and "When to use" section.
2. Draft the description with the formula in `references/description-formula.md`: action verb, object, 2 to 3 capabilities, then a `Use when` clause. Stay under 250 characters.
3. Write 4 positive phrases (real user wording) and 3 negative phrases (nearby tasks that must NOT trigger) into `tests/triggers.yaml` (format in `references/cases-format.md`).
4. Run `sh scripts/check.sh <skill-dir>`. It scores each phrase by lexical overlap with the description.
5. Fix the description, not the cases, unless a case is unrealistic. Repeat until exit 0.
6. Confirm in the real agent: paste each positive phrase into a fresh session and see if the skill loads. The score is only a pre-check.

## Rules checked

| Rule | Flags |
|---|---|
| R01 | description longer than 250 characters |
| R02 | does not start with an action verb |
| R03 | no `Use when` clause |
| R04 | positive phrase shares no terms with the description |
| R05 | negative phrase overlaps the description too much |
| R06 | generic wording such as "helps with" |

The lite script checks R01 to R05 with unigram overlap. The full CLI (`stw`) adds bigrams, R06 and JSON output.

## Running the script

```
sh scripts/check.sh path/to/skill-dir
```

It prints one line per case (`ok` or `FAIL`, score, phrase) and a final summary. Exit 0 means clean, 1 means findings, 2 means bad input. It reads only the files in the skill folder: no network, no environment variables.

## Accuracy

The score is lexical overlap, not a model of the router. It can pass a description that real agents ignore and fail one that works. Treat it as a smoke test and always confirm in the real agent.

## Limits

Does not call any model, does not edit your SKILL.md, does not guarantee activation. See `references/`.
