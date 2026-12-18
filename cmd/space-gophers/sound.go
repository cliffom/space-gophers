package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"math"
	"time"

	"github.com/ebitengine/oto/v3"
)

type sound int

const (
	laser sound = iota
	pop
	chip
	damage
	pulse
	launch
	clearWave
	bonus
	loss
	soundCount
	silence
)

type audioQueue chan sound

func (q audioQueue) play(g *game, toggle bool) {
	if g.muted {
		if toggle {
			for len(q) > 0 {
				select {
				case <-q:
				default:
				}
			}
			select {
			case q <- silence:
			default:
			}
		}
		return
	}
	for id, played := range g.sounds {
		if played {
			select {
			case q <- sound(id):
			default:
			}
		}
	}
}

const rate = 48000

// Each note sweeps from its starting pitch to a fraction of it. A short
// attack and a decaying envelope keep retriggered shots soft.
func synth(ms int, ratio, grit, amplitude float64, notes ...float64) []byte {
	n := rate * ms / 1000
	data := make([]byte, 0, 2*n*len(notes))
	var seed uint32
	for _, freq := range notes {
		phase := 0.0
		for i := range n {
			t := float64(i) / float64(n)
			phase += 2 * math.Pi * freq * (1 + t*(ratio-1)) / rate
			seed = 1664525*seed + 1013904223
			noise := float64(int32(seed)) / 2147483648
			v := math.Sin(phase) + 0.24*math.Sin(phase*3) + grit*noise
			v *= amplitude * min(1, float64(i)/80) * (1 - t)
			data = binary.LittleEndian.AppendUint16(data, uint16(int16(v)))
		}
	}
	return data
}

func clips() [soundCount][]byte {
	return [soundCount][]byte{
		laser:     synth(85, 0.18, 0, 3000, 940),
		pop:       synth(125, 0.12, 0.65, 5500, 310),
		chip:      synth(42, 0.45, 1, 2800, 177),
		damage:    synth(430, 0.08, 1, 8000, 155),
		pulse:     synth(75, 1.5, 0.05, 5500, 220, 330, 440, 660, 880),
		launch:    synth(90, 1, 0, 6000, 330, 494, 659, 988),
		clearWave: synth(105, 1, 0, 6000, 392, 494, 587, 784, 988, 1175),
		bonus:     synth(120, 1.35, 0, 3200, 350, 440, 350, 440),
		loss:      synth(275, 0.92, 0, 6500, 392, 330, 294, 247, 196, 98),
	}
}

func (q audioQueue) run() {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate: rate, ChannelCount: 1, Format: oto.FormatSignedInt16LE, BufferSize: 20 * time.Millisecond,
	})
	if err != nil {
		log.Print(err)
		return
	}
	<-ready
	var players [soundCount]*oto.Player
	for id, data := range clips() {
		players[id] = ctx.NewPlayer(bytes.NewReader(data))
	}
	for id := range q {
		if id == silence || id == loss {
			for _, p := range players {
				p.Pause()
			}
			if id == silence {
				continue
			}
		}
		p := players[id]
		if _, err := p.Seek(0, io.SeekStart); err != nil {
			log.Print(err)
			continue
		}
		p.Play()
	}
}
