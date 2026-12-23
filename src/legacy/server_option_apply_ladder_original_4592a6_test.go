package legacy

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionApplyLadderOriginal4592A6(t *testing.T) {
	// GAME.EXE ran the settings-copy and map transition path, with observers
	// on the time-limit callback, Westwood listing and map switch.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, RecordAtSwitch            string
			Connection                      int
			Game, FlagsAtSwitch, FlagsAfter noxflags.GameFlag
			AfterTime, AfterListing         *uint16
			NewGame                         uint8
			ActiveAfter                     int32
			Result                          int8
			Events                          []string
		}
	}
	raw, err := os.ReadFile("testdata/server_option_apply_ladder_original_4592a6.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Westwood ladder publication cases")
	}
	oldServer, oldRoot := GetServer, serverWindows.options
	oldQueue, oldGameres, oldRecords := QueueWestwoodRoundStart, ActiveWestwoodGameresServer, wolGameRecords_656254
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	oldFlags, oldDirty := noxflags.GetGame(), serverSettingsDirty_40A680()
	oldIndex, oldListing := ActiveGameSettingsIndex_416580(), WOLGameListingUpdatePending_416650()
	currentMap := (*[currentMapNameBufferBytes_85B420]byte)(currentMapNamePtr_409B40())
	pendingMap := (*[0x5D531C - 0x5D5310]byte)(pendingMapStemPointer_409B80())
	serverName := (*[serverNameBufferBytes_40A487]byte)(serverNamePtr_40A4C0())
	suffix := memmap.PtrT[[5]byte](0x587000, 0x5A7254-0x587000)
	questSelection := legacyQuestStateWord(QuestModeSelectionOffset_750454)
	scoreTable := memmap.PtrT[[6]uint16](0x5D4594, gameModeScoreLimitTableOffset_5D5334)
	oldCurrent, oldPending, oldName, oldSuffix, oldQuest, oldScores := *currentMap, *pendingMap, *serverName, *suffix, *questSelection, *scoreTable
	t.Cleanup(func() {
		GetServer, serverWindows.options = oldServer, oldRoot
		QueueWestwoodRoundStart, ActiveWestwoodGameresServer, wolGameRecords_656254 = oldQueue, oldGameres, oldRecords
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		setServerSettingsDirty_5D5360(oldDirty)
		SetActiveGameSettingsIndex_62F17C(oldIndex)
		SetWOLGameListingUpdatePending_62F188(int32(oldListing))
		*currentMap, *pendingMap, *serverName, *suffix, *questSelection, *scoreTable = oldCurrent, oldPending, oldName, oldSuffix, oldQuest, oldScores
	})
	serverWindows.options, ActiveWestwoodGameresServer, wolGameRecords_656254 = nil, nil, nil
	alloc.StrCopy(currentMap[:], "oldmap")
	alloc.StrCopy(pendingMap[:], "pending")
	alloc.StrCopy(suffix[:], ".map")
	*questSelection = 0
	scoreTable[gameModeRuleIndex_409A70(int16(noxflags.GameModeArena))] = 45

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			var region [0x200]byte
			var publicationDirty uint32
			var live *server.GameSettingsRecord
			t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
				Region: unsafe.Pointer(&region[0]),
				Dirty:  unsafe.Pointer(&publicationDirty),
				Word: func(service int, _ int32) (uint32, bool) {
					switch service {
					case gameSettingsFlags4161E0:
						return uint32(live.GameFlags), true
					case gameSettingsGameData4161E0:
						return uint32(live.ScoreLimit), true
					case gameSettingsModeByte4161E0:
						return uint32(live.TimeLimitMinutes), true
					}
					return 0, true
				},
				Fill: func(_ int, output []byte) bool {
					clear(output)
					return true
				},
				String: func(service int) (unsafe.Pointer, bool) {
					if service == gameSettingsServerName4161E0 {
						return serverNamePtr_40A4C0(), true
					}
					return unsafe.Pointer(&live.MapAndServerName[0]), true
				},
			}))
			live = (*server.GameSettingsRecord)(indexedGameSettingsRecord_416590(server.GameSettingsLiveRecordIndex))
			options := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(server.GameSettingsOptionsRecordIndex))
			options.SetMapName("forest")
			alloc.StrCopy(options.MapAndServerName[server.SettingsMapNameSize:], "Next Host")
			options.GameFlags = uint16(noxflags.GameModeArena | noxflags.GameClanLadder)
			options.ScoreLimit, options.TimeLimitMinutes, options.NewGame = 45, 5, tc.NewGame
			alloc.StrCopy(serverName[:], "Prior Host")
			SetConnectionMode_43AF50(tc.Connection)
			noxflags.ResetGame()
			noxflags.SetGame(tc.Game)

			var events []string
			QueueWestwoodRoundStart = func() bool {
				events = append(events, "listing")
				if tc.AfterListing != nil {
					live.GameFlags = *tc.AfterListing
				}
				return true
			}
			if tc.Connection != 1 {
				QueueWestwoodRoundStart = nil
			}
			GetServer = func() Server {
				return serverOptionMapProbe{
					updateTimeLimit: func(mode, minutes int) {
						events = append(events, fmt.Sprintf("time:%#x:%d", mode, minutes))
						if tc.AfterTime != nil {
							live.GameFlags = *tc.AfterTime
						}
					},
					switchMap: func(filename string) {
						events = append(events, "switch:"+filename)
						if got := noxflags.GetGame(); got != tc.FlagsAtSwitch {
							t.Errorf("game flags at map switch = %#x, want %#x", uint32(got), uint32(tc.FlagsAtSwitch))
						}
						wire := live.PE32Bytes()
						if got := hex.EncodeToString(wire[:]); got != tc.RecordAtSwitch {
							t.Errorf("live record at map switch = %s, want %s", got, tc.RecordAtSwitch)
						}
					},
				}
			}

			if got := finishServerOptionApply_459150(); got != tc.Result {
				t.Errorf("map apply returned %d, want %d", got, tc.Result)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("map transition events = %q, want %q", events, tc.Events)
			}
			if got := noxflags.GetGame(); got != tc.FlagsAfter || ActiveGameSettingsIndex_416580() != tc.ActiveAfter {
				t.Errorf("final flags and settings index = %#x, %d, want %#x, %d", uint32(got),
					ActiveGameSettingsIndex_416580(), uint32(tc.FlagsAfter), tc.ActiveAfter)
			}
		})
	}
}
