package opennox

import (
	"image"
	"log/slog"
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestControlBindingPriority_42D375(t *testing.T) {
	const a, b, c, d, e = keybind.KeyF9, keybind.KeyF10, keybind.KeyF11, keybind.KeyF12, keybind.KeyD
	for _, tc := range []struct {
		name     string
		bindings [][]keybind.Key
		pressed  []keybind.Key
		consumed []keybind.Key
		active   []int
	}{
		{name: "longer nonmodifier chord wins", bindings: [][]keybind.Key{{a}, {a, b}}, pressed: []keybind.Key{a, b}, active: []int{1}},
		{name: "longer chord wins regardless of insertion order", bindings: [][]keybind.Key{{a, b}, {a}}, pressed: []keybind.Key{a, b}, active: []int{0}},
		{name: "earliest equal overlap wins", bindings: [][]keybind.Key{{a}, {a}}, pressed: []keybind.Key{a}, active: []int{0}},
		{name: "disjoint bindings dispatch most recent first", bindings: [][]keybind.Key{{a}, {b}, {c, d}}, pressed: []keybind.Key{a, b, c, d}, active: []int{2, 1, 0}},
		{name: "a losing outer binding still checks its remaining keys", bindings: [][]keybind.Key{{a, b}, {a, c, d}, {b, e}}, pressed: []keybind.Key{a, b, c, d, e}, active: []int{1}},
		{name: "a binding already suppressed before its turn is skipped", bindings: [][]keybind.Key{{a, c, d}, {a, b}, {b, e}}, pressed: []keybind.Key{a, b, c, d, e}, active: []int{2, 0}},
		{name: "released key excludes longer binding", bindings: [][]keybind.Key{{a}, {a, b}}, pressed: []keybind.Key{a}, active: []int{0}},
		{name: "consumed key excludes longer binding", bindings: [][]keybind.Key{{a}, {a, b}}, pressed: []keybind.Key{a, b}, consumed: []keybind.Key{b}, active: []int{0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, screen := bindingInputFixture42D220(t)
			var ctrl CtrlEventHandler
			bindings := make([]*CtrlEventBinding, len(tc.bindings))
			indices := make(map[*CtrlEventBinding]int, len(bindings))
			for i, keys := range tc.bindings {
				binding := &CtrlEventBinding{keys: keys, lastActiveFrame: 77}
				ctrl.addBinding(binding)
				bindings[i] = binding
				indices[binding] = i
			}
			for _, key := range tc.pressed {
				screen.QueueInput(&seat.KeyboardEvent{Key: key, Pressed: true})
			}
			h.Tick()
			for _, key := range tc.consumed {
				h.SetKeyFlag(key, true)
			}
			const frame = 345
			matches := ctrl.collectMatchingControlBindings_42D220(h)
			var active []int
			for it := resolveActiveControlBindings_42D375(matches, frame); it != nil; it = it.nextActive {
				if len(active) == len(bindings) {
					t.Fatal("cyclic active bindings")
				}
				active = append(active, indices[it])
			}
			if !slices.Equal(active, tc.active) {
				t.Fatalf("active bindings %v, want %v", active, tc.active)
			}
			for i, binding := range bindings {
				wantFrame := uint32(77)
				if slices.Contains(tc.active, i) {
					wantFrame = frame
				}
				if binding.lastActiveFrame != wantFrame {
					t.Errorf("binding %d last active frame %d, want %d", i, binding.lastActiveFrame, wantFrame)
				}
			}
		})
	}
}

func TestControlBindingDevices_42D220(t *testing.T) {
	const joystick = keybind.KeyMaskJoystick | 33
	for _, tc := range []struct {
		name            string
		keys            []keybind.Key
		events          []keybind.Event
		left            input.MouseStateCode
		wheel           int
		mode            byte
		joystickMask    uint32
		joystickBlocked bool
		wantMatch       bool
	}{
		{name: "joystick bit uses low five bits of its native key", keys: []keybind.Key{joystick}, joystickMask: 1 << 1, wantMatch: true},
		{name: "absent joystick supplies no pressed buttons", keys: []keybind.Key{joystick}},
		{name: "another joystick button does not match", keys: []keybind.Key{joystick}, joystickMask: 1 << 2},
		{name: "joystick blocked flag rejects pressed button", keys: []keybind.Key{joystick}, joystickMask: 1 << 1, joystickBlocked: true},
		{name: "mode two bypasses the mouse state check", keys: []keybind.Key{keybind.KeyLeftMouse, keybind.KeyMouseWheelDown}, mode: 2, wantMatch: true},
		{name: "mode two still checks joystick state", keys: []keybind.Key{keybind.KeyLeftMouse, joystick}, mode: 2},
		{name: "action uses a new press", keys: []keybind.Key{keybind.KeyLeftMouse}, events: []keybind.Event{keybind.EventAction}, left: input.NOX_MOUSE_LEFT_DOWN, wantMatch: true},
		{name: "held mouse does not repeat Action", keys: []keybind.Key{keybind.KeyLeftMouse}, events: []keybind.Event{keybind.EventAction}, left: input.NOX_MOUSE_LEFT_PRESSED},
		{name: "mouse binding with no events uses event zero", keys: []keybind.Key{keybind.KeyLeftMouse}, left: input.NOX_MOUSE_LEFT_PRESSED, wantMatch: true},
		{name: "wheel binding requires the selected direction", keys: []keybind.Key{keybind.KeyMouseWheelDown}, events: []keybind.Event{keybind.EventJump}, wheel: -1, wantMatch: true},
		{name: "unassigned keys stay inert", events: []keybind.Event{keybind.EventJump}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, screen := bindingInputFixture42D220(t)
			if tc.wheel != 0 {
				screen.QueueInput(&seat.MouseWheelEvent{Wheel: tc.wheel})
			}
			h.Tick()
			h.SetMouseState(seat.MouseButtonLeft, tc.left)
			mask := memmap.PtrUint32(0x5D4594, joystickButtonMaskOffset_68AED8)
			previousMask := *mask
			t.Cleanup(func() { *mask = previousMask })
			*mask = tc.joystickMask
			ctrl := CtrlEventHandler{mouseInputMode_68AEDC: tc.mode, joystickBindingsBlocked_68BB00: tc.joystickBlocked}
			binding := &CtrlEventBinding{keys: tc.keys, events: tc.events}
			ctrl.addBinding(binding)
			match := ctrl.collectMatchingControlBindings_42D220(h)
			if (match == binding) != tc.wantMatch {
				t.Fatalf("binding matched = %t, want %t", match == binding, tc.wantMatch)
			}
		})
	}
}

func bindingInputFixture42D220(t *testing.T) (*input.Handler, *headless.Seat) {
	t.Helper()
	screen := headless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = screen.Close() })
	h := input.New(slog.Default(), screen, false, 0)
	previousClient := noxClient
	g := gui.New(nil)
	noxClient = &Client{Client: &client.Client{GUI: g, Inp: h}}
	t.Cleanup(func() { noxClient = previousClient; g.DestroyAll() })
	return h, screen
}
