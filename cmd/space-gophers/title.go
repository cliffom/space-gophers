package main

import (
	"math"

	graphics "github.com/cliffom/turbo-graphics"
)

// Wide, bevelled lettering for the marquee, separate from the HUD font.
var marquee = map[byte][9]byte{
	'S': {62, 127, 96, 124, 62, 15, 3, 127, 62},
	'P': {126, 127, 99, 99, 127, 126, 96, 96, 96},
	'A': {28, 62, 119, 99, 99, 127, 127, 99, 99},
	'C': {62, 127, 99, 96, 96, 96, 99, 127, 62},
	'E': {127, 127, 96, 126, 126, 96, 96, 127, 127},
	'G': {62, 127, 99, 96, 111, 111, 99, 127, 62},
	'O': {62, 127, 99, 99, 99, 99, 99, 127, 62},
	'H': {99, 99, 99, 127, 127, 99, 99, 99, 99},
	'R': {126, 127, 99, 99, 127, 126, 110, 103, 99},
}

const titleOutline = 3

var (
	spaceWord   = wordSprite("SPACE", ice, 0xc6ffff, 0x52dcf5, 0x2468ba)
	gophersWord = wordSprite("GOPHERS", 0xffffc6, 0xffde57, 0xff9635, 0xcd394d)
)

func wordSprite(s string, light, base, shade, depth color) *graphics.Sprite {
	const (
		w, h         = 7, 5
		wordHeight   = 9 * h
		slant        = 5
		shadowHeight = 13
	)
	// Leave equal room for the slant and outline on either side of the word.
	const margin = wordHeight/2/slant + titleOutline
	p := newArtwork((len(s)*8-1)*w+2*margin, wordHeight-1+shadowHeight)
	for layer := 0; layer < 4; layer++ {
		for j := 0; j < wordHeight; j++ {
			x := margin + (wordHeight/2-j)/slant
			for i := range len(s) {
				glyph := marquee[s[i]]
				for b := range 7 {
					if glyph[j/h]&(64>>b) == 0 {
						continue
					}
					u, v := x+(8*i+b)*w, titleOutline+j
					switch layer {
					case 0:
						p.box(u-titleOutline, j, w+2*titleOutline, shadowHeight, ink)
					case 1:
						p.box(u-1, v+1, w+2, 6, depth)
					case 2:
						p.box(u-1, v-1, w+2, 3, ink)
					case 3:
						c := base
						if j >= 4*h {
							c = shade
						}
						if j%h == 0 && (j == 0 || glyph[j/h-1]&(64>>b) == 0) {
							c = light
						}
						if j%h == h-1 && (j == wordHeight-1 || glyph[j/h+1]&(64>>b) == 0) {
							c = depth
						}
						p.box(u, v, w, 1, c)
					}
				}
			}
		}
	}
	return p.Sprite()
}

func (p pen) titleLettering() {
	draw := func(s *graphics.Sprite, y int) {
		p.DrawSprite((width/2-s.Width()/2)*scale, (y-titleOutline)*scale, s, scale)
	}
	draw(spaceWord, 107)
	draw(gophersWord, 160)
}

func (p pen) titleScreen(g *game) {
	t := g.tick
	p.sky(t, 0)
	for _, side := range []int{-1, 1} {
		for i := range 3 {
			length := 52 - i*10
			x := 240 + side*(60+length/2) - length/2
			p.box(x, 77+i*8, length, 5, 0x295897)
			p.box(x, 77+i*8, length, 2, aqua)
		}
	}
	p.pilot(240, 68+int(2*math.Sin(float64(t)/27)), t)
	p.titleLettering()
	p.star(114, 108, 5, ice)
	p.star(417, 159, 4, gold)
	p.star(62, 202, 3, ice)
	p.star(361, 60, 3, aqua)
	for i, x := range [...]int{49, 113, 367, 431} {
		y := 230 + i%2*14 + int(4*math.Sin(float64(t)/21+float64(i)*2))
		p.bug(x, y, i, t/24)
	}
	c := gold
	if t%100 >= 65 {
		c = flashGold
	}
	p.centered(239, 4, "PRESS ENTER", ink)
	p.centered(237, 4, "PRESS ENTER", c)
	d := t / 14 % 3
	p.text(159+d, 239, 3, ">", coral)
	p.text(321-d, 239, 3, "<", coral)

	// Let the compiler build both hints so redrawing the title doesn't allocate.
	const prefix, suffix = "H  HELP     M  ", "     ESC  QUIT"
	hint := prefix + muteLabel + suffix
	if g.muted {
		hint = prefix + unmuteLabel + suffix
	}
	p.centered(265, 2, hint, ice)
	p.status.centered(9, 2, "POWERED BY TURBO GRAPHICS", lilac)
}

