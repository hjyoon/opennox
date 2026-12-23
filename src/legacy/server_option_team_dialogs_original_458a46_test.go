package legacy

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionTeamDialogsOriginal458A46(t *testing.T) {
	type dialog struct {
		Parent, Title, Message string
		Flags                  gui.DialogFlags
		Callback               bool
	}
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		Cases         []struct {
			Name, Missing, ReplaceAt string
			Flags                    noxflags.GameFlag
			Gameplay                 noxflags.GameplayFlag
			Mode, CopiedMode         uint16
			Count                    int
			Modal                    *dialog
			Result                   int32
			Events                   []string
		}
	}
	raw, err := os.ReadFile("testdata/server_option_team_dialogs_original_458a46.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Gameplay Controls team dialog cases")
	}

	savedRoot, savedNameEntry, savedChildren := serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren
	savedSound, savedModal, savedFont := ClientPlaySoundSpecial, OpenModalDialog_449A10, SetModalDialogFont_44A360
	savedQueue := QueueWestwoodRoundStart
	savedMode, savedInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	savedFlags, savedGameplay, savedDirty := noxflags.GetGame(), noxflags.GetGamePlay(), serverSettingsDirty_40A680()
	options := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	live := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex))
	savedOptions, savedLive, savedIndex := *options, *live, activeGameSettingsIndex_416580()
	name := (*[serverNameBufferBytes_40A487]byte)(serverNamePtr_40A4C0())
	currentMap := (*[currentMapNameBufferBytes_85B420]byte)(currentMapNamePtr_409B40())
	suffix := memmap.PtrT[[5]byte](0x587000, 0x5A7254-0x587000)
	const title = "Confirm teams"
	titleBuffer := memmap.PtrT[[len(title) + 1]uint16](0x5D4594, 0x6D3DB4-0x5D4594)
	savedName, savedMap, savedSuffix, savedTitle := *name, *currentMap, *suffix, *titleBuffer
	t.Cleanup(func() {
		serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren = savedRoot, savedNameEntry, savedChildren
		ClientPlaySoundSpecial, OpenModalDialog_449A10, SetModalDialogFont_44A360 = savedSound, savedModal, savedFont
		QueueWestwoodRoundStart = savedQueue
		SetConnectionMode_43AF50(int(savedMode))
		SetInternetGameFlag_85B7B0(savedInternet)
		noxflags.ResetGame()
		noxflags.SetGame(savedFlags)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(savedGameplay)
		setServerSettingsDirty_5D5360(savedDirty)
		*options, *live = savedOptions, savedLive
		selectGameSettingsRecord_4165D0(savedIndex)
		*name, *currentMap, *suffix, *titleBuffer = savedName, savedMap, savedSuffix, savedTitle
	})
	QueueWestwoodRoundStart = nil
	SetConnectionMode_43AF50(0)
	alloc.StrCopy(currentMap[:], "castle")
	alloc.StrCopy(suffix[:], ".map")
	alloc.StrCopy16(titleBuffer[:], title)

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(tc.Gameplay)
			*live = server.GameSettingsRecord{}
			*options = server.GameSettingsRecord{ScoreLimit: uint16(gameModeScoreLimit_40A020(int16(tc.Mode)))}
			selectGameSettingsRecord_4165D0(server.GameSettingsOptionsRecordIndex)

			catalog := maps.Clone(fixture.Strings)
			delete(catalog, tc.Missing)
			world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			world.Teams.ActiveCnt = tc.Count
			world.Printer = console.NewMultiPrinter()
			teamRuntime := teamEntriesDefaults417CF0
			teamRuntime.AddRosterTeam = func(*server.Team) {}
			teamRuntime.Send = func(unsafe.Pointer, int) {}
			t.Cleanup(pushTeamEntriesRuntime417CF0(&teamRuntime))

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, serverOptionEventCallback)
			replacement := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			serverWindows.options = root
			newChild := func(id uint, event gui.WindowFunc) *gui.Window {
				child := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, event)
				child.SetID(id)
				return child
			}
			button := newChild(serverOptionGoButtonID, nil)
			newChild(10122, nil)
			mode := newChild(serverOptionModeButtonID, nil)
			mode.DrawData().SetText(Nox_xxx_guiServerOptionsGetGametypeName_4573C0(noxflags.GameFlag(tc.Mode)))

			var events []string
			var readDone bool
			entry := func(text string, recordRead bool) *gui.Window {
				wide := alloc.InternCString16(text)
				return newChild(0, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() != gui.EventEntryGetData {
						return nil
					}
					if recordRead {
						events = append(events, "read settings")
					}
					return gui.RawEventResp(uintptr(unsafe.Pointer(wide)))
				})
			}
			serverOptionsNameEntry_6D3D84 = entry("Host", true)
			serverOptionChildren.scoreLimitEntry_6D3D88 = entry("", false)
			serverOptionChildren.timeLimitEntry_6D3D8C = entry("", false)
			row := alloc.InternCString16("forest\t2-4")
			serverOptionChildren.mapList_6D3D74 = newChild(serverOptionMapListID, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventListGetItemText {
					// The original test's readback observer supplies the private bit
					// directly. The Go dropdown caption only supplies the base mode.
					options.GameFlags |= tc.Mode &^ uint16(noxflags.GameModeMask)
					readDone = true
					return gui.RawEventResp(uintptr(unsafe.Pointer(row)))
				}
				return nil
			})

			var got *dialog
			var readsAfterSettings int
			probe := serverOptionMapProbe{
				Server:          GetServer(),
				updateTimeLimit: func(int, int) {},
				switchMap: func(filename string) {
					if filename != "forest.map" {
						t.Errorf("switched to map %q, want forest.map", filename)
					}
					events = append(events, "apply")
					serverWindows.options = nil
				},
			}
			GetServer = func() Server {
				if readDone && tc.Modal != nil && got == nil {
					readsAfterSettings++
					// The first access reads the team count. The original
					// replacement cases change the parent during the first lookup.
					if readsAfterSettings > 1 {
						events = append(events, "lookup")
					}
					if readsAfterSettings == 2 && tc.ReplaceAt != "" {
						serverWindows.options = replacement
					}
				}
				return probe
			}
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				events = append(events, fmt.Sprintf("sound:%d:%d", id, volume))
			}
			OpenModalDialog_449A10 = func(parent *gui.Window, title, message string, flags gui.DialogFlags, confirm, cancel func()) {
				parents := map[*gui.Window]string{root: "a", replacement: "b"}
				got = &dialog{parents[parent], title, message, flags, confirm != nil}
				if cancel != nil {
					t.Error("team dialog has an unexpected cancel callback")
				}
				if live.GameFlags != tc.CopiedMode {
					t.Errorf("live mode at dialog = %#x, want %#x", live.GameFlags, tc.CopiedMode)
				}
				events = append(events, "show dialog")
			}
			SetModalDialogFont_44A360 = func(font int) { events = append(events, fmt.Sprintf("font:%d", font)) }

			event := gui.AsWindowPointerEvent(gui.EventControlActivated, button.C(), 0)
			if result := int32(root.DispatchWindowMessage(event).EventRespC()); result != tc.Result {
				t.Errorf("Go button returned %d, want %d", result, tc.Result)
			}
			if (got == nil) != (tc.Modal == nil) || got != nil && *got != *tc.Modal {
				t.Errorf("dialog = %+v, want %+v", got, tc.Modal)
			}
			if live.GameFlags != tc.CopiedMode {
				t.Errorf("live game mode = %#x, want %#x", live.GameFlags, tc.CopiedMode)
			}
			wantEvents := slices.Clone(tc.Events)
			for i, event := range wantEvents {
				if strings.HasPrefix(event, "lookup:") {
					wantEvents[i] = "lookup"
				}
			}
			if !slices.Equal(events, wantEvents) {
				t.Errorf("Go button events = %q, want %q", events, wantEvents)
			}
		})
	}
}
