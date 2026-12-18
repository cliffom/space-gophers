package main

import "testing"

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
	p := testScreen(b)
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

// Use preformatted digits to isolate the two text sizes in the score display.
func BenchmarkText(b *testing.B) {
	p := testScreen(b)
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

func BenchmarkShelters(b *testing.B) {
	p := testScreen(b)
	g := startGame()
	draw := func(b *testing.B) {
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

// Scrolling advances one tick per draw. The other cases isolate the cost
// of holding the same view and of moving the foreground every draw.
func BenchmarkMountains(b *testing.B) {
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
			p.mountains(landscapes[0], 0)
			tick := 0
			b.ReportAllocs()
			for b.Loop() {
				tick += tc.step
				p.mountains(landscapes[0], tick)
			}
		})
	}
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
