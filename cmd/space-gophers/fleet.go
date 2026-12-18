package main

type formation struct {
	x, y, dx, elapsed, steps, remaining, fireIn int
	dead                                        [rows][cols]bool
}

func (f *formation) position(row, col int) (int, int) {
	return f.x + spacing*col, f.y + rowGap*row
}

func (g *game) moveFleet() {
	f := &g.fleet
	difficulty := min(9, g.wave-1)
	f.elapsed++
	f.fireIn--
	stride := max(3, 5+f.remaining*16/(rows*cols)-difficulty)
	if f.elapsed < stride && f.fireIn > 0 {
		return
	}

	// Empty outer columns no longer turn the fleet. Only exposed bugs fire.
	var front [cols]int
	left, right, bottom := cols, -1, -1
	for col := range cols {
		front[col] = -1
		for row := rows - 1; row >= 0; row-- {
			if !f.dead[row][col] {
				front[col] = row
				left, right, bottom = min(left, col), col, max(bottom, row)
				break
			}
		}
	}
	if f.elapsed >= stride {
		f.elapsed = 0
		f.steps++
		next := f.x + f.dx*6
		if next+left*spacing < 18 || next+right*spacing > width-18 {
			f.dx = -f.dx
			f.y += 10 + difficulty/3
		} else {
			f.x = next
		}
		if f.y+bottom*rowGap >= shipY-16 {
			g.end()
			return
		}
		if f.y+bottom*rowGap+9 >= coverY {
			for col, row := range front {
				if row < 0 {
					continue
				}
				x, y := f.position(row, col)
				for i := range g.covers {
					if y+9 >= coverY && x+12 >= coverLeft(i) && x-12 < coverLeft(i)+brick*coverCols {
						g.covers[i] = shelter{}
					}
				}
			}
		}
	}
	if f.fireIn > 0 {
		return
	}
	g.seed = 1664525*g.seed + 1013904223
	col := int(g.seed>>16) % cols
	for front[col] < 0 {
		col = (col + 1) % cols
	}
	x, y := f.position(front[col], col)
	g.shots = append(g.shots, shot{x, y + 8, 2 + difficulty/4, false})
	f.fireIn = 52 - difficulty*3 + int(g.seed>>24)%21
}

const bonusY = 47
const saucerKind = rows

func (g *game) moveBonus() {
	if g.bonusDX == 0 {
		g.bonusTimer--
		if g.bonusTimer == 0 {
			g.bonusDX, g.bonusX = 2, -16
			if g.wave%2 == 0 {
				g.bonusDX, g.bonusX = -2, width+16
			}
			g.sounds[bonus] = true
		}
		return
	}
	g.bonusX += g.bonusDX
	if g.bonusX < -16 || g.bonusX > width+16 {
		g.bonusDX, g.bonusTimer = 0, 630
	}
}

const (
	coverCount = 4
	coverY     = 257
	coverRows  = 8
	coverCols  = 16
	brick      = 3
)

type shelter [coverRows]uint16

func coverLeft(i int) int { return 66 + i*116 - brick*coverCols/2 }

func newShelter() shelter {
	return shelter{0x1ff8, 0x3ffc, 0x7ffe, 0xffff, 0xffff, 0xfc3f, 0xf81f, 0xf81f}
}

func (b *shelter) damage(x, y int) bool {
	if x < 0 || x >= brick*coverCols || y < 0 || y >= brick*coverRows {
		return false
	}
	col, row := x/brick, y/brick
	if b[row]&(1<<col) == 0 {
		return false
	}
	b[row] &^= (1 << col) | (1<<col)<<1 | (1<<col)>>1
	if row > 0 {
		b[row-1] &^= 1 << col
	}
	if row+1 < coverRows {
		b[row+1] &^= 1 << col
	}
	return true
}
