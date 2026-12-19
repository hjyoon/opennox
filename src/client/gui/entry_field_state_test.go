package gui

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestEntryFieldReplacementKeepsCommittedLengthAndCompositionSeparate(t *testing.T) {
	f := newEntryTextFixture(t, 0, EntryFieldData{TextCapacity: 8})
	d := entryFieldData(f.win)
	d.Text[entryFieldTextBlockUnits] = '한'
	d.TextLengths = 1 << 16
	SetEntryFieldValue(f.win, "abc\x00unused")
	if got := f.text(); got != "abc" || d.TextLengths != 3 || d.Text[entryFieldTextBlockUnits] != 0 {
		t.Fatalf("replacement left text %q, lengths %#x and composition start %#x",
			got, d.TextLengths, d.Text[entryFieldTextBlockUnits])
	}
	f.win.DispatchInputEvent(WindowKeyPress{Key: keybind.KeyBackspace, Pressed: true})
	if got := f.text(); got != "ab" {
		t.Fatalf("deleting from the replaced text gave %q, want ab", got)
	}
	// A consumer of the committed block must stop before the composition block.
	for i := range entryFieldTextBlockUnits {
		d.Text[i] = 'a'
	}
	d.Text[entryFieldTextBlockUnits] = '한'
	if got := EntryFieldValue(f.win); got != strings.Repeat("a", entryFieldTextBlockUnits) {
		t.Fatalf("value crossed the committed text block: %q", got)
	}
}

func TestEntryFieldConstructorAndFocusOriginal(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_ENTRY_STATE")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_ENTRY_STATE to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	type state struct {
		Capacity        uint16
		Pending, Length uint32
		Value, Preedit  string
		Flags           uint32
	}
	type focusEvent struct {
		Focus, ID uintptr
		Flags     uint32
		Length    uint32
		Preedit   string
	}
	var cases []struct {
		Name           string
		Capacity       uint16
		Pending, Flags uint32
		FocusOrder     []int
		Initial        state
		Notifications  []focusEvent
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE entry state fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := New(nil)
			t.Cleanup(g.DestroyAll)
			var win *Window
			var notifications []focusEvent
			owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 120, 24, func(_ *Window, ev WindowEvent) WindowEventResp {
				if ev.EventCode() != EventControlFocusChanged {
					return nil
				}
				focus, id := ev.EventArgsC()
				d := entryFieldData(win)
				notifications = append(notifications, focusEvent{
					Focus: focus, ID: id, Flags: win.DrawData().StateFlags,
					Length: d.TextLengths, Preedit: alloc.GoString16S(d.Text[entryFieldTextBlockUnits:]),
				})
				return nil
			})
			draw := WindowData{Window: owner, Style: StyleEntryField, StateFlags: tc.Flags}
			opts := EntryFieldData{TextCapacity: tc.Capacity, TextLengths: 2<<16 | 5, CharacterInputPending: tc.Pending}
			alloc.StrCopyZero16(opts.Text[:entryFieldTextBlockUnits], "Prior")
			alloc.StrCopyZero16(opts.Text[entryFieldTextBlockUnits:], "한글")
			win = NewEntryFieldRaw(g, owner, StatusEnabled, 2, 3, 100, 18, &draw, &opts)
			if win == nil {
				t.Fatal("entry construction failed")
			}
			win.SetID(3748)
			d := entryFieldData(win)
			got := state{
				Capacity: d.TextCapacity, Pending: d.CharacterInputPending, Length: d.TextLengths,
				Value: EntryFieldValue(win), Preedit: alloc.GoString16S(d.Text[entryFieldTextBlockUnits:]),
				Flags: win.DrawData().StateFlags,
			}
			if got != tc.Initial {
				t.Fatalf("initial entry = %+v, GAME.EXE %+v", got, tc.Initial)
			}
			if data := EventRespPtr(win.DispatchWindowMessage(AsWindowEvent(EventEntryGetData, 0, 0))); data != win.WidgetData {
				t.Fatalf("entry data = %p, want %p", data, win.WidgetData)
			}
			// Seed the native committed block for this independent focus test,
			// even when the constructor configured a read-only typed capacity.
			alloc.StrCopyZero16(d.Text[:entryFieldTextBlockUnits], "Nox")
			alloc.StrCopyZero16(d.Text[entryFieldTextBlockUnits:], "한글")
			d.TextLengths = 2<<16 | 3
			for _, focus := range tc.FocusOrder {
				if !EventRespBool(win.DispatchWindowMessage(WindowFocus(focus != 0))) {
					t.Fatal("entry declined focus notification")
				}
			}
			if !slices.Equal(notifications, tc.Notifications) {
				t.Fatalf("focus notifications = %+v, GAME.EXE %+v", notifications, tc.Notifications)
			}
		})
	}
}

func TestEntryFieldTypedCapacityUsesSignedWord(t *testing.T) {
	for _, tc := range []struct {
		capacity uint16
		want     int
	}{
		{0, 0}, {1, 0}, {2, 1}, {256, 255}, {257, 255},
		{0x7fff, 255}, {0x8000, 0}, {0xffff, 0},
	} {
		f := newEntryTextFixture(t, 0, EntryFieldData{TextCapacity: tc.capacity})
		for range entryFieldTextBlockUnits {
			EntryFieldOnChar(f.win, 'a')
		}
		if got := len(f.text()); got != tc.want {
			t.Fatalf("typed %d units with capacity %#x, want %d", got, tc.capacity, tc.want)
		}
	}
}
