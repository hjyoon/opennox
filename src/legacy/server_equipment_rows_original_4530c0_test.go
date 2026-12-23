package legacy

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerEquipmentRowsOriginal4530C0(t *testing.T) {
	// GAME.EXE ran the list initialization, mask iteration and localization
	// with recorded equipment titles and window messages.
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		Weapons       map[uint32]string
		Armor         map[uint32]string
		Cases         []struct {
			Name, ChangeAt, Missing, Result string
			Game                            noxflags.GameFlag
			Armor                           bool
			Replace, Events                 []string
			Enabled                         map[string][3]bool
			Counts                          [2]uint32
			Kind                            uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_equipment_rows_original_4530c0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original server equipment list cases")
	}

	installEquipmentFilterTestTitles(t, titleWeapon415960, fixture.Weapons)
	installEquipmentFilterTestTitles(t, titleArmor415960, fixture.Armor)
	counts := memmap.PtrT[[2]uint32](0x5D4594, serverEquipmentFilterRowCountsOffset_6D3974)
	savedCounts, savedKind := *counts, legacyWords.serverEquipmentFilterArmorSelected_6D3968
	savedWindows, savedClient, savedLoader := *serverWindows, GetClient, Nox_new_window_from_file
	savedProc, savedDraw, savedFlags := serverObjectFilterProcC, serverObjectFilterDrawC, noxflags.GetGame()
	t.Cleanup(func() {
		*counts, legacyWords.serverEquipmentFilterArmorSelected_6D3968 = savedCounts, savedKind
		*serverWindows, GetClient, Nox_new_window_from_file = savedWindows, savedClient, savedLoader
		serverObjectFilterProcC, serverObjectFilterDrawC = savedProc, savedDraw
		noxflags.ResetGame()
		noxflags.SetGame(savedFlags)
	})
	serverObjectFilterProcC, serverObjectFilterDrawC = nil, nil

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			delete(catalog, tc.Missing)
			useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			noxflags.ResetGame()
			noxflags.SetGame(tc.Game)
			*counts = [2]uint32{107, 108}
			legacyWords.serverEquipmentFilterArmorSelected_6D3968 = 0

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			front := &client.Client{GUI: g}
			GetClient = func() Client {
				return clientMeterWindowTestClient{front: front, render: serverOptionModeTestRender{}}
			}
			parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			windows := make(map[string]*gui.Window)
			arrowNames := make(map[unsafe.Pointer]string)
			buttons := make(map[string][3]*gui.Window)
			var events []string
			applyChanges := func(event string) {
				if event != tc.ChangeAt {
					return
				}
				for _, part := range tc.Replace {
					switch part {
					case "panel":
						serverWindows.objectFilter = windows["panel-b"]
					case "list":
						serverWindows.objectList = windows["list-b"]
					case "kind":
						legacyWords.serverEquipmentFilterArmorSelected_6D3968 ^= 1
					default:
						t.Errorf("unknown fixture window %q", part)
					}
				}
			}
			notify := func(event string) {
				events = append(events, event)
				applyChanges(event)
			}
			watchList := func(role string) gui.WindowFunc {
				return func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					first, second := event.EventArgsC()
					switch event.EventCode() {
					case gui.EventWindowResized:
						applyChanges("resize:" + role)
					case gui.EventListClear:
						if first != 0 || second != 0 {
							t.Error("list clear has unexpected arguments")
						}
						notify("clear:" + role)
					case gui.EventListAddText:
						if second != ^uintptr(0) {
							t.Errorf("list row color = %#x, want the default", second)
						}
						text := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(first)))
						notify("add:" + role + ":" + text)
					case gui.EventStaticTextSetText:
						if second != 0 {
							t.Error("list caption has an unexpected second argument")
						}
						text := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(first)))
						notify("title:" + role + ":" + text)
					case gui.EventListSetScrollUpButton, gui.EventListSetScrollDownButton:
						if second != 0 {
							t.Error("scroll wiring has an unexpected second argument")
						}
						notify("wire:" + role + ":" + arrowNames[alloc.PointerFromNativeWord(first)])
					}
					return nil
				}
			}
			for _, side := range []string{"a", "b"} {
				panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
				windows["panel-"+side] = panel
				list := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 30, 30, watchList("list-"+side))
				list.SetID(1510)
				windows["list-"+side] = list
				var checkable [3]*gui.Window
				for i, id := range [...]uint{1515, 1516, 1520} {
					child := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 15, nil)
					child.SetID(id)
					checkable[i] = child
				}
				buttons[side] = checkable
				up := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 15, nil)
				up.SetID(1513)
				arrowNames[up.C()] = "up-" + side
				down := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 15, nil)
				down.SetID(1514)
				arrowNames[down.C()] = "down-" + side
			}
			Nox_new_window_from_file = func(file string, init gui.WindowFunc) *gui.Window {
				if file != "objlst.wnd" {
					t.Fatalf("unexpected equipment resource %q", file)
				}
				windows["panel-a"].SetMessageProc(init)
				return windows["panel-a"]
			}
			key, class := "Weapons", int32(0x1000000)
			if tc.Armor {
				key, class = "servopts.wnd:Armor", 0x2000000
			}
			probe := GetServer()
			GetServer = func() Server {
				notify("lookup:" + key)
				return probe
			}

			if result := openServerObjectFilters_4530C0(parent, class); result != windows[tc.Result] {
				t.Errorf("opened panel %p, want %s", result, tc.Result)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("equipment list messages = %q, want %q", events, tc.Events)
			}
			for side, controls := range buttons {
				enabled := [3]bool{controls[0].Flags.IsEnabled(), controls[1].Flags.IsEnabled(), controls[2].Flags.IsEnabled()}
				if enabled != tc.Enabled[side] {
					t.Errorf("enabled controls of panel %s = %v, want %v", side, enabled, tc.Enabled[side])
				}
			}
			if kind := uint32(legacyWords.serverEquipmentFilterArmorSelected_6D3968); *counts != tc.Counts || kind != tc.Kind {
				t.Errorf("row counts and current kind = %v, %d, want %v, %d", *counts, kind, tc.Counts, tc.Kind)
			}
		})
	}
}

func installEquipmentFilterTestTitles(t *testing.T, table titleTable415960, titles map[uint32]string) {
	t.Helper()
	for i, itemMask := range slices.Sorted(maps.Keys(titles)) {
		offset := table.Base + 12*uintptr(i)
		title, mask := memmap.PtrPtr(0x587000, offset), memmap.PtrUint32(0x587000, offset+8)
		savedTitle, savedMask := *title, *mask
		t.Cleanup(func() { *title, *mask = savedTitle, savedMask })
		*title, *mask = unsafe.Pointer(alloc.InternCString16(titles[itemMask])), itemMask
	}
	sentinel := memmap.PtrPtr(0x587000, table.Base+12*uintptr(len(titles)))
	savedSentinel := *sentinel
	t.Cleanup(func() { *sentinel = savedSentinel })
	*sentinel = nil
}
