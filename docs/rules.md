# Rules

| Id | Flags | Default |
|---|---|---|
| SK021-R01 | description too long | 250 characters |
| SK021-R02 | does not start with an action verb | verb list |
| SK021-R03 | no "Use when" clause | pattern |
| SK021-R04 | positive phrase not covered | score below 30, or no shared terms |
| SK021-R05 | negative phrase too close | score 50 or more, or near-identical to a positive |
| SK021-R06 | generic wording or too few distinct terms | fewer than 6 terms |

## Scoring

Phrase and description are lowercased, split into terms, stopwords removed and plural endings trimmed. Score = 0.7 x unigram overlap + 0.3 x bigram overlap, in percent, where overlap is the share of the phrase's terms found in the description.

- A positive passes when its score is at least `--min-score` and it shares at least one term (R04 otherwise). The reason lists the missing terms.
- A negative passes when its score is below `--max-neg-score` (R05 otherwise). A negative whose terms are almost the same as a positive's (Jaccard 0.6 or more) is also R05.

## Examples

- R03: `Write release notes from a changelog.` -> add `Use when the user asks for release notes.`
- R04: phrase `debug my kubernetes ingress controller` against a release-notes skill -> no shared terms; drop the case or widen the description.
- R05: negative `write the release notes from my changelog file` -> too close to the skill's own job; the case is probably a real positive, or the description lacks a boundary.

## Limits

Lexical overlap is a proxy. A real router may weigh meaning, names and context. Passing here does not mean activation; failing here does not mean the skill never triggers.
