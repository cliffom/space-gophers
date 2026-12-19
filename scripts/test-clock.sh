#!/usr/bin/env bash
# Expose the pinned scheduler to headless clock tests in a temporary module.
set -euo pipefail
export GOWORK=off
GO=${GO:-go}
module=github.com/cliffom/turbo-graphics
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
lib=$("$GO" list -mod=readonly -f '{{.Dir}}' "$module")
mkdir "$tmp/graphics"
cp "$lib"/*.go "$lib/go.mod" "$tmp/graphics/"
# Module cache directories are read-only. Keep the temporary copy removable.
cp -R "$lib/internal" "$tmp/graphics/"
chmod -R u+w "$tmp/graphics/internal"
cp scripts/testdata/clock.go "$tmp/graphics/space_gophers_clock.go"
cp go.mod "$tmp/game.mod"
cp go.sum "$tmp/game.sum"
"$GO" mod edit -modfile="$tmp/game.mod" -replace="$module=$tmp/graphics"
"$GO" test -modfile="$tmp/game.mod" -mod=readonly -tags=clocktest "$@" ./cmd/space-gophers
