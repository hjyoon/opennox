package gui

import (
	"image"
	"log/slog"
	"strconv"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type entryTextFixture struct {
	g   *GUI
	st  *seatheadless.Seat
	inp *input.Handler
	win *Window
}

func newEntryTextFixture(t *testing.T, language int, opts EntryFieldData) entryTextFixture {
	t.Helper()
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	inp := input.New(slog.Default(), st, false, language)
	g.SetInput(inp)
	draw := WindowData{Style: StyleEntryField}
	win := NewEntryFieldRaw(g, nil, StatusEnabled, 0, 0, 240, 20, &draw, &opts)
	if win == nil {
		t.Fatal("native entry allocation failed")
	}
	inp.OnInputString(func(text string) {
		if lang := inp.Language(); lang != 6 && lang != 8 {
			return
		}
		for _, ch := range utf16.Encode([]rune(text)) {
			EntryFieldOnChar(g.Focused(), ch)
		}
	})
	g.Focus(win)
	return entryTextFixture{g: g, st: st, inp: inp, win: win}
}

func (f entryTextFixture) poll(events ...seat.InputEvent) {
	f.st.QueueInput(events...)
	f.inp.Tick()
	f.g.ProcessKeys(f.inp)
}

func (f entryTextFixture) text() string {
	return alloc.GoString16(&entryFieldData(f.win).Text[0])
}

func TestEntryFieldCommittedTextOwnsPrintableKeys(t *testing.T) {
	for _, language := range []int{6, 8} {
		t.Run(strconv.Itoa(language), func(t *testing.T) {
			for _, tc := range []struct {
				name string
				opts EntryFieldData
				key  keybind.Key
				text string
				want string
			}{
				{"plain", EntryFieldData{TextCapacity: 64}, keybind.KeyA, "한 a", "한 a"},
				{"numeric", EntryFieldData{TextCapacity: 64, DigitsOnly: 1}, keybind.Key1, "1a2!", "12"},
				{"alphanumeric", EntryFieldData{TextCapacity: 64, AlphanumericOnly: 1}, keybind.KeyA, "A!한 1", "A한1"},
				{"password", EntryFieldData{TextCapacity: 64, MaskText: 1}, keybind.KeyA, "a한1!", "a한1!"},
				{"length-limit", EntryFieldData{TextCapacity: 5}, keybind.KeyA, "abcdef", "abcd"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					f := newEntryTextFixture(t, language, tc.opts)
					f.poll(&seat.KeyboardEvent{Key: tc.key, Pressed: true}, &seat.TextInputEvent{Text: tc.text})
					f.poll(&seat.KeyboardEvent{Key: tc.key, Pressed: false})
					if got := f.text(); got != tc.want {
						t.Fatalf("committed text = %q, want %q", got, tc.want)
					}
					for _, key := range []keybind.Key{keybind.KeyBackspace, keybind.KeyDel} {
						f.poll(&seat.KeyboardEvent{Key: key, Pressed: true})
						f.poll(&seat.KeyboardEvent{Key: key, Pressed: false})
					}
					want := string([]rune(tc.want)[:len([]rune(tc.want))-2])
					if got := f.text(); got != want {
						t.Fatalf("Backspace/Delete changed: text = %q, want %q", got, want)
					}
				})
			}
		})
	}
}

func TestEntryFieldLegacyKeyboardTextIsPreserved(t *testing.T) {
	for _, language := range []int{0, 1, 2, 3, 4, 5, 7, 9} {
		t.Run(strconv.Itoa(language), func(t *testing.T) {
			f := newEntryTextFixture(t, language, EntryFieldData{TextCapacity: 64})
			want := string(rune(f.inp.KeyToWChar(keybind.KeyA)))
			f.poll(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true}, &seat.TextInputEvent{Text: want})
			f.poll(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: false})
			if got := f.text(); got != want {
				t.Fatalf("legacy text = %q, want %q", got, want)
			}
		})
	}
}

