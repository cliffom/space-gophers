package main

import (
	"runtime"

	"github.com/ebitengine/purego/objc"
)

const gcSystemGestureStateDisabled = 2

// Ebitengine loads GameController but doesn't expose the native controller for
// a gamepad ID. Configure the connected pads when the active gamepad changes.
func configureSelectButtons() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))

	pads := objc.ID(objc.GetClass("GCController")).Send(objc.RegisterName("controllers"))
	for i := range int(pads.Send(objc.RegisterName("count"))) {
		disableSelectGesture(pads.Send(objc.RegisterName("objectAtIndex:"), i))
	}
}

// macOS can delay Back/Select (Options) while it waits for a long press.
func disableSelectGesture(pad objc.ID) {
	profile := pad.Send(objc.RegisterName("extendedGamepad"))
	responds := objc.RegisterName("respondsToSelector:")
	options := objc.RegisterName("buttonOptions")
	if profile.Send(responds, options) == 0 {
		return
	}
	button := profile.Send(options)
	setGesture := objc.RegisterName("setPreferredSystemGestureState:")
	if button.Send(responds, setGesture) != 0 {
		button.Send(setGesture, gcSystemGestureStateDisabled)
	}
}
