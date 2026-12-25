package main

import (
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// Rebuild the bitmap face, bugs, ships, hearts, projectiles and shelter bricks.
func BenchmarkMakeBuiltinSprites(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		makeFont()
		makeBugSheet()
		makeShips()
		makeHearts()
		makeShots()
		makeBrickRows()
	}
}

func BenchmarkMakeFonts(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		makeFont()
	}
}

// Each charge state runs through all 48 ticks of the exhaust animation.
func BenchmarkShip(b *testing.B) {
	p := testScreen(b)
	tick := 0
	b.ReportAllocs()
	for b.Loop() {
		p.ship(width/2, shipY, tick, tick%(2*exhaustTicks) >= exhaustTicks)
		tick++
	}
}

func BenchmarkHearts(b *testing.B) {
	p := testScreen(b).scores
	b.ReportAllocs()
	for b.Loop() {
		p.hearts(2) // Two full hearts and one empty.
	}
}

func BenchmarkShots(b *testing.B) {
	p := testScreen(b)
	shots := []shot{
		{180, 190, -5, false},
		{220, 210, -6, true},
		{300, 145, 2, false},
	}
	b.ReportAllocs()
	for b.Loop() {
		p.shots(shots)
	}
}

func BenchmarkProjectiles(b *testing.B) {
	p := testScreen(b)
	// Isolate the three 2× DrawSprite calls at the positions used by BenchmarkShots.
	for _, tc := range []struct {
		name   string
		sprite *graphics.Sprite
		x, y   int
	}{
		{"NormalLaser", normalLaser, 180 - 2, 190},
		{"ChargedLaser", chargedLaser, 220 - 2, 210},
		{"EnemyShot", enemyShot, 300 - 3, 145 - 10},
	} {
		b.Run(tc.name, func(b *testing.B) {
			x, y := tc.x*scale, tc.y*scale
			b.ReportAllocs()
			for b.Loop() {
				p.DrawSprite(x, y, tc.sprite, scale)
			}
		})
	}

	b.Run("FullWave", func(b *testing.B) {
		frames := projectileSequence()
		draws := 0
		for _, shots := range frames {
			draws += len(shots)
		}
		b.ReportAllocs()
		for b.Loop() {
			for _, shots := range frames {
				p.shots(shots)
			}
		}
		b.ReportMetric(float64(len(frames)), "frames/op")
		b.ReportMetric(float64(draws), "shots/op")
	})
}

// Record after each update, as in BenchmarkFullWave. The game reuses the
// shot slice, so each frame needs its own copy before the next update.
func projectileSequence() [][]shot {
	g := startGame()
	frames := make([][]shot, waveFrames)
	for i := range frames {
		g.update(demo(&g))
		frames[i] = slices.Clone(g.shots)
	}
	return frames
}

// Use preformatted digits to isolate the two text sizes in the score display.
func BenchmarkText(b *testing.B) {
	p := testScreen(b).scores
	b.ReportAllocs()
	for b.Loop() {
		p.text(29, 12, 2, "SCORE", aqua)
		p.text(79, 10, 3, "012345", ice)
	}
}

func BenchmarkHUD(b *testing.B) {
	p := testScreen(b)
	g := startGame()
	g.score = 12345
	b.ReportAllocs()
	for b.Loop() {
		p.hud(&g)
	}
}

func BenchmarkHUDNumbers(b *testing.B) {
	p := testScreen(b).scores
	g := game{score: 12345, best: 123456, wave: 1}
	b.ReportAllocs()
	for b.Loop() {
		p.hudNumbers(&g)
	}
}

func BenchmarkShelters(b *testing.B) {
	p := testScreen(b)
	g := startGame()
	draw := func(b *testing.B) {
		p.shelters(g.covers[:])
		b.ReportAllocs()
		for b.Loop() {
			p.shelters(g.covers[:])
		}
	}
	b.Run("Intact", draw)
	for i := range g.covers {
		g.covers[i].damage(4*brick, 0)
		g.covers[i].damage(8*brick, 3*brick)
		g.covers[i].damage(12*brick, 6*brick)
	}
	b.Run("Damaged", draw)

	b.Run("DamageSequence", func(b *testing.B) {
		p := testScreen(b)
		frames := shelterSequence()
		b.ReportAllocs()
		for b.Loop() {
			for i := range frames {
				p.shelters(frames[i][:])
			}
		}
	})
}

// Record the same first wave as TestFullReplay so timing excludes simulation.
func shelterSequence() [][coverCount]shelter {
	g := startGame()
	frames := make([][coverCount]shelter, waveFrames)
	for i := range frames {
		frames[i] = g.covers
		g.update(demo(&g))
	}
	return frames
}

// Each draw blends and fills 90 bands of 960×8 physical pixels.
func BenchmarkSkyGradient(b *testing.B) {
	p := testScreen(b)
	l := landscapes[0]
	b.ReportAllocs()
	for b.Loop() {
		p.skyGradient(l, fullSky)
	}
}

