package main

import (
	"math"

	"github.com/cliffom/turbo-go/graphics"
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

func (p pen) sky(t, wave int) {
	index := max(0, wave-1) % len(landscapes)
	l := landscapes[index]
	for y := 0; y < height; y += 4 {
		c := blend(l.sky, l.haze, min(y, 230), 230)
		if y > 230 {
			c = blend(l.haze, l.horizon, min(92, y-230), 92)
		}
		p.box(0, y, width, 4, c)
	}
	// Seeded positions keep the sky stable between frames and replays.
	seed := uint32(947)
	random := func(n int) int {
		seed = 1664525*seed + 1013904223
		return int(seed>>8) % n
	}
	for i := 0; i < 340; i++ {
		x, y := (random(width)+t/(40+i%4*22))%width, random(295)
		c := [...]color{0x50467d, 0x39376c, 0x7366a3, 0x685899, 0xad96d4}[i%5]
		if i%17 == 0 {
			r := 1
			if (t+i*9)%174 < 32 {
				r = 2
				c = ice
			}
			p.star(x, y, r, c)
		} else {
			p.dot(x, y, c)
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
		p.moon(398, 118, 14, l)
	} else {
		p.centeredSprite(418, 218, wavePlanets[index])
		p.moon(45, 117, 11, l)
	}
	for i := 0; i < 80; i++ {
		x, y := random(width), random(55)+252
		p.box(x, y, random(41)+3, random(2)+1, blend(l.haze, l.horizon, (y-240)/4, 24))
	}
	p.mountains(l, t)
}

func (p pen) moon(x, y, r int, l landscape) {
	p.FillCircle(x*scale, y*scale, r*scale, l.edge)
	p.FillCircle((x+2)*scale, (y+2)*scale, (r-1)*scale, l.rock)
	p.FillCircle((x+4)*scale, (y-4)*scale, r/2, l.haze)
	p.FillCircle((x-4)*scale, (y+3)*scale, r/3, l.haze)
}

var titlePlanet = planetSprite(36, landscapes[0])
var wavePlanets = makeWavePlanets()

func makeWavePlanets() [len(landscapes)]*graphics.Sprite {
	var planets [len(landscapes)]*graphics.Sprite
	for i, l := range landscapes {
		planets[i] = planetSprite(26, l)
	}
	return planets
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

func (p pen) mountains(l landscape, t int) {
	// Different scrolling speeds for the two ridges. Stepped faces and
	// broken highlights suggest individual lit crags at this resolution.
	for layer := 0; layer < 2; layer++ {
		for x := 0; x < width; x += 2 {
			u := x + t/(45-layer*26) + layer*101
			h := abs(u%126-63)/2 + abs(u%54-27)/2 + abs(u%22-11)/2
			y := 311 + layer*18 - h + (u*13%7)/3
			body, light := l.rock, l.edge
			if layer == 1 {
				body, light = ink, l.rock
			}
			p.box(x, y, 2, height-y, body)
			v := 1
			if u%126 > 62 {
				v += (h * 2 / 3) * (u%16 + 8) / 23
			}
			p.box(x, y, 2, v, light)
			if u%8 < 4 {
				p.box(x, y+v+2, 2, 2, light)
			}
		}
	}
}
