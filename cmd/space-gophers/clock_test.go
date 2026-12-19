//go:build clocktest

package main

import (
	"fmt"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

// Include the starting instant, then three seconds of display callbacks.
// Round each absolute timestamp independently, as a real clock would.
func clockSchedule(hz int) []time.Time {
	times := make([]time.Time, 3*hz+1)
	for i := range times {
		times[i] = time.Unix(1, int64(i)*int64(time.Second)/int64(hz))
	}
	return times
}

func TestSimulationClockCadence(t *testing.T) {
	for _, hz := range []int{30, 60, 75, 90, 120, 144, 165} {
		t.Run(fmt.Sprintf("%dHz", hz), func(t *testing.T) {
			times := clockSchedule(hz)
			a := animation{game: startGame()}
			g := &a.game
			g.charge = pulseCost
			g.update(controls{pulse: true})
			start := g.tick
			draws := 0
			clock := graphics.NewClockDriver(testScreen(t).Canvas, updateRate, a.update, func() { draws++ })
			clock.Frame(times[0], graphics.ClockSample{})
			if draws != 0 || g.tick != start {
				t.Fatal("first frame did not retain the initial picture")
			}
			for i := 1; i < len(times); i++ {
				// Check every callback. A skipped draw followed by a double
				// update can still produce the right total after three seconds.
				want := i * 60 / hz
				wantDraws := min(1, want-(i-1)*60/hz)
				draws = 0
				clock.Frame(times[i], graphics.ClockSample{})
				if draws != wantDraws || g.tick-start != want || g.power != 180-want {
					t.Fatalf("frame %d: draws=%d ticks=%d power=%d, want %d, %d, %d",
						i, draws, g.tick-start, g.power, wantDraws, want, 180-want)
				}
			}
		})
	}
}

func keys(k ...graphics.Key) graphics.ClockSample {
	return graphics.ClockSample{Keys: k}
}

func padButtons(b ...graphics.GamepadButton) graphics.ClockSample {
	return graphics.ClockSample{Connected: true, Buttons: b}
}

func TestSimulationClockBufferedInput(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		neutral, pulse, fire, right graphics.ClockSample
	}{
		{"keyboard", keys(), keys(graphics.KeyShiftLeft, graphics.KeyLeft),
			keys(graphics.KeySpace, graphics.KeyM), keys(graphics.KeyRight)},
		{"gamepad", padButtons(), padButtons(graphics.ButtonEast, graphics.ButtonDPadLeft),
			padButtons(graphics.ButtonSouth, graphics.ButtonWest), padButtons(graphics.ButtonDPadRight)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := animation{game: startGame()}
			g := &a.game
			g.charge = pulseCost
			now := time.Unix(1, 0)
			clock := graphics.NewClockDriver(testScreen(t).Canvas, updateRate, a.update, func() {})
			clock.Frame(now, tc.neutral)
			clock.Frame(now.Add(5*time.Millisecond), tc.pulse)
			clock.Frame(now.Add(8*time.Millisecond), tc.fire)
			if g.tick != 0 || g.muted {
				t.Fatal("consumed input before the first tick")
			}
			// The taps survive release, the latest direction wins, and the
			// second update must not toggle mute back off.
			clock.Frame(now.Add(34*time.Millisecond), tc.right)
			if g.tick != 2 || g.x != width/2+6 || !g.muted || g.power != pulseTime-1 || len(g.shots) != 2 {
				t.Fatalf("ticks=%d x=%d muted=%v power=%d shots=%d", g.tick, g.x, g.muted, g.power, len(g.shots))
			}
		})
	}
}

func TestGamepadDisconnectBetweenTicks(t *testing.T) {
	a := animation{game: startGame()}
	clock := graphics.NewClockDriver(testScreen(t).Canvas, updateRate, a.update, func() {})
	now := time.Unix(1, 0)
	pad := padButtons()
	clock.Frame(now, pad)
	clock.Frame(now.Add(8*time.Millisecond), keys())
	clock.Frame(now.Add(17*time.Millisecond), pad)
	if a.game.mode != paused || a.game.tick != 0 {
		t.Fatal("lost disconnect before the next tick")
	}
	pad.Keys = []graphics.Key{graphics.KeyEnter}
	clock.Frame(now.Add(34*time.Millisecond), pad)
	pad.Keys = []graphics.Key{graphics.KeyRight, graphics.KeySpace}
	clock.Frame(now.Add(51*time.Millisecond), pad)
	if a.game.mode != playing || a.game.x != width/2+3 || len(a.game.shots) != 1 {
		t.Fatal("repeated disconnect or lost keyboard input")
	}
}

func TestSimulationClockFocus(t *testing.T) {
	a := animation{game: startGame()}
	clock := graphics.NewClockDriver(testScreen(t).Canvas, updateRate, a.update, func() {})
	now := time.Unix(1, 0)
	clock.Frame(now, keys())
	clock.Frame(now.Add(time.Millisecond), graphics.ClockSample{Unfocused: true})
	held := keys(graphics.KeyEnter, graphics.KeySpace)
	clock.Frame(now.Add(2*time.Millisecond), held)
	clock.Frame(now.Add(19*time.Millisecond), held)
	if a.game.mode != paused || a.game.tick != 0 {
		t.Fatal("brief focus loss or held Enter failed to keep the battle paused")
	}
	clock.Frame(now.Add(36*time.Millisecond), keys(graphics.KeySpace))
	clock.Frame(now.Add(53*time.Millisecond), held)
	clock.Frame(now.Add(70*time.Millisecond), held)
	if a.game.mode != playing || a.game.tick != 1 || len(a.game.shots) != 0 {
		t.Fatal("expected a fresh Enter press to resume with held fire still suppressed")
	}
}

