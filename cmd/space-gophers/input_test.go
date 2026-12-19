package main

import (
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func frameTime(ms int) time.Time {
	return time.Unix(1, int64(ms)*int64(time.Millisecond))
}

func TestMouseControls(t *testing.T) {
	a := animation{game: startGame()}
	g := &a.game
	clock := testClock(t, &a, func() {})
	clock.Reset(frameTime(0))

	// A tap between ticks should aim at logical x=242 exactly once.
	pointer := graphicstest.Sample{MouseX: 485, MouseY: 420}
	left := pointer
	left.MouseButtons = []graphics.MouseButton{graphics.MouseLeft}
	clock.Frame(frameTime(4), left)
	clock.Frame(frameTime(8), pointer)
	clock.Frame(frameTime(34), pointer)
	if g.x != 242 || len(g.shots) != 1 || g.shots[0].x != 242 {
		t.Fatalf("tap: x=%d shots=%v", g.x, g.shots)
	}

	// Steer left against the pointer, then hold the button past cooldown.
	left.MouseX = 900
	left.Keys = []graphics.Key{graphics.KeyA}
	clock.Frame(frameTime(51), left)
	if g.x != 239 {
		t.Fatalf("keyboard should override mouse steering, got x=%d", g.x)
	}
	left.Keys = nil
	clock.Frame(frameTime(200), left) // Nine more ticks, through the second shot.
	if g.x != 239+9*3 || !g.sounds[laser] {
		t.Fatalf("held mouse: x=%d fired=%v", g.x, g.sounds[laser])
	}

	// Turbo Graphics still reports a held button during an outside drag.
	x := g.x
	left.MouseX = width * scale
	clock.Frame(frameTime(384), left)
	if g.x != x || g.sounds[laser] {
		t.Fatalf("outside drag: x=%d fired=%v", g.x, g.sounds[laser])
	}
}

func TestMouseBoundsAndPulse(t *testing.T) {
	a := animation{game: startGame()}
	g := &a.game
	g.charge = pulseCost
	clock := testClock(t, &a, func() {})
	clock.Reset(frameTime(0))

	// Press outside, then drag inside without releasing.
	both := graphicstest.Sample{MouseX: -1, MouseButtons: []graphics.MouseButton{graphics.MouseLeft, graphics.MouseRight}}
	clock.Frame(frameTime(17), both)
	both.MouseX = 100
	clock.Frame(frameTime(34), both)
	if g.x != width/2 || len(g.shots) != 0 || g.charge != pulseCost {
		t.Fatalf("outside press moved or fired: x=%d shots=%v charge=%d", g.x, g.shots, g.charge)
	}
	clock.Frame(frameTime(51), keys())
	clock.Frame(frameTime(68), graphicstest.Sample{MouseX: 100, MouseButtons: []graphics.MouseButton{graphics.MouseRight}})
	if g.power != pulseTime || g.charge != 0 || len(g.shots) != 0 {
		t.Fatalf("right click: power=%d charge=%d shots=%v", g.power, g.charge, g.shots)
	}
}

func TestGamepadStick(t *testing.T) {
	a := animation{game: startGame()}
	clock := testClock(t, &a, func() {})
	// A stick held on connection must be centered before it can steer.
	for i, step := range []struct {
		axis   float64
		offset int
	}{
		{0.8, 0}, {0.8, 0}, {0, 0},
		{0.35, 0}, {0.36, 3}, {-0.35, 3}, {-0.36, 0},
	} {
		clock.Frame(frameTime(i*17), graphicstest.Sample{Connected: true, LeftX: step.axis})
		if want := width/2 + step.offset; a.game.x != want {
			t.Fatalf("sample %d, stick %g: x=%d, want %d", i, step.axis, a.game.x, want)
		}
	}
}

var observedControls controls

func BenchmarkReadInput(b *testing.B) {
	b.Run("Neutral", func(b *testing.B) {
		var in graphics.Input
		b.ReportAllocs()
		for b.Loop() {
			observedControls = readInput(in)
		}
	})
	b.Run("Active", func(b *testing.B) {
		// Capture one update with simultaneous keyboard and controller input.
		// Only the game's mapping of the snapshot belongs in the timed loop.
		var in graphics.Input
		clock, err := graphicstest.NewFixed(testScreen(b).Canvas, updateRate, func(sample graphics.Input) bool {
			in = sample
			return true
		}, func() {})
		if err != nil {
			b.Fatal(err)
		}
		clock.Frame(frameTime(0), padButtons())
		active := padButtons(graphics.ButtonEast, graphics.ButtonWest)
		active.Keys = []graphics.Key{graphics.KeyD, graphics.KeySpace}
		clock.Frame(frameTime(17), active)
		want := controls{right: true, fire: true, pulse: true, mute: true}
		if got := readInput(in); got != want {
			b.Fatalf("active input: got %+v, want %+v", got, want)
		}
		b.ReportAllocs()
		for b.Loop() {
			observedControls = readInput(in)
		}
	})
}
