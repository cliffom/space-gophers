package main

import "github.com/cliffom/turbo-go/graphics"

// All artwork is built into the game, so invalid rows are a programming error.
func mustSprite(art []string, palette map[rune]color) *graphics.Sprite {
	s, err := graphics.NewSprite(art, palette)
	if err != nil {
		panic(err)
	}
	return s
}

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
		last := len(art) - 1
		sprites[kind] = bugSprite{
			body: mustSprite(art[:last], palette),
			feet: mustSprite(art[last:], palette),
		}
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

var saucers = makeSaucers()

func makeSaucers() [3]*graphics.Sprite {
	var poses [3]*graphics.Sprite
	// The dome is drawn with physical radii. Keep its center fixed while
	// the five running lights cycle through their three patterns.
	const x, y = 16, 9
	art := newArtwork(2*x*scale, 2*y*scale)
	p := pen{Canvas: art.Canvas}
	for phase := range poses {
		art.ClearTransparent()
		p.FillEllipse(x*scale, y*scale, 16, 15, aqua)
		p.FillEllipse(x*scale, (y+2)*scale, 14, 13, 0x3870bc)
		p.box(x-4, y-5, 4, 2, ice)
		p.box(x-12, y-1, 24, 8, 0xcb4763)
		p.box(x-16, y+1, 32, 4, gold)
		p.box(x-12, y-1, 24, 2, ice)
		for i := -2; i <= 2; i++ {
			c := coral
			if (i+2+phase)%len(poses) == 0 {
				c = ice
			}
			p.box(x+i*6-1, y+2, 3, 2, c)
		}
		poses[phase] = art.Sprite()
	}
	return poses
}

func (p pen) saucer(x, y, t int) {
	p.nativeSprite(x, y, saucers[t/5%len(saucers)])
}

var normalShip, chargedShip = makeShips()

func makeShips() (normal, charged *graphics.Sprite) {
	return shipSprite(0xff7839), shipSprite(aqua)
}

func shipSprite(trim color) *graphics.Sprite {
	return mustSprite([]string{
		"        AAAA      AAAA         ",
		"        AAAA      AAAA         ",
		"        ABBBBBBBBBBBBB         ",
		"   #WWW#ABWWWWWBWWWWWB #WWW#   ",
		"   #WWW# BWW##WBW##WWB #WWW#   ",
		"   #WWW# BWW##WBW##WWB #WWW#   ",
		"   #OOO# BWW##WBW##WWB #OOO#   ",
		"   #OOO# BWWWWWBWWWWWB #OOO#   ",
		"   #OOO# BBBBY###YBBBB #OOO#   ",
		"   #OOO# BBBBYYYYYBBBB #OOO#   ",
		"   #OOO# BBBBBBBBBBBBB #OOO#   ",
		"OOOWWWWWWWWWWWWWWWWWWWWWWWWWOOO",
		"OOOWWWWWWWWWWWWWWWWWWWWWWWWWOOO",
		"OOOWWWWWWOOOOOOOOOOOOOWWWWWWOOO",
		"OOOSSSSSSOOOOOOOOOOOOOSSSSSSOOO",
		"OOOSSSSSSOO##YYYYY##OOSSSSSSOOO",
		"OOOSSSSSSOO#########OOSSSSSSOOO",
		"   ##### OOOOOOOOOOOOO #####   ",
	}, map[rune]color{
		'#': ink, 'W': ice, 'A': aqua, 'O': trim,
		'B': 0x38c8dd, 'Y': gold, 'S': 0x5175ae,
	})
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
	p.DrawSprite((x-15)*scale, (y-9)*scale, body, scale)
}

var fullHeart, emptyHeart = makeHearts()

func makeHearts() (full, empty *graphics.Sprite) {
	return heartSprite(coral), heartSprite(0x38294e)
}

func heartSprite(fill color) *graphics.Sprite {
	return mustSprite([]string{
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
	return laserSprite(gold), laserSprite(aqua), mustSprite([]string{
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
	return mustSprite([]string{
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
			plain:   mustSprite([]string{"TTT", "TTT", "BBB"}, palette),
			striped: mustSprite([]string{"TTT", "TTT", "---"}, palette),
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