func TestSimulationClockGap(t *testing.T) {
	now := time.Unix(1, 0)
	a := animation{game: startGame()}
	g := &a.game
	clock := graphics.NewClockDriver(testScreen(t).Canvas, updateRate, a.update, func() {})
	clock.Frame(now, keys())
	// Exactly 250 ms still runs all 15 ticks, including held auto-fire.
	now = now.Add(250 * time.Millisecond)
	clock.Frame(now, keys(graphics.KeySpace))
	if g.tick != 15 || len(g.shots) != 2 {
		t.Fatalf("at cutoff: ticks=%d shots=%d", g.tick, len(g.shots))
	}
	now = now.Add(8 * time.Millisecond)
	clock.Frame(now, keys(graphics.KeyH, graphics.KeyM))
	now = now.Add(250*time.Millisecond + time.Nanosecond)
	clock.Frame(now, keys())
	if g.mode != paused || g.tick != 15 || g.help || g.muted {
		t.Fatal("long gap did not discard pending input and pause the battle")
	}
	clock.Frame(now.Add(17*time.Millisecond), keys(graphics.KeyEnter))
	clock.Frame(now.Add(34*time.Millisecond), keys())
	if g.mode != playing || g.tick != 16 || g.help || g.muted {
		t.Fatal("resume replayed stale input or elapsed time")
	}

	// A demo skips the backlog and continues without pausing.
	a = animation{game: startGame(), autoplay: true}
	clock.Reset(now)
	clock.Frame(now.Add(8*time.Millisecond), keys(graphics.KeyM))
	clock.Frame(now.Add(time.Second), keys())
	if g.mode != playing || g.tick != 1 || g.muted {
		t.Fatal("demo paused, caught up or replayed a stale mute tap")
	}
}

// Keep the title screen idle to measure dispatch with minimal game work.
func BenchmarkSimulationClock(b *testing.B) {
	start := time.Unix(1, 0)
	for _, tc := range []struct {
		name string
		dt   time.Duration
	}{
		{"Early", time.Second / 120},
		{"OneTick", time.Second / 60},
		{"CatchUp", time.Second / 20},
		{"LongGap", time.Second},
		{"BufferedTap", time.Second / 60},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var a animation
			clock := graphics.NewClockDriver(testScreen(b).Canvas, updateRate, a.update, func() {})
			early, now := start.Add(time.Second/120), start.Add(tc.dt)
			tap := keys(graphics.KeySpace)
			buffer := tc.name == "BufferedTap"
			b.ReportAllocs()
			for b.Loop() {
				clock.Reset(start)
				if buffer {
					clock.Frame(early, tap)
				}
				clock.Frame(now, graphics.ClockSample{})
			}
		})
	}
}

// Allocate the driver and bind callbacks once, outside the measured replay.
func clockReplay(t testing.TB, times []time.Time, start game, screen *pen) func() (int, int) {
	a := animation{autoplay: true}
	frames := 0
	clock := graphics.NewClockDriver(testScreen(t).Canvas, updateRate, a.update, func() {
		frames++
		if screen != nil {
			a.game.draw(*screen)
		}
		a.redraw = false
	})
	return func() (int, int) {
		a.game, frames = start, 0
		clock.Reset(times[0])
		for _, now := range times[1:] {
			clock.Frame(now, graphics.ClockSample{})
		}
		return a.game.tick, frames
	}
}

func TestSimulationClockReplay(t *testing.T) {
	start := startGameWithWarmSlices()
	for _, hz := range []int{30, 60, 120} {
		run := clockReplay(t, clockSchedule(hz), start, nil)
		var ticks, frames int
		allocs := testing.AllocsPerRun(1, func() {
			ticks, frames = run()
		})
		if ticks != 180 || frames != 3*min(hz, 60) || allocs != 0 {
			t.Fatalf("%d Hz: %d ticks, %d frames, %g allocations", hz, ticks, frames, allocs)
		}
	}
}

func BenchmarkClockReplay(b *testing.B) {
	start := startGameWithWarmSlices()
	for _, hz := range []int{30, 60, 120} {
		times := clockSchedule(hz)
		b.Run(fmt.Sprintf("%dHz", hz), func(b *testing.B) {
			run := func(b *testing.B, screen *pen) {
				replay := clockReplay(b, times, start, screen)
				var ticks, frames int
				b.ReportAllocs()
				for b.Loop() {
					ticks, frames = replay()
				}
				b.ReportMetric(float64(ticks), "ticks/op")
				if screen != nil {
					b.ReportMetric(float64(frames), "draws/op")
				}
			}
			b.Run("Updates", func(b *testing.B) { run(b, nil) })
			b.Run("WithDraw", func(b *testing.B) {
				p := testScreen(b)
				run(b, &p)
			})
		})
	}
}
