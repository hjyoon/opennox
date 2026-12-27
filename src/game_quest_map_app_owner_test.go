package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestOtherMapLoadPreservesTheAppsQuestRecovery(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousData := noxServer, datapath.Data()
	previousRecovery := legacy.QuestObserverRecoveryAfterFrame()
	for _, addr := range []uintptr{0x5D5354, 0x5D5364, 0x5D5328, 0x5D4B04} {
		cell := memmap.PtrUint32(0x5D4594, addr-0x5D4594)
		previous := *cell
		t.Cleanup(func() { *cell = previous })
	}
	t.Cleanup(func() {
		noxServer = previousServer
		datapath.SetData(previousData)
		legacy.SetQuestObserverRecoveryFrame_4D7140(previousRecovery)
	})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), []byte("SuddenDeathLifeTime: 45\n"), 0600); err != nil {
		t.Fatal(err)
	}
	datapath.SetData(dir)
	newWorld := func() *Server {
		world := &Server{Server: server.New(nil, nil, nil)}
		t.Cleanup(world.Server.Close)
		if err := world.Balance.Read(); err != nil {
			t.Fatal(err)
		}
		return world
	}
	active, other := newWorld(), newWorld()
	noxServer = active
	active.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	other.GameFlags.Flags_5D53A4 = noxflags.GameModeQuest
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	legacy.SetQuestObserverRecoveryFrame_4D7140(0x2345)
	other.SetTickRate(30)
	other.SetFrame(0x1240)
	other.finishLoadedServerMap_4D1F94()
	if got := legacy.QuestObserverRecoveryAfterFrame(); got != 0x2345 {
		t.Errorf("another map changed the app's Quest recovery frame to %#x", got)
	}
	if got := other.QuestObserverRecoveryAfterFrame_750444; got != 0x125e {
		t.Errorf("other Quest map recovery frame = %#x, want %#x", got, 0x125e)
	}
	other.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	other.finishLoadedServerMap_4D1F94()
	if got := other.QuestObserverRecoveryAfterFrame_750444; got != 0 {
		t.Errorf("other Arena map retained a Quest recovery frame of %#x", got)
	}
	active.finishLoadedServerMap_4D1F94()
	if got := legacy.QuestObserverRecoveryAfterFrame(); got != 0 {
		t.Errorf("the active Arena map left a Quest recovery frame of %#x", got)
	}
}
