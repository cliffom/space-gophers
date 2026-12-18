package main

import "testing"

// Each charge state runs through all 48 ticks of the exhaust animation.
func BenchmarkShip(b *testing.B) {
	p := testScreen(b)
	tick := 0
	b.ReportAllocs()
	for b.Loop() {
		p.ship(width/2, shipY, tick, tick%(2*exhaustTicks) >= exhaustTicks)
		tick++
	}
}

func BenchmarkHearts(b *testing.B) {
	p := testScreen(b)
	b.ReportAllocs()
	for b.Loop() {
		p.hearts(2) // Two full hearts and one empty.
	}
}

func BenchmarkShots(b *testing.B) {
	p := testScreen(b)
	shots := []shot{
		{180, 190, -5, false},
		{220, 210, -6, true},
		{300, 145, 2, false},
	}
	b.ReportAllocs()
	for b.Loop() {
		p.shots(shots)
	}
}
