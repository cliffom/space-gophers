package main

import (
	"image"
	"math"

	graphics "github.com/cliffom/turbo-graphics"
)

type landscape struct {
	sky, haze, horizon, sun, shade, rim, rock, edge color
}

var landscapes = [...]landscape{
	{0x0b0d2b, 0x29215a, 0xb54a8d, 0xffac82, 0xb94479, 0xffe49b, 0x352760, 0x9161ae},
	{0x07122e, 0x123b5f, 0x28a6a6, 0x99f2f4, 0x4174c1, 0xd8fff7, 0x143458, 0x348699},
	{0x130e30, 0x422062, 0xf58054, 0xc197ff, 0x663caa, 0xffcef7, 0x48205a, 0xbf527d},
}

func blend(a, b color, n, d int) color {
	part := func(shift uint) color {
		v, w := int(a>>shift&255), int(b>>shift&255)
		return color((v*(d-n)+w*n)/d) << shift
	}
	return part(16) | part(8) | part(0)
}

// Only use playfieldSky between the opaque score and status bars.
// A full-screen render can use a wave palette too, so wave alone cannot decide.
type skyMode int

const (
	fullSky skyMode = iota
	playfieldSky
)

func (p pen) skyGradient(l landscape, mode skyMode) {
	top, bottom := 0, height
	if mode == playfieldSky {
		// Keep the four-row bands aligned with the full-screen gradient.
		top, bottom = hudHeight, height-hudHeight
	}
	for y := top; y < bottom; y += 4 {
		c := blend(l.sky, l.haze, min(y, 230), 230)
		if y > 230 {
			c = blend(l.haze, l.horizon, min(92, y-230), 92)
		}
		p.box(0, y, width, 4, c)
	}
}

type skyStar struct {
	x, y int
	ink  color
}

type hazeBand struct {
	x, y, w, h int
	ink        [len(landscapes)]color
}

var stars, hazeBands = makeScenery()

// Use the same stream for both layers. The haze positions depend on every
// star, including stars hidden by the score bar during gameplay.
func makeScenery() (stars [340]skyStar, bands [80]hazeBand) {
	seed := uint32(947)
	random := func(n int) int {
		seed = 1664525*seed + 1013904223
		return int(seed>>8) % n
	}
	colors := [...]color{0x50467d, 0x39376c, 0x7366a3, 0x685899, 0xad96d4}
	for i := range stars {
		stars[i] = skyStar{random(width), random(295), colors[i%len(colors)]}
	}
	for i := range bands {
		b := &bands[i]
		b.x, b.y = random(width), random(55)+252
		b.w, b.h = random(41)+3, random(2)+1
		for j, l := range landscapes {
			b.ink[j] = blend(l.haze, l.horizon, (b.y-240)/4, 24)
		}
	}
	return stars, bands
}

func (p pen) sky(t, wave int, mode skyMode) {
	index := max(0, wave-1) % len(landscapes)
	l := landscapes[index]
	p.skyGradient(l, mode)

	// Each group advances one pixel at its own interval.
	offsets := [...]int{t / 40 % width, t / 62 % width, t / 84 % width, t / 106 % width}
	for i, star := range stars {
		// A twinkling star can reach two rows below its center.
		if mode == playfieldSky && star.y+2 < hudHeight {
			continue
		}
		x := star.x + offsets[i%len(offsets)]
		if x >= width {
			x -= width
		}
		if i%17 == 0 {
			r, c := 1, star.ink
			if (t+i*9)%174 < 32 {
				r, c = 2, ice
			}
			p.star(x, star.y, r, c)
		} else {
			p.box(x, star.y, 1, 1, star.ink)
		}
	}
	for i := 0; i < 3; i++ {
		v := (t + 230*i) % 690
		if v < 110 {
			x, y := 480-i*138-v*2, 12+v
			for j := range 18 {
				p.box(x+2*j, y-j, 2, 1, blend(0x9bddff, l.sky, j, 18))
			}
		}
	}
	if wave == 0 {
		p.centeredSprite(64, 78, titlePlanet)
		p.nativeSprite(398, 118, titleMoon)
	} else {
		p.centeredSprite(418, 218, wavePlanets[index])
		p.nativeSprite(45, 117, waveMoons[index])
	}
	for _, b := range hazeBands {
		p.box(b.x, b.y, b.w, b.h, b.ink[index])
	}
	p.mountains(l, t, mode)
}

var (
	titlePlanet            = planetSprite(36, landscapes[0])
	titleMoon              = moonSprite(14, landscapes[0])
	wavePlanets, waveMoons = makeWaveSprites()
)

func makeWaveSprites() (planets, moons [len(landscapes)]*graphics.Sprite) {
	for i, l := range landscapes {
		planets[i] = planetSprite(26, l)
		moons[i] = moonSprite(11, l)
	}
	return planets, moons
}