func TestEntryFieldPropagatesOriginalUnhandledKeys(t *testing.T) {
	f := newEntryTextFixture(t, 0, EntryFieldData{TextCapacity: 64})
	parent := f.g.NewWindowRaw(nil, StatusEnabled, 0, 0, 640, 480, nil)
	if f.win.SetParent(parent) != 0 {
		t.Fatal("cannot attach edit field to its parent")
	}
	var received []WindowKeyPress
	parent.SetInputProc(func(_ *Window, ev WindowEvent) WindowEventResp {
		if key, ok := ev.(WindowKeyPress); ok {
			received = append(received, key)
		}
		return RawEventResp(1)
	})
	keys := []keybind.Key{
		keybind.KeyEsc, keybind.KeyCaps,
		keybind.KeyF1, keybind.KeyF2, keybind.KeyF3, keybind.KeyF4, keybind.KeyF5, keybind.KeyF6,
		keybind.KeyF7, keybind.KeyF8, keybind.KeyF9, keybind.KeyF10, keybind.KeyF11, keybind.KeyF12,
		keybind.KeyHome, keybind.KeyPgUp, keybind.KeyEnd, keybind.KeyPgDn,
	}
	for _, key := range keys {
		t.Run(key.String(), func(t *testing.T) {
			received = received[:0]
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: true})
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: false})
			if len(received) != 2 ||
				received[0] != (WindowKeyPress{Key: key, Pressed: true}) ||
				received[1] != (WindowKeyPress{Key: key}) {
				t.Fatalf("parent key events = %+v, want press and release for %s", received, key)
			}
		})
	}
	received = received[:0]
	for _, key := range []keybind.Key{keybind.KeyA, keybind.KeyTab, keybind.KeyLeft, keybind.KeyRight, keybind.KeyUp, keybind.KeyDown} {
		f.poll(&seat.KeyboardEvent{Key: key, Pressed: true})
		f.poll(&seat.KeyboardEvent{Key: key, Pressed: false})
	}
	// The owner consumed the Caps Lock press. The original poll skips that
	// suppressed state when processing the later release.
	if len(received) != 0 || f.text() != "a" {
		t.Fatalf("parent key events = %+v, text = %q", received, f.text())
	}
}

func TestEntryFieldMouseFocusEventsRespectMouseTrackStyle(t *testing.T) {
	f := newEntryTextFixture(t, 0, EntryFieldData{TextCapacity: 64})
	f.g.Focus(nil)
	f.win.Flags |= StatusTabStop
	owner := f.g.NewWindowRaw(nil, StatusEnabled, 0, 0, 640, 480, nil)
	f.win.DrawData().Window = owner
	var events []int
	owner.SetMessageProc(func(_ *Window, ev WindowEvent) WindowEventResp {
		if code := ev.EventCode(); code == 0x4000 || code == 0x4005 || code == 0x4006 {
			events = append(events, code)
			if code == 0x4005 && f.g.Focused() != nil {
				t.Error("the owner must receive the activation event before the field gains focus")
			}
		}
		return RawEventResp(0)
	})
	send := func(code int) {
		t.Helper()
		if !EventRespBool(f.win.DispatchInputEvent(&WindowMouseEnterLeave{Event: code})) {
			t.Errorf("mouse event %d was unhandled", code)
		}
	}
	press := &WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED}
	send(17)
	f.win.DispatchInputEvent(press)
	send(18)
	if len(events) != 0 || f.g.Focused() != nil || f.win.DrawData().StateFlags&2 != 0 {
		t.Fatalf("field without mouse tracking changed state, events = %v", events)
	}
	f.win.Flags &^= StatusTabStop
	f.win.DrawData().Style |= StyleMouseTrack
	send(17)
	if f.g.Focused() != f.win || f.win.DrawData().StateFlags&2 == 0 {
		t.Fatal("the entry did not gain focus on activation")
	}
	f.win.DispatchInputEvent(press)
	send(18)
	if len(events) != 3 || events[0] != 0x4005 || events[1] != 0x4000 || events[2] != 0x4006 || f.win.DrawData().StateFlags&2 != 0 {
		t.Fatalf("entry did not clear activation, events = %v", events)
	}
}

