package main

import (
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"
)

func TestSelectGesture(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))

	pad := objc.ID(objc.GetClass("GCController")).Send(objc.RegisterName("controllerWithExtendedGamepad"))
	profile := pad.Send(objc.RegisterName("extendedGamepad"))
	options := profile.Send(objc.RegisterName("buttonOptions"))
	menu := profile.Send(objc.RegisterName("buttonMenu"))
	state := objc.RegisterName("preferredSystemGestureState")
	if options == 0 || options.Send(objc.RegisterName("respondsToSelector:"), state) == 0 {
		t.Skip("controller snapshot has no configurable Options button")
	}
	options.Send(objc.RegisterName("setPreferredSystemGestureState:"), 0)
	menuState := menu.Send(state)
	disableSelectGesture(pad)
	if options.Send(state) != gcSystemGestureStateDisabled {
		t.Fatal("Options still waits for system gestures")
	}
	if menu.Send(state) != menuState {
		t.Fatal("Menu gesture handling changed")
	}
}
