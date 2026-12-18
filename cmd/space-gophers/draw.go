package main

import (
	"math"
	"strconv"
)

func (g *game) draw(p pen) {
	if g.mode == title {
		p.titleScreen(g)
	} else {
		p.sky(g.tick, g.wave)
		p.battle(g)
		p.hud(g)
	}
	if g.help {
		p.helpScreen()
	} else {
		switch g.mode {
		case paused:
			p.panel(124, 103)
			p.text(240, 145, 5, "PAUSED", aqua)
			p.text(240, 180, 3, "P OR ENTER TO RESUME", ice)
			p.text(240, 204, 2, "H  HELP     M  "+soundAction(g.muted), lilac)
		case gameOver:
			p.panel(116, 123)
			p.text(240, 135, 5, "GAME OVER", coral)
			p.text(240, 169, 3, "SCORE  "+strconv.Itoa(g.score), gold)
			p.text(240, 207, 3, "ENTER TO RETRY", ice)
		case cleared:
			p.text(240, 151, 5, "WAVE CLEAR!", ink)
			p.text(240, 149, 5, "WAVE CLEAR!", gold)
			p.text(240, 187, 3, "NEXT WAVE  "+strconv.Itoa(g.wave+1), ice)
		}
	}
}

func (p pen) battle(g *game) {
	for row := range rows {
		for col := range cols {
			if !g.fleet.dead[row][col] {
				x, y := g.fleet.position(row, col)
				p.bug(x, y, row, g.fleet.steps)
			}
		}
	}
	if g.bonusDX != 0 {
		p.saucer(g.bonusX, bonusY, g.tick)
	}
	for i, b := range g.covers {
		for j, bits := range b {
			for k := range coverCols {
				if bits&(1<<k) == 0 {
					continue
				}
				x, y := coverLeft(i)+k*brick, coverY+j*brick
				c := color(0x2795bb)
				if j < 4 {
					c = 0x46d7da
				}
				if j > 5 {
					c = 0x2266a0
				}
				p.box(x, y, brick, brick, c)
				if j == 0 || b[j-1]&(1<<k) == 0 {
					p.box(x, y, brick, 2, 0xb7fff5)
				}
				if (j+k)%3 == 0 {
					p.box(x, y+2, brick, 1, 0x2475a4)
				}
			}
		}
	}
	if g.power > pulseTime-32 {
		r := (pulseTime - g.power) * scale * 16
		p.Circle(g.pulseX*scale, shipY*scale, r, ice)
		p.Circle(g.pulseX*scale, shipY*scale, r+4, aqua)
	}
	for _, s := range g.shots {
		if s.dy < 0 {
			c := gold
			if s.charged {
				c = aqua
			}
			p.box(s.x-2, s.y+1, 5, 10, ink)
			p.box(s.x-1, s.y+2, 3, 8, c)
			p.box(s.x, s.y, 1, 7, ice)
		} else {
			p.box(s.x-3, s.y-10, 7, 12, ink)
			p.box(s.x-2, s.y-9, 5, 8, 0xc2204b)
			p.box(s.x-1, s.y-8, 3, 9, coral)
			p.box(s.x, s.y-6, 1, 6, ice)
			p.box(s.x-2, s.y-3, 5, 1, gold)
		}
	}
	if g.lives > 0 && (g.immune/5)%2 == 0 {
		p.ship(g.x, shipY, g.tick, g.power > 0)
	}
	for _, b := range g.bursts {
		if b.age < 6 {
			p.star(b.x, b.y, 5+b.age*2, gold)
		}
		if b.age < 22 {
			for i := range 12 {
				a := float64(i) * math.Pi / 6
				r := float64(b.age*(2+i%3)) / 3
				x, y := b.x+int(r*math.Cos(a)), b.y+int(r*math.Sin(a))
				p.box(x, y, 3-b.age/9, 3-b.age/9, shells[b.kind][i%3])
			}
		}
		if b.points != 0 && b.age > 3 {
			p.text(b.x, b.y-b.age/2, 2, strconv.Itoa(b.points), ice)
		}
	}
}

func (p pen) hud(g *game) {
	p.box(0, 0, width, 32, ink)
	p.box(0, 31, width, 1, 0x433774)
	p.text(29, 12, 2, "SCORE", aqua)
	p.text(79, 10, 3, digits(g.score, 6), ice)
	p.text(142, 12, 2, "BEST", lilac)
	p.text(188, 10, 3, digits(g.best, 6), gold)
	p.text(280, 12, 2, "WAVE", aqua)
	p.text(312, 10, 3, digits(g.wave, 2), ice)
	p.text(387, 12, 2, "LIVES", lilac)
	for i := range 3 {
		c := color(0x38294e)
		if i < g.lives {
			c = coral
		}
		x := 412 + 20*i
		for j, bits := range [...]byte{0x36, 0x7f, 0x7f, 0x3e, 0x1c, 8} {
			for k := range 7 {
				if bits&(1<<k) != 0 {
					p.box(x+k*2, 10+j*2, 2, 2, c)
				}
			}
		}
	}
	p.box(0, 328, width, 32, ink)
	p.box(0, 328, width, 1, 0x6f538a)
	p.text(29, 341, 2, "PULSE", aqua)
	for i := range pulseCost {
		c := color(0x3a315d)
		if g.power > 0 {
			if i*pulseTime < g.power*pulseCost {
				c = aqua
			}
		} else if i < g.charge {
			c = gold
		}
		p.box(55+i*10, 340, 8, 9, c)
	}
	if g.power > 0 {
		p.text(175, 341, 2, "TWIN FIRE", aqua)
	} else if g.charge == pulseCost {
		p.text(175, 341, 2, "SHIFT!", gold)
	}
	p.text(368, 341, 2, "P  PAUSE    H  HELP    M  "+soundAction(g.muted), lilac)
}

func digits(n, width int) string {
	s := strconv.Itoa(n)
	if len(s) < width {
		return "000000"[:width-len(s)] + s
	}
	return s
}

func (p pen) panel(y, h int) {
	p.box(74, y, 332, h, ink)
	p.Rectangle(78*scale, (y+4)*scale, 402*scale, (y+h-4)*scale, 0x629bcd)
	for _, x := range []int{78, 402} {
		p.box(x-1, y+3, 3, 3, aqua)
		p.box(x-1, y+h-5, 3, 3, aqua)
	}
}

func (p pen) helpScreen() {
	p.panel(34, 292)
	p.text(240, 54, 4, "FLIGHT MANUAL", gold)
	p.text(240, 84, 2, "STOP THE BUGS BEFORE THEY REACH YOUR SHIP", ice)
	for i, row := range [][2]string{
		{"MOVE", "A / D  OR  ARROWS"}, {"FIRE", "HOLD SPACE"}, {"PULSE", "SHIFT"},
		{"PAUSE", "P  OR  ENTER"}, {"SOUND", "M"}, {"QUIT", "ESC"},
	} {
		p.text(147, 110+i*16, 2, row[0], aqua)
		p.text(287, 110+i*16, 2, row[1], ice)
	}
	p.text(240, 218, 2, "8 HITS CHARGE YOUR PULSE", gold)
	p.text(240, 234, 2, "CLEAR ENEMY FIRE AND SHOOT THROUGH COVER", ice)
	p.text(240, 250, 2, "HIT THE SAUCER FOR 500 AND A FULL CHARGE", ice)
	p.text(240, 274, 2, "DRAG LEFT MOUSE TO FLY AND FIRE", lilac)
	p.text(240, 298, 2, "H  OR  ENTER  TO RETURN", aqua)
}