func TestEntryFieldKeepsMouseClick(t *testing.T) {
	f := newEntryTextFixture(t, 0, EntryFieldData{TextCapacity: 64})
	f.g.Focus(nil)
	down := &WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN}
	for _, flags := range []StatusFlags{0, StatusEnabled | StatusNoFocus, StatusEnabled | StatusNoInput, StatusEnabled | StatusHidden} {
		f.win.Flags = flags
		if EventRespBool(f.win.DispatchInputEvent(down)) {
			t.Errorf("entry with flags %v claimed a mouse press", flags)
		}
	}
	f.win.Flags = StatusEnabled
	if !EventRespBool(f.win.DispatchInputEvent(down)) {
		t.Fatal("entry let its parent claim the mouse press")
	}
	f.win.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP})
	if f.g.Focused() != f.win {
		t.Fatal("entry did not gain keyboard focus on release")
	}
	f.poll(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
	if got := f.text(); got != "a" {
		t.Fatalf("typed text = %q, want a", got)
	}
}

func TestEntryFieldEnterAfterCommittedText(t *testing.T) {
	for _, language := range []int{0, 6, 8} {
		for _, key := range []keybind.Key{keybind.KeyEnter, keybind.KeyKpEnter} {
			t.Run(strconv.Itoa(language)+"/"+key.String(), func(t *testing.T) {
				f := newEntryTextFixture(t, language, EntryFieldData{TextCapacity: 64})
				owner := f.g.NewWindowRaw(nil, StatusEnabled, 0, 0, 640, 480, nil)
				f.win.DrawData().Window = owner
				var submissions []string
				owner.SetMessageProc(func(_ *Window, ev WindowEvent) WindowEventResp {
					if ev.EventCode() == 0x401f {
						submissions = append(submissions, f.text())
					}
					return RawEventResp(0)
				})
				want := "a"
				if language != 0 {
					want = "a 한글 中"
				}
				f.poll(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true}, &seat.TextInputEvent{Text: want})
				f.poll(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: false})
				if got := f.text(); got != want {
					t.Fatalf("committed text = %q, want %q", got, want)
				}
				f.poll(&seat.KeyboardEvent{Key: key, Pressed: false})
				if len(submissions) != 0 {
					t.Fatal("released Enter submitted the entry")
				}
				f.poll(&seat.KeyboardEvent{Key: key, Pressed: true})
				f.poll(&seat.KeyboardEvent{Key: key, Pressed: false})
				if len(submissions) != 1 || submissions[0] != want {
					t.Fatalf("Enter submissions = %q, want one %q", submissions, want)
				}
			})
		}
	}
}

func TestEntryFieldEnterDuringIMEComposition(t *testing.T) {
	for _, key := range []keybind.Key{keybind.KeyEnter, keybind.KeyKpEnter} {
		t.Run(key.String(), func(t *testing.T) {
			f := newEntryTextFixture(t, 6, EntryFieldData{TextCapacity: 64})
			owner := f.g.NewWindowRaw(nil, StatusEnabled, 0, 0, 640, 480, nil)
			f.win.DrawData().Window = owner
			submissions := 0
			owner.SetMessageProc(func(_ *Window, ev WindowEvent) WindowEventResp {
				if ev.EventCode() == 0x401f {
					submissions++
				}
				return RawEventResp(0)
			})
			f.poll(&seat.TextEditEvent{Text: "ㅎ"})
			// The widget also rejects a direct legacy GUI dispatch while the
			// IME owns Return, even before any committed character sets its latch.
			f.win.DispatchInputEvent(WindowKeyPress{Key: key, Pressed: true})
			if submissions != 0 {
				t.Fatal("Enter submitted an active IME composition")
			}
			// SDL can commit text after the confirming Return in the same poll.
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: true}, &seat.TextInputEvent{Text: "한"})
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: false})
			if submissions != 0 || f.text() != "한" {
				t.Fatal("IME confirmation submitted or lost the committed text")
			}
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: true})
			f.poll(&seat.KeyboardEvent{Key: key, Pressed: false})
			if submissions != 1 || f.text() != "한" {
				t.Fatal("the next Enter did not submit the completed text exactly once")
			}
		})
	}
}
