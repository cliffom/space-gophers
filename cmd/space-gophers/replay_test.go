package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"image"
	"os"
	"strings"
	"testing"
)

const (
	waveFrames   = 1882
	exhaustTicks = 48 // The two exhaust animations repeat every 12 and 16 ticks.
	lifeCounts   = 4
	replayFrames = waveFrames + lifeCounts*exhaustTicks
)

var updateReplay = flag.Bool("update-replay-hashes", false, "replace the full replay reference after an intentional visual change")

func TestFullReplay(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full pixel replay in short mode")
	}
	checkScreens(t, *updateReplay, checkReplay)
}

func checkReplay(t *testing.T, p pen, readFrame func() *image.RGBA) {
	const path = "testdata/replay_hashes.txt"
	var want []string
	if !*updateReplay {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want = strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
		if len(want) != replayFrames {
			t.Fatalf("%s has %d frames, want %d", path, len(want), replayFrames)
		}
	}

	var output strings.Builder
	frame := 0
	check := func(label string, index int) {
		t.Helper()
		im := readFrame()
		line := fmt.Sprintf("%s %d %x", label, index, sha256.Sum256(im.Pix))
		if *updateReplay {
			fmt.Fprintln(&output, line)
		} else if line != want[frame] {
			if *capture != "" {
				save(t, fmt.Sprintf("%s-%d", label, index), im)
			}
			t.Fatalf("replay frame %d of %d differs from %s\n got %s\nwant %s\nRun make diagnose-pixels FRAME=%s-%d", frame+1, replayFrames, path, line, want[frame], label, index)
		}
		frame++
	}

	// Frame zero is the initial formation, before the first pilot input.
	g := startGame()
	for tick := range waveFrames {
		if g.wave != 1 || g.tick != tick {
			t.Fatalf("expected wave 1 tick %d, got wave %d tick %d", tick, g.wave, g.tick)
		}
		g.draw(p)
		check("game", tick)
		g.update(demo(&g))
	}
	if g.wave != 2 {
		t.Fatalf("pilot did not reach wave 2 after %d updates", waveFrames)
	}

	// Preserve the original comparison scenes, including the wave-two
	// formation and shots crossing each edge or overlapping another shot.
	g.shots = []shot{
		{0, 120, -5, false}, {width - 1, 120, -5, true},
		{0, 150, 2, false}, {width - 1, 150, 2, false},
		{150, 3, 2, false}, {210, height - 4, -5, true},
		{260, 110, -5, true}, {262, 109, 2, false},
		{300, 220, -5, false}, {325, 220, -5, true}, {350, 220, 2, false},
	}
	for lives := range lifeCounts {
		g.lives = lives
		for tick := range exhaustTicks {
			g.tick = tick
			p.sky(tick, g.wave, playfieldSky)
			p.hud(&g)
			p.battle(&g)
			for _, x := range []int{1, 120, width - 2} {
				p.ship(x, 200, tick, false)
				p.ship(x, 250, tick, true)
			}
			check("cases", lives*exhaustTicks+tick)
		}
	}
	if frame != replayFrames {
		t.Fatalf("rendered %d frames, want %d", frame, replayFrames)
	}
	if *updateReplay {
		if err := os.WriteFile(path, []byte(output.String()), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%d gameplay frames and %d additional cases", waveFrames, replayFrames-waveFrames)
}
