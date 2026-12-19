package input

import (
	"encoding/json"
	"log/slog"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/opennox/libs/client/keybind"
)

func TestKeyboardRepeatSelectsLowestDueScanCode(t *testing.T) {
	for i := 0; i < 32; i++ {
		h := newKeyboardHandler(slog.Default(), &Handler{}, false)
		h.keyStateByCode_6950B0[keybind.KeyA] = noxKeyState{state: keyPressed, repeatTick: 30}
		h.keyStateByCode_6950B0[keybind.KeyLeft] = noxKeyState{state: keyPressed, repeatTick: 10}
		h.keyStateByCode_6950B0[keybind.KeyUp] = noxKeyState{state: keyPressed, repeatTick: 20}
		if !h.pollKeyEvents_430710(40) || !reflect.DeepEqual(h.KeyboardKeys(), []keybind.Key{keybind.KeyUp}) {
			t.Fatalf("repeat event = %v, want Up", h.KeyboardKeys())
		}
		if got := h.keyStateByCode_6950B0[keybind.KeyLeft].repeatTick; got != 40 {
			t.Fatalf("other held key timestamp = %d, want 40", got)
		}
		if got := h.keyStateByCode_6950B0[keybind.KeyUp].repeatTick; got != 28 {
			t.Fatalf("repeating key timestamp = %d, want 28", got)
		}
	}
}

func TestKeyboardRepeatUsesNativeTickWidth(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("requires an input tick above the PE32 range")
	}
	var rollover uint64 = 1 << 32
	h := newKeyboardHandler(slog.Default(), &Handler{}, false)
	h.keyStateByCode_6950B0[keybind.KeyA] = noxKeyState{state: keyPressed}
	if h.pollKeyEvents_430710(uint(rollover + 10)) {
		t.Fatal("repeat fired at exactly ten PE32 ticks")
	}
	if !h.pollKeyEvents_430710(uint(rollover+11)) || !reflect.DeepEqual(h.KeyboardKeys(), []keybind.Key{keybind.KeyA}) {
		t.Fatalf("repeat after eleven PE32 ticks = %v, want A", h.KeyboardKeys())
	}
	if got := uint64(h.keyStateByCode_6950B0[keybind.KeyA].repeatTick); got != rollover-1 {
		t.Fatalf("backdated PE32 timestamp = %#x, want %#x", got, rollover-1)
	}
}

func TestKeyboardRepeatKeepsPhysicalEventsAtCapacity(t *testing.T) {
	for _, size := range []int{keyboardEventBuf - 1, keyboardEventBuf} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			h := newKeyboardHandler(slog.Default(), &Handler{}, false)
			h.keyStateByCode_6950B0[keybind.KeyUp] = noxKeyState{state: keyPressed}
			for i := 0; i < size; i++ {
				h.pushKeyEvent(noxKeyEvent{Code: keybind.KeyA, Pressed: i%2 == 0})
			}
			if !h.pollKeyEvents_430710(11) {
				t.Fatal("physical input did not register as activity")
			}
			keys := h.KeyboardKeys()
			if len(keys) != keyboardEventBuf {
				t.Fatalf("polled %d events, want %d", len(keys), keyboardEventBuf)
			}
			for i, key := range keys[:size] {
				if key != keybind.KeyA {
					t.Fatalf("physical key %d = %v, want A", i, key)
				}
			}
			if size < keyboardEventBuf && keys[size] != keybind.KeyUp {
				t.Fatalf("last key = %v, want the repeat in the last free slot", keys[size])
			}
			if !h.pollKeyEvents_430710(12) || !reflect.DeepEqual(h.KeyboardKeys(), []keybind.Key{keybind.KeyUp}) {
				t.Fatalf("next poll = %v, want only the held key", h.KeyboardKeys())
			}
		})
	}
}

func TestKeyboardRepeatOriginal(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_KEYBOARD_REPEAT")
	if path == "" {
		t.Skip("set NOX_ORIGINAL_KEYBOARD_REPEAT to compare against GAME.EXE")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name     string
		Tick     uint32
		Focus    bool
		Physical int
		Seed     [][4]uint32
		Repeated bool
		Event    [3]byte
		Ticks    []uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE keyboard repeat fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			h := newKeyboardHandler(slog.Default(), &Handler{}, tc.Focus)
			var table [keyboardScanCount]noxKeyState
			for i := range table {
				table[i].state = keyReleased
			}
			for _, row := range tc.Seed {
				table[row[0]] = noxKeyState{state: byte(row[1]), suppressed: row[2] != 0, repeatTick: row[3]}
				h.keyStateByCode_6950B0[keybind.Key(row[0])] = table[row[0]]
			}
			for i := range tc.Physical {
				h.polledKeyEvents_6948B0[i] = noxKeyEventInt{code: keybind.Key(i%254 + 1), state: keyReleased, eventSequence: uint32(2000 + i)}
			}
			h.polledKeyEvents_6948B0[tc.Physical] = noxKeyEventInt{state: 0x58, suppressed: true, reserved: 0x58, eventSequence: 0x58585858}
			h.polledKeyEvents_6948B0[tc.Physical+1].code = 0x58

			if got := h.appendHeldKeyRepeat_4307D0(tc.Tick, tc.Physical); got != tc.Repeated {
				t.Fatalf("repeat = %v, GAME.EXE %v", got, tc.Repeated)
			}
			for i := range tc.Physical {
				want := noxKeyEventInt{code: keybind.Key(i%254 + 1), state: keyReleased, eventSequence: uint32(2000 + i)}
				if got := h.polledKeyEvents_6948B0[i]; got != want {
					t.Fatalf("physical event %d changed to %+v", i, got)
				}
			}
			event := h.polledKeyEvents_6948B0[tc.Physical]
			if event.code != keybind.Key(tc.Event[0]) || event.state != tc.Event[1] ||
				event.suppressed != (tc.Event[2] != 0) || event.reserved != 0x58 || event.eventSequence != 0x58585858 {
				t.Fatalf("event = %+v, GAME.EXE event bytes %v with untouched reserved and sequence", event, tc.Event)
			}
			if tc.Repeated && h.polledKeyEvents_6948B0[tc.Physical+1].code != 0 {
				t.Fatal("repeat did not end the event list")
			}
			for i, tick := range tc.Ticks {
				table[i].repeatTick = tick
			}
			for i, want := range table {
				if got := h.keyStateByCode_6950B0[keybind.Key(i)]; got != want {
					t.Fatalf("scan code %#x = %+v, GAME.EXE %+v", i, got, want)
				}
			}
		})
	}
}
