//go:build cgo

package legacy

import (
	"bytes"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestGame2ServerNativeOptionsDirtyDWORD(t *testing.T) {
	oldDirty := ServerOptionsDirty_459D60()
	shadow := memmap.PtrUint32(0x5D4594, 0x6D3DA4-0x5D4594)
	oldShadow := *shadow
	t.Cleanup(func() {
		SetServerOptionsDirty_459D50(oldDirty)
		*shadow = oldShadow
	})
	const canary = 0xaa7e035b
	*shadow = canary
	for _, value := range []int32{0, 1, 0x100, -2147483648, -1} {
		SetServerOptionsDirty_459D50(int(^value))
		written := game2ServerFixtureCall(false, 0x459D50, nil, value, 0)
		read := game2ServerFixtureCall(false, 0x459D60, nil, 0, 0)
		if written != uintptr(value) || read != written || ServerOptionsDirty_459D60() != int(value) || *shadow != canary {
			t.Fatalf("dirty value %d, C write %#x, C read %#x, Go read %d, original cell %#x",
				value, written, read, ServerOptionsDirty_459D60(), *shadow)
		}
	}
}

func TestGame2ServerNativeRulesHead(t *testing.T) {
	head := cfixture.Game2RulesHead()
	if head != unsafe.Pointer(serverOptionsRuleNotes_6D3B58) {
		t.Fatalf("rules head = %p, want %p", head, serverOptionsRuleNotes_6D3B58)
	}
	runtime.GC()
	if got := cfixture.Game2RulesHead(); got != head {
		t.Fatalf("rules head after GC = %p, want %p", got, head)
	}
	for i, link := range unsafe.Slice((*unsafe.Pointer)(head), 3) {
		if link != head {
			t.Fatalf("empty rules head field %d = %p, want %p", i, link, head)
		}
	}
}

func TestGame2ServerNativeOptionsWindowGetter(t *testing.T) {
	// Fixture field8 is the actual C-owned nox_window* global. The getter
	// must return that pointer, rather than reading its low DWORD as an int.
	old := game2ServerFixtureOwner(8)
	var allocations [2]unsafe.Pointer
	defer func() {
		game2ServerFixtureSetOwner(8, old)
		for _, p := range allocations {
			if p != nil {
				game2ServerFixtureFree(p)
			}
		}
	}()

	windowBytes := game2ServerFixtureLayout(0)
	var windows [2]unsafe.Pointer
	var before [2][]byte
	for i := range allocations {
		p := game2ServerFixtureAlloc(windowBytes + 32)
		if p == nil {
			t.Fatal("C window allocation")
		}
		allocations[i] = p
		windows[i] = unsafe.Add(p, 16)
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(windows[i]) <= 0xFFFFFFFF {
			t.Fatal("C window must exercise address bits above the low DWORD")
		}
		storage := unsafe.Slice((*byte)(p), int(windowBytes)+32)
		for j := range storage {
			storage[j] = byte(0x39 + i*0x21 + j*7)
		}
		before[i] = append([]byte(nil), storage...)
	}
	if windows[0] == windows[1] {
		t.Fatal("independent C window allocations alias")
	}

	for _, want := range []unsafe.Pointer{nil, windows[0], windows[1], windows[0], nil} {
		game2ServerFixtureSetOwner(8, want)
		for gc := 0; gc < 3; gc++ {
			runtime.GC()
			var got unsafe.Pointer = ServerOptionsWindow_6D3D70()
			if got != want || game2ServerFixtureOwner(8) != want {
				t.Fatalf("public getter lost live C window identity: got %p want %p", got, want)
			}
			for i, p := range allocations {
				if !bytes.Equal(unsafe.Slice((*byte)(p), int(windowBytes)+32), before[i]) {
					t.Fatal("getter changed a complete C window or its surrounding canaries")
				}
			}
		}
	}
}

func TestGame2ServerApply459AA0SignedSelection(t *testing.T) {
	g := newWidgetCallbackGUI(t)
	defer g.DestroyAll()
	oldRoot, oldName, oldChildren := serverSharedWindows.options, serverOptionsNameEntry_6D3D84, *serverOptionsChildren
	defer func() {
		serverSharedWindows.options, serverOptionsNameEntry_6D3D84, *serverOptionsChildren = oldRoot, oldName, oldChildren
	}()

	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	serverSharedWindows.options = (*nox_window)(root.C())
	check := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, nil)
	check.SetID(10122)
	(*nox_window)(check.C()).draw_data.field_0 = 4

	wideWord := func(text []uint16) gui.RawEventResp {
		buf, free := alloc.MakeHigh(text, len(text))
		t.Cleanup(free)
		return gui.RawEventResp(uintptr(unsafe.Pointer(&buf[0])))
	}
	input := func(text []uint16) *nox_window {
		value := wideWord(text)
		win := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			if event.EventCode() == 16413 {
				return value
			}
			return nil
		})
		return (*nox_window)(win.C())
	}
	serverOptionsNameEntry_6D3D84 = asWindow(input([]uint16{'H', 'o', 's', 't', 0}))
	serverOptionsChildren.scoreLimitEntry_6D3D88 = input([]uint16{'1', '2', 0})
	serverOptionsChildren.timeLimitEntry_6D3D8C = input([]uint16{0})
	mapText := wideWord([]uint16{'c', 'a', 's', 't', 'l', 'e', '\t', 'x', 0})
	nineByteMapText := wideWord([]uint16{'a', 'u', 'd', 'i', 't', 'm', 'a', 'p', 's', '\t', 'x', 0})
	noToken := wideWord([]uint16{'\t', '\t', 0})

	var selection, textCalls, requested uintptr
	var line gui.RawEventResp
	maps := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		switch event.EventCode() {
		case 16404:
			return gui.RawEventResp(selection)
		case 16406:
			textCalls++
			requested, _ = event.EventArgsC()
			return line
		}
		return nil
	})
	serverOptionsChildren.mapList_6D3D74 = (*nox_window)(maps.C())

	for _, route := range []struct {
		name  string
		apply func(*server.GameSettingsRecord) int32
	}{
		{"Go", readServerGUISettings_459AA0},
		{"C", func(record *server.GameSettingsRecord) int32 {
			return cfixture.Game2ServerApply459AA0(unsafe.Pointer(record))
		}},
	} {
		t.Run(route.name, func(t *testing.T) {
			for _, tc := range []struct {
				name    string
				word    uint32
				text    gui.RawEventResp
				want    int32
				mapName string
			}{
				{"missing", 0xffffffff, mapText, -1, ""},
				{"minimum", 0x80000000, mapText, -2147483648, ""},
				{"selected", 4, mapText, 0, "castle"},
				{"nine-byte map", 4, nineByteMapText, 0, "auditmaps"},
				{"empty token", 0, noToken, 0, ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					selection, line = uintptr(tc.word), tc.text
					textCalls, requested = 0, 0
					record := server.GameSettingsRecord{TimeLimitMinutes: 22}
					copy(record.MapAndServerName[:], "stale")
					got := route.apply(&record)
					if got != tc.want {
						t.Fatalf("selection %#x returned %d, want %d", tc.word, got, tc.want)
					}
					if tc.want < 0 && textCalls != 0 || tc.want >= 0 && (textCalls != 1 || requested != selection) {
						t.Fatalf("selection %#x requested row %#x %d times", tc.word, requested, textCalls)
					}
					name, _, _ := bytes.Cut(record.MapAndServerName[:9], []byte{0})
					if string(name) != tc.mapName || string(record.MapAndServerName[9:14]) != "Host\x00" ||
						record.ScoreLimit != 12 || record.TimeLimitMinutes != 22 || record.NewGame != 1 {
						t.Fatalf("applied settings = %+v", record)
					}
				})
			}
		})
	}
}
