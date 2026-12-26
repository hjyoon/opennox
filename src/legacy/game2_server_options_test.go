//go:build cgo

package legacy

import (
	"encoding/binary"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type serverOptionsMapTestServer struct {
	Server
	switchMap func(string)
}

func (s *serverOptionsMapTestServer) SwitchMap(name string) { s.switchMap(name) }

func TestServerOptionsApplySwitchesSelectedMap459150(t *testing.T) {
	setGameSettingsFixtureConnectionMode(t)
	oldIndex, oldListing := ActiveGameSettingsIndex_416580(), WOLGameListingUpdatePending_416650()
	t.Cleanup(func() {
		SetActiveGameSettingsIndex_62F17C(oldIndex)
		SetWOLGameListingUpdatePending_62F188(int32(oldListing))
	})
	core := server.NewHigh(nil, nil, strman.New())
	defer core.Close()
	region, free := alloc.MakeHigh([]byte{}, 320)
	defer free()
	defer pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
		World:  core,
		Region: unsafe.Pointer(&region[0]),
		Word: func(service int, _ int32) (uint32, bool) {
			if service == gameSettingsFlags4161E0 {
				return uint32(noxflags.GetGame()), true
			}
			return 0, true
		},
		Fill: func(_ int, output []byte) bool {
			clear(output)
			return true
		},
	})()
	active := unsafe.Slice((*byte)(selectGameSettingsRecord_4165D0(0)), GameSettingsRecordSizePE32)
	pending := unsafe.Slice((*byte)(selectGameSettingsRecord_4165D0(1)), GameSettingsRecordSizePE32)
	copy(pending[:9], "war03d")
	copy(pending[9:25], "Rules Host")
	binary.LittleEndian.PutUint16(pending[52:], uint16(noxflags.GameModeQuest))

	mapName := unsafe.Slice((*byte)(currentMapNamePtr_409B40()), 9)
	serverName := unsafe.Slice((*byte)(serverNamePtr_40A4C0()), 16)
	mapSuffix := unsafe.Slice((*byte)(g2ServerMemOff(0x587000, 131668)), 5)
	previousMap, previousName := slices.Clone(mapName), slices.Clone(serverName)
	previousSuffix := slices.Clone(mapSuffix)
	previousDirty := serverSettingsDirty_40A680()
	previousServer, previousWindow := GetServer, serverSharedWindows.options
	oldFlags := noxflags.GetGame()
	oldReportCount := statsReportedPlayerCount
	oldSetSlot := SetLegacyInputSlotFrame_416150
	questStats := memmap.Slice(0x5D4594, questStatsHeaderOffset_688DD8)[:questStatsSequenceOffset_6896BC+4-questStatsHeaderOffset_688DD8]
	oldQuestStats := slices.Clone(questStats)
	defer func() {
		copy(mapName, previousMap)
		copy(serverName, previousName)
		copy(mapSuffix, previousSuffix)
		setServerSettingsDirty_5D5360(previousDirty)
		GetServer, serverSharedWindows.options = previousServer, previousWindow
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		SetLegacyInputSlotFrame_416150 = oldSetSlot
		statsReportedPlayerCount = oldReportCount
		copy(questStats, oldQuestStats)
	}()
	noxflags.UnsetGame(noxflags.GameModeChat)
	serverSharedWindows.options = nil
	clear(mapName)
	copy(mapName, "war03a")
	copy(mapSuffix, ".map\x00")
	calls := 0
	questSequence := memmap.PtrUint32(0x5D4594, questStatsSequenceOffset_6896BC)
	statsSlot := 91
	SetLegacyInputSlotFrame_416150 = func(slot, value int) int {
		if slot != WOLStatsReportInputSlot || value != 0 || *questSequence != 8 {
			t.Fatalf("unexpected input slot reset %d=%d at Quest report %d", slot, value, *questSequence)
		}
		statsSlot = value
		return slot
	}
	bridge := &serverOptionsMapTestServer{Server: &playerTrackingLegacyServer425F10{srv: core}, switchMap: func(name string) {
		calls++
		if name != "war03d.map" {
			t.Errorf("map callback got %q, want war03d.map", name)
		}
		if !slices.Equal(active, pending) || ActiveGameSettingsIndex_416580() != 0 {
			t.Error("map callback must see the applied settings")
		}
		if GoStringP(serverNamePtr_40A4C0()) != "Rules Host" {
			t.Error("map callback must see the applied server name")
		}
		if ConnectionMode_43AF70() == 1 && (statsSlot != 0 || *questSequence != 8) {
			t.Error("map callback must follow the Westwood report and input slot reset")
		}
	}}
	GetServer = func() Server { return bridge }

	if result := sub_459150(); result != 0 || calls != 1 || ActiveGameSettingsIndex_416580() != 1 {
		t.Errorf("apply result=%d, map switches=%d, settings index=%d", result, calls, ActiveGameSettingsIndex_416580())
	}
	if statsSlot != 91 {
		t.Fatal("an unrelated connection mode reset the Westwood input slot")
	}

	SetConnectionMode_43AF50(1)
	noxflags.SetGame(noxflags.GameModeQuest)
	*questSequence = 7
	if result := sub_459150(); result != 0 || calls != 2 || statsSlot != 0 || *questSequence != 8 {
		t.Errorf("Westwood apply result=%d, maps=%d, input slot=%d, Quest report=%d", result, calls, statsSlot, *questSequence)
	}
}
