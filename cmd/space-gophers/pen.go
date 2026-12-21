package main

import (
	"image"

	graphics "github.com/cliffom/turbo-graphics"
)

type color = graphics.Color

// A surface draws in logical pixels relative to its own origin.
type surface struct{ *graphics.Canvas }

func (s surface) view(x0, y0, x1, y1 int) surface {
	c, err := s.View(image.Rect(x0*scale, y0*scale, x1*scale, y1*scale))
	if err != nil {
		panic(err)
	}
	return surface{c}
}

const (
	hudHeight  = 32
	panelWidth = 332
)

type pen struct {
	surface
	scores, status, banner surface
	help, pause, gameOver  surface
	ridges                 *mountainCache
	covers                 *[coverCount]shelterCache
}

func newPen(screen *graphics.Canvas) pen {
	full := surface{screen}
	status := full.view(0, height-hudHeight, width, height)
	newPanel := func(y, h int) surface {
		const left = (width - panelWidth) / 2
		return full.view(left, y, left+panelWidth, y+h)
	}
	p := pen{
		surface:  full,
		scores:   full.view(0, 0, width, hudHeight),
		status:   status,
		banner:   status.view(242, 2, width, hudHeight),
		help:     newPanel(34, 292),
		pause:    newPanel(124, 103),
		gameOver: newPanel(116, 123),
		ridges:   &mountainCache{art: newArtwork(width, mountainBottom-mountainTop)},
		covers:   new([coverCount]shelterCache),
	}
	for i := range p.covers {
		p.covers[i].art = newArtwork(coverCols*brick, coverRows*brick)
	}
	return p
}

// Artwork uses the native coordinates of its transparent canvas.
type artwork struct{ *graphics.Canvas }

func newArtwork(w, h int) artwork {
	c, err := graphics.New(w, h)
	if err != nil {
		panic(err)
	}
	c.ClearTransparent()
	return artwork{c}
}

func (a artwork) box(x, y, w, h int, c color) {
	a.FillRectangle(x, y, x+w-1, y+h-1, c)
}

func (p pen) centeredSprite(x, y int, s *graphics.Sprite) {
	p.DrawSprite((x-s.Width()/2)*scale, (y-s.Height()/2)*scale, s, scale)
}

// The moon and saucer use curves drawn at screen resolution.
func (p pen) nativeSprite(x, y int, s *graphics.Sprite) {
	p.DrawSprite(x*scale-s.Width()/2, y*scale-s.Height()/2, s, 1)
}

const (
	scale           = 2
	ink       color = 0x090b24
	ice       color = 0xeaffff
	aqua      color = 0x55f6ed
	gold      color = 0xffce42
	coral     color = 0xff6570
	lilac     color = 0xaaa8e9
	flashGold color = 0xffeb9c
)

func (p surface) box(x, y, w, h int, c color) {
	if w <= 0 || h <= 0 {
		return
	}
	p.FillRectangle(x*scale, y*scale, (x+w)*scale-1, (y+h)*scale-1, c)
}

func (p pen) dot(x, y int, c color) { p.line(x, y, x, y, c) }

// At 2×, the square stroke extends right and down from each endpoint,
// covering one logical pixel through both ends of an axis-aligned line.
func (p surface) line(x0, y0, x1, y1 int, c color) {
	p.LineWithStyle(x0*scale, y0*scale, x1*scale, y1*scale, graphics.LineStyle{Width: scale}, c)
}

func (p pen) star(x, y, r int, c color) {
	p.line(x-r, y, x+r, y, c)
	p.line(x, y-r, x, y+r, c)
	if r > 3 {
		p.box(x-1, y-1, 3, 3, c)
	}
	p.dot(x, y, ice)
}

