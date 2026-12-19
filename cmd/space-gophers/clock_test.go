package main

import (
	"fmt"
	"testing"
	"time"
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
			g := startGame()
			g.charge = pulseCost
			g.update(controls{pulse: true})
			start := g.tick
			clock := simulationClock{last: times[0]}
			for i := 1; i < len(times); i++ {
				// Check every callback. A skipped draw followed by a double
				// update can still produce the right total after three seconds.
				want := i * 60 / hz
				due := want != (i-1)*60/hz
				played := clock.advance(times[i], controls{}, &g, nil)
				if played != due || g.tick-start != want || g.power != 180-want {
					t.Fatalf("frame %d: played=%v ticks=%d power=%d, want %v, %d, %d",
						i, played, g.tick-start, g.power, due, want, 180-want)
				}
			}
		})
	}
}

func TestSimulationClockBufferedInput(t *testing.T) {
	g := startGame()
	g.charge = pulseCost
	now := time.Unix(1, 0)
	clock := simulationClock{last: now}
	clock.advance(now.Add(tickTime/3), controls{pulse: true, left: true}, &g, nil)
	clock.advance(now.Add(tickTime/2), controls{fire: true, mute: true}, &g, nil)
	if g.tick != 0 || g.muted {
		t.Fatal("consumed input before the first tick")
	}
	// The taps survive release, the latest direction wins, and a second
	// update must not toggle mute back off.
	clock.advance(now.Add(2*tickTime), controls{right: true}, &g, nil)
	if g.tick != 2 || g.x != width/2+6 || !g.muted || g.power != pulseTime-1 || len(g.shots) != 2 {
		t.Fatalf("ticks=%d x=%d muted=%v power=%d shots=%d", g.tick, g.x, g.muted, g.power, len(g.shots))
	}
}

func TestSimulationClockGap(t *testing.T) {
	now := time.Unix(1, 0)
	clock := simulationClock{last: now}
	g := startGame()
	// Exactly 250 ms still runs all 15 ticks, including held auto-fire.
	now = now.Add(250 * time.Millisecond)
	if !clock.advance(now, controls{fire: true}, &g, nil) || g.tick != 15 || len(g.shots) != 2 {
		t.Fatalf("at cutoff: ticks=%d shots=%d", g.tick, len(g.shots))
	}
	now = now.Add(tickTime / 2)
	clock.advance(now, controls{help: true, mute: true}, &g, nil)
	now = now.Add(250*time.Millisecond + time.Nanosecond)
	if !clock.advance(now, controls{}, &g, nil) || g.mode != paused || g.tick != 15 || g.help || g.muted {
		t.Fatal("long gap did not discard pending input and pause the battle")
	}
	clock.advance(now.Add(tickTime), controls{start: true}, &g, nil)
	clock.advance(now.Add(2*tickTime), controls{}, &g, nil)
	if g.mode != playing || g.tick != 16 || g.help || g.muted {
		t.Fatal("resume replayed stale input or elapsed time")
	}

	// A demo skips the backlog and continues without pausing.
	clock = simulationClock{last: now, autoplay: true}
	g = startGame()
	clock.advance(now.Add(tickTime/2), controls{mute: true}, &g, nil)
	clock.advance(now.Add(time.Second), controls{}, &g, nil)
	if g.mode != playing || g.tick != 1 || g.muted {
		t.Fatal("demo paused, caught up or replayed a stale mute tap")
	}
}

// Keep the title screen idle to measure clock.advance with minimal game work.
func BenchmarkSimulationClock(b *testing.B) {
	start := time.Unix(1, 0)
	for _, tc := range []struct {
		name string
		dt   time.Duration
	}{
		{"Early", tickTime / 2},
		{"OneTick", tickTime},
		{"CatchUp", 3 * tickTime},
		{"LongGap", time.Second},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var g game
			now := start.Add(tc.dt)
			b.ReportAllocs()
			for b.Loop() {
				clock := simulationClock{last: start}
				clock.advance(now, controls{}, &g, nil)
			}
		})
	}
	b.Run("BufferedTap", func(b *testing.B) {
		var g game
		early, due := start.Add(tickTime/2), start.Add(tickTime)
		b.ReportAllocs()
		for b.Loop() {
			clock := simulationClock{last: start}
			clock.advance(early, controls{fire: true}, &g, nil)
			clock.advance(due, controls{}, &g, nil)
		}
	})
}

// Replay the same 180 demo ticks at each display rate. A nil screen skips
// drawing so the cost of the extra callbacks remains visible.
func clockReplay(times []time.Time, g game, screen *pen) (int, int) {
	clock := simulationClock{last: times[0], autoplay: true}
	frames := 0
	for _, now := range times[1:] {
		if clock.advance(now, controls{}, &g, nil) {
			frames++
			if screen != nil {
				g.draw(*screen)
			}
		}
	}
	return g.tick, frames
}

func TestSimulationClockReplay(t *testing.T) {
	start := startGameWithWarmSlices()
	for _, hz := range []int{30, 60, 120} {
		times := clockSchedule(hz)
		var ticks, frames int
		allocs := testing.AllocsPerRun(1, func() {
			ticks, frames = clockReplay(times, start, nil)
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
				var ticks, frames int
				b.ReportAllocs()
				for b.Loop() {
					ticks, frames = clockReplay(times, start, screen)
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
