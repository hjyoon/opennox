package legacy

import (
	"encoding/binary"
	"slices"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type serverOptionsMapTestServer struct {
	Server
	switchMap func(string)
}

func (s *serverOptionsMapTestServer) SwitchMap(name string) { s.switchMap(name) }

func TestServerOptionsApplySwitchesSelectedMap459150(t *testing.T) {
	region, free := alloc.MakeHigh([]byte{}, 320)
	defer free()
	defer pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
		Region: unsafe.Pointer(&region[0]),
	})()
	active := unsafe.Slice((*byte)(selectGameSettingsRecord_4165D0(0)), gameSettingsRecordBytes4161E0)
	pending := unsafe.Slice((*byte)(selectGameSettingsRecord_4165D0(1)), gameSettingsRecordBytes4161E0)
	copy(pending[:9], "war03d")
	copy(pending[9:25], "Rules Host")
	binary.LittleEndian.PutUint16(pending[52:], uint16(noxflags.GameModeQuest))

	mapName := unsafe.Slice((*byte)(headSettingsMap409470()), 9)
	serverName := unsafe.Slice((*byte)(headSettingsName409470()), 16)
	mapSuffix := unsafe.Slice((*byte)(g2ServerMemOff(0x587000, 131668)), 5)
	previousMap, previousName := slices.Clone(mapName), slices.Clone(serverName)
	previousSuffix := slices.Clone(mapSuffix)
	previousDirty := headSettingsDirtyGet409470()
	previousServer, previousWindow := GetServer, serverSharedWindows.options
	chatMode := noxflags.HasGame(noxflags.GameModeChat)
	defer func() {
		copy(mapName, previousMap)
		copy(serverName, previousName)
		copy(mapSuffix, previousSuffix)
		headSettingsDirty409470(previousDirty)
		GetServer, serverSharedWindows.options = previousServer, previousWindow
		if chatMode {
			noxflags.SetGame(noxflags.GameModeChat)
		}
	}()
	noxflags.UnsetGame(noxflags.GameModeChat)
	serverSharedWindows.options = nil
	clear(mapName)
	copy(mapName, "war03a")
	copy(mapSuffix, ".map\x00")
	calls := 0
	bridge := &serverOptionsMapTestServer{switchMap: func(name string) {
		calls++
		if name != "war03d.map" {
			t.Errorf("map callback got %q, want war03d.map", name)
		}
		if !slices.Equal(active, pending) || gameSettingsDWORD4161E0(371688) != 0 {
			t.Error("map callback must see the applied settings")
		}
		if GoStringP(headSettingsName409470()) != "Rules Host" {
			t.Error("map callback must see the applied server name")
		}
	}}
	GetServer = func() Server { return bridge }

	if result := sub_459150(); result != 0 || calls != 1 || gameSettingsDWORD4161E0(371688) != 1 {
		t.Errorf("apply result=%d, map switches=%d, settings index=%d", result, calls, gameSettingsDWORD4161E0(371688))
	}
}
