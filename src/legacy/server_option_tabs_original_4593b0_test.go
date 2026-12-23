package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type serverOptionTabsTestRender struct{ rosterWindowTestRender }

func (serverOptionTabsTestRender) SetTabWidth(int) {}

func TestServerOptionTabsOriginal4593B0(t *testing.T) {
	// The capture runs the original activation, tab selector, focus and
	// reparenting routines. Window constructors use controlled fixture panes.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, OldPanel, Active, NewParent       string
			Button, NextButton                      uint
			Host, FocusSwap, LoadSwap, OldDestroyed bool
			Events                                  []string
			States                                  [2][6][5]int
			TabOrder                                [2][]uint
			ActivePanels, TrackedPanels             [3]string
		}
	}
	raw, err := os.ReadFile("testdata/server_option_tabs_original_4593b0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing Gameplay Controls tab vectors for GAME.EXE")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			world := teamPacketTestWorld(t)
			if tc.Host {
				noxflags.SetGame(noxflags.GameHost)
			}
			oldClient, oldWindows, oldChildren := GetClient, *serverWindows, serverOptionChildren
			oldAccess, oldRoster := *serverAccessWindows, *serverRoster
			oldGeneral, oldPerformance := serverGeneralWindow, serverPerformanceWindow
			oldImage2, oldImage3 := serverOptionsTabImage2, serverOptionsTabImage3
			oldLoad, oldImageLoad, oldSound := Nox_new_window_from_file, Nox_xxx_gLoadImg, ClientPlaySoundSpecial
			oldSoloQuest := SoloQuestSelectionWord_4D6F30
			previousInternetFlag := InternetGameFlag_85B7B0()
			settings := PublishedServerSettings_416640()
			oldSettings := *settings
			t.Cleanup(func() {
				*serverWindows, serverOptionChildren, GetClient = oldWindows, oldChildren, oldClient
				*serverAccessWindows, *serverRoster = oldAccess, oldRoster
				serverGeneralWindow, serverPerformanceWindow = oldGeneral, oldPerformance
				serverOptionsTabImage2, serverOptionsTabImage3 = oldImage2, oldImage3
				Nox_new_window_from_file, Nox_xxx_gLoadImg, ClientPlaySoundSpecial = oldLoad, oldImageLoad, oldSound
				SoloQuestSelectionWord_4D6F30 = oldSoloQuest
				SetInternetGameFlag_85B7B0(previousInternetFlag)
				*settings = oldSettings
			})
			*settings = server.Settings{}
			settings.RestrictedPingMin[0], settings.RestrictedPingMin[1] = 255, 255
			settings.RestrictedPingMax[0], settings.RestrictedPingMax[1] = 255, 255
			SetInternetGameFlag_85B7B0(0)
			SoloQuestSelectionWord_4D6F30 = func() int { return 0 }
			world.Announce = false
			*serverWindows, serverOptionChildren, *serverAccessWindows = serverWindowState{}, serverOptionWindowChildren{}, serverAccessWindowState{}
			serverGeneralWindow, serverPerformanceWindow = nil, nil
			accessListNativeClear416720(&serverRoster.players)
			accessListNativeClear416720(&serverRoster.teams)

			var images [5]noxrender.ImageHandle
			imageID := map[noxrender.ImageHandle]int{nil: 0}
			for i := 1; i < len(images); i++ {
				value, free := alloc.NewHigh(uint32(0))
				t.Cleanup(free)
				images[i] = noxrender.ImageHandle(unsafe.Pointer(value))
				imageID[images[i]] = i
			}
			serverOptionsTabImage2, serverOptionsTabImage3 = images[2], images[3]
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client {
				return clientMeterWindowTestClient{front: &client.Client{GUI: g}, render: serverOptionTabsTestRender{}}
			}
			makeWindow := func(parent *gui.Window, id uint) *gui.Window {
				win := g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 0, 0, nil)
				win.SetID(id)
				return win
			}
			a, b := makeWindow(nil, 0), makeWindow(nil, 0)
			controls := make(map[*gui.Window]map[uint]*gui.Window)
			ids := []uint{10159, 10160, 10161, 10162, 10163, 10196, 10141, 10150, 10153}
			selected := map[string]uint{"access": 10161, "players": 10162, "general": 10163}
			for _, root := range []*gui.Window{a, b} {
				controls[root] = make(map[uint]*gui.Window, len(ids))
				for _, id := range ids {
					win := makeWindow(root, id)
					controls[root][id] = win
					if id >= 10161 && id <= 10163 {
						win.DrawData().BgImageHnd, win.DrawData().DisImageHnd = images[1], images[4]
						if tc.Button == 10159 {
							win.SetEnabled(false)
							win.SetHidden(true)
						}
						if id == selected[tc.OldPanel] {
							setOptionRadio(win, true)
						}
					}
				}
				root.SetMessageProc(serverOptionEventCallback)
			}
			publish := func(root *gui.Window) {
				serverWindows.options = root
				serverOptionChildren.gamePanel_6D3D90 = controls[root][10150]
				serverOptionChildren.generalGameOptionsPanel_6D3D9C = controls[root][10153]
			}
			publish(a)
			var events []string
			old, loaded := makeWindow(a, 0), makeWindow(nil, 0)
			switch tc.OldPanel {
			case "access":
				serverAccessWindows.root, serverOptionChildren.accessTab = old, old
			case "players":
				serverWindows.players, serverOptionChildren.playersTab = old, old
			case "general":
				serverGeneralWindow, serverOptionChildren.generalTab = old, old
			}
			if tc.FocusSwap {
				old.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					switch ev {
					case gui.WindowFocusGained:
						return gui.RawEventResp(1)
					case gui.WindowFocusLost:
						events = append(events, "focus:old")
						publish(b)
					}
					return nil
				})
				g.Focus(old)
			}
			Nox_new_window_from_file = func(resource string, event gui.WindowFunc) *gui.Window {
				role, ok := map[string]string{"access.wnd": "access", "players.wnd": "players", "general.wnd": "general"}[resource]
				if !ok || event == nil {
					t.Fatalf("unexpected options pane resource %q", resource)
				}
				events = append(events, "load:"+role)
				loaded.SetMessageProc(event)
				if tc.LoadSwap {
					publish(b)
				}
				return loaded
			}
			Nox_xxx_gLoadImg = func(string) *noxrender.Image { return nil }
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				if id != 766 || volume != 100 {
					t.Errorf("activation sound = %d/%d, original 766/100", id, volume)
				}
				events = append(events, "sound")
			}
			for _, id := range []uint{tc.Button, tc.NextButton} {
				if id == 0 {
					continue
				}
				button := controls[a][id]
				if result := gui.EventRespInt(a.DispatchWindowMessage(gui.AsWindowEvent(gui.EventControlActivated, uintptr(button.C()), 0))); result != 1 {
					t.Errorf("activation %d returned %d, original 1", id, result)
				}
			}
			var expectedEvents []string
			for _, entry := range tc.Events {
				if strings.HasPrefix(entry, "load:") {
					entry = entry[:strings.LastIndexByte(entry, ':')]
				}
				expectedEvents = append(expectedEvents, entry)
			}
			if !slices.Equal(events, expectedEvents) {
				t.Errorf("tab events = %v, original %v", events, expectedEvents)
			}
			wantActive, wantTracked, wantOldDestroyed := tc.ActivePanels, tc.TrackedPanels, tc.OldDestroyed
			if tc.OldPanel == "general" && tc.Button == serverOptionGeneralTabID {
				// OpenNox keeps the open General pane tracked if it receives the
				// selection again, so the next tab switch can still close it.
				if tc.NextButton == 0 {
					wantTracked[2] = "old"
				} else {
					wantActive[2] = ""
					wantOldDestroyed = true
				}
			}
			roles := map[*gui.Window]string{nil: "", a: "a", b: "b", old: "old", loaded: "new"}
			if roles[serverWindows.options] != tc.Active || roles[loaded.Parent()] != tc.NewParent || old.Flags.Has(gui.StatusDestroyed) != wantOldDestroyed {
				t.Errorf("active window/new pane parent/old pane destroyed = %q/%q/%t, want %q/%q/%t",
					roles[serverWindows.options], roles[loaded.Parent()], old.Flags.Has(gui.StatusDestroyed), tc.Active, tc.NewParent, wantOldDestroyed)
			}
			activePanels := [3]string{roles[serverAccessWindows.root], roles[serverWindows.players], roles[serverGeneralWindow]}
			trackedPanels := [3]string{roles[serverOptionChildren.accessTab], roles[serverOptionChildren.playersTab], roles[serverOptionChildren.generalTab]}
			if activePanels != wantActive || trackedPanels != wantTracked {
				t.Errorf("active/tracked tabs = %q/%q, want %q/%q", activePanels, trackedPanels, wantActive, wantTracked)
			}
			for i, root := range []*gui.Window{a, b} {
				for j, id := range []uint{10161, 10162, 10163, 10196, 10141, 10150} {
					win := controls[root][id]
					draw := win.DrawData()
					state := [5]int{bool2int(win.Flags.IsEnabled()), bool2int(win.Flags.IsHidden()), bool2int(draw.StateFlags&4 != 0), imageID[draw.BgImageHnd], imageID[draw.DisImageHnd]}
					if state != tc.States[i][j] {
						t.Errorf("window %s control %d = %v, original %v", roles[root], id, state, tc.States[i][j])
					}
				}
				var order []uint
				for child := root.LastChild(); child != nil; child = child.Prev() {
					if id := child.ID(); id >= 10161 && id <= 10163 {
						order = append(order, id)
					}
				}
				if !slices.Equal(order, tc.TabOrder[i]) {
					t.Errorf("window %s tab order = %v, original %v", roles[root], order, tc.TabOrder[i])
				}
			}
		})
	}
}
