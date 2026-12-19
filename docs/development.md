# Inside Space Gophers

All code lives in [cmd/space-gophers](../cmd/space-gophers/). To work in Turbo Go, open the command directory and run `tgo main.go`. Press **Ctrl+R** to play.

## From a key press to a frame

1. [main.go](../cmd/space-gophers/main.go) creates a 960×720 Turbo Graphics canvas. Each `Animate` callback reads the keyboard, mouse and standard gamepad from one `graphics.Input` snapshot. The game uses `Input.Gamepad()` to map held controls to steering and fire, and presses to one-time actions. The clock carries button taps across callbacks until the next 60 Hz simulation tick.
2. [game.go](../cmd/space-gophers/game.go) moves the ship and sweeps each shot pixel by pixel. [fleet.go](../cmd/space-gophers/fleet.go) finds the lowest exposed bug in each column and stores each shelter as eight 16-bit rows. The collision check and renderer read the same bits.
3. [draw.go](../cmd/space-gophers/draw.go) composes the playfield and instruments. [pen.go](../cmd/space-gophers/pen.go) maps a 480×360 playfield to the canvas. Small details use `Pixel`, broader spans use `FillRectangle`, and pulse rings use `Circle`. The canvas retains the picture when the game is paused.
4. [sky.go](../cmd/space-gophers/sky.go) draws a tilted planet ring in two passes, a scrolling starfield and two mountain ridges. [sprites.go](../cmd/space-gophers/sprites.go) animates the bugs. [title.go](../cmd/space-gophers/title.go) draws the helmet and shaded lettering.
5. [sound.go](../cmd/space-gophers/sound.go) synthesizes mono PCM and plays effects on a separate goroutine. The simulation continues if the audio device is unavailable.

[demo.go](../cmd/space-gophers/demo.go) steers toward the nearest occupied column and spends a full pulse immediately. The live demo, benchmarks and visual tests use the same pilot and game rules.

## Verification

```sh
go test ./...
go vet ./...
go test -run '^$' -bench . -benchmem ./cmd/space-gophers
```

The gameplay benchmark measures one simulation tick and a full redraw, cycling through the first wave. The title benchmark draws the animated marquee. All benchmarks exclude window presentation, input polling and audio playback.

### Simulation clock

