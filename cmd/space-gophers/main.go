// Command space-gophers runs a fixed-screen arcade shooter with Turbo Graphics.
package main

import (
	"flag"
	"log"
	"time"

	"github.com/cliffom/turbo-go/graphics"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const tickTime = time.Second / 60

func main() {
	autoplay := flag.Bool("demo", false, "play the first wave automatically and exit")
	flag.Parse()
	screen, err := graphics.New(width*scale, height*scale)
	if err != nil {
		log.Fatal(err)
	}
	var g game
	var pad controller
	sounds := make(audioQueue, 16)
	go sounds.run()
	defer close(sounds)
	clock := simulationClock{autoplay: *autoplay}
	p := newPen(screen)
	g.draw(p)
	err = screen.Animate(func(in graphics.Input) bool {
		now := time.Now()
		gap := now.Sub(clock.last) > 250*time.Millisecond
		c := readInput(in)
		if !clock.autoplay {
			pad.read(&c, gap)
		}
		before, help, muted := g.mode, g.help, g.muted
		played := clock.advance(now, c, &g, sounds)
		if clock.autoplay && (g.wave > 1 || g.mode == gameOver) {
			return false
		}
		if played && (before != g.mode || help != g.help || muted != g.muted ||
			!g.help && g.mode != paused && g.mode != gameOver) {
			g.draw(p)
			if clock.autoplay {
				p.box(242, 330, 238, 30, ink)
				p.text(366, 341, 2, "DEMO     M  "+soundAction(g.muted)+"     ESC  QUIT", lilac)
			}
		}
		return true
	})
	if err != nil {
		log.Fatal(err)
	}
}

// Keep short taps between simulation ticks on high refresh rate displays.
// A long gap (e.g. loss of focus) never produces a burst of catch-up ticks.
type simulationClock struct {
	last     time.Time
	elapsed  time.Duration
	pending  controls
	autoplay bool
}

func (clock *simulationClock) advance(now time.Time, c controls, g *game, sounds audioQueue) bool {
	dt := now.Sub(clock.last)
	clock.last = now
	if dt > 250*time.Millisecond {
		dt = tickTime
		clock.pending = controls{}
		if !clock.autoplay && g.mode == playing && !g.help {
			c = controls{pause: true}
		}
	}
	clock.elapsed += dt
	p := clock.pending
	p.start = p.start || c.start
	p.disconnected = p.disconnected || c.disconnected
	p.help = p.help || c.help
	p.mute = p.mute || c.mute
	p.pause = p.pause || c.pause
	p.pulse = p.pulse || c.pulse
	p.fire = p.fire || c.fire
	p.left, p.right, p.mouse, p.target = c.left, c.right, c.mouse, c.target
	if clock.elapsed < tickTime {
		clock.pending = p
		return false
	}
	clock.pending = controls{}
	for clock.elapsed >= tickTime {
		clock.elapsed -= tickTime
		if clock.autoplay {
			mute := p.mute
			p = demo(g)
			p.start = g.mode == title
			p.mute = mute
		}
		g.update(p)
		sounds.play(g, p.mute)
		p = controls{left: c.left, right: c.right, fire: c.fire, mouse: c.mouse, target: c.target}
	}
	return true
}

func readInput(in graphics.Input) controls {
	x, _, inside := in.MousePosition()
	mouse := inside && (in.MouseDown(graphics.MouseLeft) || in.MousePressed(graphics.MouseLeft))
	return controls{
		left:  in.KeyDown(graphics.KeyLeft) || in.KeyDown(graphics.KeyA),
		right: in.KeyDown(graphics.KeyRight) || in.KeyDown(graphics.KeyD),
		fire:  in.KeyDown(graphics.KeySpace) || in.KeyPressed(graphics.KeySpace) || mouse,
		pulse: in.KeyPressed(graphics.KeyShiftLeft) || in.KeyPressed(graphics.KeyShiftRight) || inside && in.MousePressed(graphics.MouseRight),
		start: in.KeyPressed(graphics.KeyEnter),
		pause: in.KeyPressed(graphics.KeyP),
		help:  in.KeyPressed(graphics.KeyH),
		mute:  in.KeyPressed(graphics.KeyM),
		mouse: mouse, target: x / scale,
	}
}

// Gamepad input is the only part of the game that needs Ebitengine directly.
type controller struct {
	ids       []ebiten.GamepadID
	active    ebiten.GamepadID
	connected bool
}

func (p *controller) read(c *controls, gap bool) {
	p.ids = ebiten.AppendGamepadIDs(p.ids[:0])
	for _, id := range p.ids {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		if !p.connected || p.active != id {
			configureSelectButtons()
			p.active, p.connected = id, true
		}
		axis := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		c.left = c.left || axis < -0.35 || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftLeft)
		c.right = c.right || axis > 0.35 || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftRight)
		c.fire = c.fire || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonRightBottom)
		if !gap {
			pressed := func(b ebiten.StandardGamepadButton) bool { return inpututil.IsStandardGamepadButtonJustPressed(id, b) }
			c.pulse = c.pulse || pressed(ebiten.StandardGamepadButtonRightRight)
			c.start = c.start || pressed(ebiten.StandardGamepadButtonCenterRight)
			c.help = c.help || pressed(ebiten.StandardGamepadButtonCenterLeft)
			c.mute = c.mute || pressed(ebiten.StandardGamepadButtonRightLeft)
		}
		return
	}
	if p.connected {
		c.disconnected = true
	}
	p.connected = false
}
