#!/bin/sh
# Lite trigger check. Usage: sh check.sh <skill-dir>
# Scores positive and negative phrases against the SKILL.md description by
# unigram overlap. Heuristic only: confirm in the real agent.
# Exit 0 clean, 1 findings, 2 input error.
set -eu
[ "$#" -eq 1 ] || { echo "usage: sh check.sh <skill-dir>" >&2; exit 2; }
dir=$1
skill="$dir/SKILL.md"
[ -f "$skill" ] || { echo "check.sh: cannot read $skill" >&2; exit 2; }
cases="$dir/tests/triggers.yaml"
[ -f "$cases" ] || cases=/dev/null
desc=$(LC_ALL=C awk '
  NR == 1 && $0 != "---" { exit }
  NR > 1 && $0 == "---" { exit }
  /^description:/ { d = $0; sub(/^description:[ \t]*/, "", d); gsub(/^["\047]|["\047]$/, "", d); print d; exit }
' "$skill")
[ -n "$desc" ] || { echo "check.sh: $skill has no readable description" >&2; exit 2; }
LC_ALL=C awk -v desc="$desc" -v cfile="$cases" '
function terms(s, arr,    n, i, w, t, m) {
  s = tolower(s); gsub(/[^a-z0-9 ]/, " ", s)
  n = split(s, t, " "); m = 0
  for (i = 1; i <= n; i++) {
    w = t[i]
    if (length(w) < 3 || (w in stop)) continue
    if (length(w) > 3 && w ~ /s$/ && w !~ /ss$/) w = substr(w, 1, length(w) - 1)
    arr[++m] = w
  }
  return m
}
function strip(v) { sub(/^[ \t]+/, "", v); sub(/[ \t]+$/, "", v); gsub(/^["\047]|["\047]$/, "", v); return v }
function judge(    n, p, i, hit, s, ok, why) {
  n = terms(phrase, p); hit = 0
  for (i = 1; i <= n; i++) if (p[i] in dterm) hit++
  s = n ? int(hit * 100 / n + 0.5) : 0
  ok = 1; why = ""
  if (expect == "activate" && (hit == 0 || s < 30)) { ok = 0; why = " R04" }
  if (expect == "no" && s >= 50) { ok = 0; why = " R05" }
  total++
  if (ok) pass++; else rc = 1
  printf "%s %s %d %s\n", ok ? "ok" : "FAIL" why, expect, s, phrase
}
BEGIN {
  split("the and for with from that this into your you are use when about have has its not but all any can our out one two how what who why", sw, " ")
  for (i in sw) stop[sw[i]] = 1
  n = terms(desc, dt); for (i = 1; i <= n; i++) dterm[dt[i]] = 1
  len = length(desc); rc = 0
  if (len > 250) { printf "FINDING R01 description has %d characters, limit is 250\n", len; rc = 1 }
  first = tolower(desc); sub(/[^a-z].*/, "", first)
  if (first !~ /^(write|review|measure|generate|convert|check|find|build|create|audit|analyze|analyse|summarize|summarise|extract|format|validate|test|plan|design|draft|score|compare|trim|list|explain|run|scan|fix|refactor|translate|rank|detect|report)$/) {
    printf "FINDING R02 starts with \"%s\", not an action verb\n", first; rc = 1 }
  if (tolower(desc) !~ /use (this |the )?(skill )?(when|whenever|before|after|if|to)([^a-z]|$)|when the user/) {
    print "FINDING R03 no \"Use when\" clause"; rc = 1 }
  if (tolower(desc) ~ /(helps? (you )?with|assists? with|general[- ]purpose|various tasks|and more)/) {
    print "FINDING R06 generic wording"; rc = 1 }
  phrase = ""
  while ((getline line < cfile) > 0) {
    sub(/[ \t]+#.*$/, "", line)
    if (line ~ /^[ \t]*-[ \t]+phrase:/) { sub(/^[ \t]*-[ \t]+phrase:/, "", line); phrase = strip(line) }
    else if (line ~ /^[ \t]+expect:/) {
      sub(/^[ \t]+expect:/, "", line); v = strip(line)
      expect = (v == "activate" || v == "yes" || v == "true") ? "activate" : "no"
      if (phrase != "") judge()
      phrase = ""
    }
  }
  if (total > 0) printf "cases passed %d/%d\n", pass, total
  else print "no cases file; only description rules were checked"
  print "note: lexical-overlap heuristic, confirm in the real agent"
  if (rc == 0) print "ok: no findings"
  exit rc
}'
