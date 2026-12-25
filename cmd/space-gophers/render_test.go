package main

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

var updateHashes = flag.Bool("update-render-hashes", false, "replace the reference hashes after reviewing the captured frames")
var capture = flag.String("capture", "", "write example gameplay frames to this directory")

func testScreen(t testing.TB) pen {
	t.Helper()
	screen, err := graphics.New(width*scale, height*scale)
	if err != nil {
		t.Fatal(err)
	}
	return newPen(screen)
}

// Reuse one RGBA buffer across frames. Hashing the full replay otherwise
// allocates over 5 GiB of short-lived images.
func newFrame() *image.RGBA {
	return image.NewRGBA(image.Rect(0, 0, width*scale, height*scale))
}

// Run the same pixel checks on the standalone screen and two views with
// padding on every side. Only the standalone screen generates fixtures.
func checkScreens(t *testing.T, update bool, check func(*testing.T, pen, func() *image.RGBA)) {
	p := testScreen(t)
	frame := newFrame()
	check(t, p, func() *image.RGBA {
		p.ReadPixels(frame.Pix)
		return frame
	})
	if update || *capture != "" {
		return
	}

	for _, name := range []string{"offset", "nested"} {
		t.Run(name, func(t *testing.T) {
			bounds := frame.Bounds().Add(image.Pt(7, 9))
			root, err := graphics.New(bounds.Max.X+14, bounds.Max.Y+13)
			if err != nil {
				t.Fatal(err)
			}
			root.Clear(0x123456)
			parent, local := root, bounds
			if name == "nested" {
				outer := image.Rectangle{Max: root.Size()}.Inset(2)
				parent, err = root.View(outer)
				if err != nil {
					t.Fatal(err)
				}
				local = bounds.Sub(outer.Min)
			}
			view, err := parent.View(local)
			if err != nil {
				t.Fatal(err)
			}

			// The root must contain the view at its exact offset and the
			// original guard pixels everywhere else, including row padding.
			want := image.NewRGBA(image.Rectangle{Max: root.Size()})
			root.ReadPixels(want.Pix)
			got := make([]byte, len(want.Pix))
			index := 0
			check(t, newPen(view), func() *image.RGBA {
				view.ReadPixels(frame.Pix)
				draw.Draw(want, bounds, frame, image.Point{}, draw.Src)
				root.ReadPixels(got)
				if !bytes.Equal(got, want.Pix) {
					t.Fatalf("frame %d: parent pixels differ inside or around %v", index, bounds)
				}
				index++
				return frame
			})
		})
	}
}

