package legacy

import (
	"runtime"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

type questDepartureTestHost struct {
	disconnectMatchTestHost
	maps    []string
	deleted *server.Object
}

func (h *questDepartureTestHost) SwitchMap(name string)                     { h.maps = append(h.maps, name) }
func (h *questDepartureTestHost) DelayedDelete(unit *server.Object)         { h.deleted = unit }
func (*questDepartureTestHost) Nox_script_event_playerLeave(*server.Player) {}
func (*questDepartureTestHost) ClearQuestShopSessionNative510E20(int) bool  { return true }

func TestPlayerDisconnectAdvancesOnlyTheActiveQuest4DEA14(t *testing.T) {
	InitBlobData()
	oldServer, oldWallCleanup := GetServer, ClearMagicWallRecipientBits_4FF990
	oldTicks, oldFrame := PlatformTicks, gameFrameHook
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	transition := unsafe.Slice(questTransitionMapBuffer_4E8E50(), 32)
	oldMap := [32]byte(transition)
	t.Cleanup(func() {
		GetServer, ClearMagicWallRecipientBits_4FF990 = oldServer, oldWallCleanup
		PlatformTicks, gameFrameHook = oldTicks, oldFrame
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
		copy(transition, oldMap[:])
	})
	SetConnectionMode_43AF50(2)
	PlatformTicks = func() uint64 { return 1000 }
	ClearMagicWallRecipientBits_4FF990 = func(uint32) {}
	const mapName = "g_crypts"
	storeQuestNextMap4E9090(mapName)
	newHost := func(flags noxflags.GameFlag) *questDepartureTestHost {
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		world.SetTickRate(30)
		world.GameFlags.Flags_5D53A4 = flags | noxflags.GameHost
		world.ConnectionMode_59C56C = 2
		world.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
		survivor := disconnectMatchTestPlayer(world, 7, 0)
		survivor.QuestParticipation = 1
		unit := survivor.PlayerUnit
		unit.UpdateDataPlayer().QuestExit = &server.Object{}
		t.Cleanup(func() { runtime.KeepAlive(unit) })
		return &questDepartureTestHost{disconnectMatchTestHost: disconnectMatchTestHost{world: world}}
	}
	active := newHost(noxflags.GameModeQuest)
	other := newHost(noxflags.GameModeArena)
	GetServer = func() Server { return active }
	gameFrameHook = active.world.Frame
	defer noxflags.BindGameFlagState(&active.world.GameFlags, &active.world.ServerRuleWords().Dirty_5D5360)()

	for _, host := range []*questDepartureTestHost{other, active} {
		const leaving = 8
		departing := disconnectMatchTestPlayer(host.world, leaving, 0)
		unit := departing.PlayerUnit
		packets := ImportantPacketQueue{world: host.world}
		ReleaseDisconnectedPlayerInWorld_4DE7C0(host, &packets, leaving)
		packets.ReleaseOwned()
		if host.deleted != unit || departing.PlayerUnit != nil {
			t.Error("leaving player was not removed")
		}
	}
	if len(other.maps) != 0 {
		t.Errorf("Arena departure switched to a Quest map: %v", other.maps)
	}
	if !slices.Equal(active.maps, []string{mapName}) {
		t.Errorf("Quest departure switched to %v, want %q once", active.maps, mapName)
	}
}
