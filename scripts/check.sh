#!/bin/sh
# Full local validation: build, unit and e2e tests, lite scripts, determinism.
set -eu
cd "$(dirname "$0")/.."
gofmt_out=$(gofmt -l .)
[ -z "$gofmt_out" ] || { echo "gofmt needed: $gofmt_out" >&2; exit 1; }
go vet ./...
mkdir -p bin
go build -o bin/stw .
go test -count=1 ./...
# determinism: two runs, byte-identical
./bin/stw check testdata/neg-dup --format json > bin/run1.json || [ $? -eq 1 ]
./bin/stw check testdata/neg-dup --format json > bin/run2.json || [ $? -eq 1 ]
cmp bin/run1.json bin/run2.json
# exit codes through the real binary
./bin/stw check testdata/good > /dev/null
rc=0; ./bin/stw check testdata/neg-dup > /dev/null || rc=$?
[ "$rc" -eq 1 ] || { echo "expected exit 1, got $rc" >&2; exit 1; }
rc=0; ./bin/stw check testdata/bad-yaml > /dev/null 2>&1 || rc=$?
[ "$rc" -eq 2 ] || { echo "expected exit 2, got $rc" >&2; exit 1; }
# lite scripts
for f in skill/skill-trigger-writer/scripts/*.sh; do sh -n "$f"; done
out=$(sh skill/skill-trigger-writer/scripts/check.sh testdata/good)
echo "$out" | grep -q 'ok' || { echo "lite check.sh did not report ok" >&2; exit 1; }
out2=$(sh skill/skill-trigger-writer/scripts/check.sh testdata/good)
[ "$out" = "$out2" ] || { echo "lite check.sh not deterministic" >&2; exit 1; }
rc=0; sh skill/skill-trigger-writer/scripts/check.sh testdata/pos-no-overlap > /dev/null || rc=$?
[ "$rc" -eq 1 ] || { echo "lite check.sh expected exit 1 on no overlap, got $rc" >&2; exit 1; }
echo "check: OK"
