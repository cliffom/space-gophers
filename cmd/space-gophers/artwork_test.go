//go:build artwork

package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

var exportSprites = flag.String("export-sprites", "", "write verified artwork and a gallery to an empty directory")
var previewSprites = flag.String("preview-sprites", "", "check edited PNGs and refresh their gallery")

func TestSpriteRoundTrip(t *testing.T) {
	dir := *exportSprites
	preview := *previewSprites != ""
	if preview {
		if dir != "" {
			t.Fatal("choose export or preview")
		}
		dir = *previewSprites
	} else if dir != "" {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) > 0 {
			t.Fatal("export requires an empty directory")
		}
	}
	type entry struct {
		Name, Source                string
		Width, Height, DisplayWidth int
		Edited                      bool
	}
	type section struct {
		Title  string
		Images []entry
	}
	// The gallery keeps its original export names. Only whole sheets and
	// individual source images map back to files that the game embeds.
	files, err := artworkFiles.ReadDir("assets")
	if err != nil {
		t.Fatal(err)
	}
	sources := make(map[string]string)
	for _, f := range files {
		sources[strings.TrimSuffix(f.Name(), ".png")] = "assets/" + f.Name()
	}
	var gallery []section
	group := func(title string) { gallery = append(gallery, section{Title: title}) }
	add := func(name string, c *graphics.Canvas) {
		t.Helper()
		size := c.Size()
		original := image.NewRGBA(image.Rectangle{Max: size})
		c.ReadPixels(original.Pix)
		path := filepath.Join(dir, name+".png")
		var raw bytes.Buffer
		if preview {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			raw.Write(data)
		} else if err := png.Encode(&raw, original); err != nil {
			t.Fatal(err)
		}
		restored, err := importSprite(raw.Bytes(), size)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		pixels := make([]byte, len(original.Pix))
		restored.ReadPixels(pixels)
		changed := !bytes.Equal(original.Pix, pixels)
		if !preview && changed {
			t.Fatalf("%s: pixels changed after PNG round trip", name)
		}
		if dir != "" && !preview {
			if err := os.WriteFile(path, raw.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
		}
		g := &gallery[len(gallery)-1]
		zoom := min(10, max(1, 224/max(size.X, size.Y)))
		key := strings.TrimSuffix(name, "-sheet")
		g.Images = append(g.Images, entry{name, sources[key], size.X, size.Y, size.X * zoom, changed})
		delete(sources, key)
	}
	visitArtwork(t, group, add)
	if len(sources) != 0 {
		t.Fatalf("missing embedded artwork in gallery: %v", sources)
	}
	if dir != "" {
		var html bytes.Buffer
		if err := template.Must(template.New("gallery").Parse(galleryHTML)).Execute(&html, gallery); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "index.html")
		if err := os.WriteFile(path, html.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
		t.Logf("Gallery: %s", path)
	}
}

// visitArtwork supplies original, unscaled pixels for each item. Read each
// canvas in the callback, before the next state reuses the same storage.
func visitArtwork(t *testing.T, group func(string), add func(string, *graphics.Canvas)) {
	sprite := func(name string, s *graphics.Sprite) {
		a := newArtwork(s.Width(), s.Height())
		a.DrawSprite(0, 0, s, 1)
		add(name, a.Canvas)
	}

	group("Swarm")
	sprite("bugs-sheet", bugSheet)
	for kind := range rows {
		a := newArtwork(bugWidth, bugHeight)
		src := image.Rect(0, kind*bugHeight, bugWidth, (kind+1)*bugHeight)
		a.DrawSpriteRegion(0, 0, bugSheet, src, 1, graphics.FlipNone)
		add(fmt.Sprintf("bug-%d", kind), a.Canvas)
		for step := range 2 {
			a := newArtwork(36*scale, 22*scale)
			pen{surface: surface{Canvas: a.Canvas}}.bug(18, 11, kind, step)
			add(fmt.Sprintf("bug-%d-step-%d", kind, step), a.Canvas)
		}
	}
	group("Flight deck")
	strip := func(name string, frames []*graphics.Canvas) {
		size := frames[0].Size()
		sheet := newArtwork(size.X, size.Y*len(frames))
		for i, frame := range frames {
			sheet.DrawCanvas(0, i*size.Y, frame, 1)
			add(fmt.Sprintf("%s-%d", name, i), frame)
		}
		add(name+"-sheet", sheet.Canvas)
	}
	strip("pilot", pilotFrames[:])
	strip("saucer", saucers[:])
	add("ships-sheet", loadArtwork("ships.png", 31, 36))
	sprite("ship", normalShip)
	sprite("ship-charged", chargedShip)
	sprite("laser", normalLaser)
	sprite("laser-charged", chargedLaser)
	sprite("enemy-shot", enemyShot)
	sprite("heart", fullHeart)
	sprite("heart-empty", emptyHeart)

	group("Shelters")
	for i, row := range []int{0, 4, 6} {
		bricks := brickRows[row]
		for j, pair := range []brickPair{bricks.normal, bricks.exposed} {
			name := fmt.Sprintf("brick-%d-%d", i, j)
			sprite(name, pair.plain)
			sprite(name+"-striped", pair.striped)
		}
	}
	p := testScreen(t)
	g := startGame()
	for i := range 4 {
		if i > 0 {
			g.covers[0].damage((1+i*3)*brick, brick)
		}
		p.shelters(g.covers[:])
		add(fmt.Sprintf("shelter-%d", i), p.covers[0].art.Canvas)
	}
	group("Title and landscapes")
	sprite("space", spaceWord)
	sprite("gophers", gophersWord)
	sprite("title-planet", titlePlanet)
	sprite("title-moon", titleMoon)
	for i, l := range landscapes {
		sprite(fmt.Sprintf("planet-%d", i), wavePlanets[i])
		sprite(fmt.Sprintf("moon-%d", i), waveMoons[i])
		p.ridges.update(l, 0)
		add(fmt.Sprintf("ridges-%d", i), p.ridges.art.Canvas)
	}
	group("Instruments")
	p.hud(&g)
	add("scores", p.scores.Canvas)
	add("status", p.status.Canvas)
}

