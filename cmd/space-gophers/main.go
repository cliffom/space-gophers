// Command space-gophers runs a fixed-screen arcade shooter with Turbo Graphics.
package main

import (
	"flag"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

const updateRate = 60

func main() {
	autoplay := flag.Bool("demo", false, "play the first wave automatically and exit")
	confirmQuit := flag.Bool("confirm-quit", true, "ask before quitting a game in progress")
	flag.Parse()
	screen, err := graphics.New(width*scale, height*scale)
	if err != nil {
		log.Fatal(err)
	}
	a := animation{pen: newPen(screen), sounds: make(audioQueue, 16), autoplay: *autoplay}
	go a.sounds.run()
	defer close(a.sounds)

	a.game.draw(a.pen)
	options := graphics.WindowOptions{HandleClose: *confirmQuit && !*autoplay}
	if err := screen.AnimateFixed(updateRate, a.update, a.draw, options); err != nil {
		log.Fatal(err)
	}
}

type animation struct {
	game             game
	pen              pen
	sounds           audioQueue
	autoplay, redraw bool
	confirmingQuit   bool
}

func (a *animation) update(in graphics.Input) bool {
	g := &a.game
	// Keep the simulation and its sounds frozen until the player answers.
	// A key buffered alongside the initial request can't confirm it.
	if a.confirmingQuit {
		if in.KeyPressed(graphics.KeyN) {
			a.confirmingQuit = false
			a.redraw = true
			return true
		}
		return !in.KeyPressed(graphics.KeyY)
	}
	if in.CloseRequested() {
		if a.autoplay || g.mode == title || g.mode == gameOver {
			return false
		}
		a.confirmingQuit = true
		a.redraw = true
		return true
	}

	var c controls
	if a.autoplay {
		c = demo(g)
		c.start = g.mode == title
		c.mute = in.KeyPressed(graphics.KeyM)
	} else {
		c = readInput(in)
	}
	mode, help, muted := g.mode, g.help, g.muted
	g.update(c)
	a.sounds.play(g, c.mute)

	// Several ticks can precede one draw. Keep changes from earlier ticks
	// even if the final tick is on a static screen.
	a.redraw = a.redraw || mode != g.mode || help != g.help || muted != g.muted ||
		!g.help && g.mode != paused && g.mode != gameOver
	return !a.autoplay || g.wave <= 1 && g.mode != gameOver
}

func (a *animation) draw() {
	if !a.redraw {
		return
	}
	a.redraw = false
	if a.confirmingQuit {
		a.game.drawPlayfield(a.pen)
		a.pen.pause.drawQuitPrompt()
		return
	}
	a.game.draw(a.pen)
	if a.autoplay {
		banner := a.pen.banner
		banner.Clear(ink)
		banner.text(124, 11, 2, "DEMO     M  "+soundAction(a.game.muted)+"     ESC  QUIT", lilac)
	}
}

func readInput(in graphics.Input) controls {
	x, _, inside := in.MousePosition()
	mouse := inside && (in.MouseDown(graphics.MouseLeft) || in.MousePressed(graphics.MouseLeft))
	pad := in.Gamepad()
	axis, _ := pad.LeftStick()
	return controls{
		left: in.KeyDown(graphics.KeyLeft) || in.KeyDown(graphics.KeyA) ||
			pad.Down(graphics.ButtonDPadLeft) || axis < -0.35,
		right: in.KeyDown(graphics.KeyRight) || in.KeyDown(graphics.KeyD) ||
			pad.Down(graphics.ButtonDPadRight) || axis > 0.35,
		fire: in.KeyDown(graphics.KeySpace) || in.KeyPressed(graphics.KeySpace) ||
			pad.Down(graphics.ButtonSouth) || pad.Pressed(graphics.ButtonSouth) || mouse,
		pulse: in.KeyPressed(graphics.KeyShiftLeft) || in.KeyPressed(graphics.KeyShiftRight) ||
			pad.Pressed(graphics.ButtonEast) || inside && in.MousePressed(graphics.MouseRight),
		start:   in.KeyPressed(graphics.KeyEnter) || pad.Pressed(graphics.ButtonStart),
		pause:   in.KeyPressed(graphics.KeyP),
		help:    in.KeyPressed(graphics.KeyH) || pad.Pressed(graphics.ButtonBack),
		mute:    in.KeyPressed(graphics.KeyM) || pad.Pressed(graphics.ButtonWest),
		suspend: in.Interrupted() || pad.Disconnected(),
		mouse:   mouse, target: x / scale,
	}
}
