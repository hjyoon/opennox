package legacy

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type inventoryScrollMessage struct {
	Event            string
	Target, Argument uint32
	Scroll           [3]int32
	Flags            [2]uint8
}

type originalInventoryScrollCase struct {
	Name, Route, Mutation string
	Initial               [10]int32
	Event                 int
	Arg, Button           uint32
	Y                     uint16
	Alias                 bool
	Ret                   int
	Scroll                [3]int32
	PanelState            [4]int32
	ButtonState           [7]uint32
	FirstSlider           [4]int64
	SecondSlider          [4]int64
	ThumbPositions        [2]int32
	Trace                 []inventoryScrollMessage
}

func TestInventoryScrollMatchesGAMEEXE_466220_46370E(t *testing.T) {
	data, err := os.ReadFile("testdata/inventory_scroll_original_466220_46370e.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Cases            []originalInventoryScrollCase
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Cases) != 204 {
		t.Fatal("unexpected GAME.EXE inventory scroll reference")
	}

	state := memmap.PtrT[[3]uint8](0x5D4594, inventoryAnimationStateOffset_6D4AA0)
	height := memmap.PtrInt32(0x5D4594, journalContentHeightOffset_6D8524)
	oldState, oldHeight := *state, *height
	oldWords := legacyWords
	oldWindows, oldOwner, oldDragged := inventoryWindowOwner, *inventoryOwner, clientInventoryDragged
	oldClient, oldSound, oldImages := GetClient, ClientPlaySoundSpecial, inventoryImageHandles
	t.Cleanup(func() {
		*state, *height = oldState, oldHeight
		legacyWords = oldWords
		inventoryWindowOwner, *inventoryOwner, clientInventoryDragged = oldWindows, oldOwner, oldDragged
		GetClient, ClientPlaySoundSpecial, inventoryImageHandles = oldClient, oldSound, oldImages
	})

	images, free := alloc.New([6]byte{})
	t.Cleanup(free)
	for i, key := range [...]int{inventoryImageJournalLit, inventoryImageInventory, inventoryImageInventoryLit,
		inventoryImageDollLit, inventoryImageStats, inventoryImageStatsLit} {
		inventoryImageHandles[key] = noxrender.ImageHandle(unsafe.Pointer(&images[i]))
	}
	imageID := func(handle noxrender.ImageHandle) uint32 {
		for i := range images {
			if handle == noxrender.ImageHandle(unsafe.Pointer(&images[i])) {
				return uint32(i + 1)
			}
		}
		if handle != nil {
			t.Errorf("unexpected inventory image handle %p", handle)
		}
		return 0
	}
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	oldButton := NewButtonOrCheckbox
	t.Cleanup(func() { NewButtonOrCheckbox = oldButton })
	NewButtonOrCheckbox = func(parent *gui.Window, status gui.StatusFlags, x, y, w, h int, data *gui.WindowData) *gui.Window {
		return gui.NewButtonRaw(g, parent, status, x, y, w, h, data)
	}
	front := &client.Client{}
	front.GUI = g
	GetClient = func() Client { return clientMeterWindowTestClient{front: front} }
	clientInventoryDragged = nil
	panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 563, 224, nil)
	inventoryOwner.root = panel
	if !createInventoryScroll_466950(panel) || !createInventoryPanelButtons_466C40(panel) {
		t.Fatal("could not create inventory controls")
	}
	inventoryWindowOwner.weapon = g.NewWindowRaw(panel, gui.StatusEnabled, 173, 174, 50, 50, nil)
	a := inventoryWindowOwner.slider
	draw := gui.WindowData{Style: gui.StyleVertSlider, Window: panel}
	b := newGame3Slider(panel, gui.StatusEnabled, 524, 42, 16, 91, &draw, &game3SliderData{Max: 120})
	if b == nil || a.LastChild() == nil || b.LastChild() == nil {
		t.Fatal("could not create both sliders and their thumbs")
	}
	b.LastChild().SetSize(image.Pt(16, 16))
	aData, bData := game3Slider(a), game3Slider(b)
	sender := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 20, nil)

	scrollState := func() [3]int32 {
		return [3]int32{int32(legacyWords.inventoryPanelScrollY_6D7C04), int32(legacyWords.inventorySavedGridScrollY_6D7C08),
			int32(legacyWords.inventorySavedJournalScrollY_6D7C0C)}
	}
	sliderState := func(slider *game3SliderData) [4]int64 {
		return [4]int64{int64(slider.Min), int64(slider.Max), int64(math.Float32bits(slider.Scale)), int64(slider.Value)}
	}
	sliderID := func(word uintptr) uint32 {
		switch word {
		case uintptr(a.C()):
			return 1
		case uintptr(b.C()):
			return 2
		default:
			return 0
		}
	}
	var trace []inventoryScrollMessage
	record := func(event string, target, value uint32) {
		trace = append(trace, inventoryScrollMessage{event, target, value, scrollState(), [2]uint8{state[1], state[2]}})
	}
	ClientPlaySoundSpecial = func(id sound.ID, volume int) { record("sound", uint32(id), uint32(volume)) }
	panel.SetMessageProc(func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == gui.EventSliderChanged {
			source, value := event.EventArgsC()
			record("changed", sliderID(source), uint32(value))
		}
		return inventoryPanelControlEvent(w, event)
	})
	var mutation string
	for _, win := range []*gui.Window{a, b} {
		win.SetMessageProc(func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			first, second := event.EventArgsC()
			switch event.EventCode() {
			case gui.EventSliderSetRange:
				record("range", sliderID(uintptr(w.C())), uint32(second))
			case gui.EventSliderSetValue:
				record("value", sliderID(uintptr(w.C())), uint32(first))
			}
			result := game3SliderPre(w, true, event.EventCode(), first, second)
			if w == a && event.EventCode() == gui.EventSliderSetRange && mutation != "" {
				switch mutation {
				case "window":
					inventoryWindowOwner.slider = b
				case "record":
					a.WidgetData = unsafe.Pointer(bData)
				default:
					t.Fatalf("unknown mutation %q", mutation)
				}
				legacyWords.inventoryPanelScrollY_6D7C04 = 33
			}
			return gui.RawEventResp(result)
		})
	}

	for _, tc := range original.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			initial := tc.Initial
			legacyWords.inventoryPanelScrollY_6D7C04, legacyWords.inventorySavedGridScrollY_6D7C08, legacyWords.inventorySavedJournalScrollY_6D7C0C =
				legacyUint32(initial[0]), legacyUint32(initial[1]), legacyUint32(initial[2])
			*height, inventoryOwner.interactionMode_6D4A9C = initial[4], uint32(initial[5])
			*state = [3]uint8{uint8(initial[6]), uint8(initial[7]), uint8(initial[8])}
			legacyWords.inventoryTrayOffsetY_5A83F8 = legacyUint32(initial[9])
			_, scale := gui.InitialSliderRange_4B4F86(0, initial[3], 91)
			if initial[3] == 0 {
				scale = 0
			}
			_, otherScale := gui.InitialSliderRange_4B4F86(0, 120, 91)
			*aData = game3SliderData{Max: initial[3], Scale: scale, Value: 17}
			*bData = game3SliderData{Max: 120, Scale: otherScale, Value: 23}
			a.WidgetData = unsafe.Pointer(aData)
			a.LastChild().SetPos(image.Pt(0, 26))
			b.LastChild().SetPos(image.Pt(0, 26))
			inventoryWindowOwner.slider = a
			t.Cleanup(func() { a.WidgetData = unsafe.Pointer(aData) })
			if tc.Alias {
				// The native fixture aliases the live scroll position with the slider's +0x04 maximum.
				legacyWords.pendingReturnWeaponCode_6D7BF4 = 0xA01000
				a.WidgetData = unsafe.Pointer(&legacyWords.pendingReturnWeaponCode_6D7BF4)
			}
			if state[1] == 1 {
				setInventoryPanelButton(inventoryWindowOwner.journal, inventoryImageHandles[inventoryImageInventory],
					inventoryImageHandles[inventoryImageInventoryLit], 9106)
			} else {
				setInventoryPanelButton(inventoryWindowOwner.journal, nil, inventoryImageHandles[inventoryImageJournalLit], 9105)
			}
			if state[2] == 1 {
				setInventoryPanelButton(inventoryWindowOwner.stats, nil, inventoryImageHandles[inventoryImageDollLit], 9108)
			} else {
				setInventoryPanelButton(inventoryWindowOwner.stats, inventoryImageHandles[inventoryImageStats],
					inventoryImageHandles[inventoryImageStatsLit], 9107)
			}
			inventoryWindowOwner.weapon.SetHidden(state[2] == 1)
			sender.SetID(uint(tc.Button))
			trace = trace[:0]
			mutation = tc.Mutation
			var result int
			switch tc.Route {
			case "control":
				result = gui.EventRespInt(panel.DispatchWindowMessage(gui.AsWindowPointerEvent(tc.Event, sender.C(), uintptr(tc.Arg))))
			case "animate":
				advanceInventoryTraySlide_46370E()
			case "reset":
				result = int(resetInventoryPane_467A1F())
			case "track":
				event := gui.AsWindowPointerEvent(gui.EventControlHeld, a.LastChild().C(), uintptr(tc.Y)<<16)
				result = gui.EventRespInt(a.DispatchWindowMessage(event))
			default:
				t.Fatalf("unknown inventory scroll route %q", tc.Route)
			}
			if got := scrollState(); got != tc.Scroll || result != tc.Ret {
				t.Errorf("positions/return = %v/%d, GAME.EXE = %v/%d", got, result, tc.Scroll, tc.Ret)
			}
			observedState := [4]int32{int32(state[0]), int32(state[1]), int32(state[2]), int32(legacyWords.inventoryTrayOffsetY_5A83F8)}
			if observedState != tc.PanelState {
				t.Errorf("panel state = %v, GAME.EXE = %v", observedState, tc.PanelState)
			}
			journal, stats := inventoryWindowOwner.journal, inventoryWindowOwner.stats
			buttons := [7]uint32{uint32(journal.ID()), imageID(journal.DrawData().BgImageHnd), imageID(journal.DrawData().SelImageHnd),
				uint32(stats.ID()), imageID(stats.DrawData().BgImageHnd), imageID(stats.DrawData().SelImageHnd),
				uint32(bool2int(inventoryWindowOwner.weapon.GetFlags().IsHidden()))}
			if buttons != tc.ButtonState {
				t.Errorf("panel buttons/weapon visibility = %v, GAME.EXE = %v", buttons, tc.ButtonState)
			}
			wantFirst, wantThumbs := tc.FirstSlider, tc.ThumbPositions
			if wantFirst[0] == wantFirst[1] && wantFirst[2] == int64(math.Float32bits(float32(math.Inf(1)))) {
				// The original stores infinity for an empty range. OpenNox already stores zero.
				wantFirst[2] = 0
			}
			if tc.Route == "track" && initial[3] == 0 {
				// An empty range keeps its thumb at the top in OpenNox.
				wantThumbs[0] = 0
			}
			if first, second := sliderState(aData), sliderState(bData); first != wantFirst || second != tc.SecondSlider {
				t.Errorf("slider records = %v/%v, want %v/%v", first, second, wantFirst, tc.SecondSlider)
			}
			if thumbs := [2]int32{int32(a.LastChild().Offs().Y), int32(b.LastChild().Offs().Y)}; thumbs != wantThumbs {
				t.Errorf("thumb offsets = %v, want %v", thumbs, wantThumbs)
			}
			if !slices.Equal(trace, tc.Trace) {
				t.Errorf("dispatch = %v, GAME.EXE = %v", trace, tc.Trace)
			}
		})
	}
}
