# Inside Space Gophers

All code lives in [cmd/space-gophers](../cmd/space-gophers/). To work in Turbo Go, open the command directory and run `tgo main.go`. Press **Ctrl+R** to play.

## From a key press to a frame

1. [main.go](../cmd/space-gophers/main.go) creates a 960×720 Turbo Graphics canvas. It paints the title before calling `AnimateFixed` at 60 Hz. Turbo Graphics buffers taps between ticks and reports held controls on each update. The game plays sounds per tick and draws once per batch, retaining an unchanged pause, help or game-over screen. `Input.Interrupted()` and `Gamepad.Disconnected()` pause an active battle.
2. [game.go](../cmd/space-gophers/game.go) moves the ship and sweeps each shot pixel by pixel. [fleet.go](../cmd/space-gophers/fleet.go) finds the lowest exposed bug in each column and stores each shelter as eight 16-bit rows. The collision check and renderer read the same bits.
3. [draw.go](../cmd/space-gophers/draw.go) draws the battle between the [retained HUD bars](#retained-hud-and-precomputed-scenery). [pen.go](../cmd/space-gophers/pen.go) maps a 480×360 logical screen to the canvas. Star rays and HUD dividers use `LineWithStyle` at a width of two canvas pixels. Boxes use `FillRectangle`, pulse rings use `CircleWithStyle` and panel borders use `RectangleWithStyle`. The canvas retains the picture when the game is paused.
4. [sky.go](../cmd/space-gophers/sky.go) prepares the stars and haze at startup. During play it scrolls the starfield and two mountain ridges. [sprites.go](../cmd/space-gophers/sprites.go) animates the bugs. [title.go](../cmd/space-gophers/title.go) draws the helmet and shaded lettering.
5. [sound.go](../cmd/space-gophers/sound.go) synthesizes mono PCM and plays effects on a separate goroutine. The simulation continues if the audio device is unavailable.

[demo.go](../cmd/space-gophers/demo.go) steers toward the nearest occupied column and spends a full pulse immediately. The live demo, benchmarks and visual tests use the same pilot and game rules.

## Verification

```sh
make test
go vet ./...
make bench
```

The gameplay benchmark measures one simulation tick and a full redraw, cycling through the first wave. The title benchmark draws the animated marquee. All benchmarks exclude window presentation, input polling and audio playback.

### Turbo Graphics reference baseline

All four tags pin [Turbo Graphics v0.22.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.22.0) and share the same [scene and replay hashes](#pixel-references). Measure the builds on the same machine with the same Go toolchain.

| Space Gophers tag | Commit | Use |
| --- | --- | --- |
| [`turbo-graphics-v0.22.0-retained-hud-baseline`](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-retained-hud-baseline) | `2df48a9` | Current reference for upgrades. [Retains the HUD and precomputes scenery](#retained-hud-and-precomputed-scenery). |
| [`turbo-graphics-v0.22.0-hud-overdraw-baseline`](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-hud-overdraw-baseline) | `1756cad` | Reference for [pixel diagnostics](#diagnosing-a-pixel-difference) and control for the [retained HUD benchmarks](#rendering-results). |
| [`turbo-graphics-v0.22.0-embedded-artwork-baseline`](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-embedded-artwork-baseline) | `27506a2` | Control for the [HUD overdraw benchmarks](#measuring-the-savings). Introduced all six [embedded PNGs](#embedded-artwork). |
| [`turbo-graphics-v0.22.0-baseline`](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-baseline) | `b5f3608` | Original Go artwork. Use as the [migration control](#embedded-png-benchmarks) and for comparisons with v0.21.x. |

From the Space Gophers root, create a detached worktree. If the tag is missing locally, fetch it first with `git fetch origin tag turbo-graphics-v0.22.0-retained-hud-baseline`. Run the following examples in the same shell.

```sh
tag=turbo-graphics-v0.22.0-retained-hud-baseline
results=$(mktemp -d)
baseline="$results/baseline"
git worktree add --detach "$baseline" "$tag"
GOWORK=off make -C "$baseline" verify-pixels
```

The retained HUD baseline checks 2,074 replay frames and 11 scenes on standalone, offset and nested canvases. The view checks verify that surrounding pixels stay untouched. The HUD tests check clipping, repaint counts, pulse thresholds and transitions between gameplay, the demo, the quit prompt and the title. The suite also checks all four pilot poses and 61 [PNG round trips](#artwork-gallery), including the bug and ship sheets.

#### Compare a Turbo Graphics upgrade

Run the [comparison script](#checking-a-turbo-graphics-upgrade) from the tagged worktree to hold the game code and hashes fixed. It uses the version in that worktree's `go.mod` as the baseline. Start with a one-round control that uses v0.22.0 on both sides.

```sh
make -C "$baseline" compare-graphics GRAPHICS=v0.22.0 ROUNDS=1
```

For a release comparison, replace `v0.22.0` with the candidate **library version** and omit `ROUNDS=1` for six alternating pairs. For a sibling Turbo Graphics checkout, pass an absolute path because `make -C` changes directories.

```sh
make -C "$baseline" compare-graphics GRAPHICS="$PWD/../turbo-graphics"
```

Both builds must match the tagged pixels before timing starts. In the printed results directory, check `versions.txt`, then compare median times in `summary.txt` and `B/op` and `allocs/op` in the raw files. `GameplayFixedWave` reports time per tick across the same 1,882 ticks. Use `FullWave/Reused` to spot occasional allocations that a per-tick measurement can round down to zero.

#### Compare changes to Space Gophers

If the renderer or game code also changed, run each checkout with its own dependencies. Check both [pixel reference files](#pixel-references) against the retained HUD tag. Review any intentional visual changes before comparing timings.

```sh
git diff --exit-code "$tag" -- cmd/space-gophers/testdata
GOWORK=off make verify-pixels
GOWORK=off make -C "$baseline" bench-wave > "$results/before.txt"
GOWORK=off make bench-wave > "$results/after.txt"
```

Compare [fresh and warmed waves](#full-wave-allocations) in the two files. For the full suite, substitute `bench` for `bench-wave` in both commands. Compare matching workloads and alternate which checkout runs first across repeated measurements. At the tag, `BenchmarkTitle`, `BenchmarkHUD` and `BenchmarkFullWave/Reused` all report zero heap allocations.

#### Keep the results and remove the worktree

When finished, save any library comparison logs before removing the worktree. The following commands keep the results in the temporary directory printed at the end.

```sh
if [ -d "$baseline/benchmark-results" ]; then
    mv "$baseline/benchmark-results" "$results/"
fi
git worktree remove "$baseline"
echo "$results"
```

### Retained HUD and precomputed scenery

We compared the [HUD overdraw baseline](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-hud-overdraw-baseline) (`1756cad`), the same game with HUD reuse alone (P1) and the [retained HUD baseline](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-retained-hud-baseline) (`2df48a9`, P1 + P2). All three builds use Turbo Graphics v0.22.0 and the same six PNGs and pixel references.

**P1 keeps the HUD pixels on the screen.** The [renderer](../cmd/space-gophers/draw.go) clips the sky and battle to logical rows 32–327. It repaints both bars together when the score, best score, wave, lives, visible pulse segments, sound setting or demo banner changes. During twin fire the countdown advances every tick, but the meter has only eight segments. Returning from the title or entering or dismissing the quit prompt forces a repaint.

**P2 prepares the scenery once.** [makeScenery](../cmd/space-gophers/sky.go) consumes the original seeded sequence in order, including stars hidden by the score bar. It stores 340 stars and 80 haze bands with colors for all three palettes. The frame loop computes four scroll offsets, keeps the original twinkle timing and draws ordinary stars as 2×2 physical rectangles. Shooting stars still move independently.

#### Rendering results

**Gameplay took 11.12% less time per tick and a warmed wave took 11.85% less time.** The table shows six-round medians. Negative changes mean less time. The [full results](benchmarks-retained-hud.csv) include the timings, allocations, confidence intervals and pairwise comparisons.

| Work | HUD overdraw tag | P1 | P1 + P2 | Final vs HUD overdraw | p |
| --- | ---: | ---: | ---: | ---: | ---: |
| `Gameplay` | 72.50 µs | 65.12 µs | 64.44 µs | -11.12% | 0.002 |
| `GameplayFixedWave` | 72.20 µs | 65.30 µs | 63.79 µs | -11.65% | 0.002 |
| `FullWave/Fresh` | 135.46 ms | 121.60 ms | 120.50 ms | -11.05% | 0.002 |
| `FullWave/Reused` | 136.06 ms | 121.24 ms | 119.94 ms | -11.85% | 0.002 |
| `HUDWave` | 17.308 ms | 0.654 ms | 0.649 ms | -96.25% | 0.002 |
| `HUD` | 9.21 µs | 9.37 µs | 9.33 µs | +1.24% | 0.240 |
| `Playfield/Sky` | 57.09 µs | 57.70 µs | 57.12 µs | +0.05% | 0.937 |
| `Title` | 113.48 µs | 113.50 µs | 113.03 µs | -0.40% | 0.937 |
| `NewPen` | 9.73 µs | 9.78 µs | 10.03 µs | +3.03% | 0.065 |

The 30, 60 and 120 Hz clock replays with drawing took 10.73%, 11.79% and 11.74% less time respectively. These measurements exclude window presentation. The HUD and sky measurements isolate parts of the same work and should not be added to the gameplay totals.

**Where the time went.** Only 68 of 1,882 first-wave ticks needed a HUD repaint. Skipping the other 1,814 explains most of the savings. `HUDWave` includes all 1,882 checks and the resulting paints. A single forced repaint (`HUD`) cost about the same in all three builds.

**Ten-round repeat.** Gameplay fell from 71.46 to 62.65 µs per tick (−12.33%), the fixed-length run from 71.16 to 62.65 µs per tick (−11.96%) and the warmed wave from 134.07 to 118.26 ms (−11.79%). All three comparisons with the HUD overdraw baseline had p < 0.001. Title time was essentially unchanged (+0.01%, p = 0.684).

P1 alone saved 10.77% per gameplay tick in the repeat. The incremental benefit of P2 was inconclusive in the six-round suite. In the repeat, P2 reduced background time by another 1.40% (p = 0.005), gameplay time by 1.75% (p = 0.001) and warmed wave time by 1.44% (p = 0.043) relative to P1.

**Shelter follow-up.** Intact shelters took 40 ns longer to draw in the full suite (+2.56%, p = 0.030). That slowdown did not recur over ten additional rounds (−3.07%, p = 0.280). Neither damaged shelters nor the full damage sequence showed a significant timing change in the follow-up.

**Memory.** All three builds used 0 B and 0 allocations per warmed wave. A fresh wave allocated 1,280 bytes in eight allocations in each build. Creating a pen went from 168,149 bytes in 36 allocations to 168,429 bytes in 38 allocations. P2 shares its tables across pens. On arm64, `go tool nm -size` reported 8,160 bytes for the stars and 3,840 bytes for the haze. Those 12,000 bytes are separate from pen creation.

**Pixel identity.** All three builds matched the unchanged [11 scenes and 2,074 replay frames](#pixel-references) on standalone, offset and nested canvases. A separate run matched 2,379 additional RGBA hashes per build across the three palettes. These covered skipped draws, mute and demo changes, help, pause, quit, title transitions, all pulse levels, shots crossing both HUD edges and ticks immediately before, at and after each star group's wrap. The `title`, `paused`, `game-742` and `cases-191` diagnostic PNGs were byte-identical to the HUD overdraw baseline.

<details>
<summary>How to repeat the retained HUD comparison</summary>

Use three separate source copies. Append `BenchmarkHUDWave` from the [retained HUD benchmarks](https://github.com/cliffom/space-gophers/blob/turbo-graphics-v0.22.0-retained-hud-baseline/cmd/space-gophers/components_test.go) to the HUD overdraw baseline and call `p.hud(&states[i])` in its loop to reproduce the original unconditional paint. To build P1 from the retained HUD baseline, restore `sky.go` from the HUD overdraw baseline and use `p.pixelY(mountainTop)` for both mountain draws. Keep the new playfield view in P1 and P1 + P2. Both use that view in the three `BenchmarkPlayfield` cases too.

On an Apple M4 Max on AC power with macOS 27.2.1 arm64 and Go 1.27.5, we used `GOWORK=off GOPROXY=off GOMAXPROCS=1 CGO_ENABLED=0 GOFLAGS=''` with dependencies cached. Compile each copy once with `go test -mod=readonly -c -o "$binary" ./cmd/space-gophers` using an absolute output path. Run the tests from each copy's `cmd/space-gophers` directory. Discard a 100 ms warm-up of all benchmarks.

Run the following pair in each directory with `focus='.'` for six rounds. With A = HUD overdraw, B = P1 and C = retained HUD, use ABC, CBA, BCA, ACB, CAB, BAC. Save the 1,882-tick runs separately as `GameplayFixedWave`. Then cycle through the same orders for ten rounds with the narrower filter below.

```sh
"$binary" -test.run '^$' -test.bench "$focus" -test.benchmem -test.benchtime=250ms
"$binary" -test.run '^$' -test.bench '^BenchmarkGameplay$' -test.benchmem -test.benchtime=1882x
```

```sh
focus='^Benchmark(Playfield|SkyGradient|Planet|Shots|Gameplay|Title|HUD|HUDWave|Swarm|NewPen)$|^Benchmark(Mountains|FullWave|Projectiles)$/^(Scrolling|Reused|FullWave|FullCycle)$|^BenchmarkClockReplay$/^60Hz$/^WithDraw$'
```

For the shelter follow-up, use `focus='^BenchmarkShelters$'` for a separate 100 ms warm-up and ten rounds of the 250 ms command. The 55 full-suite cases, 18 focused cases and three shelter cases gave 1,620 samples across the three builds.

We used `benchstat` at `331cfee220ce` for all three pairwise comparisons. The CSV gives medians for time, bytes and allocations per operation. Each CI column gives the larger distance from the median to either end of its 95% interval, rounded to a percentage. P-values are two-sided and unadjusted for multiple comparisons.

</details>

### Avoiding HUD overdraw

At the [HUD overdraw baseline](#turbo-graphics-reference-baseline), the playfield renderer repainted opaque score and status bars over the top and bottom 32 logical rows every frame. The [sky renderer](../cmd/space-gophers/sky.go) uses that coverage in two steps. The title and standalone bug poses still need a full background, so the caller chooses the mode explicitly.

1. **P1** draws gradient bands only from row 32 through 327. Keeping the original row coordinates preserves every color. This skips 16 fills of 960×8 physical pixels and the 960×48 solid base below the ridges.
2. **P2** draws the top 66 rows of the 480×74 mountain cache. A single `Canvas.View` created with the pen shares the original pixels, so both modes see the same 63 ridge refreshes per 855 ticks. The status bar covers the remaining eight rows.

#### Measuring the savings

The [complete comparison](benchmarks-hud-overdraw.csv) includes the [embedded artwork control](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-embedded-artwork-baseline) (`27506a2`), P1 alone and the [HUD overdraw baseline](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-hud-overdraw-baseline) (`1756cad`, P1 + P2). All three use Turbo Graphics v0.22.0, the same artwork and the same pixel references.

**Gameplay took 12.34 µs less per tick** in the six-round suite. P1 saved 10.06 µs and the smaller mountain draw saved a further 2.27 µs. The table shows medians. Negative changes mean less time. The background measurements overlap with gameplay and should not be added together.

| Work | Control | P1 | P1 + P2 | Final vs control | Final vs P1 |
| --- | ---: | ---: | ---: | ---: | ---: |
| `Gameplay` | 84.75 µs | 74.68 µs | 72.41 µs | -14.56% | -3.04% |
| `GameplayFixedWave` | 84.25 µs | 74.49 µs | 73.45 µs | -12.82% | -1.40% |
| `FullWave/Fresh` | 158.68 ms | 140.31 ms | 136.04 ms | -14.27% | -3.04% |
| `FullWave/Reused` | 159.64 ms | 139.91 ms | 136.63 ms | -14.41% | -2.34% |
| `Playfield/Gradient` | 44.82 µs | 36.94 µs | 36.37 µs | -18.86% | -1.54% |
| `Playfield/Mountains` | 15.73 µs | 13.53 µs | 12.03 µs | -23.49% | -11.05% |
| `Playfield/Sky` | 69.48 µs | 59.51 µs | 57.56 µs | -17.15% | -3.27% |

All seven final comparisons against the control had p = 0.002. The extra change from P1 to P2 was inconclusive for the fixed-wave tick and gradient (both p = 0.394). The 30, 60 and 120 Hz clock replays with drawing took 13.09–13.24% less time. The update-only runs showed no significant change. These headless measurements exclude window presentation.

**Ten-round repeat.** Gameplay took 13.47% less time, the fixed-wave tick 13.62% less and the warmed wave 13.57% less than the control (all p < 0.001). P2 alone saved 10.16% on the visible mountains (p < 0.001) and 2.31% on gameplay (p = 0.011) compared with P1. Together the changes cut gameplay mountain time by 22.85% and total background time by 16.60%. We found no significant timing change in the title, HUD, full-screen gradient, planet, shots or full-wave projectile sequence.

**Follow-up.** Two small slowdowns warranted another ten rounds. The full-screen mountain cycle measured +0.53% in the focused repeat (p = 0.043), then less than 0.01% difference in the follow-up (p = 0.631). The saucer measured +0.81% in the full suite (p = 0.041), then +0.66% in the follow-up (p = 0.190). Neither slowdown was statistically significant in the follow-up.

**Allocation cost.** Creating a pen went from 168,045 bytes in 34 allocations to 168,149 bytes in 36 allocations. The extra 104 bytes and two allocations occur once per pen. A fresh first wave still allocated 1,280 bytes in eight allocations. The warmed wave and all three playfield benchmarks stayed at 0 B/op and 0 allocs/op.

**Pixel identity.** All three builds matched the [11 scenes and 2,074 replay frames](#pixel-references) on standalone, offset and nested canvases. A separate check compared 2,586 RGBA hashes per build. For each of the three palettes we held the battle state fixed, varied the tick through one 855-tick scroll cycle, then drew pause, help, wave clear, game over, quit confirmation, demo and the return to the title. Every hash matched the control. The diagnostic PNGs for `title`, `game-742` and `cases-191` were byte-identical. No reference files changed.

<details>
<summary>How to repeat the HUD comparison</summary>

Use three independent directories. For the embedded artwork control, append `BenchmarkPlayfield` and `BenchmarkNewPen` from the [HUD overdraw benchmarks](https://github.com/cliffom/space-gophers/blob/turbo-graphics-v0.22.0-hud-overdraw-baseline/cmd/space-gophers/components_test.go), dropping the extra `, playfieldSky` arguments so those calls use the original renderer. For P1, start with the HUD overdraw baseline, restore the control’s `pen.go` and `mountainCache` definition, and remove `newMountainCache` and its `image` import. Draw the full ridge canvas in both modes and fill the base only in `fullSky`. Omit the final-only `TestPlayfieldBackground` in this intermediate copy because P1 still draws eight ridge rows behind the status bar.

We used an Apple M4 Max on AC power, macOS 27.2.1 arm64, Go 1.27.5 and `benchstat` at `331cfee220ce`. With the modules cached, set `GOWORK=off GOPROXY=off GOMAXPROCS=1 CGO_ENABLED=0 GOFLAGS=''`. Compile each copy once with `go test -mod=readonly -c -o "$binary" ./cmd/space-gophers` using an absolute path. Run the tests in each copy’s `cmd/space-gophers` directory and discard a 100 ms warm-up of all benchmarks.

Run the first two commands in that directory for each binary in six rounds. With A = control, B = P1 and C = P1 + P2, use ABC, CBA, BCA, ACB, CAB, BAC. For the ten-round repeat, cycle through those orders using the last two commands. Save each fixed-length run separately as `GameplayFixedWave`. It reports the average per tick across exactly one first wave.

```sh
"$binary" -test.run '^$' -test.bench . -test.benchmem -test.benchtime=250ms
"$binary" -test.run '^$' -test.bench '^BenchmarkGameplay$' -test.benchmem -test.benchtime=1882x

focus='^Benchmark(Playfield|SkyGradient|Planet|Shots|Gameplay|Title|HUD|NewPen)$|^Benchmark(Mountains|FullWave|Projectiles)$/^(Scrolling|Reused|FullWave|FullCycle)$'
"$binary" -test.run '^$' -test.bench "$focus" -test.benchmem -test.benchtime=250ms
"$binary" -test.run '^$' -test.bench '^BenchmarkGameplay$' -test.benchmem -test.benchtime=1882x
```

We also repeated `^BenchmarkSaucer$|^BenchmarkMountains$/^FullCycle$` for ten rounds at 250 ms after a separate 100 ms warm-up. The 54 full-suite measurements, 15 focused measurements and two follow-ups gave 1,482 samples across all builds and rounds.

The CSV reports medians for time, bytes and allocations per operation and all three pairwise timing comparisons. Each CI column gives the larger distance from the median to either end of its 95% interval, rounded to a percentage. P-values are two-sided and unadjusted for multiple comparisons.

</details>

### Embedded PNG benchmarks

#### Decision to keep embedded artwork

**We accept the measured costs and will keep the [six embedded PNGs](#embedded-artwork).** Artists can edit the pilot, saucer, title words, ships and bugs directly in a pixel editor. Each design has one source, so an artwork change no longer requires translating pixels into Go drawing instructions. Go still handles the animation timing, palette-driven scenery and damage effects. The game remains a single executable.

Preparing the artwork once costs about 0.63 ms more and allocates an additional 729 KiB across 247 allocations, including temporary decoding buffers. The executable grew by about 153 KiB. These costs are small enough for the desktop game that we will defer optimizing PNG loading.

We also accept the [small increases in shot, planet and mountain drawing times](#other-drawing-measurements). All reference pixels matched, warmed gameplay stayed allocation-free and we found no statistically significant change in gameplay, full-wave or title timing at the 0.05 level. Keep these benchmarks in future comparisons. Revisit the decision if loading becomes noticeable, warmed drawing starts allocating or the slowdowns affect frame times.

PNG changes are harder to merge and review in Git. Use the [gallery](#artwork-gallery) to review the artwork and [pixel diagnostics](#diagnosing-a-pixel-difference) to check how a change looks in the game. The original v0.22.0 tag preserves the Go drawing routines.

#### Comparison setup

We measured the same game with Turbo Graphics v0.22.0 in three configurations. The [control](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-baseline) (`b5f3608`) generates the artwork in Go. **P1** embeds the pilot and saucer. The [**P1 + P2** build](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-embedded-artwork-baseline) (`27506a2`) also embeds the two title words, both ship hulls and all four bug designs. The [six PNGs](#embedded-artwork) replace those drawing routines. The simulation, scene references and dependency versions stayed fixed.

The following tables show ten-round medians. Positive percentages mean more time. The last two columns compare the embedded artwork build with the original Go control.

#### Drawing

| Work | Go control | P1 | P1 + P2 | Final vs control | p |
| --- | ---: | ---: | ---: | ---: | ---: |
| `Gameplay` | 86.17 µs | 86.54 µs | 86.71 µs | +0.62% | 0.123 |
| `FullWave/Reused` | 161.90 ms | 162.47 ms | 162.93 ms | +0.64% | 0.315 |
| `Title` | 115.45 µs | 116.55 µs | 116.32 µs | +0.75% | 0.315 |
| `Swarm` | 8.21 µs | 8.30 µs | 8.24 µs | +0.37% | 0.247 |
| `Ship` | 338.65 ns | 337.05 ns | 336.25 ns | -0.71% | 0.239 |
| `Pilot` | 4.42 µs | 4.46 µs | 4.43 µs | +0.36% | 0.118 |
| `Saucer` | 804.75 ns | 801.45 ns | 805.30 ns | +0.07% | 0.644 |
| `TitleLettering` | 14.81 µs | 14.80 µs | 14.78 µs | -0.19% | 0.529 |

All rows above stayed at 0 B/op and 0 allocs/op. Gameplay took an additional 0.53 µs per tick in the repeat. The six-round suite measured +0.45% per tick (p = 0.132), while the fixed 1,882-tick run measured −0.14% (p = 1.000). A fresh wave still allocated 1,280 bytes in eight allocations in each build.

#### Other drawing measurements

The initial six rounds measured +2.79% for the planet, +1.20% for scrolling mountains and +1.63% for three shots. The separate ten-round repeat below still showed small increases. The median differences were 30.5 ns for the planet, 212 ns per scrolling tick and 0.7 ns for the three shots. The full mountain cycle spans 855 ticks, so its extra 0.24 ms averages 0.28 µs per tick. These tests overlap and their costs do not add together.

| Work | Go control | P1 | P1 + P2 | Final vs control | p |
| --- | ---: | ---: | ---: | ---: | ---: |
| `Shots` | 118.35 ns | 118.85 ns | 119.05 ns | +0.59% | 0.045 |
| `Text` | 332.25 ns | 336.40 ns | 334.45 ns | +0.66% | 0.105 |
| `Planet` | 1.55 µs | 1.55 µs | 1.58 µs | +1.97% | 0.003 |
| `Mountains/DrawCanvas` | 9.96 µs | 10.00 µs | 10.07 µs | +1.18% | 0.043 |
| `Mountains/Scrolling` | 15.77 µs | 16.02 µs | 15.99 µs | +1.34% | 0.029 |
| `Mountains/Still` | 12.15 µs | 12.27 µs | 12.28 µs | +1.11% | 0.043 |
| `Mountains/Refresh` | 55.89 µs | 55.92 µs | 55.96 µs | +0.12% | 0.912 |
| `Mountains/FullCycle` | 13.16 ms | 13.36 ms | 13.40 ms | +1.81% | 0.035 |

All eight workloads remained allocation-free. Their drawing code is unchanged, and these measurements cannot identify the cause. Text and mountain refresh timings were inconclusive in the repeat. The smaller timing changes merit tracking alongside gameplay in future comparisons.

#### Artwork preparation

| Work | Go control | P1 | P1 + P2 | Final vs control | p |
| --- | ---: | ---: | ---: | ---: | ---: |
| `PrepareArtwork` | 419.42 µs | 889.29 µs | 1,050.32 µs | +150.42% | <0.001 |
| `PreparePilot` | 144.08 µs | 539.23 µs | 541.60 µs | +275.90% | <0.001 |
| `PrepareSaucer` | 5.84 µs | 61.15 µs | 61.33 µs | +951.11% | <0.001 |
| `MakeBugSprites` | 1.74 µs | 1.76 µs | 14.30 µs | +723.21% | <0.001 |
| `MakeBuiltinSprites` | 10.04 µs | 10.11 µs | 37.65 µs | +274.82% | <0.001 |

`PrepareArtwork` measures all migrated artwork together. The control took 419 µs. Embedding the pilot and saucer added 470 µs, then the two words, ships and bugs added another 161 µs. Decoding happens once before opening the window. These measurements exclude the rest of application startup. The component rows overlap with the combined benchmark.

| Per preparation | Go control | P1 | P1 + P2 |
| --- | ---: | ---: | ---: |
| Bytes allocated, rounded | 593,614 | 962,145 | 1,340,170 |
| Allocations | 46 | 169 | 293 |

The final build allocated about 729 KiB more across 247 additional allocations. These totals include temporary decoding buffers. The decoded frames have the same dimensions and pixel payload as before. The benchmark does not measure peak or retained memory.

**Pixel checks.** All three builds matched all 2,074 replay frames and 11 scenes on standalone, offset and nested canvases. No reference files changed. We compared 108 additional RGBA hashes per build by drawing 21 pilot ticks, seven saucer ticks and both steps of all four bugs at the center and each horizontal edge. All matched. All 59 PNGs in the original gallery were byte-identical across the builds. We stacked the four original bug images and two hulls vertically without scaling to produce the two additional sheets. [Turbo Go also built and ran the demo](#embedded-artwork).

**Distribution.** The six source files total 15,089 bytes. With `go build -trimpath -buildvcs=false` and the settings below, executable sizes were 13,430,722 bytes (control), 13,588,130 bytes (P1) and 13,587,650 bytes (P1 + P2). The final increase was 156,928 bytes. The production executable now includes PNG decoding. The game needs no separate image files.

<details>
<summary>How to repeat the comparison</summary>

Use three independent source directories. Keep the module files and reference hashes identical. The intermediate P1 build uses the new loader and just `pilot.png` and `saucer.png`. Start from the control, replace the pilot and saucer constructors with their embedded versions and remove the old pilot painter. Keep the control's `wordSprite`, `makeBugSprites` and `makeShips` implementations. Use the updated pilot tests and move the original gallery's `importSprite` helper into the loader.

The [combined preparation benchmark](../cmd/space-gophers/components_test.go) runs all five constructors once per iteration. In the control and P1 harnesses, replace `makeBugSheet()` with `makeBugSprites()` and `makeTitleWords()` with the two `wordSprite` calls from the [original title code](https://github.com/cliffom/space-gophers/blob/turbo-graphics-v0.22.0-baseline/cmd/space-gophers/title.go). The other 48 timed benchmarks already existed. The order of benchmark declarations can differ between binaries.

We used an Apple M4 Max on AC power, macOS 27.2.1 arm64, Go 1.27.5 and `benchstat` at `331cfee220ce`. Set `GOWORK=off GOPROXY=off GOMAXPROCS=1 CGO_ENABLED=0 GOFLAGS=''` with the dependencies cached. Compile once in each copy with `go test -mod=readonly -c -o "$binary" ./cmd/space-gophers` using an absolute output path. From each copy's `cmd/space-gophers` directory, run its binary to verify the tests and discard a 100 ms warm-up of every benchmark.

Run the following pair for each binary in each round. The order was ABC, CBA, BCA, ACB, CAB, BAC with A = control, B = P1 and C = P1 + P2. The 49 timed cases plus one fixed wave gave 900 samples. Save the fixed-wave samples separately as `GameplayFixedWave` to keep them apart from the timed `Gameplay` samples.

```sh
"$binary" -test.run '^$' -test.bench . -test.benchmem -test.benchtime=250ms
"$binary" -test.run '^$' -test.bench '^BenchmarkGameplay$' -test.benchmem -test.benchtime=1882x
```

For the separate ten-round repeat, cycle through the same orders. This adds 390 samples across 13 benchmarks.

```sh
focus='^Benchmark(PrepareArtwork|TitleLettering|Ship|PreparePilot|PrepareSaucer|MakeBuiltinSprites|MakeBugSprites|Swarm|Pilot|Saucer|Title|Gameplay)$|^BenchmarkFullWave$/^Reused$'
"$binary" -test.run '^$' -test.bench "$focus" -test.benchmem -test.benchtime=250ms
```

After the first suite showed small changes outside the migrated drawing paths, we repeated eight drawing workloads in a separate series. Use the same ten-round procedure with `focus='^Benchmark(Shots|Text|Planet|Mountains)$'` and a fresh 100 ms warm-up. These 240 samples bring the total to 1,530 across all three series.

The [complete results](benchmarks-embedded-artwork.csv) report medians for time, bytes and allocations per operation, plus all three timing comparisons. CI columns show the larger distance from the median to either end of its 95% interval, rounded to a percentage. P-values are two-sided and unadjusted for multiple comparisons. Treat isolated small differences in the full suite as leads for a repeat test.

</details>

### Image regions in v0.22.0

We compared the [v0.21.2 tag](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.21.2-baseline) (**base**), the same source with only `go.mod` and `go.sum` updated to v0.22.0 (**pin**), and the [original v0.22.0 tag](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-baseline) with the new [bug and saucer](https://github.com/cliffom/space-gophers/blob/turbo-graphics-v0.22.0-baseline/cmd/space-gophers/sprites.go), [pilot](https://github.com/cliffom/space-gophers/blob/turbo-graphics-v0.22.0-baseline/cmd/space-gophers/title.go) and [sheet](https://github.com/cliffom/space-gophers/blob/turbo-graphics-v0.22.0-baseline/cmd/space-gophers/pen.go) code (**regions**). Comparing the last two isolates the game changes. Gallery generation, PNG import and pixel checks run outside the timed loops.

**Pixel identity.** All three builds matched the unchanged 11 scenes and 2,074 replay frames on standalone, offset and nested canvases. We also compared 108 full-frame hashes from isolated poses at the center and both horizontal edges. These covered both steps for every bug, pilot blink and antenna transitions, and the saucer light cycle. All matched. The tagged [artwork gallery](#artwork-gallery) separately verified 59 PNG round trips through the new v0.22.0 importer.

**Ten-round medians.** An asterisk marks a timing difference with p ≥ 0.05. Percentages use unrounded medians.

| Benchmark | v0.21.2 | v0.22.0 pin | v0.22.0 regions | Regions vs base | Regions vs pin |
| --- | ---: | ---: | ---: | ---: | ---: |
| `Gameplay` | 82.66 µs | 82.52 µs | 82.40 µs | -0.31% \* | -0.14% \* |
| `FullWave/Reused` | 155.43 ms | 155.15 ms | 154.91 ms | -0.34% \* | -0.16% \* |
| `Title` | 111.29 µs | 111.07 µs | 111.21 µs | -0.07% \* | +0.13% \* |
| `Swarm` | 7.89 µs | 7.92 µs | 7.96 µs | +0.87% | +0.57% |
| `Pilot` | 4.31 µs | 4.29 µs | 4.29 µs | -0.55% | -0.05% \* |
| `Saucer` | 788.00 ns | 787.00 ns | 784.40 ns | -0.46% \* | -0.33% \* |
| `MakeBugSprites` | 1.77 µs | 1.76 µs | 1.65 µs | -7.01% | -6.69% |
| `PreparePilot` | 141.81 µs | 140.72 µs | 138.77 µs | -2.14% | -1.39% |
| `PrepareSaucer` | 6.33 µs | 6.32 µs | 5.55 µs | -12.25% | -12.08% |
| `MakeBuiltinSprites` | 9.66 µs | 9.65 µs | 9.53 µs | -1.35% | -1.24% |

**Construction.** Preparing the bugs, pilot and saucer once each allocated 66,664 fewer bytes and made 10 fewer allocations in total. The four whole bugs saved 192 bytes and eight allocations. Painting directly into frame views saved 57,376 bytes and two allocations for the pilot and 9,096 bytes for the saucer. The sheets retain the same pixel payload. The built-in sprite benchmark already includes the bugs, so its savings count only once.

**Drawing.** Gameplay, a warmed wave and the title showed no clear timing change and stayed at 0 B/op and 0 allocs/op. The 36-bug swarm took 1.89% longer than v0.21.2 in the six-round suite. In the repeat, the difference was 68.5 ns against v0.21.2 and 45 ns against the pin (p = 0.029 for the latter). We kept the four whole sprites for simpler artwork and cheaper setup. The extra work was too small to detect in gameplay. The full suite also showed a 2.26% increase for intact shelters against v0.21.2. The pin alone measured 3.14% higher, and the difference between the two v0.22.0 builds was inconclusive.

The [complete results](benchmarks-v0.22.0.csv) include all three pairwise differences, two-sided p-values, median bytes and allocations per operation. Each CI column gives the larger distance from the median to either end of the 95% interval as a rounded percentage. Negative changes mean less time.

<details><summary>Measurement procedure</summary>

- Use separate copies with their own module files and identical benchmark harnesses. Add `BenchmarkPreparePilot` and `BenchmarkPrepareSaucer` to the two old renderers, calling `makePilotSprites()` and `makeSaucers()` once per iteration. In the new renderer the pilot constructor is `makePilotFrames()`.
- We used an Apple M4 Max on AC power, macOS 27.2.1 arm64, Go 1.27.5 and `benchstat` at `331cfee220ce`. Set `GOWORK=off CGO_ENABLED=0 GOMAXPROCS=1 GOFLAGS=''`. Build each test binary once with `go test -mod=readonly -c` and run it from its package directory. Verify the test suite before timing.
- Discard a 100 ms warm-up per benchmark. Run `-test.run '^$' -test.bench . -test.benchmem -test.benchtime=250ms` and separately `-test.bench '^BenchmarkGameplay$' -test.benchtime=1882x` with the same test and memory flags. The fixed run measures each tick of exactly one wave. Alternate the three builds in order ABC, CBA, BCA, ACB, CAB, BAC with A = base, B = pin, C = regions. This gives 882 samples across 48 timed benchmarks and the fixed wave.
- Repeat ten cases at 250 ms for ten rounds, cycling through those same orders. Use `-test.bench '^Benchmark(PreparePilot|PrepareSaucer|MakeBuiltinSprites|MakeBugSprites|Swarm|Pilot|Saucer|Title|Gameplay)$|^BenchmarkFullWave$/^Reused$'`. Keep these 300 samples separate from the full suite.

</details>

### Three-way baseline comparison

**v0.21.2 recovered the text and HUD losses from v0.21.0.** In the ten-round repeat, drawing the HUD took 1.56 µs less than on v0.21.0 and 1.12 µs less than on v0.17.0. A full gameplay tick and redraw took 1.76 µs less than on v0.21.0, about 0.011% of a 60 Hz frame budget.

We ran [v0.17.0](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.17.0-baseline), [v0.21.0](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.21.0-baseline) and [v0.21.2](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.21.2-baseline) together. The last two have identical game code, benchmarks and reference files, so that comparison isolates the graphics upgrade. The v0.17.0 game used colored glyph sprites and drew its score without the later fit check. The [earlier two-way run](#v0170-vs-v0210-benchmarks) is preserved below.

These are the **ten-round medians**. Both change columns compare v0.21.2 with the indicated baseline. A negative percentage means less time.

| Benchmark | v0.17.0 | v0.21.0 | v0.21.2 | vs v0.17.0 | vs v0.21.0 |
| --- | ---: | ---: | ---: | ---: | ---: |
| `Text` | 347.55 ns | 464.65 ns | 325.15 ns | -6.45% | -30.02% |
| `HUDNumbers` | 566.45 ns | 846.65 ns | 527.70 ns | -6.84% | -37.67% |
| `HUD` | 10.47 µs | 10.91 µs | 9.34 µs | -10.73% | -14.34% |
| `Title` | 111.58 µs | 114.68 µs | 111.42 µs | inconclusive | -2.84% |
| `Gameplay` | 84.37 µs | 84.62 µs | 82.86 µs | -1.79% | -2.08% |
| `GameplayFixedWave` | 84.15 µs | 84.47 µs | 82.48 µs | -1.98% | -2.35% |
| `FullWave/Reused` | 157.96 ms | 158.70 ms | 155.79 ms | -1.37% | -1.83% |
| `SkyGradient` | 42.87 µs | 42.86 µs | 43.36 µs | +1.16% | +1.18% |
| `Mountains/Refresh` | 53.81 µs | 53.65 µs | 54.30 µs | +0.91% | +1.20% |

The [upstream optimizations](https://github.com/cliffom/turbo-graphics/blob/v0.21.2/docs/OPTIMIZATION.md) apply directly to the 3× score digits and the two 960×64 HUD clears. The sky uses 90 shallow 960×8 bands, which still use row copies.

**Allocations.** All 47 cases had identical bytes and allocations per operation on v0.21.0 and v0.21.2. Each fresh wave used 1,280 bytes in eight allocations. Every warmed wave used zero bytes and zero allocations. Building the font used 2,144 bytes in 45 allocations on both newer builds, down from 66,281 bytes in 615 allocations on v0.17.0.

**Pixels.** All three builds matched the same 2,074 replay hashes on standalone, offset and nested canvases. The 11 reference scenes also passed on each canvas. A separate byte comparison of the 11 scenes and four quit-prompt states found identical RGBA output on v0.21.0 and v0.21.2. Compared with v0.17.0, only the approved inner border pixels changed in help (2,408 pixels), pause (1,652) and game over (1,732). No reference files changed in this upgrade.

#### Accepted sky and mountain regressions

**We accept both regressions in v0.21.2 and will keep the current renderer.** Compared with v0.21.0, the ten-round repeat measured an extra 0.51 µs per sky gradient (+1.18%, p = 0.003) and 0.65 µs per mountain refresh (+1.20%, p < 0.001). The initial sky result was inconclusive. Mountain refresh took 0.64% longer in the initial run.

Even if both operations ran once every frame, their combined increase would use about 0.007% of a 60 Hz frame budget. In play, the game reuses the mountain cache between refreshes. The full suite measured a 4.12% reduction in time for the 855-tick mountain cycle. The repeat measured a 2.08% reduction in gameplay time per tick.

Both benchmarks remain regression controls for future upgrades. Revisit the decision if a significant slowdown reaches either [Turbo Graphics investigation threshold](https://github.com/cliffom/turbo-graphics/blob/v0.21.2/docs/CONTRIBUTING.md#performance-regression-review) (5% or an extra 0.20 ms per representative frame), or if profiling shows a meaningful cost in another game or scene.

#### Interpreting the full suite

The six-round run measured 30.01% less time for text, 38.78% less for HUD numbers and 13.22% less for the HUD versus v0.21.0 (each p = 0.002). The initial fixed-wave and warmed-wave differences were inconclusive (p = 0.093 and 0.065). Both improved in the repeat (p < 0.001). We kept all samples, including a 236.37 µs fixed-wave tick average on v0.17.0 that widened its interval.

Several clock operations still cost more than on v0.17.0. We found no significant change in those update-only timings from v0.21.0 to v0.21.2.

The [full results](benchmarks-v0.21.2.csv) cover 46 benchmarks plus `GameplayFixedWave`, a separate `Gameplay` run over exactly 1,882 ticks. It measures time per tick. `FullWave/Reused` measures the entire wave with warmed slices. These workloads overlap, so their savings do not add up.

We ran the three game snapshots with their pinned modules on an Apple M4 Max on AC power (macOS 27.2.1 arm64, Go 1.27.5, `GOMAXPROCS=1`, cgo off). Each binary passed its own tests and ran one discarded 100 ms warm-up per timed benchmark. The full suite used 450 ms per timed case and all six permutations of build order, for 846 samples including the fixed waves. We then repeated seven cases in ten rounds at 250 ms per case. A final ten rounds rechecked the fixed wave and mountain refresh separately. The two follow-ups added 270 samples. These are offscreen CPU timings. They exclude presentation, device polling and audio playback.

The CSV reports medians per operation, all three pairwise changes and two-sided p-values from `benchstat` (`331cfee220ce`). Each CI column gives the larger distance from the median to either end of its 95% confidence interval as a rounded percentage. Treat p ≥ 0.05 as inconclusive and small isolated differences across the suite with caution.

<details>
<summary>Reproduce the three-way comparison</summary>

Fetch the three Space Gophers tags, then run this Bash block from the repository root. Each test binary reads its own reference files. Keep the timed, fixed-wave and confirmation samples in separate files. The optional `benchstat` commands compare each pair.

```bash
(
  set -euo pipefail
  export GOWORK=off GOMAXPROCS=1 CGO_ENABLED=0 GOFLAGS='' LC_ALL=C
  out=$(mktemp -d)
  echo "$out"
  versions=(0.17.0 0.21.0 0.21.2)
  orders=(012 210 120 021 201 102)
  sample() (
    cd "$out/$1/cmd/space-gophers"
    "$out/$1.test" -test.run '^$' -test.bench "$2" -test.benchmem -test.benchtime="$3"
  )
  for v in "${versions[@]}"; do
    mkdir "$out/$v"
    git archive "turbo-graphics-v$v-baseline" | tar -xf - -C "$out/$v"
    (
      cd "$out/$v/cmd/space-gophers"
      go test -mod=readonly -c -o "$out/$v.test" .
      "$out/$v.test" -test.v > "$out/$v-tests.txt"
    )
  done
  for v in "${versions[@]}"; do sample "$v" . 100ms > /dev/null; done
  filter='^Benchmark(Text|HUDNumbers|HUD|Title|Gameplay|SkyGradient)$|^BenchmarkFullWave$/^Reused$'
  for series in full repeat recheck; do
    rounds=6
    if [[ $series != full ]]; then rounds=10; fi
    for ((i=0; i<rounds; i++)); do
      order=${orders[i%6]}
      for j in 0 1 2; do
        v=${versions[${order:j:1}]}
        if [[ $series == full ]]; then
          sample "$v" . 450ms >> "$out/$v-full.txt"
          sample "$v" '^BenchmarkGameplay$' 1882x >> "$out/$v-wave.txt"
        elif [[ $series == recheck ]]; then
          sample "$v" '^BenchmarkGameplay$' 1882x >> "$out/$v-checkwave.txt"
          sample "$v" '^BenchmarkMountains$/^Refresh$' 250ms >> "$out/$v-refresh.txt"
        else
          sample "$v" "$filter" 250ms >> "$out/$v-repeat.txt"
        fi
      done
    done
  done
  if command -v benchstat >/dev/null; then
    cd "$out"
    for s in full wave repeat checkwave refresh; do
      benchstat "0.17.0-$s.txt" "0.21.0-$s.txt" "0.21.2-$s.txt"
      benchstat "0.21.0-$s.txt" "0.21.2-$s.txt"
    done
  fi
)
```

</details>

### v0.17.0 vs v0.21.0 benchmarks

**Gameplay time held steady.** A tick and redraw took 84.04 µs on v0.17.0 and 84.00 µs on v0.21.0 over the same first wave. Both builds finished a warmed wave with zero heap allocations. Font construction took 96.3% less time, while drawing the full HUD took 0.47 µs more per frame.

We compared the complete Space Gophers builds at [v0.17.0 (`7283037`)](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.17.0-baseline) and [v0.21.0 (`83fb073`)](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.21.0-baseline). Each used its own pinned Turbo Graphics release. The measurements include changes to the game and the library. For a library-only comparison, [hold the game revision fixed](#compare-a-turbo-graphics-upgrade).

Both test suites passed before timing. All 2,074 replay hashes matched across tags, including the one-pixel pulse rings. Of the 11 reference scenes, only help, pause and game over changed, each with a second pixel inside the panel border.

On an Apple M4 Max (darwin/arm64, Go 1.27.5), we ran six pairs of the full suite with `-benchmem -benchtime=450ms`, alternating which build ran first. Each pair also included a separate `Gameplay` run of exactly 1,882 ticks per build, labeled `GameplayFixedWave` below. Times are **medians per operation**, with the minimum and maximum in parentheses. Change uses the unrounded medians. Negative means less time. All runs were offscreen and excluded window presentation, hardware polling and audio playback.

| Gameplay and title | v0.17.0 | v0.21.0 | Change |
| --- | ---: | ---: | ---: |
| `Gameplay` | 83.86 µs (82.28–85.37) | 84.23 µs (84.00–85.04) | +0.44% |
| `GameplayFixedWave` | 84.04 µs (83.24–86.50) | 84.00 µs (83.24–84.40) | -0.05% |
| `FullWave/Fresh` | 157.75 ms (155.30–158.87) | 157.27 ms (157.01–163.27) | -0.31% |
| `FullWave/Reused` | 157.71 ms (155.68–161.36) | 158.19 ms (156.60–161.59) | +0.31% |
| `Title` | 111.99 µs (110.40–114.85) | 114.41 µs (113.61–115.28) | +2.16% |

`Gameplay` cycles through the wave for the duration of the timed sample. `GameplayFixedWave` reports the cost per tick for one wave. The two `FullWave` rows measure the [entire wave](#full-wave-allocations). Go's `benchstat` found no significant difference in those four comparisons (all p ≥ 0.39). The animated title took 2.42 µs longer per frame. Treat small differences as estimates from one machine, especially across this many comparisons.

#### Font construction and drawing

| Construction and text | v0.17.0 | v0.21.0 | Change |
| --- | ---: | ---: | ---: |
| `MakeFonts` | 27.70 µs (26.81–30.03) | 1.02 µs (0.99–1.08) | -96.30% |
| `MakeBuiltinSprites` | 35.67 µs (34.95–39.16) | 8.63 µs (8.52–8.74) | -75.81% |
| `MakeBugSprites` | 1.65 µs (1.63–1.70) | 1.65 µs (1.63–1.68) | +0.33% |
| `Text` | 336.40 ns (334.00–344.10) | 465.00 ns (461.40–469.40) | +38.23% |
| `HUDNumbers` | 550.60 ns (542.60–564.40) | 852.90 ns (845.50–858.40) | +54.90% |
| `HUD` | 10.24 µs (10.17–10.56) | 10.71 µs (10.38–10.88) | +4.62% |

The [font constructor](../cmd/space-gophers/pen.go) now copies the glyph masks into one bitmap face. The old constructor built 301 colored sprites. `MakeBuiltinSprites` includes that font work plus the same 27 other sprites in both builds. These benchmarks exclude package initialization and the rest of startup.

The same preformatted label and digits took 129 ns longer to draw. Formatting, measuring and drawing the three HUD numbers took 302 ns longer. The [HUD benchmark](../cmd/space-gophers/components_test.go) uses a score of 12,345, so it exercises the fit check at normal size. The tests cover shrinking longer values separately.

#### Heap allocations

| Heap per operation | v0.17.0 bytes | v0.21.0 bytes | v0.17.0 allocations | v0.21.0 allocations |
| --- | ---: | ---: | ---: | ---: |
| `FullWave/Fresh` | 1,280 | 1,280 | 8 | 8 |
| `MakeFonts` | 66,281.5 | 2,144 | 615 | 45 |
| `MakeBuiltinSprites` | 75,833.5 | 11,696 | 669 | 99 |
| `MakeBugSprites` | 2,304 | 2,304 | 16 | 16 |

The table lists median bytes and allocations per operation. All other cases had medians of **0 B/op and 0 allocs/op**. Three individual clock replays with drawing reported 1–6 B/op and zero whole allocations per operation. Per-tick averages can hide occasional allocations. Every fresh wave allocated 1,280 bytes in eight allocations for shots and bursts. Reusing those slices eliminated all eight in every sample.

<details>
<summary>Input, simulation, sprites, projectiles, scenery and caches (36 benchmarks)</summary>

The [clock replays](#simulation-clock) cover 180 ticks each. At 120 Hz the updates alone took 2.62 µs longer in v0.21.0. With drawing included, `benchstat` found no significant difference at any of the three display rates. Input mapping increased by less than half a nanosecond per operation.

| Input and simulation | v0.17.0 | v0.21.0 | Change |
| --- | ---: | ---: | ---: |
| `ReadInput/Neutral` | 13.12 ns (12.84–13.22) | 13.46 ns (13.32–13.75) | +2.59% |
| `ReadInput/Active` | 13.07 ns (12.98–13.21) | 13.38 ns (13.23–13.50) | +2.33% |
| `SimulationClock/Early` | 51.53 ns (49.58–53.09) | 58.11 ns (57.33–58.44) | +12.78% |
| `SimulationClock/OneTick` | 91.55 ns (87.06–93.91) | 96.22 ns (95.91–97.41) | +5.10% |
| `SimulationClock/CatchUp` | 157.85 ns (151.20–158.90) | 161.75 ns (159.20–163.80) | +2.47% |
| `SimulationClock/LongGap` | 90.14 ns (86.47–91.54) | 95.24 ns (93.63–95.81) | +5.66% |
| `SimulationClock/BufferedTap` | 135.80 ns (130.50–138.40) | 147.55 ns (144.80–148.50) | +8.65% |
| `ClockReplay/30Hz/Updates` | 24.60 µs (23.75–25.25) | 25.11 µs (24.80–25.39) | +2.05% |
| `ClockReplay/60Hz/Updates` | 28.17 µs (27.19–28.53) | 29.25 µs (28.80–29.57) | +3.83% |
| `ClockReplay/120Hz/Updates` | 36.14 µs (34.65–36.95) | 38.76 µs (38.28–39.46) | +7.25% |
| `ClockReplay/30Hz/WithDraw` | 8.29 ms (7.97–8.43) | 8.23 ms (8.19–8.27) | -0.74% |
| `ClockReplay/60Hz/WithDraw` | 15.89 ms (15.43–15.99) | 15.97 ms (15.80–16.07) | +0.56% |
| `ClockReplay/120Hz/WithDraw` | 15.83 ms (15.47–16.15) | 16.04 ms (15.88–16.52) | +1.32% |

| Sprites and projectiles | v0.17.0 | v0.21.0 | Change |
| --- | ---: | ---: | ---: |
| `Swarm` | 7.91 µs (7.86–7.98) | 7.86 µs (7.80–7.99) | -0.70% |
| `Ship` | 321.55 ns (315.20–324.90) | 324.50 ns (320.10–331.10) | +0.92% |
| `Hearts` | 153.55 ns (149.90–155.20) | 153.85 ns (152.40–154.80) | +0.20% |
| `Shots` | 114.90 ns (112.80–116.10) | 114.20 ns (113.10–116.80) | -0.61% |
| `Projectiles/NormalLaser` | 31.12 ns (30.68–31.58) | 30.94 ns (30.80–31.15) | -0.59% |
| `Projectiles/ChargedLaser` | 31.05 ns (30.61–31.51) | 30.97 ns (30.61–31.40) | -0.26% |
| `Projectiles/EnemyShot` | 49.23 ns (48.74–49.94) | 48.99 ns (48.68–49.49) | -0.49% |
| `Projectiles/FullWave` | 407.27 µs (404.48–416.54) | 407.12 µs (403.24–411.08) | -0.04% |
| `Saucer` | 780.60 ns (776.40–784.70) | 779.70 ns (776.00–785.40) | -0.12% |
| `Pilot` | 4.32 µs (4.27–4.33) | 4.35 µs (4.28–4.38) | +0.81% |
| `TitleLettering` | 14.29 µs (14.14–14.41) | 14.40 µs (14.21–14.52) | +0.78% |

| Scenery and caches | v0.17.0 | v0.21.0 | Change |
| --- | ---: | ---: | ---: |
| `SkyGradient` | 42.62 µs (41.60–44.18) | 42.90 µs (42.50–44.42) | +0.66% |
| `Planet` | 1.45 µs (1.44–1.47) | 1.47 µs (1.44–1.49) | +0.89% |
| `Moon/Gameplay` | 989.80 ns (983.50–1015.00) | 981.85 ns (975.90–997.00) | -0.80% |
| `Moon/Title` | 1.58 µs (1.57–1.61) | 1.60 µs (1.58–1.64) | +0.85% |
| `Mountains/DrawCanvas` | 9.55 µs (9.47–9.63) | 9.57 µs (9.50–9.78) | +0.24% |
| `Mountains/Still` | 12.25 µs (12.05–12.90) | 12.34 µs (12.19–12.46) | +0.76% |
| `Mountains/Scrolling` | 15.77 µs (15.54–16.36) | 15.81 µs (15.55–15.94) | +0.22% |
| `Mountains/Refresh` | 54.39 µs (53.43–55.62) | 53.68 µs (53.58–53.85) | -1.30% |
| `Mountains/FullCycle` | 13.30 ms (13.09–13.71) | 13.09 ms (13.04–13.15) | -1.58% |
| `Shelters/Intact` | 1.50 µs (1.47–1.52) | 1.51 µs (1.48–1.54) | +0.73% |
| `Shelters/Damaged` | 1.37 µs (1.34–1.40) | 1.40 µs (1.37–1.42) | +2.16% |
| `Shelters/DamageSequence` | 2.68 ms (2.66–2.69) | 2.68 ms (2.68–2.78) | +0.29% |

</details>

<details>
<summary>Repeat the six alternating pairs</summary>

Run this Bash block from the repository root with both tags available locally. Each binary reads its own reference files. The temporary directory holds the two source snapshots, test logs and raw benchmark samples. Compare the timed files separately from the fixed-length files so the two `Gameplay` measurements stay distinct.

```bash
(
  set -euo pipefail
  export GOWORK=off
  results=$(mktemp -d)
  echo "$results"
  for v in 17 21; do
    mkdir "$results/$v"
    git archive "turbo-graphics-v0.$v.0-baseline" | tar -x -C "$results/$v"
    (
      cd "$results/$v/cmd/space-gophers"
      go test -mod=readonly -c -o "$results/$v.test" .
      "$results/$v.test" -test.v > "$results/$v-tests.txt"
    )
  done
  for round in {1..6}; do
    order=(17 21)
    if ((round % 2 == 0)); then order=(21 17); fi
    for v in "${order[@]}"; do
      cd "$results/$v/cmd/space-gophers"
      "$results/$v.test" -test.run '^$' -test.bench . -test.benchmem \
        -test.benchtime=450ms >> "$results/$v.txt"
      "$results/$v.test" -test.run '^$' -test.bench '^BenchmarkGameplay$' \
        -test.benchmem -test.benchtime=1882x >> "$results/$v-wave.txt"
    done
  done
  if command -v benchstat >/dev/null; then
    cd "$results"
    benchstat 17.txt 21.txt
    benchstat 17-wave.txt 21-wave.txt
  fi
)
```

</details>

### Input mapping

Interactive play uses `WindowOptions.HandleClose` by default. During a run, `Input.CloseRequested()` opens a confirmation over the frozen playfield using the pause panel's viewport. The animation handles Y and N before simulation or sound dispatch so cancellation restores the previous screen. The title and game-over screens exit immediately. Demo mode and `-confirm-quit=false` leave closing to the window backend.

Run `make bench-input` to check the controls and measure [`readInput`](../cmd/space-gophers/main.go). The [input tests](../cmd/space-gophers/input_test.go) use `graphicstest` to feed the game mouse clicks, held buttons, drags across the canvas boundary and simultaneous keyboard input. They also check that a controller connected with a tilted stick requires centering and that movement starts only beyond ±0.35.

`BenchmarkReadInput/Neutral` maps an empty `graphics.Input`. `Active` connects a controller at rest, then captures a single update with D, Space and the east and west face buttons pressed. It checks for movement to the right, firing, pulse and mute before timing begins. Both cases reuse one snapshot so that the measurement excludes scheduling and input filtering.

With Turbo Graphics v0.10.0 on an Apple M4 Max and Go 1.27.5, six 450 ms samples gave medians of **13.38 ns** for neutral input and **13.52 ns** for active input. Both measured **0 B/op and 0 allocs/op**.

### Simulation clock

Run `make bench-clock` to test and benchmark the 60 Hz simulation. The [clock tests](../cmd/space-gophers/clock_test.go) also run under `go test ./...`. The cadence test checks the tick count, draw count and remaining pulse time at every callback at 30, 60, 75, 90, 120, 144 and 165 Hz. It computes each timestamp from the frame number to avoid cumulative rounding errors.

Input tests cover short taps, held controls, a disconnect followed by a reconnect between ticks, and brief focus loss. A 250 ms interval runs 15 ticks. A longer gap clears pending input and pauses a live battle, while the demo advances one tick.

The [animation tests](../cmd/space-gophers/animation_test.go) check that a two-tick catch-up produces one game-over redraw and one loss sound. The demo must stop at wave two with 2,750 points after one launch update and 1,882 gameplay ticks at 30, 60 and 120 Hz.

Turbo Graphics v0.10.0 added `graphicstest.NewFixed`, which runs the same scheduler as `Canvas.AnimateFixed` without opening a window. Each call to `Frame` supplies a timestamp and a `graphicstest.Sample` containing the held controls. The benchmarks reuse the driver with `Reset(start)`, which primes the clock with neutral input. They reset the game state separately. To repeat the timing samples, run

```sh
go test -run '^Test(SimulationClock|GamepadDisconnectBetweenTicks|AnimationRedraw|DemoClearsWave)' -bench '^Benchmark(SimulationClock|ClockReplay)$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

`BenchmarkSimulationClock` starts each operation on the idle title screen with a reset clock and skips drawing. The original v0.6.0 benchmark received already mapped game controls. The v0.8.0 measurement also includes resetting the input filter, processing raw input and dispatching the game's callbacks. These timings describe different amounts of work.

| Case | Work per operation | v0.6.0 local clock | v0.8.0 with input |
| --- | --- | ---: | ---: |
| `Early` | Half a tick elapsed, no update | 11.17 ns | 53.82 ns |
| `OneTick` | One update | 16.76 ns | 87.17 ns |
| `CatchUp` | Three updates in one callback | 27.05 ns | 142.40 ns |
| `LongGap` | One update after a one-second gap | 17.00 ns | 86.84 ns |
| `BufferedTap` | Two callbacks, a fire tap and one update | 26.17 ns | 134.25 ns |

`BenchmarkClockReplay` starts from a fresh wave with warmed shot and explosion slices. One operation plays three simulated seconds using the demo pilot. `Updates` measures scheduling and simulation. `WithDraw` also calls `game.draw` once per batch, excluding the initial paint and demo banner.

For a like-for-like replay, a temporary v0.6.0 build passed neutral samples through its own `window.advance`, `readInput` and local clock. The v0.8.0 build used the former private test driver. Both processed 180 ticks.

| Display rate | Callbacks | Draws | v0.6.0 updates | v0.8.0 updates | v0.6.0 with draw | v0.8.0 with draw |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 30 Hz | 90 | 90 | 23.51 µs | 24.46 µs | 9.22 ms | 9.08 ms |
| 60 Hz | 180 | 180 | 27.17 µs | 28.15 µs | 17.95 ms | 17.58 ms |
| 120 Hz | 360 | 180 | 35.75 µs | 36.20 µs | 17.92 ms | 17.56 ms |

Both tables show medians of six alternating pairs on an Apple M4 Max with Go 1.27.5. All samples measured **0 B and 0 allocations per operation**. These offscreen measurements exclude hardware polling, audio playback and presentation. Use a windowed replay to assess display pacing and input latency.

#### Migrating to `graphicstest`

The v0.9.2 baseline at `c48508c` used a temporary copy of Turbo Graphics with a private clock driver. The v0.10.0 tests use the released module directly. The following medians cover six alternating pairs at 250 ms per sample on the same machine and Go version. All 11 clock cases stayed at **0 B/op and 0 allocs/op**.

| Work per operation | v0.9.2 private driver | v0.10.0 `graphicstest` |
| --- | ---: | ---: |
| Early | 52.61 ns | 50.28 ns |
| One tick | 85.30 ns | 90.01 ns |
| Catch up three ticks | 138.65 ns | 155.70 ns |
| Long gap | 85.12 ns | 89.44 ns |
| Buffered tap | 131.65 ns | 134.55 ns |
| 30 Hz replay, updates only / with draw | 24.95 µs / 8.91 ms | 24.40 µs / 8.82 ms |
| 60 Hz replay, updates only / with draw | 28.27 µs / 17.32 ms | 27.83 µs / 17.15 ms |
| 120 Hz replay, updates only / with draw | 37.20 µs / 17.56 ms | 36.18 µs / 17.26 ms |

The three-tick case took an additional 17 ns on the idle title screen. The demo replay measured slightly faster at each display rate, with overlapping timing ranges across versions. The comparison includes both the library change and the test driver change.

### Full-wave allocations

Run `make bench-wave` to measure all 1,882 updates and redraws as one operation. Go reports whole allocations per operation, so a per-tick benchmark can round occasional allocations down to zero. Each variant runs three waves and reports time, bytes and allocations per wave.

- `BenchmarkFullWave/Fresh` starts each wave with empty, zero-capacity shot and explosion slices. The measurement includes growing both slices during play.
- `BenchmarkFullWave/Reused` runs the demo once before timing to establish the slice capacities. Each measured wave starts from the same initial game state with those backing arrays available for reuse.

[TestFullWaveAllocations](../cmd/space-gophers/game_test.go) requires the pilot to reach wave two after 1,882 ticks with zero heap allocations using the warmed slices. Both benchmarks create the screen and drawing caches before timing begins and include all cache refreshes during play. Pixel verification runs separately.

### Drawing projectiles

Run `make bench-projectiles` to check the recorded wave and measure the 2× sprite draws tracked in [Turbo Graphics #12](https://github.com/cliffom/turbo-graphics/issues/12). The individual cases call `DrawSprite` once at the same positions used in `BenchmarkShots`. The three-shot and full-wave cases also include the game's [sprite selection and positioning](../cmd/space-gophers/draw.go).

`BenchmarkProjectiles/FullWave` copies the shots after each demo update before timing starts. One operation replays all 1,882 frames, including empty frames, through `pen.shots`. It excludes simulation, other drawing and pixel capture. [TestProjectileSequence](../cmd/space-gophers/render_test.go) checks every frame against a fresh simulation, verifies the counts (3,939 normal lasers, 5,414 charged lasers and 1,776 enemy shots) and requires zero allocations during drawing.

The v0.11.0 baseline uses six 450 ms samples on an Apple M4 Max with Go 1.27.5, darwin/arm64. All samples measured **0 B/op and 0 allocs/op**.

| Work per operation | Median | Range |
| --- | ---: | ---: |
| Normal laser (5×11) | 65.30 ns | 64.00–65.74 ns |
| Charged laser (5×11) | 65.00 ns | 64.79–65.85 ns |
| Enemy shot (7×12) | 102.55 ns | 99.17–104.40 ns |
| Three projectiles | 258.05 ns | 252.90–260.30 ns |
| First wave, 11,129 projectile draws | 855.13 µs | 835.54–863.90 µs |

To repeat the baseline, run

```sh
go test -run '^TestProjectileSequence$' -bench '^Benchmark(Shots|Projectiles)$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

### Drawing the swarm

The four bugs share a 13×36 sprite. Each 13×9 region contains one design. `DrawSpriteRegion` draws the top eight rows of that region as the body and the last row as the feet. The feet move one logical pixel to either side, half the width of an artwork cell. Drawing them separately preserves both poses with the same artwork. The side appendages still use rectangles.

`BenchmarkSwarm` draws 36 bugs, alternating poses over a fixed sky. `BenchmarkMakeBugSprites` measures decoding and preparing the whole sheet once. The historical v0.2.0 renderer split them into eight separate sprites. Four paired runs on an Apple M4 Max with Go 1.27.5 gave these median times, alternating which version ran first and using `-benchtime=750ms`.

| Work per iteration | v0.1.2 cell drawing | v0.2.0 sprites |
| --- | ---: | ---: |
| Full swarm | 93.41 µs | 32.14 µs |
| Gameplay tick and redraw | 363.52 µs | 339.73 µs |

Both swarm renderers allocated zero bytes per iteration. All nine game frames and two extra frames covering both poses at each canvas edge matched pixel for pixel.

### Drawing text and shelters

At startup, [pen.go](../cmd/space-gophers/pen.go) passes the original five-bit rows to `graphics.NewBitmapFace` with a one-column gap. `TextWithStyle` centers a line at the supplied position and applies the color and scale when drawing. [TestFontMasks](../cmd/space-gophers/render_test.go) checks the ink and transparent gaps against the original masks. The shaded title words still use their own sprites.

The [HUD](../cmd/space-gophers/draw.go) pads the score and best score to six digits and the wave to two. Floating scores stay centered without padding. `TextSizeWithStyle` measures each HUD value at 1×. Values that fit at 3× keep their original centers. Longer values align to the right of the available field and shrink to 2× or 1× when needed. [TestHUDNumbers](../cmd/space-gophers/render_test.go) checks digit placement through the largest positive `int`.

[newPen](../cmd/space-gophers/pen.go) creates seven reusable screen views with `Canvas.View`. Each view clips drawing to its own bounds and shares the screen's pixels. The playfield view is 960×592 physical pixels. Its `pixelY` helper subtracts the 32-row score bar before scaling, so game coordinates stay the same. The status bar occupies the last 32 logical rows. The demo banner starts at (242, 2) within the status bar, leaving the pulse meter and divider intact. The title screen draws its credit in the same status area without clearing the sky behind it.

The help, pause and game-over panels share a [frame drawing routine](../cmd/space-gophers/draw.go) that reads the view's dimensions. The panels, title screen and wave-clear message use the same `centered` helper to place text halfway across the current drawing surface. To move a panel vertically, change its starting row in `newPen`. [TestPanelRedrawAllocations](../cmd/space-gophers/render_test.go) checks that all three screens redraw without heap allocations, including a six-digit game-over score. The mountain and shelter caches keep separate transparent canvases for drawing at 2× scale.

Each 3×3 shelter brick uses one of twelve [sprites](../cmd/space-gophers/sprites.go). The row selects one of three base colors, the cell above determines whether the top is highlighted, and every third diagonal has a stripe.

Each shelter has a transparent 48×24 canvas. The four canvases hold 18 KiB of pixel data in total. When any of a shelter's eight rows changes, the [renderer](../cmd/space-gophers/draw.go) clears that canvas and redraws the surviving bricks, including newly exposed highlights. Each frame, `DrawCanvas()` places the nonempty shelters over the sky at 2× scale.

`BenchmarkShelters/DamageSequence` records the same 1,882 first-wave states as the pixel replay before starting the timer. Each iteration draws the whole sequence, including 47 shelter redraws across 44 frames. The [regression tests](../cmd/space-gophers/render_test.go) check the redraw count for each shelter and require zero allocations across the sequence.

### Checking a Turbo Graphics upgrade

For a fixed comparison, use the [retained HUD baseline](#turbo-graphics-reference-baseline). The commands below use the current checkout.

Run `make verify-pixels` for an uncached pixel check or `make bench-components` for the component benchmarks. Both use the current game code and run without a window. The full replay also runs under `go test ./...`. Use `go test -short ./...` to skip it while keeping the 11 scene checks.

To compare two builds, leave the baseline version pinned in `go.mod`. Pass a release version or the directory containing the candidate graphics module to `make compare-graphics`. The embedded artwork requires `graphics.NewFromImage` (v0.22.0 or later). To compare v0.21.x with v0.22.0, follow the [worktree instructions](#turbo-graphics-reference-baseline) with `tag=turbo-graphics-v0.22.0-baseline`. That revision uses the importer only in its separate gallery tests. For v0.17.0 through v0.20.0, run the comparison from [`turbo-graphics-v0.17.0-baseline`](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.17.0-baseline). For older releases, build the corresponding game revision separately, such as `4eb7ea1` for v0.16.0, `6e1167c` for v0.11.2, `aee2774` for v0.10.0 or `c48508c` for v0.9.2. These commands run a same-version control using the current pin and compare a local development checkout.

```sh
make compare-graphics GRAPHICS="$(GOWORK=off go list -m -f '{{.Version}}' github.com/cliffom/turbo-graphics)" ROUNDS=1
make compare-graphics GRAPHICS=../turbo-graphics
```

The [comparison script](../scripts/compare-graphics.sh) uses Bash and temporary Go module files with `GOWORK=off`. It leaves the game's dependency files alone. Both builds must pass all pixel checks before timing starts. A replay mismatch stops the run and reports the frame and expected and actual hashes.

By default the script runs six pairs, alternating which build goes first. Each build runs the benchmarks that use the public graphics API at 450 ms per sample and a separate `BenchmarkGameplay` sample of exactly 1,882 updates. The fixed run gives both builds the same sequence of game states. The summary compares median ns/op. Negative changes mean less time. Check the spread across rounds before interpreting small differences.

Each run gets its own directory under `benchmark-results/`. It contains `versions.txt`, verification logs, `summary.txt` and raw Go benchmark output including bytes and allocations per operation. The time-based samples are in `baseline.txt` and `candidate.txt`. The matching `-wave.txt` files contain the fixed-length samples.

| Component benchmark | One measured operation |
| --- | --- |
| `BenchmarkMakeBuiltinSprites` | Build the font, bug sheet, ships, hearts, projectiles and shelter bricks |
| `BenchmarkMakeBugSprites` | Decode the four bugs into one sprite |
| `BenchmarkPreparePilot` | Decode the pilot sheet and create four frame views |
| `BenchmarkPrepareSaucer` | Decode the saucer sheet and create three frame views |
| `BenchmarkPrepareArtwork` | Prepare all six embedded PNGs, including the two title words |
| `BenchmarkMakeFonts` | Build the 5×7 bitmap face from the original masks |
| `BenchmarkShip` | One ship and its exhaust, alternating normal and charged palettes every 48 ticks |
| `BenchmarkHearts` | Three life icons, two full and one empty |
| `BenchmarkShots` | One normal laser, one charged laser and one enemy shot |
| `BenchmarkProjectiles/NormalLaser`, `ChargedLaser` and `EnemyShot` | One fully visible projectile sprite at 2× |
| `BenchmarkProjectiles/FullWave` | Draw the [first wave’s projectile sequence](#drawing-projectiles) across 1,882 frames |
| `BenchmarkText` | The SCORE label at 2× and six preformatted digits at 3× |
| `BenchmarkHUD` | Force a full repaint of both bars, including score formatting, with 12,345 points |
| `BenchmarkHUDWave` | Replay 1,882 recorded HUD states with reuse, including change detection and repaints, excluding simulation and the playfield |
| `BenchmarkHUDNumbers` | Format and draw just the score, best score and wave, including leading zeros |
| `BenchmarkShelters/Intact` | Four intact shelters with a warm cache |
| `BenchmarkShelters/Damaged` | Four shelters with three impacts each and a warm cache |
| `BenchmarkShelters/DamageSequence` | Draw all four shelters over the full first wave, including cache refreshes |
| `BenchmarkNewPen` | Set up views and caches on an existing screen, once per pen |
| `BenchmarkSkyGradient` | Full-screen control that blends and fills all 90 bands using the first wave’s palette |
| `BenchmarkPlayfield/Gradient` | Blend and fill the 74 bands between the score and status bars |
| `BenchmarkPlayfield/Mountains` | Advance one tick and draw the visible ridges, including periodic cache refreshes |
| `BenchmarkPlayfield/Sky` | Advance one tick and draw the entire gameplay background, including stars, planet, moon and mountains |
| `BenchmarkPlanet` | The first wave’s radius-26 planet with its ring, without the surrounding sky |
| `BenchmarkTitleLettering` | The two shaded title words, SPACE and GOPHERS |
| `BenchmarkPilot` | One pilot at a fixed position, advancing the blink and antenna animations by one tick |
| `BenchmarkMountains/DrawCanvas` | Draw the cached 480×74 mountain canvas once at 2× scale |
| `BenchmarkMountains/Scrolling` | Full-screen control that advances one tick and draws both ridges and the base, including periodic cache refreshes |
| `BenchmarkMountains/Still` | Redraw an unchanged view from a warm cache |
| `BenchmarkMountains/Refresh` | Advance 19 ticks to force a refresh, then draw the new view |
| `BenchmarkMountains/FullCycle` | Draw ticks 1 through 855 as one operation, including all 63 refreshes |
| `BenchmarkMoon/Gameplay` and `BenchmarkMoon/Title` | One moon at the corresponding screen resolution |
| `BenchmarkSaucer` | One fully visible saucer, advancing its running lights by one tick |

The [component benchmarks](../cmd/space-gophers/components_test.go) use the same constructors and drawing methods as the game. Drawing benchmarks exclude startup work, pixel reads and hashing.

### Built-in sprite construction

The original [Turbo Go #247](https://github.com/cliffom/turbo-go/issues/247) benchmark built 328 sprites, including 301 glyphs (43 characters in seven colors). Today `BenchmarkMakeBuiltinSprites` prepares the bitmap face, loads the bug and ship sheets, and uses `graphics.MustNewSprite()` for 12 shelter bricks, three projectiles and two hearts. Both this benchmark and `BenchmarkPrepareArtwork` include the bug and ship sheets. Avoid adding their results together.

```sh
go test -run '^$' -bench '^BenchmarkMakeBuiltinSprites$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

To repeat the migration comparison, run the benchmark at `0fdefc4` for the local helper and on the v0.5.0 renderer for `MustNewSprite`. Six alternating pairs on an Apple M4 Max with Go 1.27.5 gave the following medians. The game pays this cost once at startup.

| Constructor | Time per set | Bytes per set | Allocations per set |
| --- | ---: | ---: | ---: |
| v0.4.1 with the local helper | 52.17 µs | 77,207 | 966 |
| v0.5.0 with `graphics.MustNewSprite` | 52.13 µs | 77,207 | 966 |

### Sky gradient

For [Turbo Go #257](https://github.com/cliffom/turbo-go/issues/257), `BenchmarkSkyGradient` runs the [gradient renderer](../cmd/space-gophers/sky.go) in full-screen mode. Each draw covers the 960×720 canvas with 90 calls to `FillRectangle`, each 960×8 physical pixels. The timed loop includes color blending and excludes the other sky layers. Use `BenchmarkPlayfield/Gradient` to measure the 74 bands left after [avoiding HUD overdraw](#avoiding-hud-overdraw).

```sh
go test -run '^$' -bench '^BenchmarkSkyGradient$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

The Turbo Graphics v0.4.0 baseline on an Apple M4 Max with Go 1.27.5 was **94.52 µs per gradient** (median of six samples). All six samples measured **0 B and 0 allocations per draw**.

### Procedural sprites

The [artwork helper](../cmd/space-gophers/pen.go) starts with a transparent canvas. Each call to `Canvas.Sprite()` saves an independent copy. Most artwork uses logical coordinates and draws at 2×. The moving sky shows through the rings and letter openings.

- [Planet](../cmd/space-gophers/sky.go) draws the rear arc, globe and front arc once for the title and once per gameplay palette.
- The [title words](../cmd/space-gophers/title.go) preserve the original four shading passes, slant, outline and shadow in two PNGs.
- The pilot and saucer use [embedded sheets](#embedded-artwork). `DrawCanvas` reads a prebuilt frame view at 2× for the pilot and 1× for the saucer. Keeping each frame the full sheet width preserves packed rows and avoids individual snapshot copies.

The four planets, two words and pilot sheet retain 487,528 bytes of pixel data. Four moons and the saucer sheet add another 71,344 bytes. The moons and saucer use physical pixels and draw at 1× to preserve the exact curves of the circles and ellipses.

These workloads match [Turbo Go #251](https://github.com/cliffom/turbo-go/issues/251). To repeat the comparison, run both commands on the direct renderer at `0d51209` and on the snapshot renderer at `4137662`. Both revisions use Turbo Graphics v0.3.0.

```sh
go test -run '^$' -bench '^Benchmark(Planet|TitleLettering|Pilot|Title)$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
go test -run '^$' -bench '^BenchmarkGameplay$' -benchmem -benchtime=1882x -count=6 ./cmd/space-gophers
```

Median time per draw on an Apple M4 Max with Go 1.27.5 and Turbo Graphics v0.3.0, alternating which build ran first across six pairs. The three individual components allocated zero bytes per draw. Frame allocation counts stayed the same.

| Work per iteration | Direct drawing | Snapshots | Time saved |
| --- | ---: | ---: | ---: |
| Ringed planet | 40.60 µs | 4.85 µs | 88.1% |
| Both title words | 573.31 µs | 47.37 µs | 91.7% |
| Pilot | 135.98 µs | 14.79 µs | 89.1% |
| Title screen | 1,030.26 µs | 331.04 µs | 67.9% |
| Gameplay tick and redraw | 307.54 µs | 270.33 µs | 12.1% |

The earlier v0.2.1 baseline measured 41.12 µs for the planet, 569.72 µs for both words and 133.29 µs for the pilot.

### Scrolling mountains

Each screen reuses one transparent 480×74 canvas. The two ridges move every 45 and 19 ticks. A change to either offset or to the palette triggers a redraw of both ridges. The title draws the full canvas at 2× scale and fills the solid area below it. Gameplay draws a [480×66 view](#avoiding-hud-overdraw) of the same pixels at 2× scale. Use `BenchmarkPlayfield/Mountains` for gameplay and `BenchmarkMountains` for the original full-screen workloads.

For [Turbo Go #261](https://github.com/cliffom/turbo-go/issues/261), `BenchmarkMountains/DrawCanvas` prepares the first wave’s ridges at tick 0 before timing starts. Each iteration measures only the fully visible 2× draw into a 960×148 region. The `Still` benchmark also checks the cache and fills the solid base.

```sh
go test -run '^$' -bench '^BenchmarkMountains$/^DrawCanvas$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

The Turbo Graphics v0.5.0 baseline on an Apple M4 Max with Go 1.27.5 was **29.36 µs per draw** (median of six samples). All six samples measured **0 B and 0 allocations per draw**.

The two scroll periods align every 855 ticks. With a fixed palette and a warm cache, 63 of those ticks redraw the ridges. The [mountain tests](../cmd/space-gophers/render_test.go) check that count and require zero allocations across a full cycle. Measuring one tick at a time can hide occasional allocations because Go reports whole allocations per operation.

For [Turbo Go #254](https://github.com/cliffom/turbo-go/issues/254), use `FullCycle` to measure all refreshes together. Each iteration draws tick 0 outside the timer to warm the cache and exclude the rewind from the previous cycle. The timed sequence uses the first wave's palette throughout.

```sh
go test -run '^$' -bench '^BenchmarkMountains$/^FullCycle$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

The following medians come from six rounds on an Apple M4 Max with Go 1.27.5, running the three builds in all six possible orders. The first two builds use the mountain renderer at `a4fb2f8` to isolate the library upgrade.

| Turbo Graphics | Mountain renderer | Time per cycle | Bytes allocated per cycle | Allocations per cycle |
| --- | --- | ---: | ---: | ---: |
| v0.3.0 | `Canvas.Sprite()` | 36.26 ms | 9.29 MB | 126 |
| v0.4.0 | `Canvas.Sprite()` | 32.00 ms | 9.29 MB | 126 |
| v0.4.0 | `DrawCanvas()` | 32.03 ms | 0 B | 0 |

The library upgrade accounted for the improvement in cycle time. On v0.4.0, drawing the canvas directly eliminated two allocations per refresh and kept full-cycle time within the variation between runs.

### Embedded artwork

Edit the six PNGs in [cmd/space-gophers/assets](../cmd/space-gophers/assets/). These files are the source artwork. The [loader](../cmd/space-gophers/assets.go) names each one in a `//go:embed` directive so a missing file fails the build. At startup it checks the dimensions, decodes the PNG and calls `graphics.NewFromImage` once per file. Use opaque or fully transparent pixels. Disable antialiasing and keep the transparent margins, which set the drawing anchors. Errors include the filename.

| Source | Pixels | Contents, top to bottom |
| --- | ---: | --- |
| [pilot.png](../cmd/space-gophers/assets/pilot.png) | 125×444 | Four 125×111 poses. Eyes open then closed, antenna off then on within each pair |
| [saucer.png](../cmd/space-gophers/assets/saucer.png) | 64×108 | Three 64×36 light patterns, five ticks each |
| [bugs.png](../cmd/space-gophers/assets/bugs.png) | 13×36 | Four 13×9 designs in formation row order. Go draws the appendages separately |
| [ships.png](../cmd/space-gophers/assets/ships.png) | 31×36 | Two 31×18 hulls, normal then charged. Go animates the exhaust |
| [space.png](../cmd/space-gophers/assets/space.png) | 287×57 | Upper title word |
| [gophers.png](../cmd/space-gophers/assets/gophers.png) | 399×57 | Lower title word |

Rebuild after an edit. Run `make verify-pixels` before accepting artwork changes. The game needs no asset directory at runtime. The HUD, bitmap font, planets, moons, mountains, shelters, particles, hearts and projectiles remain in Go.

**Turbo Go.** We tested the installed Turbo Go v0.34.0 on macOS arm64 with Go 1.27.5. From `cmd/space-gophers`, run `tgo --clean main.go`. The IDE selected `./cmd/space-gophers` and **Ctrl+B** reported **Build successful**. In **Run → Arguments** (**Ctrl+P**, **R**, **A**), enter `-demo`, press **Enter**, then **Ctrl+R**. The demo ran to **Program finished**. Clear the arguments to return to interactive play.

### Artwork gallery

Git ignores gallery and diagnostic output under `benchmark-results/`. The game reads the [embedded artwork](#embedded-artwork) and never loads an exported gallery.

Run `make export-sprites` and open the printed `index.html`. Select an image to see the source PNG. Toggle actual size or a light background to inspect crisp edges and transparent gaps. Each run creates a new directory under `benchmark-results/`. The 61 entries include all 59 original exports plus `bugs-sheet.png` and `ships-sheet.png`. The six entries with source paths correspond to embedded PNGs. For example, `pilot-sheet.png` maps to `assets/pilot.png`. Individual poses, the HUD and shelter damage examples are previews.

To try an edit outside the game, change a PNG in the exported directory and run `make preview-sprites SPRITES=path/to/directory`. Keep the dimensions and use only opaque or fully transparent pixels. Reload the gallery to see which entries differ. Preview rewrites the index and leaves the PNGs alone. To keep a change, update the corresponding source sheet, standalone PNG or Go drawing code. Export a fresh gallery after rebuilding to see dependent poses.

`make verify-sprites` tests a fresh export in memory. The [artwork tests](../cmd/space-gophers/artwork_test.go) encode each image with `image/png`, reimport it with the game's loader and check every RGBA byte. They also check gallery coverage of all embedded files and rejection of truncated images, wrong dimensions and partial transparency. `make verify-pixels` includes these checks.

### Diagnosing a pixel difference

The diagnostic script renders the expected frame using the code and PNGs from the [v0.22.0 HUD overdraw baseline](#turbo-graphics-reference-baseline). It renders the actual frame using your checkout, including local PNG edits. If the tag is missing locally, run `git fetch origin tag turbo-graphics-v0.22.0-hud-overdraw-baseline`.

From the repository root, pass the first failing scene or replay label. Replay numbers are zero-based within each sequence.

```sh
make diagnose-pixels FRAME=paused
make diagnose-pixels FRAME=game-742
make diagnose-pixels FRAME=cases-191
```

The [diagnostic script](../scripts/diagnose-pixels.sh) builds the tagged game in a temporary directory. Each build runs its own scene or replay checks. The selected frame goes to `expected.png` and `actual.png` in a new directory under `benchmark-results/`. On a mismatch the test also saves `expected-crop.png`, `actual-crop.png` and a pink `difference.png` mask with up to eight pixels of context. The report gives the changed pixel count and bounds in screen pixels, with the right and bottom edges excluded. The region label describes the location. It cannot identify which overlapping layer caused the change. This command never updates the references.

### Pixel references

The scene and replay tests use `Canvas.ReadPixels` to copy the 960×720 canvas into a reusable `image.RGBA` and hash the row-major RGBA bytes using SHA-256. PNG captures use the same buffer. This preserves alpha and avoids allocating a new image for every frame. The reference files are independent of local benchmark output.

Both tests run on a standalone canvas, an offset view and a nested view. Every view frame must match the same hashes, appear at the expected offset in the parent canvas and leave every surrounding pixel untouched. Capturing PNGs or updating the reference hashes uses only the standalone canvas.

- [TestFullReplay](../cmd/space-gophers/replay_test.go) checks [2,074 hashes](../cmd/space-gophers/testdata/replay_hashes.txt) from the original sprite comparison. Frames `game 0` through `game 1881` cover every first-wave tick, starting before the first pilot input. Frames `cases 0` through `cases 191` exercise all four life counts across 48 exhaust ticks, both ship palettes, clipped sprites and overlapping shots. The case index is `lives * 48 + tick`.
- [TestRenderHashes](../cmd/space-gophers/render_test.go) checks [11 scenes](../cmd/space-gophers/testdata/render_hashes.txt), including menus, gameplay, a second wave and both bug poses at the canvas edges.
- [TestPlayfieldBackground](../cmd/space-gophers/render_test.go) checks the gradient and ridges before the HUD is drawn. It compares the visible rows with a full render and checks that neither layer writes into the two bars, across all palettes and both ridge scroll boundaries.
- [TestRetainedHUD and TestRetainedHUDClipping](../cmd/space-gophers/render_test.go) check the first-wave repaint count, pulse thresholds, and clipping of shots and rings while the bars retain their pixels. [TestRetainedHUDTransitions](../cmd/space-gophers/animation_test.go) compares a fresh repaint with the retained display across demo, mute, quit and title transitions.
- [TestPilotFrames](../cmd/space-gophers/render_test.go) checks all four pilot poses against RGBA hashes taken from the original Go artwork, then tests the blink and antenna transitions at the center and both edges. Only change the four expected hashes after reviewing an intentional edit.
- [TestScreenTransitions](../cmd/space-gophers/animation_test.go) reaches the title, help, first wave and muted pause screens with both keyboard and controller input. It compares the resulting pixels with the same scene hashes. Separate checks verify that idle pause and game-over frames retain their pixels and that the demo banner switches between MUTE and UNMUTE.
- [TestQuitPrompt](../cmd/space-gophers/animation_test.go) injects a close request between ticks, checks that play stays frozen and compares the entire screen before and after cancellation.

To capture the first failing replay frame, run the following from the project root. Running the same command with `TestRenderHashes` instead saves its 11 scenes and the first 12 seconds of gameplay at 20 frames per second.

```sh
mkdir -p /tmp/space-gophers-frames
go test -count=1 -run '^TestFullReplay$' ./cmd/space-gophers -args -capture=/tmp/space-gophers-frames
```

Investigate differences during upgrades. Only replace references for an intentional visual change after reviewing the output. Each command below updates one reference file. Review the diff and rerun the checks.

```sh
go test -count=1 -run '^TestRenderHashes$' ./cmd/space-gophers -args -update-render-hashes
go test -count=1 -run '^TestFullReplay$' ./cmd/space-gophers -args -update-replay-hashes
git diff -- cmd/space-gophers/testdata
make verify-pixels
```
