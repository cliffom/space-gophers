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
		p.help.drawManual()
	} else {
		switch g.mode {
		case paused:
			p.pause.frame()
			p.pause.centered(21, 5, "PAUSED", aqua)
			p.pause.centered(56, 3, "P OR ENTER TO RESUME", ice)
			p.pause.centered(80, 2, "H  HELP     M  "+soundAction(g.muted), lilac)
		case gameOver:
			var buf [20]byte
			score := strconv.AppendInt(buf[:0], int64(g.score), 10)
			p.gameOver.frame()
			p.gameOver.centered(19, 5, "GAME OVER", coral)
			p.gameOver.centered(53, 3, "SCORE  "+string(score), gold)
			p.gameOver.centered(91, 3, "ENTER TO RETRY", ice)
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
	p.shelters(g.covers[:])
	if g.power > pulseTime-32 {
		r := (pulseTime - g.power) * scale * 16
		p.Circle(g.pulseX*scale, shipY*scale, r, ice)
		p.Circle(g.pulseX*scale, shipY*scale, r+4, aqua)
	}
	p.shots(g.shots)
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
			p.number(b.x, b.y-b.age/2, 2, b.points, 0, ice)
		}
	}
}

type shelterCache struct {
	art  artwork
	bits shelter
}

// Redraw the whole shelter when damage changes which bricks are exposed.
func (s *shelterCache) update(b shelter) bool {
	if s.bits == b {
		return false
	}
	s.bits = b
	s.art.ClearTransparent()
	for row, bits := range b {
		bricks := brickRows[row]
		for col := range coverCols {
			if bits&(1<<col) == 0 {
				continue
			}
			pair := bricks.normal
			if row == 0 || b[row-1]&(1<<col) == 0 {
				pair = bricks.exposed
			}
			tile := pair.plain
			if (row+col)%3 == 0 {
				tile = pair.striped
			}
			s.art.DrawSprite(col*brick, row*brick, tile, 1)
		}
	}
	return true
}

func (p pen) shelters(covers []shelter) {
	for i, b := range covers {
		s := &p.covers[i]
		s.update(b)
		if b != (shelter{}) {
			p.DrawCanvas(coverLeft(i)*scale, coverY*scale, s.art.Canvas, scale)
		}
	}
}

func (p pen) shots(shots []shot) {
	for _, s := range shots {
		if s.dy >= 0 {
			p.DrawSprite((s.x-3)*scale, (s.y-10)*scale, enemyShot, scale)
			continue
		}
		beam := normalLaser
		if s.charged {
			beam = chargedLaser
		}
		p.DrawSprite((s.x-2)*scale, s.y*scale, beam, scale)
	}
}

func (p pen) hearts(lives int) {
	for i := range 3 {
		heart := emptyHeart
		if i < lives {
			heart = fullHeart
		}
		p.DrawSprite((412+20*i)*scale, 10*scale, heart, 2*scale)
	}
}

func (p pen) hud(g *game) {
	p.box(0, 0, width, hudHeight, ink)
	p.line(0, hudHeight-1, width-1, hudHeight-1, 0x433774)
	p.text(29, 12, 2, "SCORE", aqua)
	p.number(79, 10, 3, g.score, 6, ice)
	p.text(142, 12, 2, "BEST", lilac)
	p.number(188, 10, 3, g.best, 6, gold)
	p.text(280, 12, 2, "WAVE", aqua)
	p.number(312, 10, 3, g.wave, 2, ice)
	p.text(387, 12, 2, "LIVES", lilac)
	p.hearts(g.lives)

	bar := p.status
	bar.Clear(ink)
	bar.line(0, 0, width-1, 0, 0x6f538a)
	bar.text(29, 13, 2, "PULSE", aqua)
	for i := range pulseCost {
		c := color(0x3a315d)
		if g.power > 0 {
			if i*pulseTime < g.power*pulseCost {
				c = aqua
			}
		} else if i < g.charge {
			c = gold
		}
		bar.box(55+i*10, 12, 8, 9, c)
	}
	if g.power > 0 {
		bar.text(175, 13, 2, "TWIN FIRE", aqua)
	} else if g.charge == pulseCost {
		bar.text(175, 13, 2, "SHIFT!", gold)
	}
	bar.text(368, 13, 2, "P  PAUSE    H  HELP    M  "+soundAction(g.muted), lilac)
}

// The HUD pads to two or six digits. Floating scores use zero for no padding.
func (p pen) number(x, y, size, n, width int, c color) {
	var buf [20]byte // Enough for any signed 64-bit integer.
	digits := strconv.AppendInt(buf[:0], int64(n), 10)
	padding := "000000"[:max(0, width-len(digits))]
	p.text(x, y, size, padding+string(digits), c)
}

func (p panel) frame() {
	h := p.Size().Y / scale
	p.Clear(ink)
	p.Rectangle(4*scale, 4*scale, (panelWidth-4)*scale, (h-4)*scale, 0x629bcd)
	for _, x := range []int{4, panelWidth - 4} {
		p.box(x-1, 3, 3, 3, aqua)
		p.box(x-1, h-5, 3, 3, aqua)
	}
}

func (p panel) centered(y, size int, s string, c color) {
	p.text(panelWidth/2, y, size, s, c)
}

func (p panel) drawManual() {
	p.frame()
	p.centered(20, 4, "FLIGHT MANUAL", gold)
	p.centered(50, 2, "STOP THE BUGS BEFORE THEY REACH YOUR SHIP", ice)
	for i, row := range [][2]string{
		{"MOVE", "A / D  OR  ARROWS"}, {"FIRE", "HOLD SPACE"}, {"PULSE", "SHIFT"},
		{"PAUSE", "P  OR  ENTER"}, {"SOUND", "M"}, {"QUIT", "ESC"},
	} {
		p.text(73, 76+i*16, 2, row[0], aqua)
		p.text(213, 76+i*16, 2, row[1], ice)
	}
	p.centered(184, 2, "8 HITS CHARGE YOUR PULSE", gold)
	p.centered(200, 2, "CLEAR ENEMY FIRE AND SHOOT THROUGH COVER", ice)
	p.centered(216, 2, "HIT THE SAUCER FOR 500 AND A FULL CHARGE", ice)
	p.centered(240, 2, "DRAG LEFT MOUSE TO FLY AND FIRE", lilac)
	p.centered(264, 2, "H  OR  ENTER  TO RETURN", aqua)
}
