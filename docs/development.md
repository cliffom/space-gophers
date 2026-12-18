# Inside Space Gophers

All code lives in [cmd/space-gophers](../cmd/space-gophers/). To work in Turbo Go, open the command directory and run `tgo main.go`. Press **Ctrl+R** to play.

## From a key press to a frame

1. [main.go](../cmd/space-gophers/main.go) creates a 960×720 Turbo Graphics canvas. Each `Animate` callback samples keyboard, mouse and gamepad input. The clock carries button taps across callbacks until the next 60 Hz simulation tick.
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

### Drawing the swarm

Each bug uses two sprites. `NewSprite` resolves the colors for the body and feet once at startup. The feet move one logical pixel to either side, half the width of an artwork cell. Drawing them separately preserves both poses with the same artwork. The side appendages still use rectangles.

`BenchmarkSwarm` draws 36 bugs, alternating poses over a fixed sky. `BenchmarkMakeBugSprites` measures the one-time preparation of all eight sprites. Four paired runs on an Apple M4 Max with Go 1.27.5 gave these median times, alternating which version ran first and using `-benchtime=750ms`.

| Work per iteration | v0.1.2 cell drawing | v0.2.0 sprites |
| --- | ---: | ---: |
| Full swarm | 93.41 µs | 32.14 µs |
| Gameplay tick and redraw | 363.52 µs | 339.73 µs |

Both swarm renderers allocated zero bytes per iteration. All nine game frames and two extra frames covering both poses at each canvas edge matched pixel for pixel.

### Checking a Turbo Graphics upgrade

Run `go test -count=1 -run TestRenderHashes ./cmd/space-gophers` before and after changing the graphics dependency. The test reads each canvas with `GetPixel` and compares SHA-256 hashes of row-major RGBA bytes against the [reference frames](../cmd/space-gophers/testdata/render_hashes.txt).

To inspect the frames, run the following commands from the project root. The capture also includes the first 12 seconds of play at 20 frames per second.

```sh
mkdir -p /tmp/space-gophers-frames
go test -count=1 -run TestRenderHashes ./cmd/space-gophers -args -capture=/tmp/space-gophers-frames
```

For an intentional visual change, review the PNG files before replacing the hashes.

```sh
go test -count=1 -run TestRenderHashes ./cmd/space-gophers -args -update-render-hashes
go test ./...
```
