package main

import "github.com/cliffom/turbo-go/graphics"

// The four swarms share an eye and rim palette, with a different shell,
// silhouette and animated appendages for each row.
var bugs = [rows][9]string{
	{
		"  +       +  ",
		"   +  +  +   ",
		"  +++***+++  ",
		" +*********+ ",
		" **##***##** ",
		" **##***##** ",
		"  *****-***  ",
		"   --###--   ",
		"   -     -   ",
	}, {
		" +         + ",
		" ++  +++  ++ ",
		"  *++***++*  ",
		"  *********  ",
		" +*#o***o#*+ ",
		" **##***##** ",
		"  *********  ",
		"   -*---*-   ",
		"  --     --  ",
	}, {
		"     +++     ",
		"   ++***++   ",
		"  +*******+  ",
		"  ***ooo***  ",
		" +**oo##o**+ ",
		" ***oo##o*** ",
		"  ***ooo***  ",
		" --*******-- ",
		"   --   --   ",
	}, {
		"   +     +   ",
		"    +   +    ",
		"  +++++*+++  ",
		" +*********+ ",
		" **ooo#ooo** ",
		" **o##*##o** ",
		"  *********  ",
		"   -**-**-   ",
		"  --     --  ",
	},
}

var shells = [5][3]color{
	{0xffc6a4, 0xff6267, 0xc12657},
	{0xfff2a4, 0xffbe35, 0xe96639},
	{0xf2c5ff, 0xcd84ff, 0x8143d4},
	{0xb9fff1, 0x38edcd, 0x1498b9},
	{ice, 0x76e9ff, 0x4274e0},
}

type bugSprite struct{ body, feet *graphics.Sprite }

var bugSprites = makeBugSprites()

func makeBugSprites() [rows]bugSprite {
	var sprites [rows]bugSprite
	for kind, art := range bugs {
		c := shells[kind]
		palette := map[rune]color{'+': c[0], '*': c[1], '-': c[2], 'o': ice, '#': ink}
		part := func(lines []string) *graphics.Sprite {
			s, err := graphics.NewSprite(lines, palette)
			if err != nil {
				panic(err) // Invalid built-in artwork.
			}
			return s
		}
		last := len(art) - 1
		sprites[kind] = bugSprite{part(art[:last]), part(art[last:])}
	}
	return sprites
}

func (p pen) bug(x, y, kind, step int) {
	colors := shells[kind]
	pose := (step + kind) % 2
	// Each cell spans two logical pixels. The feet shift half a cell either way.
	s := bugSprites[kind]
	p.DrawSprite((x-13)*scale, (y-9)*scale, s.body, 2*scale)
	p.DrawSprite((x-14+pose*2)*scale, (y+7)*scale, s.feet, 2*scale)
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

func (p pen) saucer(x, y, t int) {
	p.FillEllipse(x*scale, y*scale, 16, 15, aqua)
	p.FillEllipse(x*scale, (y+2)*scale, 14, 13, 0x3870bc)
	p.box(x-4, y-5, 4, 2, ice)
	p.box(x-12, y-1, 24, 8, 0xcb4763)
	p.box(x-16, y+1, 32, 4, gold)
	p.box(x-12, y-1, 24, 2, ice)
	for i := -2; i <= 2; i++ {
		c := coral
		if (i+2+t/5)%3 == 0 {
			c = ice
		}
		p.box(x+i*6-1, y+2, 3, 2, c)
	}
}

func (p pen) ship(x, y, t int, charged bool) {
	body := color(0xff7839)
	if charged {
		body = aqua
	}
	for _, side := range []int{-1, 1} {
		u := x + side*10
		p.box(u-2, y+6, 5, 6+t/3%4, 0x3b8aff)
		p.box(u-1, y+6, 3, 4+t/4%4, aqua)
		p.box(u-2, y-6, 5, 15, ink)
		p.box(u-1, y-5, 3, 12, body)
		p.box(u-1, y-6, 3, 3, ice)
		p.box(u+side*4-1, y+2, 3, 6, body)
		p.box(x+side*5-2, y-9, 4, 4, aqua)
	}
	p.box(x-6, y-7, 13, 13, 0x38c8dd)
	p.box(x-5, y-6, 5, 5, ice)
	p.box(x+1, y-6, 5, 5, ice)
	p.box(x-3, y-5, 2, 3, ink)
	p.box(x+2, y-5, 2, 3, ink)
	p.box(x-2, y-1, 5, 2, gold)
	p.box(x-1, y-1, 3, 1, ink)
	p.box(x-12, y+3, 25, 5, 0x5175ae)
	p.box(x-12, y+2, 25, 3, ice)
	p.box(x-6, y+4, 13, 5, body)
	p.box(x-4, y+6, 9, 2, ink)
	p.box(x-2, y+6, 5, 1, gold)
}
