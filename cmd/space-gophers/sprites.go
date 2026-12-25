package main

import (
	"image"

	graphics "github.com/cliffom/turbo-graphics"
)

// Colors for the moving appendages and burst particles, including the saucer.
var shells = [5][3]color{
	{0xffc6a4, 0xff6267, 0xc12657},
	{0xfff2a4, 0xffbe35, 0xe96639},
	{0xf2c5ff, 0xcd84ff, 0x8143d4},
	{0xb9fff1, 0x38edcd, 0x1498b9},
	{ice, 0x76e9ff, 0x4274e0},
}

const bugWidth, bugHeight = 13, 9

var bugSheet = makeBugSheet()

func makeBugSheet() *graphics.Sprite {
	return loadArtwork("bugs.png", bugWidth, rows*bugHeight).Sprite()
}

func (p pen) bug(x, y, kind, step int) {
	colors := shells[kind]
	pose := (step + kind) % 2
	// Each cell spans two logical pixels. The feet shift half a cell either way.
	top := kind * bugHeight
	last := top + bugHeight - 1
	body := image.Rect(0, top, bugWidth, last)
	feet := image.Rect(0, last, bugWidth, last+1)
	p.DrawSpriteRegion((x-13)*scale, p.pixelY(y-9), bugSheet, body, 2*scale, graphics.FlipNone)
	p.DrawSpriteRegion((x-14+pose*2)*scale, p.pixelY(y+7), bugSheet, feet, 2*scale, graphics.FlipNone)
	for _, s := range []int{-1, 1} {
		u := x + 12*s - 1
		switch kind {
		case 0:
			p.box(u, y-3+4*pose, 2, 6, colors[1])
			p.box(u+s*2, y-5+4*pose, 2, 4, colors[0])
		case 1:
			p.box(u, y+pose*4-1, 2, 5, colors[2])
			p.box(u+s*2, y+pose*4-3, 2, 4, colors[1])
		case 2:
			p.box(u, y-6+pose*6, 2, 6, colors[1])
			p.box(u-1, y-8+pose*6, 4, 2, colors[0])
		case 3:
			p.box(u, y-6+pose*3, 2, 7, colors[0])
			p.box(u+s*2, y-9+pose*4, 2, 7, colors[1])
		}
	}
}

var saucers = makeSaucers()

func makeSaucers() [3]*graphics.Canvas {
	var poses [3]*graphics.Canvas
	// The three light patterns use physical pixels at 1×.
	loadFrames("saucer.png", poses[:], 64, 36)
	return poses
}

func (p pen) saucer(x, y, t int) {
	frame := saucers[t/5%len(saucers)]
	size := frame.Size()
	p.DrawCanvas(x*scale-size.X/2, p.pixelY(y)-size.Y/2, frame, 1)
}

var normalShip, chargedShip = makeShips()

func makeShips() (normal, charged *graphics.Sprite) {
	var frames [2]*graphics.Canvas
	loadFrames("ships.png", frames[:], 31, 18)
	return frames[0].Sprite(), frames[1].Sprite()
}

func (p pen) ship(x, y, t int, charged bool) {
	body := normalShip
	if charged {
		body = chargedShip
	}
	// The two exhaust colors flicker at different rates behind the hull.
	for _, side := range []int{-1, 1} {
		u := x + side*10
		p.box(u-2, y+6, 5, 6+t/3%4, 0x3b8aff)
		p.box(u-1, y+6, 3, 4+t/4%4, aqua)
	}
	p.DrawSprite((x-15)*scale, p.pixelY(y-9), body, scale)
}

var fullHeart, emptyHeart = makeHearts()

func makeHearts() (full, empty *graphics.Sprite) {
	return heartSprite(coral), heartSprite(0x38294e)
}

func heartSprite(fill color) *graphics.Sprite {
	return graphics.MustNewSprite([]string{
		" HH HH ",
		"HHHHHHH",
		"HHHHHHH",
		" HHHHH ",
		"  HHH  ",
		"   H   ",
	}, map[rune]color{'H': fill})
}

var normalLaser, chargedLaser, enemyShot = makeShots()

func makeShots() (normal, charged, enemy *graphics.Sprite) {
	return laserSprite(gold), laserSprite(aqua), graphics.MustNewSprite([]string{
		"#######",
		"#RRRRR#",
		"#RCCCR#",
		"#RCCCR#",
		"#RCWCR#",
		"#RCWCR#",
		"#RCWCR#",
		"#YYYYY#",
		"#RCWCR#",
		"##CWC##",
		"##CCC##",
		"#######",
	}, map[rune]color{'#': ink, 'R': 0xc2204b, 'C': coral, 'W': ice, 'Y': gold})
}

func laserSprite(beam color) *graphics.Sprite {
	return graphics.MustNewSprite([]string{
		"  W  ",
		"##W##",
		"#LWL#",
		"#LWL#",
		"#LWL#",
		"#LWL#",
		"#LWL#",
		"#LLL#",
		"#LLL#",
		"#LLL#",
		"#####",
	}, map[rune]color{'#': ink, 'L': beam, 'W': ice})
}

// Each depth has a plain and a striped brick. Damage can expose the top
// of either one, even deep inside a shelter.
type brickPair struct{ plain, striped *graphics.Sprite }
type brickSet struct{ normal, exposed brickPair }

func makeBricks(base color) brickSet {
	pair := func(top color) brickPair {
		palette := map[rune]color{'T': top, 'B': base, '-': 0x2475a4}
		return brickPair{
			plain:   graphics.MustNewSprite([]string{"TTT", "TTT", "BBB"}, palette),
			striped: graphics.MustNewSprite([]string{"TTT", "TTT", "---"}, palette),
		}
	}
	return brickSet{normal: pair(base), exposed: pair(0xb7fff5)}
}

var brickRows = makeBrickRows()

func makeBrickRows() [coverRows]brickSet {
	upper := makeBricks(0x46d7da)
	middle := makeBricks(0x2795bb)
	lower := makeBricks(0x2266a0)
	return [coverRows]brickSet{upper, upper, upper, upper, middle, middle, lower, lower}
}