func TestSpriteImportErrors(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 2, 1))
	var valid bytes.Buffer
	if err := png.Encode(&valid, im); err != nil {
		t.Fatal(err)
	}
	im.Pix[3] = 128
	var raw bytes.Buffer
	if err := png.Encode(&raw, im); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		data []byte
		size image.Point
	}{
		{"truncated", raw.Bytes()[:12], im.Bounds().Size()},
		{"dimensions", valid.Bytes(), image.Pt(1, 2)},
		{"partial alpha", raw.Bytes(), im.Bounds().Size()},
	} {
		if c, err := importSprite(tc.data, tc.size); c != nil || err == nil {
			t.Errorf("accepted %s", tc.name)
		}
	}
}

const galleryHTML = `<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Space Gophers · Artwork</title>
<style>
*{box-sizing:border-box}body{margin:auto;max-width:1160px;padding:2rem 5%;background:#090b24;color:#eaffff;font:1rem system-ui}
h1{font-size:clamp(2rem,6vw,4rem);letter-spacing:-.05em;margin:.5em 0}h2{margin:2.5rem 0 1rem;color:#55f6ed}
a{color:inherit;text-decoration:none}nav{display:flex;gap:1rem;flex-wrap:wrap;color:#bab9ff}a:hover{text-decoration:underline}
section{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,224px),1fr));gap:1rem}
figure{margin:0;border:1px solid #383d71;border-radius:10px;overflow:hidden;background:#151933}
figure a{display:flex;align-items:center;justify-content:center;height:250px;overflow:auto;background:repeating-conic-gradient(#242948 0 25%,#1e2342 0 50%) 0/24px 24px}
img{image-rendering:pixelated;max-width:100%;max-height:224px;object-fit:contain;height:auto}figcaption{padding:.8rem;font:14px monospace}small{float:right;color:#bab9ff}
strong{color:#ff6570}p{color:#c9d2ea}#light:checked~section figure a{background:#eee}#native:checked~section img{width:auto;max-width:none;max-height:none;flex:none;margin:auto}#native:checked~section figure a{justify-content:flex-start;align-items:flex-start}
label{margin-right:1.2rem}input{accent-color:#55f6ed}
</style>
<h1>Space Gophers</h1>
<nav>{{range $i,$g:=.}}<a href="#set-{{$i}}">{{$g.Title}}</a>{{end}}</nav>
<p>Select an image for its PNG. Source paths are relative to cmd/space-gophers. Dimensions are in pixels.</p>
<input id="native" type="checkbox"><label for="native">Actual size</label>
<input id="light" type="checkbox"><label for="light">Light background</label>
{{range $i,$g:=.}}<h2 id="set-{{$i}}">{{$g.Title}}</h2><section>{{range .Images}}
<figure><a href="{{.Name}}.png"><img alt="{{.Name}}" src="{{.Name}}.png" width="{{.DisplayWidth}}"></a>
<figcaption><small>{{.Width}}×{{.Height}}</small>{{.Name}} {{if .Edited}}<strong>edited</strong>{{end}}{{if .Source}}<br><code>{{.Source}}</code>{{end}}</figcaption></figure>
{{end}}</section>{{end}}</html>`
