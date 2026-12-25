package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestScreenTransitions(t *testing.T) {
	data, err := os.ReadFile("testdata/render_hashes.txt")
	if err != nil {
		t.Fatal(err)
	}
	scenes := strings.Split(string(data), "\n")
	for _, tc := range []struct {
		name                             string
		neutral, help, start, pauseMuted graphicstest.Sample
	}{
		{"keyboard", keys(), keys(graphics.KeyH), keys(graphics.KeyEnter), keys(graphics.KeyP, graphics.KeyM)},
		{"gamepad", padButtons(), padButtons(graphics.ButtonBack), padButtons(graphics.ButtonStart),
			padButtons(graphics.ButtonStart, graphics.ButtonWest)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var a animation
			clock := testClock(t, &a, a.draw)
			im := newFrame()
			check := func(scene string) {
				t.Helper()
				a.pen.ReadPixels(im.Pix)
				line := fmt.Sprintf("%s %x", scene, sha256.Sum256(im.Pix))
				if !slices.Contains(scenes, line) {
					t.Fatalf("no matching reference scene for %s", line)
				}
			}

			a.game.draw(a.pen) // main paints the title before AnimateFixed.
			clock.Frame(frameTime(0), tc.neutral)
			check("title")
			clock.Frame(frameTime(17), tc.help)
			check("help")
			clock.Frame(frameTime(22), tc.neutral)
			clock.Frame(frameTime(34), tc.help)
			check("title")
			clock.Frame(frameTime(51), tc.start)
			check("wave")
			clock.Frame(frameTime(55), tc.neutral)
			clock.Frame(frameTime(85), tc.pauseMuted)
			check("paused")

			// A held pause button must leave the existing pixels untouched.
			a.pen.Pixel(0, 0, coral)
			clock.Frame(frameTime(102), tc.pauseMuted)
			if a.game.mode != paused || !a.game.muted || a.pen.GetPixel(0, 0) != coral {
				t.Fatal("held pause changed or repainted the paused screen")
			}
		})
	}
}

func TestAnimationRedraw(t *testing.T) {
	a := animation{game: startGame(), sounds: make(audioQueue, 2)}
	a.game.lives = 1
	a.game.shots = []shot{{x: a.game.x, y: shipY - 9, dy: 2}}
	draws := 0
	clock := testClock(t, &a, func() {
		draws++
		a.draw()
	})
	clock.Reset(frameTime(0))
	// The first tick ends the game. The second is idle, before the same draw.
	a.pen.Pixel(0, 0, coral)
	clock.Frame(frameTime(34), keys())
	if a.game.mode != gameOver || draws != 1 || a.redraw || a.pen.GetPixel(0, 0) == coral {
		t.Fatal("expected one game-over redraw during catch-up")
	}
	if len(a.sounds) != 1 || <-a.sounds != loss {
		t.Fatal("expected one loss sound during catch-up")
	}
	a.pen.Pixel(0, 0, coral)
	clock.Frame(frameTime(51), keys())
	if draws != 2 || a.redraw || a.pen.GetPixel(0, 0) != coral || len(a.sounds) != 0 {
		t.Fatal("idle game-over tick repainted the screen or repeated the sound")
	}
}

func TestQuitPrompt(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode phase
		help bool
	}{
		{"battle", playing, false},
		{"pause", paused, false},
		{"manual", playing, true},
		{"between-waves", cleared, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := animation{game: startGame(), sounds: make(audioQueue, 4)}
			a.game.mode, a.game.help, a.game.delay = tc.mode, tc.help, 1
			clock := testClock(t, &a, a.draw)
			clock.Reset(frameTime(0))
			before, after := newFrame(), newFrame()
			a.game.draw(a.pen)
			a.pen.ReadPixels(before.Pix)

			// A close event between ticks freezes the entire catch-up batch.
			closeEvent := graphicstest.Sample{CloseRequested: true}
			clock.Frame(frameTime(5), closeEvent)
			if !clock.Frame(frameTime(34), keys(graphics.KeyY, graphics.KeySpace)) || !a.confirmingQuit {
				t.Fatal("a simultaneous Y must not confirm the request")
			}
			a.pen.ReadPixels(after.Pix)
			if bytes.Equal(before.Pix, after.Pix) || a.redraw {
				t.Fatal("quit prompt was not drawn")
			}
			a.pen.Pixel(0, 0, coral)
			clock.Frame(frameTime(51), closeEvent)
			clock.Frame(frameTime(68), keys(graphics.KeyEnter, graphics.KeyH, graphics.KeyM, graphics.KeySpace))
			if !a.confirmingQuit || a.pen.GetPixel(0, 0) != coral {
				t.Fatal("unexpected redraw or dismissal while confirming")
			}
			if !clock.Frame(frameTime(85), keys(graphics.KeyN)) || a.confirmingQuit {
				t.Fatal("N should return to the original screen")
			}
			a.pen.ReadPixels(after.Pix)
			if !bytes.Equal(before.Pix, after.Pix) || a.game.tick != 0 || a.game.delay != 1 || len(a.sounds) != 0 {
				t.Fatal("cancel changed the screen, advanced the simulation or played sounds")
			}
			clock.Frame(frameTime(102), closeEvent)
			if clock.Frame(frameTime(119), keys(graphics.KeyY)) {
				t.Fatal("Y should stop the animation")
			}
		})
	}
}

