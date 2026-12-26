package legacy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerRulesPublicationMatchesGAMEEXE43E3B5(t *testing.T) {
	type observation struct {
		Action         string
		Dirty, General uint32
	}
	var fixture struct {
		Executable      string `json:"game_exe_sha256"`
		Initializations []struct{ Rate, Next uint32 }
		Cases           []struct {
			Name                 string
			Flags                noxflags.GameFlag
			OptionsOpen          bool `json:"options_open"`
			Menu, General, Dirty uint32
			Frame, Next, Rate    uint32
			DirtyAfter           uint32 `json:"dirty_after"`
			GeneralAfter         uint32 `json:"general_after"`
			NextAfter            uint32 `json:"next_after"`
			FrameDuringWOL       uint32 `json:"frame_during_wol"`
			RateDuringWOL        uint32 `json:"rate_during_wol"`
			Trace                []observation
		}
	}
	data, err := os.ReadFile("testdata/server_rules_publication_original_43e3b5.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Executable != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(fixture.Initializations) != 4 || len(fixture.Cases) != 18 {
		t.Fatal("unexpected GAME.EXE server rules publication reference")
	}

	for _, tc := range fixture.Initializations {
		t.Run(fmt.Sprintf("initial rate %d", tc.Rate), func(t *testing.T) {
			s := &server.Server{}
			s.SetTickRate(tc.Rate)
			s.SetFrame(1234)
			s.NextServerRulesPublishFrame_69BAA4 = 0xa1b1c1d1
			InitServerRulesPublishFrame_43E299(s)
			if got := s.NextServerRulesPublishFrame_69BAA4; got != tc.Next {
				t.Fatalf("initial publication frame %d, original %d", got, tc.Next)
			}
		})
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			world := useServerGUISettingsTestQueue(t)
			player := world.Players.ByIndRaw(1)
			player.Active, player.PlayerInd = 1, 1
			setImportantRecipientMaskC(1 << 1)

			oldFlags, oldTimer := noxflags.GetGame(), matchTimerEnabledNative_40A220()
			oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
			oldDirty, oldGeneral := ServerOptionsDirty_459D60(), ServerSettingsDirty_40A680()
			oldPublished := lastPublishedServerGUISettings_751FE2
			oldRoot, oldName, oldChildren := serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren
			questMode := legacyQuestStateWord(QuestModeSelectionOffset_750454)
			savedQuestMode := *questMode
			options := clientSettingsRecordBytes(world, server.GameSettingsOptionsRecordIndex)
			oldOptions := bytes.Clone(options)
			t.Cleanup(func() {
				noxflags.ResetGame()
				setMatchTimerEnabledNative_40A1F0(oldTimer)
				noxflags.SetGame(oldFlags)
				SetConnectionMode_43AF50(int(oldMode))
				SetInternetGameFlag_85B7B0(oldInternet)
				SetServerOptionsDirty_459D50(oldDirty)
				setServerSettingsDirty_5D5360(int32(oldGeneral))
				lastPublishedServerGUISettings_751FE2 = oldPublished
				serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren = oldRoot, oldName, oldChildren
				*questMode = savedQuestMode
				copy(options, oldOptions)
			})
			noxflags.ResetGame()
			setMatchTimerEnabledNative_40A1F0(0)
			noxflags.SetGame(tc.Flags)
			SetConnectionMode_43AF50(1)
			SetServerOptionsDirty_459D50(int(int32(tc.Dirty)))
			setServerSettingsDirty_5D5360(int32(tc.General))
			clear(lastPublishedServerGUISettings_751FE2[:])
			clear(options)
			*questMode = 0
			serverWindows.options = nil

			var trace []observation
			observe := func(action string) {
				trace = append(trace, observation{action, uint32(ServerOptionsDirty_459D60()), uint32(ServerSettingsDirty_40A680())})
			}
			generalObserved := false
			gameFrameHook = func() uint32 {
				if !generalObserved && ServerSettingsDirty_40A680() != 0 {
					generalObserved = true
					observe("general settings")
				}
				return world.Frame()
			}

			if tc.OptionsOpen {
				g := gui.NewHigh(nil)
				t.Cleanup(g.DestroyAll)
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 80, 80, nil)
				serverWindows.options = root
				g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 16, 16, nil).SetID(10122)
				name := alloc.InternCString16("Round settings")
				empty := alloc.InternCString16("")
				serverOptionsNameEntry_6D3D84 = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 16, 16, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					if ev.EventCode() == gui.EventEntryGetData {
						observe("gui settings")
						return gui.RawEventResp(uintptr(unsafe.Pointer(name)))
					}
					return nil
				})
				entry := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 16, 16, func(_ *gui.Window, _ gui.WindowEvent) gui.WindowEventResp {
					return gui.RawEventResp(uintptr(unsafe.Pointer(empty)))
				})
				serverOptionChildren.scoreLimitEntry_6D3D88, serverOptionChildren.timeLimitEntry_6D3D8C = entry, entry
				serverOptionChildren.mapList_6D3D74 = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 16, 16, func(_ *gui.Window, _ gui.WindowEvent) gui.WindowEventResp {
					return gui.RawEventResp(0xffffffff)
				})
			}

			// Isolate the published record, then observe both refresh calls.
			// The WOL publisher refreshes once more after copying the live record pointer.
			var region [512]byte
			var publicationDirty uint32
			refreshes := 0
			pop := pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
				Region: unsafe.Pointer(&region[0]), Dirty: unsafe.Pointer(&publicationDirty),
				Word: func(service int, _ int32) (uint32, bool) {
					if service == gameSettingsPlayerCount4161E0 {
						if refreshes == 0 {
							observe("refresh published settings")
						} else {
							observe("publish WOL rules")
							if tc.FrameDuringWOL != 0 {
								world.SetFrame(tc.FrameDuringWOL)
								world.SetTickRate(tc.RateDuringWOL)
							}
						}
						refreshes++
					}
					return 0, true
				},
				Fill: func(_ int, out []byte) bool { clear(out); return true },
			})
			defer pop()

			world.SetFrame(tc.Frame)
			world.SetTickRate(tc.Rate)
			world.NextServerRulesPublishFrame_69BAA4 = tc.Next
			PublishPendingServerSettings_43E3B5(world, tc.Menu != 0)
			if dirty, general, next := uint32(ServerOptionsDirty_459D60()), uint32(ServerSettingsDirty_40A680()), world.NextServerRulesPublishFrame_69BAA4; dirty != tc.DirtyAfter || general != tc.GeneralAfter || next != tc.NextAfter {
				t.Errorf("dirty %#x, general %#x, deadline %#x, original %#x, %#x, %#x", dirty, general, next, tc.DirtyAfter, tc.GeneralAfter, tc.NextAfter)
			}
			if !slices.Equal(trace, tc.Trace) {
				t.Errorf("publication trace %v, original %v", trace, tc.Trace)
			}

			var want, sent []netmsg.Op
			for _, call := range tc.Trace {
				switch call.Action {
				case "general settings":
					want = append(want, netmsg.MSG_GAME_SETTINGS, netmsg.MSG_GAME_SETTINGS_2)
				case "gui settings":
					want = append(want, netmsg.MSG_UPDATE_GUI_GAME_SETTINGS)
				}
			}
			for packet := importantQueue.last; packet != nil; packet = packet.prev {
				sent = append(sent, netmsg.Op(packet.payload[0]))
			}
			if !slices.Equal(sent, want) {
				t.Errorf("queued messages %v, want %v", sent, want)
			}
		})
	}
}