Run `make bench-clock` to check the 60 Hz clock and measure the baseline for [Turbo Go #243](https://github.com/cliffom/turbo-go/issues/243). The [clock tests](../cmd/space-gophers/clock_test.go) use synthetic timestamps without sleeps. Each timestamp comes from the frame number and display rate so rounding a frame interval to whole nanoseconds cannot accumulate over the run.

The cadence test checks the tick count, whether a redraw is due and how much of a 180-tick pulse remains at **every callback** at 30, 60, 75, 90, 120, 144 and 165 Hz. Checking only the final tick count can miss a skipped frame followed by two updates. The input and gap tests cover short taps, held controls, a disconnect between ticks and recovery after an interruption. A 250 ms interval runs 15 ticks. A longer gap clears pending input and pauses a live battle, while the demo advances one tick.

To repeat the six-sample baseline before and after the `AnimateFixed` conversion, run this command on each revision.

```sh
go test -run '^Test(SimulationClock|GamepadDisconnectBetweenTicks)' -bench '^Benchmark(SimulationClock|ClockReplay)$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

`BenchmarkSimulationClock` starts each operation with a fresh clock and uses the title screen to keep game work small. Timing includes any due calls to `game.update` and skips drawing.

| Case | Work per operation | Median |
| --- | --- | ---: |
| `Early` | Half a tick elapsed, no update | 10.86 ns |
| `OneTick` | One update | 16.53 ns |
| `CatchUp` | Three updates in one callback | 26.81 ns |
| `LongGap` | One update after a one-second gap | 16.76 ns |
| `BufferedTap` | Two callbacks, a fire tap and one update | 25.94 ns |

`BenchmarkClockReplay` starts from a fresh wave with warmed shot and explosion slices. One operation plays three simulated seconds using the demo pilot. `Updates` includes scheduling and simulation. `WithDraw` also calls `game.draw` once per callback with due updates, excluding the initial paint and demo banner.

| Display rate | Callbacks | Ticks | Draws with rendering | Updates | WithDraw |
| --- | ---: | ---: | ---: | ---: | ---: |
| 30 Hz | 90 | 180 | 90 | 20.56 µs | 9.23 ms |
| 60 Hz | 180 | 180 | 180 | 21.04 µs | 17.86 ms |
| 120 Hz | 360 | 180 | 180 | 22.91 µs | 18.16 ms |

Both tables show medians on an Apple M4 Max with Go 1.27.5 and Turbo Graphics v0.6.0. All six samples of every case measured **0 B and 0 allocations per operation**. These offscreen timings measure processing cost. Use a windowed replay to assess display pacing and input latency.

### Full-wave allocations

Run `make bench-wave` to measure all 1,882 updates and redraws as one operation. Go reports whole allocations per operation, so a per-tick benchmark can round occasional allocations down to zero. Each variant runs three waves and reports time, bytes and allocations per wave.

- `BenchmarkFullWave/Fresh` starts each wave with empty, zero-capacity shot and explosion slices. The measurement includes growing both slices during play.
- `BenchmarkFullWave/Reused` runs the demo once before timing to establish the slice capacities. Each measured wave starts from the same initial game state with those backing arrays available for reuse.

[TestFullWaveAllocations](../cmd/space-gophers/game_test.go) requires the pilot to reach wave two after 1,882 ticks with zero heap allocations using the warmed slices. Both benchmarks create the screen and drawing caches before timing begins and include all cache refreshes during play. Pixel verification runs separately.

### Drawing the swarm

Each bug uses two sprites. `MustNewSprite` resolves the colors for the body and feet once at startup. The feet move one logical pixel to either side, half the width of an artwork cell. Drawing them separately preserves both poses with the same artwork. The side appendages still use rectangles.

`BenchmarkSwarm` draws 36 bugs, alternating poses over a fixed sky. `BenchmarkMakeBugSprites` measures the one-time preparation of all eight sprites. Four paired runs on an Apple M4 Max with Go 1.27.5 gave these median times, alternating which version ran first and using `-benchtime=750ms`.

| Work per iteration | v0.1.2 cell drawing | v0.2.0 sprites |
| --- | ---: | ---: |
| Full swarm | 93.41 µs | 32.14 µs |
| Gameplay tick and redraw | 363.52 µs | 339.73 µs |

Both swarm renderers allocated zero bytes per iteration. All nine game frames and two extra frames covering both poses at each canvas edge matched pixel for pixel.

### Drawing text and shelters

At startup, [pen.go](../cmd/space-gophers/pen.go) turns each 5×7 bitmap into a sprite for each text color. All sizes reuse those sprites. A space advances the cursor by the same six columns as a visible character. When adding a text color, include it in `makeFonts`.

The HUD and floating scores share a [number renderer](../cmd/space-gophers/draw.go) that uses `strconv.AppendInt` in a local buffer. The HUD pads the score and best score to six digits and the wave to two. Floating scores use no padding. Longer values keep all their digits.

Each 3×3 shelter brick uses one of twelve [sprites](../cmd/space-gophers/sprites.go). The row selects one of three base colors, the cell above determines whether the top is highlighted, and every third diagonal has a stripe.

Each shelter has a transparent 48×24 canvas. The four canvases hold 18 KiB of pixel data in total. When any of a shelter's eight rows changes, the [renderer](../cmd/space-gophers/draw.go) clears that canvas and redraws the surviving bricks, including newly exposed highlights. Each frame, `DrawCanvas()` places the nonempty shelters over the sky at 2× scale.

`BenchmarkShelters/DamageSequence` records the same 1,882 first-wave states as the pixel replay before starting the timer. Each iteration draws the whole sequence, including 47 shelter redraws across 44 frames. The [regression tests](../cmd/space-gophers/render_test.go) check the redraw count for each shelter and require zero allocations across the sequence.

### Checking a Turbo Graphics upgrade

Run `make verify-pixels` for an uncached pixel check or `make bench-components` for the component benchmarks. Both use the current game code and run without a window. The full replay also runs under `go test ./...`. Use `go test -short ./...` to skip it while keeping the 11 scene checks.

To compare two builds, leave the baseline version pinned in `go.mod`. Pass a release version or the directory containing the candidate graphics module to `make compare-graphics`. Both versions must provide `Input.Gamepad()`, introduced in v0.6.0. These commands run a same-version control using the current pin and compare a local development checkout.

```sh
make compare-graphics GRAPHICS="$(GOWORK=off go list -m -f '{{.Version}}' github.com/cliffom/turbo-go/graphics)" ROUNDS=1
make compare-graphics GRAPHICS=../turbo-golang/graphics
```

The [comparison script](../scripts/compare-graphics.sh) uses Bash and temporary Go module files with `GOWORK=off`. It leaves the game's dependency files alone. Both builds must pass both pixel checks before timing starts. A mismatch stops the run and reports the frame and expected and actual hashes.

By default the script runs six pairs, alternating which build goes first. Each build runs the full benchmark suite at 450 ms per sample and a separate `BenchmarkGameplay` sample of exactly 1,882 updates. The fixed run gives both builds the same sequence of game states. The summary compares median ns/op. Negative changes mean less time. Check the spread across rounds before interpreting small differences.

Each run gets its own directory under `benchmark-results/`. It contains `versions.txt`, verification logs, `summary.txt` and raw Go benchmark output including bytes and allocations per operation. The time-based samples are in `baseline.txt` and `candidate.txt`. The matching `-wave.txt` files contain the fixed-length samples.

| Component benchmark | One measured operation |
| --- | --- |
| `BenchmarkMakeBuiltinSprites` | Construct all 328 sprites made from rows and palettes at startup |
| `BenchmarkShip` | One ship and its exhaust, alternating normal and charged palettes every 48 ticks |
| `BenchmarkHearts` | Three life icons, two full and one empty |
| `BenchmarkShots` | One normal laser, one charged laser and one enemy shot |
| `BenchmarkText` | The SCORE label at 2× and six preformatted digits at 3× |
| `BenchmarkHUD` | The full in-game display, including score formatting, with 12,345 points |
| `BenchmarkHUDNumbers` | Format and draw just the score, best score and wave, including leading zeros |
| `BenchmarkShelters/Intact` | Four intact shelters with a warm cache |
| `BenchmarkShelters/Damaged` | Four shelters with three impacts each and a warm cache |
| `BenchmarkShelters/DamageSequence` | Draw all four shelters over the full first wave, including cache refreshes |
| `BenchmarkSkyGradient` | Blend and fill all 90 bands of the first wave’s sky before drawing the stars and scenery |
| `BenchmarkPlanet` | The first wave’s radius-26 planet with its ring, without the surrounding sky |
| `BenchmarkTitleLettering` | The two shaded title words, SPACE and GOPHERS |
| `BenchmarkPilot` | One pilot at a fixed position, advancing the blink and antenna animations by one tick |
| `BenchmarkMountains/DrawCanvas` | Draw the cached 480×74 mountain canvas once at 2× scale |
| `BenchmarkMountains/Scrolling` | Advance one tick and draw both ridges, including periodic cache refreshes |
| `BenchmarkMountains/Still` | Redraw an unchanged view from a warm cache |
| `BenchmarkMountains/Refresh` | Advance 19 ticks to force a refresh, then draw the new view |
| `BenchmarkMountains/FullCycle` | Draw ticks 1 through 855 as one operation, including all 63 refreshes |
| `BenchmarkMoon/Gameplay` and `BenchmarkMoon/Title` | One moon at the corresponding screen resolution |
| `BenchmarkSaucer` | One fully visible saucer, advancing its running lights by one tick |

The [component benchmarks](../cmd/space-gophers/components_test.go) use the same constructors and drawing methods as the game. Drawing benchmarks exclude startup work, pixel reads and hashing.

### Built-in sprite construction

Space Gophers uses `graphics.MustNewSprite()` for built-in artwork because an invalid row or palette is a programming error. For [Turbo Go #247](https://github.com/cliffom/turbo-go/issues/247), `BenchmarkMakeBuiltinSprites` rebuilds all 328 sprites. Each iteration constructs 301 glyphs (43 characters in seven colors), 12 shelter bricks, eight bug parts, three projectiles, two ships and two hearts. Timing includes generating the glyph rows and preparing palettes. It excludes drawing and procedural artwork captured with `Canvas.Sprite()`.

```sh
go test -run '^$' -bench '^BenchmarkMakeBuiltinSprites$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

To repeat the migration comparison, run the benchmark at `0fdefc4` for the local helper and on the v0.5.0 renderer for `MustNewSprite`. Six alternating pairs on an Apple M4 Max with Go 1.27.5 gave the following medians. The game pays this cost once at startup.

| Constructor | Time per set | Bytes per set | Allocations per set |
| --- | ---: | ---: | ---: |
| v0.4.1 with the local helper | 52.17 µs | 77,207 | 966 |
| v0.5.0 with `graphics.MustNewSprite` | 52.13 µs | 77,207 | 966 |

### Sky gradient

For [Turbo Go #257](https://github.com/cliffom/turbo-go/issues/257), `BenchmarkSkyGradient` calls the same [gradient renderer](../cmd/space-gophers/sky.go) as the game. Each draw covers the 960×720 canvas with 90 calls to `FillRectangle`, each 960×8 physical pixels. The timed loop includes color blending and excludes the other sky layers.

```sh
go test -run '^$' -bench '^BenchmarkSkyGradient$' -benchmem -benchtime=450ms -count=6 ./cmd/space-gophers
```

The Turbo Graphics v0.4.0 baseline on an Apple M4 Max with Go 1.27.5 was **94.52 µs per gradient** (median of six samples). All six samples measured **0 B and 0 allocations per draw**.

### Procedural sprites

The [artwork helper](../cmd/space-gophers/pen.go) starts with a transparent canvas. Each call to `Canvas.Sprite()` saves an independent copy. Most artwork uses logical coordinates and draws at 2×. The moving sky shows through the rings and letter openings.

- [Planet](../cmd/space-gophers/sky.go) draws the rear arc, globe and front arc once for the title and once per gameplay palette.
- [Title lettering](../cmd/space-gophers/title.go) applies four shading passes to each word. The canvas dimensions include the slant, outline and shadow.
- The pilot reuses one canvas for the four combinations of blinking eyes and a flashing antenna. Each pose has the same center, so only the draw position changes when the pilot bobs.

These ten snapshots retain 487,528 bytes of pixel data. Four moons and three saucer poses add another 71,344 bytes. The moons and saucer use physical pixels and draw at 1× to preserve the exact curves of the circles and ellipses.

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

Each screen reuses one transparent 480×74 canvas. The two ridges move every 45 and 19 ticks. A change to either offset or to the palette triggers a redraw of both ridges. Every frame, `DrawCanvas()` places the current ridges over the sky at 2× scale. A rectangle fills the solid area below them.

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

### Pixel references

Both tests read the 960×720 canvas with `GetPixel` and hash row-major RGBA bytes using SHA-256. The reference files are independent of local benchmark output.

- [TestFullReplay](../cmd/space-gophers/replay_test.go) checks [2,074 hashes](../cmd/space-gophers/testdata/replay_hashes.txt) from the original sprite comparison. Frames `game 0` through `game 1881` cover every first-wave tick, starting before the first pilot input. Frames `cases 0` through `cases 191` exercise all four life counts across 48 exhaust ticks, both ship palettes, clipped sprites and overlapping shots. The case index is `lives * 48 + tick`.
- [TestRenderHashes](../cmd/space-gophers/render_test.go) checks [11 scenes](../cmd/space-gophers/testdata/render_hashes.txt), including menus, gameplay, a second wave and both bug poses at the canvas edges.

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
