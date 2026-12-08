package sdl

import (
	"math"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/opennox/libs/client/seat"
)

func observeNativeMouse(record func(seat.MouseButton, bool, time.Time, time.Time)) func() {
	eventClass := objc.ID(objc.GetClass("NSEvent"))
	appClass := objc.ID(objc.GetClass("NSApplication"))
	processClass := objc.ID(objc.GetClass("NSProcessInfo"))
	if eventClass == 0 || appClass == 0 || processClass == 0 {
		return nil
	}
	app := objc.Send[objc.ID](appClass, objc.RegisterName("sharedApplication"))
	process := objc.Send[objc.ID](processClass, objc.RegisterName("processInfo"))
	if app == 0 || process == 0 {
		return nil
	}
	selectWindow := objc.RegisterName("window")
	selectKeyWindow := objc.RegisterName("keyWindow")
	selectType := objc.RegisterName("type")
	selectButton := objc.RegisterName("buttonNumber")
	selectTimestamp := objc.RegisterName("timestamp")
	selectUptime := objc.RegisterName("systemUptime")
	const (
		leftDown  = 1 // NSEventTypeLeftMouseDown
		leftUp    = 2
		rightDown = 3
		rightUp   = 4
		otherDown = 25
		otherUp   = 26
		mask      = uintptr(1<<leftDown | 1<<leftUp | 1<<rightDown | 1<<rightUp | 1<<otherDown | 1<<otherUp)
	)
	handler := objc.NewBlock(func(_ objc.Block, event objc.ID) objc.ID {
		if window := objc.Send[objc.ID](event, selectWindow); window == 0 || window != objc.Send[objc.ID](app, selectKeyWindow) {
			return event
		}
		typ := objc.Send[uintptr](event, selectType)
		var button seat.MouseButton
		switch typ {
		case leftDown, leftUp:
			button = seat.MouseButtonLeft
		case rightDown, rightUp:
			button = seat.MouseButtonRight
		case otherDown, otherUp:
			if objc.Send[int](event, selectButton) != 2 {
				return event
			}
			button = seat.MouseButtonMiddle
		default:
			return event
		}
		pressed := typ == leftDown || typ == rightDown || typ == otherDown
		timestamp := objc.Send[float64](event, selectTimestamp)
		dispatch := time.Now()
		// Both AppKit clocks count seconds since startup. Anchor the duration
		// to Go's monotonic clock without storing input outside this application.
		age := objc.Send[float64](process, selectUptime) - timestamp
		if timestamp > 0 && age >= 0 && age < float64(math.MaxInt64)/float64(time.Second) {
			record(button, pressed, dispatch.Add(-time.Duration(age*float64(time.Second))), dispatch)
		}
		return event
	})
	token := objc.Send[objc.ID](eventClass, objc.RegisterName("addLocalMonitorForEventsMatchingMask:handler:"), mask, handler)
	if token == 0 {
		handler.Release()
		return nil
	}
	return func() {
		objc.Send[objc.ID](eventClass, objc.RegisterName("removeMonitor:"), token)
		handler.Release()
	}
}
