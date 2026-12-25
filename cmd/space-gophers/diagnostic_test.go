package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var diagnoseFrame = flag.String("diagnose-frame", "", "scene name, game-N or cases-N to compare")
var diagnosticDir = flag.String("diagnostic-dir", "", "directory for comparison PNGs")
var writeExpected = flag.Bool("write-expected", false, "capture a baseline frame for diagnosis only")

// The diagnostic command also compiles this file in a disposable baseline.
// Reuse each revision's own scene sequence, simulation and hash assertions.
func TestDiagnoseFrame(t *testing.T) {
	name := *diagnoseFrame
	if name == "" {
		t.Skip("use make diagnose-pixels FRAME=...")
	}
	dir := *diagnosticDir
	if dir == "" || *capture != "" || *updateHashes || *updateReplay {
		t.Fatal("use a diagnostic directory without capture or reference updates")
	}
	find := func(path string) int {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			// Scene labels use one field, replay labels use two. The hash is last.
			fields := strings.Fields(line)
			if len(fields) > 1 && strings.Join(fields[:len(fields)-1], "-") == name {
				return i
			}
		}
		return -1
	}
	target, run := find("testdata/render_hashes.txt"), checkRenderHashes
	if target < 0 {
		target, run = find("testdata/replay_hashes.txt"), checkReplay
	}
	if target < 0 {
		t.Fatalf("unknown scene or replay frame %q", name)
	}
	p := testScreen(t)
	im := newFrame()
	index := 0
	run(t, p, func() *image.RGBA {
		p.ReadPixels(im.Pix)
		if index == target {
			if *writeExpected {
				writePNG(t, dir, "expected", im)
			} else {
				compareFrame(t, dir, im)
			}
		}
		index++
		return im
	})
	if index <= target {
		t.Fatalf("frame %q was never drawn", name)
	}
}

func writePNG(t *testing.T, dir, name string, im image.Image) {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".png"), buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
}

func compareFrame(t *testing.T, dir string, got *image.RGBA) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "expected.png"))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != got.Bounds() {
		t.Fatalf("bounds %v, want %v", got.Bounds(), decoded.Bounds())
	}
	want := image.NewRGBA(got.Bounds())
	draw.Draw(want, want.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	writePNG(t, dir, "actual", got)
	bounds, n, diff := pixelDiff(want, got)
	if n == 0 {
		t.Logf("%s matches the baseline", *diagnoseFrame)
		return
	}
	crop := bounds.Inset(-8).Intersect(got.Bounds())
	writePNG(t, dir, "expected-crop", want.SubImage(crop))
	writePNG(t, dir, "actual-crop", got.SubImage(crop))
	writePNG(t, dir, "difference", diff.SubImage(crop))
	t.Fatalf("%s: changed pixels = %d, bounds %v (%s). See %s", *diagnoseFrame, n, bounds, screenRegion(bounds), dir)
}

// Both frames are packed, zero-origin RGBA of the same dimensions.
func pixelDiff(want, got *image.RGBA) (image.Rectangle, int, *image.RGBA) {
	diff := image.NewRGBA(got.Bounds())
	var bounds image.Rectangle
	n := 0
	for i := 0; i < len(got.Pix); i += 4 {
		if bytes.Equal(got.Pix[i:i+4], want.Pix[i:i+4]) {
			continue
		}
		x, y := (i%got.Stride)/4, i/got.Stride
		bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
		copy(diff.Pix[i:], []byte{255, 45, 108, 255})
		n++
	}
	return bounds, n, diff
}

func screenRegion(r image.Rectangle) string {
	if r.Max.Y <= hudHeight*scale {
		return "score bar"
	}
	if r.Min.Y >= (height-hudHeight)*scale {
		return "status bar"
	}
	for i := range coverCount {
		x := coverLeft(i)
		if r.In(image.Rect(x*scale, coverY*scale, (x+coverCols*brick)*scale, (coverY+coverRows*brick)*scale)) {
			return fmt.Sprintf("shelter %d", i+1)
		}
	}
	if r.Min.Y >= mountainTop*scale && r.Max.Y <= mountainBottom*scale {
		return "mountain band"
	}
	if r.Min.Y >= hudHeight*scale && r.Max.Y <= (height-hudHeight)*scale {
		return "playfield"
	}
	return "multiple bands"
}

func TestPixelDiff(t *testing.T) {
	a, b := newFrame(), newFrame()
	if _, n, _ := pixelDiff(a, b); n != 0 {
		t.Fatal("identical images differ")
	}
	b.Pix[3] = 255
	b.Pix[len(b.Pix)-4] = 127
	bounds, n, diff := pixelDiff(a, b)
	if bounds != a.Bounds() || n != 2 || diff.Pix[3] != 255 || diff.Pix[7] != 0 || diff.Pix[len(diff.Pix)-1] != 255 {
		t.Fatal("incorrect edge or alpha difference")
	}
	for _, tc := range []struct {
		r    image.Rectangle
		want string
	}{
		{image.Rect(0, 0, 960, 64), "score bar"},
		{image.Rect(0, 656, 960, 720), "status bar"},
		{image.Rect(84, 514, 180, 562), "shelter 1"},
		{image.Rect(1, 536, 8, 560), "mountain band"},
		{image.Rect(0, 64, 960, 110), "playfield"},
		{a.Bounds(), "multiple bands"},
	} {
		if got := screenRegion(tc.r); got != tc.want {
			t.Errorf("%v: got %s, want %s", tc.r, got, tc.want)
		}
	}
}