func moonSprite(r int, l landscape) *graphics.Sprite {
	// The second disc extends one logical pixel beyond the first.
	center := (r + 1) * scale
	p := newArtwork(2*center+1, 2*center+1)
	p.FillCircle(center, center, r*scale, l.edge)
	p.FillCircle(center+2*scale, center+2*scale, (r-1)*scale, l.rock)
	p.FillCircle(center+4*scale, center-4*scale, r/2, l.haze)
	p.FillCircle(center-4*scale, center+3*scale, r/3, l.haze)
	return p.Sprite()
}

// Project a tilted ring in two passes so the globe occludes its rear arc.
func planetSprite(r int, l landscape) *graphics.Sprite {
	x, y := 2*r, r
	p := newArtwork(2*x+1, 2*y+1)
	ring := func(side int) {
		for i := -2 * r; i <= 2*r; i++ {
			h := int(math.Sqrt(float64(4*r*r-i*i)) * 0.21)
			v := y - i/3 + side*h
			c := l.rim
			if side < 0 {
				c = l.shade
			}
			p.box(x+i, v-1, 1, 4, l.shade)
			p.box(x+i, v-1, 1, 2, c)
			p.Pixel(x+i, v+4, l.sun)
		}
	}
	ring(-1)
	for j := -r; j <= r; j++ {
		w := int(math.Sqrt(float64(r*r - j*j)))
		for i := -w; i <= w; i++ {
			v := j + i/3
			c := l.sun
			switch {
			case v < -r*3/4:
				c = l.rim
			case v > r/2 || v >= -r/3 && v < -r/5:
				c = l.shade
			case v == -r/2 || v >= -r/10 && v <= 1:
				c = l.rim
			case v > r/4:
				c = blend(l.sun, l.shade, 1, 2)
			}
			if (i+r/2)*(i+r/2)+(j+r/3)*(j+r/3) > r*r {
				c = blend(c, l.rock, 2, 3)
			}
			if i*i+j*j >= (r-1)*(r-1) && i+j < 0 {
				c = l.rim
			}
			p.Pixel(x+i, y+j, c)
		}
	}
	ring(1)
	return p.Sprite()
}

const (
	// The rear peaks rise at most 31+13+5 pixels above row 311.
	mountainTop = 262
	// Below the lowest foreground highlights the whole band is solid ink.
	mountainBottom = 336
	rearTicks      = 45
	frontTicks     = 19
)

// Copies of a pen share one transparent canvas for both ridges.
type mountainCache struct {
	art         artwork
	playfield   *graphics.Canvas
	palette     landscape
	rear, front int
	ready       bool
}

func newMountainCache() *mountainCache {
	art := newArtwork(width, mountainBottom-mountainTop)
	// The view shares both ridges and their refreshes. Its coordinates are
	// unscaled and relative to the top of the mountain canvas.
	visible, err := art.View(image.Rect(0, 0, width, height-hudHeight-mountainTop))
	if err != nil {
		panic(err)
	}
	return &mountainCache{art: art, playfield: visible}
}

// update reports whether the ridges needed redrawing.
func (m *mountainCache) update(l landscape, t int) bool {
	rear, front := t/rearTicks, t/frontTicks
	if m.ready && m.rear == rear && m.front == front && m.palette == l {
		return false
	}
	m.art.ClearTransparent()
	m.art.ridge(rear, 311, l.rock, l.edge)
	m.art.ridge(front+101, 329, ink, l.rock)
	m.rear, m.front, m.palette = rear, front, l
	m.ready = true
	return true
}

func (p pen) mountains(l landscape, t int, mode skyMode) {
	p.ridges.update(l, t)
	// The status bar covers the entire solid base during gameplay.
	if mode == playfieldSky {
		p.DrawCanvas(0, p.pixelY(mountainTop), p.ridges.playfield, scale)
		return
	}
	p.DrawCanvas(0, p.pixelY(mountainTop), p.ridges.art.Canvas, scale)
	p.box(0, mountainBottom, width, height-mountainBottom, ink)
}

// Stepped faces and broken highlights suggest individual lit crags.
func (a artwork) ridge(offset, base int, body, light color) {
	for x := 0; x < width; x += 2 {
		u := x + offset
		h := abs(u%126-63)/2 + abs(u%54-27)/2 + abs(u%22-11)/2
		y := base - h + (u*13%7)/3
		a.box(x, y-mountainTop, 2, mountainBottom-y, body)
		v := 1
		if u%126 > 62 {
			v += (h * 2 / 3) * (u%16 + 8) / 23
		}
		a.box(x, y-mountainTop, 2, v, light)
		if u%8 < 4 {
			a.box(x, y-mountainTop+v+2, 2, 2, light)
		}
	}
}
