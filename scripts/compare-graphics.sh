#!/usr/bin/env bash
# Run from the project root via make compare-graphics GRAPHICS=...
set -euo pipefail
export GOWORK=off LC_ALL=C
GO=${GO:-go}
rounds=${ROUNDS:-6}
module=github.com/cliffom/turbo-graphics
if [[ -z ${GRAPHICS:-} || ! $rounds =~ ^[1-9][0-9]*$ ]]; then
    echo 'Usage: make compare-graphics GRAPHICS=<version or graphics directory> [ROUNDS=6]' >&2
    exit 2
fi

# Keep both builds independent of the working tree's module files.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for side in baseline candidate; do
    cp go.mod "$tmp/$side.mod"
    cp go.sum "$tmp/$side.sum"
done
if [[ -d $GRAPHICS ]]; then
    library=$(cd "$GRAPHICS" && pwd -P)
    "$GO" mod edit -modfile="$tmp/candidate.mod" -replace="$module=$library"
else
    "$GO" mod edit -modfile="$tmp/candidate.mod" -require="$module@$GRAPHICS"
fi

mkdir -p benchmark-results
out=$(mktemp -d "$PWD/benchmark-results/graphics-XXXXXXXX")
echo "Results in $out"
{
    "$GO" version
    echo "Rounds: $rounds"
    echo "Game: $(git describe --always --dirty 2>/dev/null || echo unknown)"
    if [[ -n ${library:-} ]]; then
        echo "Local graphics: $(git -C "$library" describe --always --dirty 2>/dev/null || echo unknown)"
    fi
} | tee "$out/versions.txt"
for side in baseline candidate; do
    flags=(-modfile="$tmp/$side.mod")
    if [[ $side == candidate ]]; then flags+=(-mod=mod); else flags+=(-mod=readonly); fi
    "$GO" test "${flags[@]}" -c -o "$tmp/$side.test" ./cmd/space-gophers
    version=$("$GO" list "${flags[@]}" -m "$module")
    echo "$side $version" | tee -a "$out/versions.txt"
done

# Compiled Go tests read testdata relative to the package directory.
cd cmd/space-gophers
for side in baseline candidate; do
    echo "Verifying $side"
    "$tmp/$side.test" -test.v -test.run '^Test(RenderHashes|PlayfieldBackground|PilotFrames|FullReplay|ScreenTransitions|DemoBanner|AnimationRedraw|HUDNumbers|RetainedHUD.*|QuitPrompt)$' | tee "$out/$side-pixels.txt"
done

# Alternate first run. Keep fixed-length gameplay separate from timed samples.
ticks=$(awk '$1 == "game" {n++} END {print n}' testdata/replay_hashes.txt)
for ((i=1; i<=rounds; i++)); do
    order=(baseline candidate)
    if ((i % 2 == 0)); then order=(candidate baseline); fi
    echo "Round $i/$rounds (${order[*]})"
    for side in "${order[@]}"; do
        "$tmp/$side.test" -test.run '^$' -test.bench . -test.benchmem \
            -test.benchtime=450ms >> "$out/$side.txt"
        "$tmp/$side.test" -test.run '^$' -test.bench '^BenchmarkGameplay$' -test.benchmem \
            -test.benchtime="${ticks}x" >> "$out/$side-wave.txt"
    done
done

# Print medians while retaining the unmodified Go output for benchstat.
awk '
function median(key,    n) {
    n = count[key]
    return (samples[key, int((n+1)/2)] + samples[key, int((n+2)/2)]) / 2
}
/^Benchmark/ && $4 == "ns/op" {
    name = $1
    sub(/-[0-9]+$/, "", name)
    if (FILENAME ~ /-wave.txt$/) name = "GameplayFixedWave"
    if (!seen[name]++) names[++total] = name
    key = side SUBSEP name
    i = ++count[key]
    while (i > 1 && samples[key, i-1] > $3) {
        samples[key, i] = samples[key, i-1]
        i--
    }
    samples[key, i] = $3
}
END {
    printf "%-26s %14s %14s %10s\n", "Median ns/op", "Baseline", "Candidate", "Change"
    for (i=1; i<=total; i++) {
        name = names[i]
        old = median("base" SUBSEP name)
        newTime = median("new" SUBSEP name)
        printf "%-26s %14.2f %14.2f %+9.2f%%\n", name, old, newTime, 100*(newTime/old-1)
    }
}' side=base "$out/baseline.txt" "$out/baseline-wave.txt" \
   side=new "$out/candidate.txt" "$out/candidate-wave.txt" | tee "$out/summary.txt"
