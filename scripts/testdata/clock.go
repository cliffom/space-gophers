// Compiled only in a temporary copy of Turbo Graphics by test-clock.sh.
// Replace hardware polling and wall time, leaving window.advance intact.
package graphics

import "time"

type ClockSample struct {
	Keys                 []Key
	Connected, Unfocused bool
	Buttons              []GamepadButton
}

type ClockDriver struct {
	w   window
	now time.Time
}

func NewClockDriver(c *Canvas, hz int, update func(Input) bool, draw func()) *ClockDriver {
	d := &ClockDriver{}
	d.w = window{canvas: *c, next: update, fixed: &fixedAnimation{
		hz: int64(hz), draw: draw, now: func() time.Time { return d.now },
	}}
	return d
}

// Reset to just after a neutral first frame without allocating a new window.
func (d *ClockDriver) Reset(start time.Time) {
	f := d.w.fixed
	*f = fixedAnimation{hz: f.hz, draw: f.draw, now: f.now, last: start}
	d.w.input = inputState{sampled: true}
}

func (d *ClockDriver) Frame(now time.Time, s ClockSample) {
	d.now = now
	var raw sample
	raw.pad.connected = s.Connected
	for _, k := range s.Keys {
		raw.down |= keyBit(k)
	}
	for _, b := range s.Buttons {
		raw.pad.down |= buttonBit(b)
	}
	if err := d.w.advance(!s.Unfocused, raw); err != nil {
		panic(err)
	}
}