func save(t *testing.T, name string, im *image.RGBA) {
	t.Helper()
	f, err := os.Create(filepath.Join(*capture, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
}

func TestRenderHashes(t *testing.T) {
	checkScreens(t, *updateHashes, checkRenderHashes)
}

func checkRenderHashes(t *testing.T, p pen, readFrame func() *image.RGBA) {
	var g game
	var hashes strings.Builder
	record := func(name string) {
		im := readFrame()
		if *capture != "" {
			save(t, name, im)
		}
		fmt.Fprintf(&hashes, "%s %x\n", name, sha256.Sum256(im.Pix))
	}
	check := func(name string) {
		g.draw(p)
		record(name)
	}
	check("title")
	g.update(controls{help: true})
	check("help")
	g.update(controls{help: true})
	g.update(controls{start: true})
	check("wave")
	g.update(controls{pause: true, mute: true})
	check("paused")
	g.update(controls{pause: true, mute: true})
	for i := range 2100 {
		g.update(demo(&g))
		switch i {
		case 320:
			check("twin-fire")
		case 650:
			check("saucer")
		case 1800:
			check("wave-clear")
		case 2000:
			check("second-wave")
		}
		if *capture != "" && i < 720 && i%3 == 0 {
			g.draw(p)
			save(t, fmt.Sprintf("play%03d", i/3), readFrame())
		}
	}
	g.end()
	check("game-over")
	// Exercise both poses on all four edges, outside normal fleet bounds.
	for step := range 2 {
		p.sky(0, 1, fullSky)
		for kind := range rows {
			x, y := 60+kind*90, 75+kind*40
			p.bug(1, y, kind, step)
			p.bug(width-1, y, kind, step)
			p.bug(x, 1, kind, step)
			p.bug(x, height-1, kind, step)
			p.bug(x, y, kind, step)
		}
		record(fmt.Sprintf("bug-pose-%d", step))
	}
	const path = "testdata/render_hashes.txt"
	if *updateHashes {
		if err := os.WriteFile(path, []byte(hashes.String()), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if hashes.String() != string(want) {
		expected := strings.Split(string(want), "\n")
		for i, line := range strings.Split(hashes.String(), "\n") {
			if i < len(expected) && line != expected[i] && line != "" {
				scene, _, _ := strings.Cut(line, " ")
				t.Fatalf("scene differs from %s\n got %s\nwant %s\nRun make diagnose-pixels FRAME=%s", path, line, expected[i], scene)
			}
		}
		t.Errorf("unexpected scene list, compare with %s\n%s", path, hashes.String())
	}
}

func TestProjectileSequence(t *testing.T) {
	frames := projectileSequence()
	g := startGame()
	var normal, charged, enemy int
	for i, shots := range frames {
		g.update(demo(&g))
		if !slices.Equal(shots, g.shots) {
			t.Fatalf("projectiles at tick %d: got %v, want %v", i+1, shots, g.shots)
		}
		for _, s := range shots {
			switch {
			case s.dy >= 0:
				enemy++
			case s.charged:
				charged++
			default:
				normal++
			}
		}
	}
	if g.wave != 2 || g.tick != waveFrames || normal != 3939 || charged != 5414 || enemy != 1776 {
		t.Fatalf("wave %d tick %d: %d normal, %d charged, %d enemy shots", g.wave, g.tick, normal, charged, enemy)
	}
	p := testScreen(t)
	allocs := testing.AllocsPerRun(1, func() {
		for _, shots := range frames {
			p.shots(shots)
		}
	})
	if allocs != 0 {
		t.Fatalf("got %g allocations drawing the projectile sequence, want zero", allocs)
	}
}

func TestShelterCache(t *testing.T) {
	p := testScreen(t)
	g := startGame()
	draw := func() {
		p.Clear(ink)
		p.shelters(g.covers[:])
	}
	// Inspect the top of a brick in column four.
	check := func(i, row int, want color) {
		t.Helper()
		got := p.GetPixel((coverLeft(i)+4*brick)*scale, (coverY+row*brick)*scale)
		if got != want {
			t.Fatalf("shelter %d row %d: got %#06x, want %#06x", i, row, got, want)
		}
	}
	const body, highlight = 0x46d7da, 0xb7fff5
	draw()
	check(0, 1, body)
	check(0, 3, body)

	g.covers[0].damage(4*brick, brick)
	draw()
	check(0, 1, ink)
	check(0, 3, highlight) // The hit removed the brick above this one.
	check(1, 1, body)

	g.covers[0] = shelter{}
	draw()
	check(0, 3, ink)
	g.newWave()
	draw()
	check(0, 1, body)
	check(0, 3, body)
}

func TestShelterDamageSequence(t *testing.T) {
	p := testScreen(t)
	frames := shelterSequence()
	var refreshes [coverCount]int
	for _, covers := range frames {
		for i, bits := range covers {
			if p.covers[i].update(bits) {
				refreshes[i]++
			}
		}
	}
	// Includes the initial draw of each shelter.
	if want := [coverCount]int{14, 18, 11, 4}; refreshes != want {
		t.Fatalf("shelter refreshes = %v, want %v", refreshes, want)
	}
	allocs := testing.AllocsPerRun(1, func() {
		for i := range frames {
			p.shelters(frames[i][:])
		}
	})
	if allocs != 0 {
		t.Fatalf("got %g allocations drawing the shelter damage sequence, want zero", allocs)
	}
}

func TestFontMasks(t *testing.T) {
	const background color = 0x123456
	glyph := newArtwork(5, 7)
	for _, c := range []color{ink, ice, aqua, gold, coral, lilac, flashGold, 0x345678} {
		for ch, mask := range letters {
			glyph.Clear(background)
			glyph.TextWithStyle(0, 0, string(ch), graphics.TextStyle{Face: gameFont}, c)
			for y, row := range mask {
				for x := range 5 {
					want := background
					if row&(16>>x) != 0 {
						want = c
					}
					if got := glyph.GetPixel(x, y); got != want {
						t.Fatalf("glyph %q in %#06x at (%d,%d): got %#06x, want %#06x", ch, c, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestTitleScreenAllocations(t *testing.T) {
	p := testScreen(t)
	for _, muted := range []bool{false, true} {
		allocs := testing.AllocsPerRun(1, func() {
			g := game{mode: title, muted: muted}
			// Measure four seconds together so even one allocation is visible.
			for range 4 * updateRate {
				g.update(controls{})
				g.draw(p)
			}
		})
		if allocs != 0 {
			t.Errorf("got %g allocations animating the title screen (muted=%v), want zero", allocs, muted)
		}
	}
}

func TestRetainedHUD(t *testing.T) {
	p := testScreen(t)
	g := startGame()
	redraws := 0
	for range waveFrames {
		g.update(demo(&g))
		if p.updateHUD(&g) {
			redraws++
		}
	}
	if redraws != 68 {
		t.Fatalf("got %d HUD repaints in %d ticks, want 68", redraws, waveFrames)
	}

	// The cache key and paint must change on the same tick as the original
	// segment-by-segment pulse test, including the last tick of twin fire.
	for power := pulseTime; power >= 0; power-- {
		g.power = power
		lit := 0
		for i := range pulseCost {
			if i*pulseTime < power*pulseCost {
				lit++
			}
		}
		if got := p.hudState(&g).powered; got != lit {
			t.Fatalf("power %d: got %d lit segments, want %d", power, got, lit)
		}
	}
}

func TestRetainedHUDClipping(t *testing.T) {
	p, want := testScreen(t), testScreen(t)
	gotFrame, wantFrame := newFrame(), newFrame()
	g := startGame()
	g.shots = []shot{{2, hudHeight + 1, 2, false}, {width - 2, height - hudHeight - 2, -5, true}}
	g.power, g.pulseX = pulseTime-2, width/2
	g.draw(p)
	// Mark both bars to catch a redundant repaint as well as stray writes.
	p.scores.Clear(coral)
	p.status.Clear(gold)
	for _, tick := range []int{1, 19, 45, 40*width - 1, 40 * width, 106 * width} {
		g.tick = tick
		g.draw(p)
		p.ReadPixels(gotFrame.Pix)

		// Draw the battle without a clip, then mask off the HUD.
		want.sky(tick, g.wave, fullSky)
		want.battle(&g)
		want.scores.Clear(coral)
		want.status.Clear(gold)
		want.ReadPixels(wantFrame.Pix)
		if !bytes.Equal(gotFrame.Pix, wantFrame.Pix) {
			t.Fatalf("tick %d: clipped playfield or retained HUD differs", tick)
		}
	}
}

func TestHUDAllocations(t *testing.T) {
	p := testScreen(t)
	g := startGame()
	for _, n := range []int{1, math.MaxInt} {
		g.score, g.best, g.wave = n, n, n
		if allocs := testing.AllocsPerRun(10, func() { p.hud(&g) }); allocs != 0 {
			t.Fatalf("got %g allocations drawing the HUD with %d, want zero", allocs, n)
		}
	}
}

func TestHUDNumbers(t *testing.T) {
	got, want := testScreen(t).scores, testScreen(t).scores
	actual := make([]byte, got.Size().X*got.Size().Y*4)
	expected := make([]byte, len(actual))
	// Draw from explicit top-left positions to check the anchors, scale,
	// padding and every digit, including the gaps beside neighboring labels.
	type label struct {
		text       string
		x, y, size int
	}
	check := func(score, wave int, a, b, w label) {
		t.Helper()
		got.Clear(ink)
		want.Clear(ink)
		got.hudNumbers(&game{score: score, best: score, wave: wave})
		for i, l := range []label{a, b, w} {
			want.TextWithStyle(l.x, l.y, l.text, graphics.TextStyle{Face: gameFont, Scale: l.size}, []color{ice, gold, ice}[i])
		}
		got.ReadPixels(actual)
		want.ReadPixels(expected)
		if !bytes.Equal(actual, expected) {
			t.Fatalf("incorrect HUD digits for score %d and wave %d", score, wave)
		}
	}
	check(42, 7, label{"000042", 106, 20, 3}, label{"000042", 324, 20, 3}, label{"07", 608, 20, 3})
	check(1234567, 1234, label{"1234567", 97, 20, 3}, label{"1234567", 315, 20, 3}, label{"1234", 590, 20, 3})
	check(12345678, 12345, label{"12345678", 97, 20, 3}, label{"12345678", 319, 20, 3}, label{"12345", 623, 20, 3})
	const ten = "1234567890"
	check(1234567890, 1234567890, label{ten, 120, 23, 2}, label{ten, 342, 23, 2}, label{ten, 592, 23, 2})
	if strconv.IntSize == 64 {
		s := strconv.Itoa(math.MaxInt)
		check(math.MaxInt, math.MaxInt, label{s, 125, 27, 1}, label{s, 347, 27, 1}, label{s, 597, 27, 1})
	}
}

func TestPanelRedrawAllocations(t *testing.T) {
	p := testScreen(t)
	g := startGame()
	g.score = 123456
	for _, tc := range []struct {
		name string
		mode phase
		help bool
	}{
		{"help", playing, true},
		{"pause", paused, false},
		{"game-over", gameOver, false},
	} {
		g.mode, g.help = tc.mode, tc.help
		if allocs := testing.AllocsPerRun(10, func() { g.draw(p) }); allocs != 0 {
			t.Errorf("got %g allocations redrawing %s, want zero", allocs, tc.name)
		}
	}
}

// Check the two optimized layers before the HUD can hide unwanted writes.
// Stars and other decorations still follow the full-screen drawing path.
func TestPlayfieldBackground(t *testing.T) {
	p := testScreen(t)
	got, want := newFrame(), newFrame()
	const guard = 0x123456
	for palette, l := range landscapes {
		for _, tick := range []int{0, 18, 19, 44, 45, mountainCycleTicks, 0} {
			p.Clear(guard)
			p.skyGradient(l, playfieldSky)
			p.mountains(l, tick, playfieldSky)
			p.ReadPixels(got.Pix)

			// Reuse the same cached ridges for a full render, then mask the bars.
			p.skyGradient(l, fullSky)
			p.mountains(l, tick, fullSky)
			p.scores.Clear(guard)
			p.status.Clear(guard)
			p.ReadPixels(want.Pix)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("palette %d tick %d: playfield differs from masked full background", palette, tick)
			}
		}
	}
}

func TestMountainCache(t *testing.T) {
	p := testScreen(t)
	for _, tc := range []struct {
		tick, palette int
		refresh       bool
	}{
		{0, 0, true},
		{18, 0, false},
		{19, 0, true}, // Front ridge moves.
		{44, 0, true}, // Skip a few ticks.
		{45, 0, true}, // Only the rear ridge moves.
		{45, 1, true}, // Same offsets, different colors.
		{46, 1, false},
		{0, 1, true}, // Restart the clock.
	} {
		if changed := p.ridges.update(landscapes[tc.palette], tc.tick); changed != tc.refresh {
			t.Fatalf("tick %d palette %d: refreshed = %t, want %t", tc.tick, tc.palette, changed, tc.refresh)
		}
	}
}

func TestMountainScrollCycle(t *testing.T) {
	p := testScreen(t)
	p.ridges.update(landscapes[0], 0)
	refreshes := 0
	for tick := 1; tick <= mountainCycleTicks; tick++ {
		if p.ridges.update(landscapes[0], tick) {
			refreshes++
		}
	}
	// The rear moves 19 times and the front 45, sharing the last refresh.
	if refreshes != 63 {
		t.Fatalf("got %d mountain refreshes in %d ticks, want 63", refreshes, mountainCycleTicks)
	}
}

func TestMountainScrollAllocations(t *testing.T) {
	p := testScreen(t)
	for _, mode := range []skyMode{fullSky, playfieldSky} {
		p.mountains(landscapes[0], 0, mode)
		// Keep scrolling after AllocsPerRun's warmup to avoid a rewind refresh.
		tick := 0
		allocs := testing.AllocsPerRun(1, func() {
			for range mountainCycleTicks {
				tick++
				p.mountains(landscapes[0], tick, mode)
			}
		})
		if allocs != 0 {
			t.Fatalf("sky mode %d: got %g allocations in %d mountain ticks, want zero", mode, allocs, mountainCycleTicks)
		}
	}
}

// BenchmarkSwarm isolates both poses of the full formation from simulation
// and scenery. Each iteration draws all 36 bugs, including their appendages.
func BenchmarkSwarm(b *testing.B) {
	p := testScreen(b)
	p.sky(0, 1, fullSky)
	f := formation{x: 84, y: 80}
	b.ReportAllocs()
	for b.Loop() {
		for row := range rows {
			for col := range cols {
				x, y := f.position(row, col)
				p.bug(x, y, row, f.steps)
			}
		}
		f.steps++
	}
}

func BenchmarkMakeBugSprites(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		makeBugSheet()
	}
}

// The title scene covers only the initial pose. Check each frame against the
// v0.22.0 baseline, then test frame selection, centering and clipping.
func TestPilotFrames(t *testing.T) {
	for i, want := range [...]string{
		"83c8df008a889910e5ea670a85a9cf257a0e04f8dc2acd6ee1773f9157e297f1",
		"1ce8f67a901f222efd58fe67bd1bbcefe3ed745be09ad1f2d89e646db88c4661",
		"4310e0d4f0a984ee06161dec07dea1ef85c2f024c0229878e714fa468ad115d0",
		"2559d1f3b155b756401a0fe5c84cc984723834d8c77626f794e919a4a61484ec",
	} {
		pixels := make([]byte, 125*111*4)
		pilotFrames[i].ReadPixels(pixels)
		if got := fmt.Sprintf("%x", sha256.Sum256(pixels)); got != want {
			t.Errorf("pilot frame %d has hash %s, want %s", i, got, want)
		}
	}
	got, want := testScreen(t), testScreen(t)
	actual, expected := newFrame(), newFrame()
	for _, tc := range []struct{ tick, frame int }{
		{0, 1}, {29, 1}, {30, 0}, {59, 0}, {60, 1}, {227, 0}, {228, 2}, {234, 2}, {235, 0}, {1643, 3},
	} {
		art := pilotFrames[tc.frame]
		snapshot := art.Sprite()
		for _, x := range []int{1, width / 2, width - 1} {
			got.Clear(coral)
			want.Clear(coral)
			got.pilot(x, 68, tc.tick)
			want.centeredSprite(x, 68, snapshot)
			got.ReadPixels(actual.Pix)
			want.ReadPixels(expected.Pix)
			if !bytes.Equal(actual.Pix, expected.Pix) {
				t.Fatalf("pilot tick %d at x=%d differs from the isolated pose", tc.tick, x)
			}
		}
	}
}