func TestImmediateQuit(t *testing.T) {
	for _, a := range []animation{
		{},
		{game: game{mode: gameOver}},
		{game: startGame(), autoplay: true},
	} {
		clock := testClock(t, &a, func() { t.Fatal("drew after closing") })
		clock.Reset(frameTime(0))
		if clock.Frame(frameTime(17), graphicstest.Sample{CloseRequested: true}) {
			t.Fatalf("expected immediate exit in mode %d, demo=%v", a.game.mode, a.autoplay)
		}
	}
}

func TestDemoBanner(t *testing.T) {
	a := animation{autoplay: true}
	clock := testClock(t, &a, a.draw)
	clock.Reset(frameTime(0))
	want := testScreen(t)
	gotFrame, wantFrame := newFrame(), newFrame()
	check := func(muted bool, label string) {
		t.Helper()
		if a.game.muted != muted {
			t.Fatalf("muted=%v, want %v", a.game.muted, muted)
		}
		// Draw the original screen-space overlay independently so this also
		// catches a misplaced banner or damage to the rest of the HUD.
		a.game.draw(want)
		want.box(242, 330, 238, 30, ink)
		want.text(366, 341, 2, label, lilac)
		a.pen.ReadPixels(gotFrame.Pix)
		want.ReadPixels(wantFrame.Pix)
		if !bytes.Equal(gotFrame.Pix, wantFrame.Pix) {
			t.Fatalf("demo frame differs with banner %q", label)
		}
		allocs := testing.AllocsPerRun(10, func() {
			a.redraw = true
			a.draw()
		})
		if allocs != 0 {
			t.Fatalf("got %g allocations redrawing demo with banner %q, want zero", allocs, label)
		}
	}
	clock.Frame(frameTime(17), keys())
	check(false, "DEMO     M  MUTE     ESC  QUIT")
	clock.Frame(frameTime(51), keys(graphics.KeyM)) // Two updates, one toggle.
	check(true, "DEMO     M  UNMUTE     ESC  QUIT")
	clock.Frame(frameTime(68), keys())
	clock.Frame(frameTime(85), keys(graphics.KeyM))
	check(false, "DEMO     M  MUTE     ESC  QUIT")
}

func TestRetainedHUDTransitions(t *testing.T) {
	a := animation{game: startGame(), pen: testScreen(t)}
	want := testScreen(t)
	gotFrame, wantFrame := newFrame(), newFrame()
	check := func(label string) {
		t.Helper()
		a.redraw = true
		a.draw()
		a.pen.ReadPixels(gotFrame.Pix)

		// Rebuild the reference from scratch with the original layer order.
		g := &a.game
		want.sky(g.tick, g.wave, fullSky)
		want.battle(g)
		want.hud(g)
		if a.confirmingQuit {
			want.pause.drawQuitPrompt()
		} else if a.autoplay {
			want.demoBanner(g.muted)
		}
		want.ReadPixels(wantFrame.Pix)
		if !bytes.Equal(gotFrame.Pix, wantFrame.Pix) {
			t.Fatalf("%s: retained HUD differs from full repaint", label)
		}
	}
	check("first draw")
	a.game.best++
	check("new best")
	a.autoplay = true
	check("demo")
	a.game.muted = true
	check("muted demo")
	// Exercise the renderer even though normal demo input exits directly.
	a.confirmingQuit = true
	check("prompt over demo")
	a.confirmingQuit = false
	check("cancel into demo")
	a.autoplay = false
	check("leave demo")
	a.game.mode, a.redraw = title, true
	a.draw()
	a.game.mode = playing
	check("return from title with identical scores")
}

func TestDemoClearsWave(t *testing.T) {
	for _, hz := range []int{30, 60, 120} {
		t.Run(fmt.Sprintf("%dHz", hz), func(t *testing.T) {
			a := animation{autoplay: true}
			draws := 0
			clock := testClock(t, &a, func() { draws++ })
			start := frameTime(0)
			clock.Reset(start)
			// One update launches the game before the first wave starts.
			last := ((waveFrames+1)*hz + updateRate - 1) / updateRate
			for i := 1; i <= last; i++ {
				now := start.Add(time.Duration(i) * time.Second / time.Duration(hz))
				if running := clock.Frame(now, keys()); running != (i < last) {
					t.Fatalf("frame %d of %d: running=%v", i, last, running)
				}
			}
			// Stopping the animation skips the final draw.
			if want := min(last-1, waveFrames); draws != want {
				t.Fatalf("got %d draws, want %d", draws, want)
			}
			g := &a.game
			if g.tick != waveFrames || g.wave != 2 || g.score != 2750 || g.fleet.remaining != rows*cols || g.covers[0] != newShelter() {
				t.Fatalf("tick %d wave %d score %d bugs %d", g.tick, g.wave, g.score, g.fleet.remaining)
			}
		})
	}
}
