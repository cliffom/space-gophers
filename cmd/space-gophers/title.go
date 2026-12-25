package main

import (
	"math"

	graphics "github.com/cliffom/turbo-graphics"
)

const titleOutline = 3

var spaceWord, gophersWord = makeTitleWords()

func makeTitleWords() (*graphics.Sprite, *graphics.Sprite) {
	return loadArtwork("space.png", 287, 57).Sprite(), loadArtwork("gophers.png", 399, 57).Sprite()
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
	p.sky(t, 0, fullSky)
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

var pilotFrames = makePilotFrames()

func makePilotFrames() [4]*graphics.Canvas {
	var frames [4]*graphics.Canvas
	// Open, then closed eyes. Within each pair the antenna is off, then on.
	loadFrames("pilot.png", frames[:], 125, 111)
	return frames
}

func (p pen) pilot(x, y, t int) {
	i := 0
	if t%235 >= 228 {
		i += 2
	}
	if t%60 < 30 {
		i++
	}
	frame := pilotFrames[i]
	size := frame.Size()
	p.DrawCanvas((x-size.X/2)*scale, (y-size.Y/2)*scale, frame, scale)
}
