package main

// Follow the nearest exposed bug and activate the pulse as soon as it's ready.
func demo(g *game) controls {
	target, dist := g.x, width
	for col := range cols {
		for row := rows - 1; row >= 0; row-- {
			if g.fleet.dead[row][col] {
				continue
			}
			x, _ := g.fleet.position(row, col)
			if d := abs(x - g.x); d < dist {
				dist, target = d, x
			}
			break
		}
	}
	return controls{fire: true, pulse: g.charge == pulseCost, mouse: true, target: target}
}
