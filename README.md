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

Go embeds [six PNGs](cmd/space-gophers/assets/) in the executable. The game loads them once at startup and needs no external image or font files. The [pilot](cmd/space-gophers/title.go) and [saucer](cmd/space-gophers/sprites.go) animate using views into their sheets. A single bug sheet supplies four designs. `DrawSpriteRegion` shifts the feet independently of the body. The two ship variants and the shaded title words use sprites.

Go still draws the planets, moons, moving appendages and ship exhaust. The [sprite renderer](cmd/space-gophers/sprites.go) builds hearts, projectiles and shelter bricks from text and palettes. The [bitmap font](cmd/space-gophers/pen.go) shares one set of 5×7 glyphs across text colors and sizes. Run `make export-sprites` to browse the [offline gallery](docs/development.md#artwork-gallery) or see [how to edit the embedded artwork](docs/development.md#embedded-artwork).

The [mountain ridges](docs/development.md#scrolling-mountains) share a canvas that the game redraws when either ridge scrolls or the palette changes. Each [shelter](docs/development.md#drawing-text-and-shelters) has its own canvas so a hit only requires rebuilding the damaged shelter. `DrawCanvas()` draws these canvases directly onto the screen without allocating new sprites.

Turbo Graphics runs the [simulation](cmd/space-gophers/main.go) at 60 ticks per second with `Canvas.AnimateFixed()`. It buffers keyboard, mouse and gamepad taps between ticks and requests one draw after each batch of updates. Oto plays synthesized sound effects.

[Controls, rules and scoring](docs/gameplay.md) · [Rendering, regression tests and benchmarks](docs/development.md)

## Turbo Graphics reference baseline

Use [`turbo-graphics-v0.22.0-hud-overdraw-baseline`](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-hud-overdraw-baseline) for future upgrades and [pixel diagnostics](docs/development.md#diagnosing-a-pixel-difference). It [skips gradient and mountain drawing hidden by the HUD](docs/development.md#avoiding-hud-overdraw) and preserves the reference pixels from both the [embedded artwork](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-embedded-artwork-baseline) and [original Go artwork](https://github.com/cliffom/space-gophers/tree/turbo-graphics-v0.22.0-baseline) baselines.

Run `make verify-pixels` to check the current checkout. The [development guide](docs/development.md#turbo-graphics-reference-baseline) explains how to compare pixels, timings and allocations in a separate worktree. See the [embedded PNG benchmarks](docs/development.md#embedded-png-benchmarks), [image region results](docs/development.md#image-regions-in-v0220) and [earlier baseline comparison](docs/development.md#three-way-baseline-comparison) for previous measurements.

## Make commands

| Command | Action |
| --- | --- |
| `make` | Build the game in `bin/` |
| `make run` | Play from source |
| `make demo` | Watch the first wave with sound |
| `make test` | Run gameplay, rendering and fixed-rate timing tests |
| `make verify-pixels` | Recheck the 2,074-frame replay, 11 reference scenes, playfield background, pilot poses, PNGs, screen transitions, HUD numbers, quit prompt and demo banner without the test cache |
| `make verify-sprites` | Round-trip the artwork through PNG and Turbo Graphics v0.22.0 |
| `make export-sprites` | Export transparent PNGs and an offline gallery in a new directory |
| `make preview-sprites SPRITES=directory` | Check edited PNGs and mark changed artwork in the gallery |
| `make diagnose-pixels FRAME=game-742` | [Compare a scene or replay frame](docs/development.md#diagnosing-a-pixel-difference) with the v0.22.0 HUD overdraw baseline |
| `make bench` | Measure frame time and allocations offscreen |
| `make bench-input` | Check controls and benchmark [neutral and active input mapping](docs/development.md#input-mapping) |
| `make bench-clock` | Check [simulation timing](docs/development.md#simulation-clock) and benchmark three seconds of play at 30, 60 and 120 Hz |
| `make bench-wave` | Measure [a full wave](docs/development.md#full-wave-allocations) with fresh and reused shot and explosion slices |
| `make bench-projectiles` | Measure [projectile drawing](docs/development.md#drawing-projectiles) individually, in a group of three and across the first wave |
| `make bench-components` | Measure individual [drawing components](docs/development.md#checking-a-turbo-graphics-upgrade), including mountain reuse and refreshes |
| `make compare-graphics GRAPHICS=../turbo-graphics` | [Compare the pinned library with a local checkout or release](docs/development.md#checking-a-turbo-graphics-upgrade) |
| `make clean` | Remove the compiled game from `bin/` |