// Seven rows of five bits, with a one-column gap between glyphs.
var letters = [128][7]byte{
	'A': {14, 17, 17, 31, 17, 17, 17}, 'B': {30, 17, 17, 30, 17, 17, 30},
	'C': {15, 16, 16, 16, 16, 16, 15}, 'D': {30, 17, 17, 17, 17, 17, 30},
	'E': {31, 16, 16, 30, 16, 16, 31}, 'F': {31, 16, 16, 30, 16, 16, 16},
	'G': {15, 16, 16, 23, 17, 17, 15}, 'H': {17, 17, 17, 31, 17, 17, 17},
	'I': {31, 4, 4, 4, 4, 4, 31}, 'J': {7, 2, 2, 2, 2, 18, 12},
	'K': {17, 18, 20, 24, 20, 18, 17}, 'L': {16, 16, 16, 16, 16, 16, 31},
	'M': {17, 27, 21, 21, 17, 17, 17}, 'N': {17, 25, 25, 21, 19, 19, 17},
	'O': {14, 17, 17, 17, 17, 17, 14}, 'P': {30, 17, 17, 30, 16, 16, 16},
	'Q': {14, 17, 17, 17, 21, 18, 13}, 'R': {30, 17, 17, 30, 20, 18, 17},
	'S': {15, 16, 16, 14, 1, 1, 30}, 'T': {31, 4, 4, 4, 4, 4, 4},
	'U': {17, 17, 17, 17, 17, 17, 14}, 'V': {17, 17, 17, 17, 17, 10, 4},
	'W': {17, 17, 17, 21, 21, 27, 17}, 'X': {17, 17, 10, 4, 10, 17, 17},
	'Y': {17, 17, 10, 4, 4, 4, 4}, 'Z': {31, 1, 2, 4, 8, 16, 31},
	'0': {14, 17, 19, 21, 25, 17, 14}, '1': {4, 12, 4, 4, 4, 4, 14},
	'2': {30, 1, 1, 14, 16, 16, 31}, '3': {30, 1, 1, 14, 1, 1, 30},
	'4': {2, 6, 10, 18, 31, 2, 2}, '5': {31, 16, 16, 30, 1, 1, 30},
	'6': {14, 16, 16, 30, 17, 17, 14}, '7': {31, 1, 2, 4, 8, 8, 8},
	'8': {14, 17, 17, 14, 17, 17, 14}, '9': {14, 17, 17, 15, 1, 1, 14},
	'+': {0, 4, 4, 31, 4, 4, 0}, '-': {0, 0, 0, 31, 0, 0, 0},
	'/': {1, 1, 2, 4, 8, 16, 16}, '.': {0, 0, 0, 0, 0, 6, 6},
	'<': {2, 4, 8, 16, 8, 4, 2}, '>': {8, 4, 2, 1, 2, 4, 8},
	'!': {4, 4, 4, 4, 4, 0, 4},
}

type bitmapFont [len(letters)]*graphics.Sprite

var fonts = makeFonts()

// Expand each 5×7 mask once. All text sizes share the same colored glyphs.
func makeFonts() map[color]*bitmapFont {
	fonts := make(map[color]*bitmapFont)
	for _, c := range []color{ink, ice, aqua, gold, coral, lilac, flashGold} {
		fonts[c] = new(bitmapFont)
	}
	glyph := newArtwork(5, 7)
	for ch, mask := range letters {
		if mask == [7]byte{} {
			continue
		}
		style := graphics.FillStyle{Pattern: graphics.FillCustom}
		for row, bits := range mask {
			// The leftmost pixel of an eight-pixel fill pattern is bit 7.
			style.Rows[row] = bits << 3
		}
		for c, font := range fonts {
			glyph.ClearTransparent()
			glyph.FillRectangleWithStyle(0, 0, 4, 6, style, c)
			font[ch] = glyph.Sprite()
		}
	}
	return fonts
}

func (p surface) centered(y, size int, s string, c color) {
	p.text(p.Size().X/(2*scale), y, size, s, c)
}

// Text size is in physical pixels, allowing half steps on the logical grid.
func (p surface) text(cx, y, size int, s string, c color) {
	font := fonts[c]
	x := cx*scale - (len(s)*6-1)*size/2
	for i := range len(s) {
		// Spaces have a nil sprite and still advance the cursor.
		p.DrawSprite(x, y*scale, font[s[i]], size)
		x += 6 * size
	}
}
