package legacy

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionControlsOriginal457B60(t *testing.T) {
	// GAME.EXE ran the settings refresh, rule defaults and GUI tree
	// operations, with observers at widget messages and rule-file reads.
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		ModeRules     [6]uint32
		MapCatalog    []struct {
			Name             string
			Minimum, Maximum uint8
			Flags            uint32
		}
		Cases []struct {
			Name, SwapOn, Settings, ReplaceMapOn, ReplacementMap string
			Flags                                                noxflags.GameFlag
			Gameplay                                             noxflags.GameplayFlag
			Connection                                           int
			GameMode                                             uint16
			Private, ReplaceOptions, PacketRefresh               bool
			Result                                               int32
			Events                                               []string
			State                                                map[string]uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_option_controls_original_457b60.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Gameplay Controls refresh fixtures")
	}
	t.Chdir(t.TempDir())
	useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, fixture.Strings))

	rootBefore, childrenBefore, nameEntryBefore := serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84
	headBefore := mapListHead_748308
	mapToFlagsBefore := Nox_mapToGameFlags
	head, releaseHead := alloc.NewHigh(intrusiveListNode425760{})
	t.Cleanup(releaseHead)
	empty, releaseEmpty := alloc.NewHigh(intrusiveListNode425760{})
	t.Cleanup(releaseEmpty)
	flagsBefore, gameplayBefore := noxflags.GetGame(), noxflags.GetGamePlay()
	connectionBefore, internetBefore := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	mapMode := memmap.PtrUint32(0x5D4594, serverOptionMapModeOffset_6D3DAC)
	spells, weapons, armor := serverSpellFilterMask_6D3984(), serverWeaponFilterMask_6D3960(), serverArmorFilterMask_6D3964()
	mapModeBefore, spellsBefore, weaponsBefore, armorBefore := *mapMode, *spells, *weapons, *armor
	score := memmap.PtrT[[6]uint16](0x5D4594, gameModeScoreLimitTableOffset_5D5334)
	time := memmap.PtrT[[6]uint8](0x5D4594, GameModeTimeLimitMinutesOffset_5D5340)
	modeRules := memmap.PtrT[[6]uint32](0x587000, 0x588260-0x587000)
	serverName := (*[serverNameBufferBytes_40A487]byte)(serverNamePtr_40A4C0())
	scoreBefore, timeBefore, modeRulesBefore, serverNameBefore := *score, *time, *modeRules, *serverName
	activeBefore := ActiveGameSettingsIndex_416580()
	settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex))
	options := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	settingsBefore, optionsBefore := *settings, *options
	t.Cleanup(func() {
		serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84 = rootBefore, childrenBefore, nameEntryBefore
		mapListHead_748308 = headBefore
		Nox_mapToGameFlags = mapToFlagsBefore
		SetConnectionMode_43AF50(int(connectionBefore))
		SetInternetGameFlag_85B7B0(internetBefore)
		noxflags.ResetGame()
		noxflags.SetGame(flagsBefore)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(gameplayBefore)
		*mapMode, *spells, *weapons, *armor = mapModeBefore, spellsBefore, weaponsBefore, armorBefore
		*score, *time, *modeRules, *serverName = scoreBefore, timeBefore, modeRulesBefore, serverNameBefore
		*settings, *options = settingsBefore, optionsBefore
		selectGameSettingsRecord_4165D0(activeBefore)
	})
	mapListHead_748308 = head
	intrusiveListClear425760(mapListHead_748308)
	intrusiveListClear425760(empty)
	for _, item := range fixture.MapCatalog {
		entry, release := alloc.NewHigh(Nox_map_list_item{})
		*entry = Nox_map_list_item{
			Available: 1, MapModeFlags: item.Flags,
			MinRecommendedPlayers: item.Minimum, MaxRecommendedPlayers: item.Maximum,
		}
		t.Cleanup(release)
		alloc.StrCopyZero(entry.Name[:], item.Name)
		InitMapListEntry_425770(entry)
		InsertMapListEntry_4D0760(entry)
	}
	Nox_mapToGameFlags = func(flags int) noxflags.GameFlag {
		if flags != 0x0c {
			t.Errorf("unexpected catalog map flags %#x", flags)
		}
		return noxflags.GameModeArena | noxflags.GameModeCTF
	}
	*score, *time = [6]uint16{61, 62, 63, 64, 65, 66}, [6]uint8{11, 12, 13, 14, 15, 16}
	*modeRules = fixture.ModeRules
	alloc.StrCopyZero(serverName[:], "Lobby Host")

	observed := map[uint]string{
		10110: "count", serverOptionNameEntryID: "name", serverOptionMapCaptionID: "map",
		serverOptionScoreLimitID: "score", serverOptionTimeLimitID: "time",
		serverOptionModeButtonID: "mode", serverOptionLadderLabelID: "ladder",
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(tc.Gameplay)
			SetConnectionMode_43AF50(tc.Connection)
			SetInternetGameFlag_85B7B0(0)
			selectGameSettingsRecord_4165D0(server.GameSettingsLiveRecordIndex)
			*settings, *options = server.GameSettingsRecord{}, server.GameSettingsRecord{}
			settings.SetMapName("inferno")
			copy(settings.MapAndServerName[server.SettingsMapNameSize:], "Game Host")
			settings.GameFlags, settings.ScoreLimit, settings.TimeLimitMinutes = tc.GameMode, 532, 17
			if settings.GameFlags == 0 {
				settings.GameFlags = uint16(noxflags.GameModeArena)
			}
			if tc.Private {
				settings.GameFlags |= 0x8000
			}
			options.SetMapName("arena")
			options.GameFlags = uint16(noxflags.GameModeCTF)
			traceMapSelection := tc.ReplaceMapOn != ""
			mapListHead_748308 = empty
			if traceMapSelection {
				mapListHead_748308 = head
			}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			windows := make(map[string]map[uint]*gui.Window)
			var events []string
			var rows []string
			selected := int32(-1)
			for _, role := range []string{"a", "b"} {
				controls := make(map[uint]*gui.Window)
				windows[role] = controls
				newControl := func(parent, id uint) {
					flags := gui.StatusEnabled
					if id == serverOptionLadderLabelID {
						flags |= gui.StatusHidden
					}
					win := g.NewWindowRaw(controls[parent], flags, 0, 0, 50, 50, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
						word, _ := ev.EventArgsC()
						var phase, detail string
						var reply gui.WindowEventResp
						switch ev.EventCode() {
						case gui.EventListClear:
							phase = "clear"
							rows, selected = nil, -1
						case gui.EventListAddText:
							phase = fmt.Sprintf("add-%d", len(rows))
							row := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(word)))
							rows = append(rows, row)
							detail = ":" + row
						case gui.EventListSetSelection:
							if word < uintptr(len(rows)) {
								selected = int32(word)
							}
							if traceMapSelection {
								phase = fmt.Sprintf("select-%d", word)
							}
						case gui.EventListScrollToRow:
							if traceMapSelection {
								phase = fmt.Sprintf("scroll-%d", word)
							}
						case gui.EventListGetSelection:
							if traceMapSelection {
								phase = "selection"
							}
							reply = gui.RawEventResp(uintptr(uint32(selected)))
						case gui.EventListGetItemText:
							if word >= uintptr(len(rows)) {
								t.Fatalf("row %d outside list of %d entries", word, len(rows))
							}
							phase = fmt.Sprintf("row-%d", word)
							reply = gui.RawEventResp(uintptr(unsafe.Pointer(alloc.InternCString16(rows[word]))))
						case gui.EventEntrySetText, gui.EventStaticTextSetText:
							phase = observed[id]
							if phase != "" {
								detail = ":" + alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(word)))
							}
						}
						if phase == "" {
							return reply
						}
						events = append(events, role+":"+phase+detail)
						if phase == tc.ReplaceMapOn {
							target := settings
							if tc.ReplaceOptions {
								target = options
							}
							target.SetMapName(tc.ReplacementMap)
						}
						if role+":"+phase == tc.SwapOn {
							serverWindows.options = windows["b"][0]
							serverOptionChildren.teamSettingsPanel_6D3D80 = windows["b"][10199]
						}
						return reply
					})
					win.SetID(id)
					controls[id] = win
				}
				newControl(0, 0)
				for _, id := range []uint{10110, 10117, 10118, 10122, 10153, 10161, 10183, 10197, 10199,
					serverOptionNameEntryID, serverOptionMapListID, serverOptionMapCaptionID, serverOptionModeButtonID, serverOptionLadderLabelID} {
					newControl(0, id)
				}
				for _, id := range []uint{10152, serverOptionScoreLimitID, serverOptionTimeLimitID, serverOptionResetRulesButtonID} {
					newControl(10197, id)
				}
				for id := uint(10330); id <= 10333; id++ {
					newControl(10199, id)
				}
			}
			first := windows["a"]
			serverWindows.options, serverOptionsNameEntry_6D3D84 = first[0], first[serverOptionNameEntryID]
			serverOptionChildren = serverOptionWindowChildren{
				mapList_6D3D74: first[serverOptionMapListID], mapListPanel_6D3D78: first[10183],
				matchSettingsPanel_6D3D7C: first[10197], teamSettingsPanel_6D3D80: first[10199],
				scoreLimitEntry_6D3D88: first[serverOptionScoreLimitID], timeLimitEntry_6D3D8C: first[serverOptionTimeLimitID],
				generalGameOptionsPanel_6D3D9C: first[10153],
			}
			var result int32
			if tc.PacketRefresh {
				result = refreshServerOptionsFromRecord_459C30()
			} else {
				result = refreshServerOptionControls_457B60(settings)
			}
			if result != tc.Result {
				t.Errorf("refresh returned %d, want %d", result, tc.Result)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("messages = %q, want %q", events, tc.Events)
			}
			for role, controls := range windows {
				for id, win := range controls {
					key := fmt.Sprintf("%s:%d", role, id)
					if want, ok := tc.State[key]; ok {
						state := uint32(win.Flags&(gui.StatusEnabled|gui.StatusHidden)) | uint32(win.DrawData().StateFlags&4)
						if state != want {
							t.Errorf("%s window state = %#x, want %#x", key, state, want)
						}
					}
				}
			}
			firstBytes, secondBytes := settings.PE32Bytes(), options.PE32Bytes()
			records := hex.EncodeToString(firstBytes[:]) + hex.EncodeToString(secondBytes[:])
			if records != tc.Settings {
				t.Errorf("settings = %s, want %s", records, tc.Settings)
			}
		})
	}
}