const muteLabel, unmuteLabel = "MUTE", "UNMUTE"

func soundAction(muted bool) string {
	if muted {
		return unmuteLabel
	}
	return muteLabel
}

type pilotPose struct{ blink, lit bool }

var pilotSprites = makePilotSprites()

func makePilotSprites() map[pilotPose]*graphics.Sprite {
	sprites := make(map[pilotPose]*graphics.Sprite)
	// Each snapshot keeps its own pixels and the same center as the helmet.
	const x, y = 62, 55
	art := newArtwork(2*x+1, 2*y+1)
	for _, pose := range []pilotPose{{}, {lit: true}, {blink: true}, {blink: true, lit: true}} {
		art.drawPilot(x, y, pose)
		sprites[pose] = art.Sprite()
		art.ClearTransparent()
	}
	return sprites
}

func (p pen) pilot(x, y, t int) {
	pose := pilotPose{blink: t%235 >= 228, lit: t%60 < 30}
	p.centeredSprite(x, y, pilotSprites[pose])
}

// Draw the pilot in horizontal spans to retain stepped edges on the visor.
func (p artwork) drawPilot(x, y int, pose pilotPose) {
	oval := func(dx, dy, rx, ry int, c color) {
		for j := -ry; j <= ry; j++ {
			w := int(float64(rx)*math.Sqrt(1-float64(j*j)/float64(ry*ry)) + 0.5)
			p.box(x+dx-w, y+dy+j, 2*w+1, 1, c)
		}
	}
	oval(0, 0, 56, 55, ink)
	oval(0, 0, 53, 52, 0x587dba)
	oval(-1, -2, 52, 50, ice)
	oval(0, 0, 49, 47, 0x319ed1)
	oval(0, 2, 47, 45, 0x183865)
	oval(0, 6, 44, 41, ink)
	for _, s := range []int{-1, 1} {
		// Helmet radio and padded ear cups.
		u := x + 54*s
		if s == 1 {
			p.box(u-2, y-39, 4, 43, ink)
			p.box(u-1, y-39, 2, 40, lilac)
			oval(54, -39, 6, 6, ink)
			oval(54, -39, 4, 4, coral)
			if pose.lit {
				oval(53, -40, 2, 2, ice)
			}
		}
		p.box(u-8, y-8, 17, 29, ink)
		p.box(u-6, y-6, 13, 25, 0xda4245)
		p.box(u-6, y-6, 13, 18, 0xff9836)
		p.box(u-6, y-6, 13, 4, gold)
		p.box(u-4, y+1, 9, 3, ink)
		p.box(u-4, y+7, 9, 3, ink)
		oval(s*30, -17, 11, 11, ink)
		oval(s*30, -17, 9, 9, aqua)
		oval(s*30, -17, 6, 6, 0x21759b)
	}
	oval(0, 12, 39, 41, ink)
	oval(0, 12, 37, 39, 0x1d87be)
	oval(0, 8, 36, 35, 0x34cede)
	oval(-3, 0, 30, 26, 0x68f2f4)
	oval(0, 8, 34, 32, 0x34cede)
	for _, s := range []int{-1, 1} {
		oval(s*15, -2, 15, 16, ink)
		if pose.blink {
			oval(s*15, -2, 14, 15, 0x34cede)
			p.box(x+s*15-11, y-3, 23, 4, ink)
		} else {
			oval(s*15, -2, 13, 14, ice)
			oval(s*12, -1, 6, 8, ink)
			oval(s*12-2, -5, 2, 2, ice)
		}
		oval(s*26, 15, 5, 2, 0xff9094)
	}
	oval(0, 21, 12, 12, ink)
	p.box(x-7, y+16, 6, 12, ice)
	p.box(x+1, y+16, 6, 12, ice)
	oval(0, 14, 14, 8, ink)
	oval(0, 14, 12, 6, 0xffcf85)
	oval(0, 9, 7, 4, ink)
	p.box(x-4, y+7, 5, 2, lilac)
	// Visor reflection. The four-pixel brush spans offsets -1 through +2.
	p.LineWithStyle(x-38, y-24, x-31, y-31, graphics.LineStyle{Width: 4}, ice)
	oval(-28, -36, 3, 2, ice)
	oval(38, 23, 2, 4, aqua)
}
