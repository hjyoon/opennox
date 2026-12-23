package legacy

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerOptionGuestOriginal45790D(t *testing.T) {
	// GAME.EXE ran the constructor, settings refresh, radio button message
	// handler, tooltip setter and window tree operations.
	type captionMessage struct {
		Window, Text string
		Value        uint32
	}
	type guestControlState struct {
		Title, Tooltip string
		Hidden         []uint
	}
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		Cases         []struct {
			Name, SwapOn, Resource, CurrentRoot string
			FontHeight, Connection, Result      int
			MissingStrings                      []string
			CatalogOverrides                    map[string][]string
			Messages                            []captionMessage
			State                               map[string]guestControlState
		}
	}
	raw, err := os.ReadFile("testdata/server_option_guest_original_45790d.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Gameplay Controls guest cases")
	}
	oldHead := mapListHead_748308
	head, releaseHead := alloc.NewHigh(intrusiveListNode425760{})
	t.Cleanup(releaseHead)
	t.Cleanup(func() { mapListHead_748308 = oldHead })
	intrusiveListClear425760(head)
	mapListHead_748308 = head

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			for _, missing := range tc.MissingStrings {
				delete(catalog, missing)
			}
			maps.Copy(catalog, tc.CatalogOverrides)
			state := setupServerOptionWindowTest(t, serverOptionWindowBindings{
				DisplayWidth: 640, FontHeight: tc.FontHeight, Resource: tc.Resource, Size: [2]int{210, 132},
				Panels: []uint{10183, 10197, serverOptionTeamPanelID, 10150, 10153}, TooltipIDs: []uint{10331, 10333},
			}, catalog)
			oldConnection, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
			t.Cleanup(func() {
				SetConnectionMode_43AF50(int(oldConnection))
				SetInternetGameFlag_85B7B0(oldInternet)
			})
			SetConnectionMode_43AF50(tc.Connection)
			SetInternetGameFlag_85B7B0(0)

			roots := make(map[string]*gui.Window)
			var messages []captionMessage
			onEvent := func(role, event string) {
				if role+":"+event == tc.SwapOn {
					serverWindows.options = roots["b"]
					serverOptionChildren.teamSettingsPanel_6D3D80 = roots["b"].ChildByID(serverOptionTeamPanelID)
				}
			}
			load := Nox_new_window_from_file
			Nox_new_window_from_file = func(file string, init gui.WindowFunc) *gui.Window {
				for _, role := range []string{"a", "b"} {
					root := load(file, init)
					roots[role] = root
					tab := root.ChildByID(serverOptionServerTabID)
					tab.DrawData().Style = gui.StyleRadioButton
					tab.DrawData().SetText("Server")
					tab.DrawData().SetTooltip(nil, "Server setup")
					tab.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
						if text, ok := event.(*gui.StaticTextSetText); ok {
							_, value := text.EventArgsC()
							messages = append(messages, captionMessage{role, text.Text(), uint32(value)})
							onEvent(role, "teams")
						}
						return gui.RadioButtonProcPre(win, event)
					})
					list := state.gui.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
						if event.EventCode() == gui.EventListClear {
							onEvent(role, "clear")
						}
						return nil
					})
					list.SetID(serverOptionMapListID)
					for _, id := range []uint{serverOptionGoButtonID, serverOptionCancelButtonID, serverOptionOKButtonID} {
						button := state.gui.NewWindowRaw(root, gui.StatusEnabled|gui.StatusImage, 0, 0, 20, 20, nil)
						button.SetID(id)
						button.SetHidden(id == serverOptionOKButtonID)
					}
				}
				return roots["a"]
			}
			if got := openServerOptionsWindow_457500(); got != tc.Result {
				t.Errorf("open result = %d, want %d", got, tc.Result)
			}
			if serverWindows.options != roots[tc.CurrentRoot] {
				t.Errorf("wrong active window, want %s", tc.CurrentRoot)
			}
			if !slices.Equal(messages, tc.Messages) {
				t.Errorf("Teams messages = %+v, want %+v", messages, tc.Messages)
			}
			for role, want := range tc.State {
				root := roots[role]
				tab := root.ChildByID(serverOptionServerTabID)
				got := guestControlState{Title: tab.DrawData().Text(), Tooltip: tab.DrawData().Tooltip()}
				for _, id := range []uint{serverOptionGoButtonID, serverOptionCancelButtonID, serverOptionOKButtonID, serverOptionTeamPanelID} {
					if root.ChildByID(id).GetFlags().IsHidden() {
						got.Hidden = append(got.Hidden, id)
					}
				}
				if got.Title != want.Title || got.Tooltip != want.Tooltip || !slices.Equal(got.Hidden, want.Hidden) {
					t.Errorf("window %s = %+v, want %+v", role, got, want)
				}
			}
			catalog["servopts.wnd:teams"] = []string{"Team list"}
			catalog["servopts.wnd:TeamTT"] = []string{"Show team members"}
			useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			state.gui.RefreshLocalizedText()
			tab := roots[tc.Messages[0].Window].ChildByID(serverOptionServerTabID).DrawData()
			if tab.Text() != "Team list" || tab.Tooltip() != "Show team members" {
				t.Errorf("Teams tab after language change = %q, %q", tab.Text(), tab.Tooltip())
			}
		})
	}
}
