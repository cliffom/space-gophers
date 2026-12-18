package main

// The simulation runs at 60 ticks per second in logical pixels.
const (
	width, height = 480, 360
	shipY         = 309
	cols, rows    = 9, 4
	spacing       = 39
	rowGap        = 31
	pulseCost     = 8
	pulseTime     = 180
)

type phase int

const (
	title phase = iota
	playing
	paused
	cleared
	gameOver
)

type controls struct {
	left, right, fire, pulse bool
	start, pause, help, mute bool
	mouse, disconnected      bool
	target                   int
}

type game struct {
	mode                               phase
	help, muted                        bool
	tick, wave, score, best, lives     int
	x, cooldown, immune, charge, power int
	pulseX, delay                      int
	fleet                              formation
	covers                             [coverCount]shelter
	shots                              []shot
	bursts                             []burst
	bonusX, bonusDX, bonusTimer        int
	seed                               uint32
	sounds                             [soundCount]bool
}

type shot struct {
	x, y, dy int
	charged  bool
}

type burst struct {
	x, y, age, points, kind int
}

func (g *game) newWave() {
	g.wave++
	g.mode = playing
	g.fleet = formation{x: (width - (cols-1)*spacing) / 2, y: 74, dx: 1,
		remaining: rows * cols, fireIn: 60}
	g.x = width / 2
	g.shots = g.shots[:0]
	g.bursts = g.bursts[:0]
	g.power, g.cooldown, g.immune = 0, 0, 0
	g.bonusTimer, g.bonusDX = 550, 0
	for i := range g.covers {
		g.covers[i] = newShelter()
	}
	g.sounds[launch] = true
}

func (g *game) update(c controls) {
	g.sounds = [soundCount]bool{}
	if c.mute {
		g.muted = !g.muted
	}
	if c.help || g.help && (c.start || c.pause) {
		g.help = !g.help
		return
	}
	if g.help {
		return
	}
	switch g.mode {
	case title, gameOver:
		if g.mode == title {
			g.tick++
		}
		if c.start {
			*g = game{lives: 3, best: g.best, muted: g.muted, seed: 1}
			g.newWave()
		}
		return
	case paused:
		if c.start || c.pause {
			g.mode = playing
		}
		return
	case cleared:
		g.tick++
		g.animateBursts()
		g.delay--
		if g.delay == 0 {
			g.newWave()
		}
		return
	}
	if c.pause || c.start || c.disconnected {
		g.mode = paused
		return
	}
	g.tick++
	g.animateBursts()
	g.controlShip(c)
	g.moveFleet()
	if g.mode == gameOver {
		return
	}
	g.moveBonus()
	g.moveShots()
}

func (g *game) controlShip(c controls) {
	g.immune = max(0, g.immune-1)
	g.power = max(0, g.power-1)
	g.cooldown = max(0, g.cooldown-1)
	if c.left != c.right {
		if c.left {
			g.x -= 3
		} else {
			g.x += 3
		}
	} else if c.mouse {
		g.x += min(3, max(-3, c.target-g.x))
	}
	g.x = min(width-18, max(18, g.x))
	if c.pulse && g.charge == pulseCost && g.power == 0 {
		g.power, g.charge, g.pulseX = pulseTime, 0, g.x
		g.sounds[pulse] = true
		kept := g.shots[:0]
		for _, s := range g.shots {
			if s.dy < 0 {
				kept = append(kept, s)
			} else {
				g.bursts = append(g.bursts, burst{x: s.x, y: s.y, kind: saucerKind})
			}
		}
		g.shots = kept
	}
	if c.fire && g.cooldown == 0 {
		g.sounds[laser] = true
		g.cooldown = 11
		if g.power > 0 {
			g.shots = append(g.shots, shot{g.x - 9, shipY - 6, -6, true}, shot{g.x + 9, shipY - 6, -6, true})
			g.cooldown = 8
		} else {
			g.shots = append(g.shots, shot{g.x, shipY - 9, -5, false})
		}
	}
}

func (g *game) moveShots() {
	kept := g.shots[:0]
	for _, s := range g.shots {
		// Sweep each pixel so even a single surviving brick can stop a shot.
		step := 1
		if s.dy < 0 {
			step = -1
		}
		hit := false
		for i := 0; i != s.dy; i += step {
			s.y += step
			if s.y < 34 || s.y > 326 || g.hit(s) {
				hit = true
				break
			}
		}
		if !hit {
			kept = append(kept, s)
		}
		if g.mode == gameOver {
			return
		}
		if g.fleet.remaining == 0 {
			g.mode, g.delay = cleared, 105
			g.shots = g.shots[:0]
			g.sounds[clearWave] = true
			return
		}
	}
	g.shots = kept
}

func (g *game) animateBursts() {
	active := g.bursts[:0]
	for _, b := range g.bursts {
		b.age++
		if b.age < 34 {
			active = append(active, b)
		}
	}
	g.bursts = active
}

func (g *game) end() {
	g.mode = gameOver
	g.shots = g.shots[:0]
	g.sounds = [soundCount]bool{loss: true}
}

func (g *game) hit(s shot) bool {
	if !s.charged && s.y >= coverY && s.y < coverY+brick*coverRows {
		for i := range g.covers {
			if g.covers[i].damage(s.x-coverLeft(i), s.y-coverY) {
				g.sounds[chip] = true
				return true
			}
		}
	}
	if s.dy > 0 {
		if g.immune == 0 && abs(s.x-g.x) <= 13 && abs(s.y-shipY) <= 8 {
			g.lives--
			g.immune = 120
			g.bursts = append(g.bursts, burst{x: g.x, y: shipY, kind: 1})
			g.sounds[damage] = true
			if g.lives == 0 {
				g.end()
			}
			return true
		}
		return false
	}
	if g.bonusDX != 0 && abs(s.y-bonusY) <= 7 && abs(s.x-g.bonusX) <= 15 {
		g.reward(g.bonusX, bonusY, 500, saucerKind)
		g.bonusDX, g.bonusTimer = 0, 630
		return true
	}
	f := &g.fleet
	col, row := (s.x-f.x+spacing/2)/spacing, (s.y-f.y+rowGap/2)/rowGap
	if col < 0 || col >= cols || row < 0 || row >= rows || f.dead[row][col] {
		return false
	}
	x, y := f.position(row, col)
	if abs(s.x-x) > 12 || abs(s.y-y) > 9 {
		return false
	}
	f.dead[row][col] = true
	f.remaining--
	g.reward(x, y, (rows-row)*25, row)
	return true
}

func (g *game) reward(x, y, points, kind int) {
	g.score += points
	g.best = max(g.best, g.score)
	if kind == saucerKind {
		g.charge = pulseCost
	} else if g.power == 0 {
		g.charge = min(pulseCost, g.charge+1)
	}
	g.bursts = append(g.bursts, burst{x: x, y: y, kind: kind, points: points})
	g.sounds[pop] = true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
