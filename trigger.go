package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const disclaimer = "Heuristic lexical-overlap score (terms and bigrams). It does not predict whether a real model will activate the skill; confirm in the real agent."

var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an the to of and or for in on at by with without from into is are was were be been am it its this that these those my me i we you your our their
		do does did can could should would will shall may might must please how what when where which who why not no use using used than then so as if but also just any all some
		need want like get got make makes help helps about over under up down out off via per each more most very`) {
		stopwords[w] = true
	}
}

func stem(w string) string {
	n := utf8.RuneCountInString(w)
	switch {
	case strings.HasSuffix(w, "ies") && n > 4:
		return w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "ing") && n > 5:
		return w[:len(w)-3]
	case strings.HasSuffix(w, "ed") && n > 4:
		return w[:len(w)-2]
	case strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") && n > 3:
		return w[:len(w)-1]
	}
	return w
}

// terms returns the stemmed, stopword-free terms of s in order.
func terms(s string) []string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var out []string
	for _, w := range words {
		if utf8.RuneCountInString(w) < 2 || stopwords[w] {
			continue
		}
		out = append(out, stem(w))
	}
	return out
}

func bigrams(ts []string) []string {
	var out []string
	for i := 0; i+1 < len(ts); i++ {
		out = append(out, ts[i]+" "+ts[i+1])
	}
	return out
}

func set(xs []string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// overlap returns the fraction (0..1) of unique items of a present in b, and the missing items.
func overlap(a []string, b map[string]bool) (float64, []string) {
	a = uniq(a)
	if len(a) == 0 {
		return 0, nil
	}
	hit := 0
	var miss []string
	for _, x := range a {
		if b[x] {
			hit++
		} else {
			miss = append(miss, x)
		}
	}
	return float64(hit) / float64(len(a)), miss
}

func jaccard(a, b []string) float64 {
	sa, sb := set(a), set(b)
	if len(sa) == 0 || len(sb) == 0 {
		return 0
	}
	inter := 0
	for x := range sa {
		if sb[x] {
			inter++
		}
	}
	return float64(inter) / float64(len(sa)+len(sb)-inter)
}

type caseResult struct {
	Phrase  string   `json:"phrase"`
	Expect  string   `json:"expect"`
	Score   int      `json:"score"`
	Unigram int      `json:"unigram_pct"`
	Bigram  int      `json:"bigram_pct"`
	OK      bool     `json:"ok"`
	Reason  string   `json:"reason"`
	Missing []string `json:"missing_terms"`
}

type finding struct {
	Rule     string `json:"rule"`
	Case     string `json:"case"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type config struct {
	descMax  int
	minScore int // positives below this fail (R04)
	maxNeg   int // negatives at or above this fail (R05)
	dupJac   float64
}

var actionVerbs = map[string]bool{}

func init() {
	for _, v := range strings.Fields(`add analyze analyse apply audit automate build calculate check clean compare configure convert create debug define deploy design detect diagnose document draft edit enforce estimate evaluate explain extract fix find format generate guide identify implement improve inspect install lint list manage map measure migrate monitor name optimize organize parse plan prepare produce propose publish query read rank refactor release remove rename render report review rewrite run scan score search select set setup simplify sort split summarize suggest sync test track transform translate trim triage update upgrade validate verify write scaffold review outline convert compile compose curate benchmark catalog classify consolidate decide derive draft enrich ensure examine export gather group import inventory investigate label merge normalize pick prioritize profile reconcile record resolve restructure revise schedule screen shorten standardize structure tag tighten trace tune turn walk`) {
		actionVerbs[v] = true
	}
}

var useWhenRe = regexp.MustCompile(`(?i)\buse (this |the )?(skill )?(when|whenever|before|after|if|to)\b|\bwhen the user\b|\btrigger(s|ed)? (when|on)\b`)
var genericRe = regexp.MustCompile(`(?i)\b(helps? (you )?with|assists? with|general[- ]purpose|various tasks|anything|everything|and more|any task|all kinds of|miscellaneous|useful for)\b`)

func isActionVerb(w string) bool {
	w = strings.ToLower(w)
	if actionVerbs[w] {
		return true
	}
	return len(w) > 4 && (strings.HasSuffix(w, "ize") || strings.HasSuffix(w, "ise") || strings.HasSuffix(w, "ify"))
}