// Use the first wave's ringed planet, without the rest of the sky.
func BenchmarkPlanet(b *testing.B) {
	p := testScreen(b)
	b.ReportAllocs()
	for b.Loop() {
		p.centeredSprite(418, 218, wavePlanets[0])
	}
}

func BenchmarkTitleLettering(b *testing.B) {
	p := testScreen(b)
	b.ReportAllocs()
	for b.Loop() {
		p.titleLettering()
	}
}

// Advance the eyes and antenna while keeping the pilot at a fixed position.
func BenchmarkPilot(b *testing.B) {
	p := testScreen(b)
	tick := 0
	b.ReportAllocs()
	for b.Loop() {
		p.pilot(240, 68, tick)
		tick++
	}
}

// Both ridges move together every 855 ticks (the least common multiple of 45 and 19).
const mountainCycleTicks = 855

func BenchmarkMountains(b *testing.B) {
	// Isolate the 2× draw from the cache check and solid base in p.mountains.
	b.Run("DrawCanvas", func(b *testing.B) {
		p := testScreen(b)
		p.ridges.update(landscapes[0], 0)
		src := p.ridges.art.Canvas
		b.ReportAllocs()
		for b.Loop() {
			p.DrawCanvas(0, mountainTop*scale, src, scale)
		}
	})

	for _, tc := range []struct {
		name string
		step int
	}{
		{"Scrolling", 1},
		{"Still", 0},
		{"Refresh", frontTicks},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p := testScreen(b)
			p.mountains(landscapes[0], 0, fullSky)
			tick := 0
			b.ReportAllocs()
			for b.Loop() {
				tick += tc.step
				p.mountains(landscapes[0], tick, fullSky)
			}
		})
	}

	// Count allocations across a whole cycle so occasional refreshes show up.
	b.Run("FullCycle", func(b *testing.B) {
		p := testScreen(b)
		b.ReportAllocs()
		for b.Loop() {
			// Rewind outside the timer. Otherwise tick 855 to 1 adds a refresh.
			b.StopTimer()
			p.mountains(landscapes[0], 0, fullSky)
			b.StartTimer()
			for tick := 1; tick <= mountainCycleTicks; tick++ {
				p.mountains(landscapes[0], tick, fullSky)
			}
		}
	})
}

func BenchmarkMoon(b *testing.B) {
	p := testScreen(b)
	b.Run("Gameplay", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			p.nativeSprite(45, 117, waveMoons[0])
		}
	})
	b.Run("Title", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			p.nativeSprite(398, 118, titleMoon)
		}
	})
}

// Keep the saucer on screen while its lights cycle through all three poses.
func BenchmarkSaucer(b *testing.B) {
	p := testScreen(b)
	tick := 0
	b.ReportAllocs()
	for b.Loop() {
		p.saucer(width/2, bonusY, tick)
		tick++
	}
}

func BenchmarkPreparePilot(b *testing.B) {
	for b.Loop() {
		makePilotFrames()
	}
}

func BenchmarkPrepareSaucer(b *testing.B) {
	for b.Loop() {
		makeSaucers()
	}
}

// BenchmarkPrepareArtwork measures all migrated artwork once, including both
// title words. The benchmark excludes game setup, rendering and window creation.
func BenchmarkPrepareArtwork(b *testing.B) {
	for b.Loop() {
		makePilotFrames()
		makeSaucers()
		makeBugSheet()
		makeShips()
		makeTitleWords()
	}
}

// Keep the original full-screen controls above. These measure the same
// operations as drawPlayfield, before the opaque HUD covers the margins.
func BenchmarkPlayfield(b *testing.B) {
	b.Run("Gradient", func(b *testing.B) {
		p := testScreen(b)
		p.surface = p.field
		l := landscapes[0]
		b.ReportAllocs()
		for b.Loop() {
			p.skyGradient(l, playfieldSky)
		}
	})
	b.Run("Mountains", func(b *testing.B) {
		p := testScreen(b)
		p.surface = p.field
		l := landscapes[0]
		p.mountains(l, 0, playfieldSky)
		tick := 0
		b.ReportAllocs()
		for b.Loop() {
			tick++
			p.mountains(l, tick, playfieldSky)
		}
	})
	b.Run("Sky", func(b *testing.B) {
		p := testScreen(b)
		p.surface = p.field
		p.sky(0, 1, playfieldSky)
		tick := 0
		b.ReportAllocs()
		for b.Loop() {
			tick++
			p.sky(tick, 1, playfieldSky)
		}
	})
}

// Measure view and cache setup separately from frame rendering.
func BenchmarkNewPen(b *testing.B) {
	screen := testScreen(b).Canvas
	b.ReportAllocs()
	for b.Loop() {
		newPen(screen)
	}
}

// Replay the first wave's HUD inputs without timing the simulation. As in
// BenchmarkGameplay, draw after each update, including the change to wave 2.
func BenchmarkHUDWave(b *testing.B) {
	p := testScreen(b)
	g := startGame()
	states := make([]game, waveFrames)
	for i := range states {
		g.update(demo(&g))
		states[i] = g
	}
	b.ReportAllocs()
	for b.Loop() {
		for i := range states {
			p.updateHUD(&states[i])
		}
	}
}
