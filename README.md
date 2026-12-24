# Space Gophers

[![Go checks](https://github.com/cliffom/space-gophers/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/cliffom/space-gophers/actions/workflows/check.yml)

Fly a gopher through a bug invasion in this fixed-screen arcade shooter written in Go. Like [Gotris](https://github.com/cliffom/gotris), it doubles as a playable demo of [Turbo Graphics](https://github.com/cliffom/turbo-graphics#first-drawing).

[![Space Gophers title screen with a gopher pilot above a mountain range](docs/images/space-gophers.png)](docs/gameplay.md)

## Play

With Go 1.27.5 or newer, run this from the project root.

```sh
go run ./cmd/space-gophers
```

Press **Enter** to launch. Move with **A/D** or the **arrow keys** and hold **Space** to fire. After eight hits, press **Shift** to wipe out incoming shots and fire twin beams through your cover. Press **H** for help.

During a game, press **Esc** or close the window to bring up the quit prompt. Press **Y** to quit or **N** to go back. Run with `-confirm-quit=false` to quit immediately.

For a hands-free tour, run `go run ./cmd/space-gophers -demo`. The pilot plays through the first wave in about 32 seconds and the window closes automatically.

![The pilot breaks through the formation, activates twin fire and dodges shots as a saucer crosses the sky](docs/images/gameplay.gif)

## What Turbo Graphics draws

The entire scene is drawn in Go, including the pilot, lettering, animated bugs, cratered shelters and layered mountain skylines. There are no runtime image or font files. At startup, the [sprite renderer](cmd/space-gophers/sprites.go) uses `graphics.MustNewSprite()` to turn text artwork into reusable bugs, ships, hearts, projectiles and shelter bricks. The [bitmap font](cmd/space-gophers/pen.go) uses `graphics.NewBitmapFace` to share one set of 5×7 glyphs across all text colors and sizes.

At startup, the game draws the [ringed planets and moons](cmd/space-gophers/sky.go), [saucer lights](cmd/space-gophers/sprites.go), [title lettering and pilot poses](cmd/space-gophers/title.go) on transparent canvases. `Canvas.Sprite()` saves each drawing for reuse over the moving sky.

The [mountain ridges](docs/development.md#scrolling-mountains) share a canvas that the game redraws when either ridge scrolls or the palette changes. Each [shelter](docs/development.md#drawing-text-and-shelters) has its own canvas so a hit only requires rebuilding the damaged shelter. `DrawCanvas()` draws these canvases directly onto the screen without allocating new sprites.

Turbo Graphics runs the [simulation](cmd/space-gophers/main.go) at 60 ticks per second with `Canvas.AnimateFixed()`. It buffers keyboard, mouse and gamepad taps between ticks and requests one draw after each batch of updates. Oto plays synthesized sound effects.

[Controls, rules and scoring](docs/gameplay.md) · [Rendering, regression tests and benchmarks](docs/development.md)

## Turbo Graphics reference baseline

The [`turbo-graphics-v0.21.0-baseline` tag](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.21.0-baseline) pins Space Gophers at [`83fb073`](https://github.com/cliffom/space-gophers/commit/83fb073511880db5e39fc14b39b8c496ebe84076) with Turbo Graphics v0.21.0. It uses a shared bitmap font, one-pixel pulse rings and two-pixel panel borders. Title animation and warmed gameplay remain allocation-free.

Run `make verify-pixels` to check the current checkout. For future upgrades, [compare pixels, timings and allocations against the tag](docs/development.md#turbo-graphics-reference-baseline) in a separate worktree so you can keep working on your branch.

## Make commands

| Command | Action |
| --- | --- |
| `make` | Build the game in `bin/` |
| `make run` | Play from source |
| `make demo` | Watch the first wave with sound |
| `make test` | Run gameplay, rendering and fixed-rate timing tests |
| `make verify-pixels` | Recheck the 2,074-frame replay, 11 reference scenes, screen transitions, HUD numbers, quit prompt and demo banner without the test cache |
| `make bench` | Measure frame time and allocations offscreen |
| `make bench-input` | Check controls and benchmark [neutral and active input mapping](docs/development.md#input-mapping) |
| `make bench-clock` | Check [simulation timing](docs/development.md#simulation-clock) and benchmark three seconds of play at 30, 60 and 120 Hz |
| `make bench-wave` | Measure [a full wave](docs/development.md#full-wave-allocations) with fresh and reused shot and explosion slices |
| `make bench-projectiles` | Measure [projectile drawing](docs/development.md#drawing-projectiles) individually, in a group of three and across the first wave |
| `make bench-components` | Measure individual [drawing components](docs/development.md#checking-a-turbo-graphics-upgrade), including mountain reuse and refreshes |
| `make compare-graphics GRAPHICS=../turbo-graphics` | [Compare the pinned library with a local checkout or release](docs/development.md#checking-a-turbo-graphics-upgrade) |
| `make clean` | Remove the compiled game from `bin/` |