func firstWord(s string) string {
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) })
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// descriptionFindings applies R01, R02, R03 and R06 to a description.
func descriptionFindings(desc string, c config) []finding {
	var out []finding
	if n := utf8.RuneCountInString(desc); n > c.descMax {
		out = append(out, finding{"SK021-R01", "(description)", "error", fmt.Sprintf("description has %d characters, limit is %d", n, c.descMax)})
	}
	if w := firstWord(desc); !isActionVerb(w) {
		out = append(out, finding{"SK021-R02", "(description)", "error", fmt.Sprintf("starts with %q, not an action verb (start with a verb such as Write, Review, Measure)", w)})
	}
	if !useWhenRe.MatchString(desc) {
		out = append(out, finding{"SK021-R03", "(description)", "error", "no \"Use when\" clause that says when the skill should trigger"})
	}
	ts := uniq(terms(desc))
	if m := genericRe.FindString(desc); m != "" {
		out = append(out, finding{"SK021-R06", "(description)", "error", fmt.Sprintf("generic wording %q says nothing a router can match", m)})
	} else if len(ts) < 6 {
		out = append(out, finding{"SK021-R06", "(description)", "error", fmt.Sprintf("only %d distinct content terms; name the object, the actions and the triggers", len(ts))})
	}
	return out
}

func pct(f float64) int { return int(f*100 + 0.5) }

func scoreCases(desc string, cases []triggerCase, c config) ([]caseResult, []finding) {
	dt := terms(desc)
	dset, dbi := set(dt), set(bigrams(dt))
	var res []caseResult
	var fs []finding
	for _, tc := range cases {
		ct := terms(tc.Phrase)
		uni, miss := overlap(ct, dset)
		bi := uni
		if len(ct) >= 2 {
			bi, _ = overlap(bigrams(ct), dbi)
		}
		r := caseResult{Phrase: tc.Phrase, Score: pct(0.7*uni + 0.3*bi), Unigram: pct(uni), Bigram: pct(bi), Missing: miss}
		if r.Missing == nil {
			r.Missing = []string{}
		}
		if tc.Expect {
			r.Expect = "activate"
			if len(uniq(ct)) == 0 || r.Unigram == 0 || r.Score < c.minScore {
				msg := fmt.Sprintf("positive case not covered: score %d is below %d; description lacks: %s", r.Score, c.minScore, joinOr(miss))
				if r.Unigram == 0 {
					msg = "positive case shares no terms with the description; description lacks: " + joinOr(miss)
				}
				r.Reason = msg
				fs = append(fs, finding{"SK021-R04", tc.Phrase, "error", msg})
			} else {
				r.OK = true
				r.Reason = fmt.Sprintf("covered: score %d (unigram %d%%, bigram %d%%)", r.Score, r.Unigram, r.Bigram)
			}
		} else {
			r.Expect = "no"
			dup := ""
			for _, p := range cases {
				if p.Expect && jaccard(ct, terms(p.Phrase)) >= c.dupJac {
					dup = p.Phrase
					break
				}
			}
			switch {
			case r.Score >= c.maxNeg:
				r.Reason = fmt.Sprintf("negative case overlaps the description too much: score %d is at or above %d (false-trigger risk)", r.Score, c.maxNeg)
				fs = append(fs, finding{"SK021-R05", tc.Phrase, "error", r.Reason})
			case dup != "":
				r.Reason = fmt.Sprintf("negative case is nearly identical to positive case %q (false-trigger risk)", dup)
				fs = append(fs, finding{"SK021-R05", tc.Phrase, "error", r.Reason})
			default:
				r.OK = true
				r.Reason = fmt.Sprintf("separated: score %d is below %d", r.Score, c.maxNeg)
			}
		}
		res = append(res, r)
	}
	return res, fs
}

func joinOr(xs []string) string {
	if len(xs) == 0 {
		return "(nothing)"
	}
	if len(xs) > 8 {
		xs = xs[:8]
	}
	return strings.Join(xs, ", ")
}

func sortFindings(fs []finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		if fs[i].Rule != fs[j].Rule {
			return fs[i].Rule < fs[j].Rule
		}
		return fs[i].Case < fs[j].Case
	})
}
