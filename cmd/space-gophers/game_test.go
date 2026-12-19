package main

import (
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func startGame() game {
	var g game
	g.update(controls{start: true})
	return g
}

func TestPauseAndHelp(t *testing.T) {
	g := startGame()
	g.update(controls{fire: true})
	g.update(controls{pause: true})
	g.update(controls{suspend: true})
	g.update(controls{help: true})
	g.update(controls{mute: true, right: true})
	g.update(controls{start: true})
	if g.mode != paused || g.help || !g.muted || g.tick != 1 || g.x != width/2 {
		t.Fatal("help did not return to the paused game")
	}
	g.update(controls{pause: true})
	g.update(controls{right: true})
	if g.tick != 2 || g.x != width/2+3 {
		t.Fatal("did not resume")
	}
	g.update(controls{suspend: true})
	if g.mode != paused {
		t.Fatal("disconnect did not pause")
	}
}

func TestControlsAndCoolDown(t *testing.T) {
	g := startGame()
	for range 100 {
		g.update(controls{left: true})
	}
	if g.x != 18 {
		t.Fatal("left bound", g.x)
	}
	for range 160 {
		g.update(controls{mouse: true, target: width})
	}
	if g.x != width-18 {
		t.Fatal("right bound", g.x)
	}
	g.update(controls{left: true, mouse: true, target: width, fire: true})
	if g.x != width-21 || !g.sounds[laser] {
		t.Fatal("keyboard priority or firing")
	}
	for range 10 {
		g.update(controls{fire: true})
		if g.sounds[laser] {
			t.Fatal("fired during cooldown")
		}
	}
	g.update(controls{fire: true})
	if !g.sounds[laser] {
		t.Fatal("failed to auto-fire")
	}
}

func TestCover(t *testing.T) {
	for _, dy := range []int{-6, 4} {
		g := startGame()
		x := coverLeft(0) + 4*brick
		y := coverY - 1
		if dy < 0 {
			y = coverY + brick*coverRows
		}
		g.shots = []shot{{x, y, dy, false}}
		g.update(controls{})
		if len(g.shots) != 0 || g.covers[0] == newShelter() || g.covers[1] != newShelter() {
			t.Fatal("expected local crater", dy)
		}
	}
	b := shelter{0, 0, 1}
	if !b.damage(0, brick*2) || b != (shelter{}) || b.damage(0, brick*2) {
		t.Fatal("edge brick")
	}
}

func TestPulse(t *testing.T) {
	g := startGame()
	for col := range pulseCost {
		x, y := g.fleet.position(3, col)
		if !g.hit(shot{x, y, -5, false}) || g.hit(shot{x, y, -5, false}) {
			t.Fatal("duplicate or missed hit", col)
		}
	}
	if g.score != 200 || g.charge != pulseCost {
		t.Fatal("charge or score", g.score, g.charge)
	}
	g.shots = []shot{{g.x, shipY - 9, 2, false}, {coverLeft(0) + 12, coverY + 24, -6, true}}
	g.update(controls{pulse: true, fire: true})
	if g.lives != 3 || len(g.shots) != 3 || g.power != pulseTime || g.charge != 0 {
		t.Fatal("pulse activation")
	}
	for _, s := range g.shots {
		if !s.charged || s.dy >= 0 {
			t.Fatal("expected only charged shots")
		}
	}
	if g.covers[0] != newShelter() {
		t.Fatal("twin shot broke cover")
	}
	for range pulseTime {
		g.update(controls{})
	}
	if g.power != 0 {
		t.Fatal("pulse did not expire")
	}
	g.bonusX, g.bonusDX = 100, 2
	if !g.hit(shot{100, bonusY, -5, false}) || g.charge != pulseCost || g.bonusDX != 0 || g.score < 700 {
		t.Fatal("bonus saucer reward")
	}
}

func TestDamageAndRestart(t *testing.T) {
	g := startGame()
	g.reward(40, 50, 100, 0)
	s := shot{g.x, shipY, 2, false}
	if !g.hit(s) || g.hit(s) || g.lives != 2 {
		t.Fatal("damage immunity")
	}
	g.immune, g.lives = 0, 1
	g.hit(s)
	if g.mode != gameOver || g.lives != 0 || !g.sounds[loss] {
		t.Fatal("last hit did not end game")
	}
	g.update(controls{mute: true, start: true})
	if g.score != 0 || g.best != 100 || g.lives != 3 || g.mode != playing || !g.muted || g.wave != 1 {
		t.Fatal("restart state")
	}
}

func TestFormation(t *testing.T) {
	g := startGame()
	f := &g.fleet
	f.dx, f.x, f.elapsed = -1, 18, 22
	for row := range rows {
		f.dead[row][0] = true
		f.remaining--
	}
	g.moveFleet()
	if f.x != 12 || f.dx != -1 {
		t.Fatal("empty column still turns fleet")
	}
	f.x, f.elapsed = 18-spacing, 22
	g.moveFleet()
	if f.dx != 1 || f.y != 84 {
		t.Fatal("formation did not descend")
	}
	f.y, f.elapsed = shipY-16-(rows-1)*rowGap, 22
	g.moveFleet()
	if g.mode != gameOver {
		t.Fatal("fleet reached the base")
	}
}

func TestAnimationRedraw(t *testing.T) {
	a := animation{game: startGame(), pen: testScreen(t), sounds: make(audioQueue, 2)}
	a.game.lives = 1
	a.game.shots = []shot{{x: a.game.x, y: shipY - 9, dy: 2}}
	// The first tick ends the game. The second is idle, before the same draw.
	a.update(graphics.Input{})
	a.update(graphics.Input{})
	if a.game.mode != gameOver || !a.redraw || len(a.sounds) != 1 || <-a.sounds != loss {
		t.Fatal("lost the game-over frame or sound during catch-up")
	}
	a.draw()
	if a.redraw {
		t.Fatal("draw did not consume the pending frame")
	}
	a.update(graphics.Input{})
	if a.redraw {
		t.Fatal("unchanged game-over screen requested a redraw")
	}
}

func TestDemoClearsWave(t *testing.T) {
	a := animation{autoplay: true}
	for i := 0; i < waveFrames; i++ {
		if !a.update(graphics.Input{}) {
			t.Fatalf("demo exited early at update %d", i+1)
		}
	}
	// One update launches the game before the first wave starts.
	if a.update(graphics.Input{}) {
		t.Fatal("demo continued into wave two")
	}
	g := &a.game
	if g.wave != 2 || g.score != 2750 || g.fleet.remaining != rows*cols || g.covers[0] != newShelter() {
		t.Fatalf("wave %d score %d bugs %d", g.wave, g.score, g.fleet.remaining)
	}
}

func TestSoundQueue(t *testing.T) {
	for i, pcm := range clips() {
		if len(pcm) == 0 || len(pcm)%2 != 0 {
			t.Fatal("invalid PCM", i)
		}
	}
	q := make(audioQueue, 1)
	g := startGame()
	q.play(&g, false)
	g.update(controls{mute: true})
	q.play(&g, true)
	if len(q) != 1 || <-q != silence {
		t.Fatal("mute failed to flush pending sounds")
	}
}

func BenchmarkGameplay(b *testing.B) {
	p := testScreen(b)
	g := startGame()
	b.ReportAllocs()
	for b.Loop() {
		if g.wave > 1 {
			g = startGame()
		}
		g.update(demo(&g))
		g.draw(p)
	}
}

// Let the demo determine the slice capacities, then reset all gameplay state.
func startGameWithWarmSlices() game {
	prev := startGame()
	for range waveFrames {
		prev.update(demo(&prev))
	}
	g := startGame()
	g.shots = prev.shots[:0]
	g.bursts = prev.bursts[:0]
	return g
}

// Copy the starting state so each run plays the same ticks as BenchmarkGameplay.
func playFirstWave(p pen, g game) game {
	for range waveFrames {
		g.update(demo(&g))
		g.draw(p)
	}
	return g
}

func BenchmarkFullWave(b *testing.B) {
	for _, tc := range []struct {
		name  string
		start func() game
	}{
		{"Fresh", startGame},
		{"Reused", startGameWithWarmSlices},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p := testScreen(b)
			start := tc.start()
			b.ReportAllocs()
			for b.Loop() {
				playFirstWave(p, start)
			}
		})
	}
}

func TestFullWaveAllocations(t *testing.T) {
	p := testScreen(t)
	start := startGameWithWarmSlices()
	var end game
	allocs := testing.AllocsPerRun(1, func() {
		end = playFirstWave(p, start)
	})
	if end.wave != 2 || end.tick != waveFrames {
		t.Fatalf("finished at wave %d tick %d, want wave 2 tick %d", end.wave, end.tick, waveFrames)
	}
	if allocs != 0 {
		t.Fatalf("got %g allocations over %d ticks with reused slices, want zero", allocs, waveFrames)
	}
}

func BenchmarkTitle(b *testing.B) {
	p := testScreen(b)
	var g game
	b.ReportAllocs()
	for b.Loop() {
		g.update(controls{})
		g.draw(p)
	}
}
