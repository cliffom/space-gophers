package main

import (
	"math"
	"strconv"

	graphics "github.com/cliffom/turbo-graphics"
)

// Inward stroke widths in physical pixels.
const (
	pulseRingWidth   = 1
	panelBorderWidth = 2
)

func (g *game) draw(p pen) {
	if g.mode == title {
		p.hudValid = false
		p.titleScreen(g)
		if p.demo {
			p.demoBanner(g.muted)
		}
	} else {
		g.drawPlayfield(p)
	}
	if g.help {
		p.help.drawManual()
	} else {
		switch g.mode {
		case paused:
			p.pause.panelFrame()
			p.pause.centered(21, 5, "PAUSED", aqua)
			p.pause.centered(56, 3, "P OR ENTER TO RESUME", ice)
			p.pause.centered(80, 2, "H  HELP     M  "+soundAction(g.muted), lilac)
		case gameOver:
			var buf [20]byte
			score := strconv.AppendInt(buf[:0], int64(g.score), 10)
			p.gameOver.panelFrame()
			p.gameOver.centered(19, 5, "GAME OVER", coral)
			p.gameOver.centered(53, 3, "SCORE  "+string(score), gold)
			p.gameOver.centered(91, 3, "ENTER TO RETRY", ice)
		case cleared:
			p.centered(151, 5, "WAVE CLEAR!", ink)
			p.centered(149, 5, "WAVE CLEAR!", gold)
			p.centered(187, 3, "NEXT WAVE  "+strconv.Itoa(g.wave+1), ice)
		}
	}
}

func (g *game) drawPlayfield(p pen) {
	p.surface = p.field
	p.sky(g.tick, g.wave, playfieldSky)
	p.battle(g)
	p.updateHUD(g)
}

func (p surface) drawQuitPrompt() {
	p.panelFrame()
	p.centered(22, 5, "ABANDON GAME?", coral)
	p.centered(66, 3, "Y  QUIT     N  CANCEL", ice)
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
		style := graphics.LineStyle{Width: pulseRingWidth}
		p.CircleWithStyle(g.pulseX*scale, p.pixelY(shipY), r, style, ice)
		p.CircleWithStyle(g.pulseX*scale, p.pixelY(shipY), r+4, style, aqua)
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
			var buf [20]byte
			points := strconv.AppendInt(buf[:0], int64(b.points), 10)
			p.text(b.x, b.y-b.age/2, 2, string(points), ice)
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
			p.DrawCanvas(coverLeft(i)*scale, p.pixelY(coverY), s.art.Canvas, scale)
		}
	}
}

func (p pen) shots(shots []shot) {
	for _, s := range shots {
		if s.dy >= 0 {
			p.DrawSprite((s.x-3)*scale, p.pixelY(s.y-10), enemyShot, scale)
			continue
		}
		beam := normalLaser
		if s.charged {
			beam = chargedLaser
		}
		p.DrawSprite((s.x-2)*scale, p.pixelY(s.y), beam, scale)
	}
}

func (p surface) hearts(lives int) {
	for i := range 3 {
		heart := emptyHeart
		if i < lives {
			heart = fullHeart
		}
		p.DrawSprite((412+20*i)*scale, 10*scale, heart, 2*scale)
	}
}

// Track the visible meter segments, not the countdown between changes.
type hudState struct {
	score, best, wave, lives int
	charge, powered          int
	muted, demo              bool
}

func (p pen) hudState(g *game) hudState {
	state := hudState{score: g.score, best: g.best, wave: g.wave, lives: g.lives, muted: g.muted, demo: p.demo}
	if g.power > 0 {
		state.powered = (g.power*pulseCost + pulseTime - 1) / pulseTime
	} else {
		state.charge = g.charge
	}
	return state
}

func (p pen) updateHUD(g *game) bool {
	state := p.hudState(g)
	if p.hudValid && p.lastHUD == state {
		return false
	}
	p.paintHUD(g, state)
	return true
}

// Standalone draws and the full-repaint benchmark always paint both bars.
func (p pen) hud(g *game) { p.paintHUD(g, p.hudState(g)) }

func (p pen) paintHUD(g *game, state hudState) {
	p.lastHUD, p.hudValid = state, true
	top := p.scores
	top.Clear(ink)
	top.line(0, hudHeight-1, width-1, hudHeight-1, 0x433774)
	top.text(29, 12, 2, "SCORE", aqua)
	top.text(142, 12, 2, "BEST", lilac)
	top.text(280, 12, 2, "WAVE", aqua)
	top.text(387, 12, 2, "LIVES", lilac)
	top.hudNumbers(g)
	top.hearts(g.lives)

	bar := p.status
	bar.Clear(ink)
	bar.line(0, 0, width-1, 0, 0x6f538a)
	bar.text(29, 13, 2, "PULSE", aqua)
	for i := range pulseCost {
		c := color(0x3a315d)
		if i < state.powered {
			c = aqua
		} else if i < state.charge {
			c = gold
		}
		bar.box(55+i*10, 12, 8, 9, c)
	}
	if state.powered > 0 {
		bar.text(175, 13, 2, "TWIN FIRE", aqua)
	} else if state.charge == pulseCost {
		bar.text(175, 13, 2, "SHIFT!", gold)
	}
	if state.demo {
		p.demoBanner(state.muted)
	} else {
		bar.text(368, 13, 2, "P  PAUSE    H  HELP    M  "+soundAction(state.muted), lilac)
	}
}

func (p pen) demoBanner(muted bool) {
	p.banner.Clear(ink)
	p.banner.text(124, 11, 2, "DEMO     M  "+soundAction(muted)+"     ESC  QUIT", lilac)
}

func (p surface) hudNumbers(g *game) {
	// Leave a gap on either side of each field for the adjacent labels.
	p.hudNumber(46, 79, 119, g.score, 6, ice)
	p.hudNumber(156, 188, 230, g.best, 6, gold)
	p.hudNumber(294, 312, 355, g.wave, 2, ice)
}

func (p surface) hudNumber(left, center, right, n, minDigits int, c color) {
	var buf [20]byte
	digits := strconv.AppendInt(buf[:0], int64(n), 10)
	text := "000000"[:max(0, minDigits-len(digits))] + string(digits)
	style := graphics.TextStyle{Face: gameFont, Align: graphics.TextCenter, VAlign: graphics.TextMiddle}
	unitWidth := graphics.TextSizeWithStyle(text, style).X
	style.Scale = 3
	w := unitWidth * style.Scale
	// Keep the original 3× position until the digits would touch a label.
	// Longer numbers share a right edge and shrink only when necessary.
	x := center * scale
	if x-w/2 < left*scale || x-w/2+w > right*scale {
		x = right * scale
		style.Align = graphics.TextRight
		style.Scale = min(style.Scale, (right-left)*scale/unitWidth)
	}
	p.TextWithStyle(x, 15*scale, text, style, c)
}

func (p surface) panelFrame() {
	size := p.Size()
	w, h := size.X/scale, size.Y/scale
	p.Clear(ink)
	p.RectangleWithStyle(4*scale, 4*scale, (w-4)*scale, (h-4)*scale, graphics.LineStyle{Width: panelBorderWidth}, 0x629bcd)
	for _, x := range []int{4, w - 4} {
		p.box(x-1, 3, 3, 3, aqua)
		p.box(x-1, h-5, 3, 3, aqua)
	}
}

func (p surface) drawManual() {
	p.panelFrame()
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
