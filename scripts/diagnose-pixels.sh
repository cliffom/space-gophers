#!/usr/bin/env bash
# Render a named frame twice without changing the checkout or its references.
set -euo pipefail
export GOWORK=off
GO=${GO:-go}
tag=turbo-graphics-v0.21.2-baseline
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git archive "$tag" | tar -xf - -C "$tmp"
cp cmd/space-gophers/diagnostic_test.go "$tmp/cmd/space-gophers/"
mkdir -p benchmark-results
out=$(mktemp -d "$PWD/benchmark-results/pixels-XXXXXXXX")
echo "Comparing ${FRAME:-wave} with $tag in $out"
args=(-mod=readonly -count=1 -v -run '^TestDiagnoseFrame$' ./cmd/space-gophers
      -args "-diagnose-frame=${FRAME:-wave}" "-diagnostic-dir=$out")
(cd "$tmp" && "$GO" test "${args[@]}" -write-expected)
"$GO" test "${args[@]}"
