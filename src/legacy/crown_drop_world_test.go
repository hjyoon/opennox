package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestCrownDropChoosesPickupTargetInItsMatch4ED5E0(t *testing.T) {
	InitBlobData()
	oldServer := GetServer
	t.Cleanup(func() { GetServer = oldServer })
	newMatch := func() *server.Server {
		world := server.New(nil, console.NewMultiPrinter(), strman.New())
		t.Cleanup(world.Close)
		if !world.Objs.Init(2) {
			t.Fatal("initialize Crown and carrier")
		}
		world.SetFrame(100)
		world.ExtServer = disconnectMatchTestHost{world: world}
		return world
	}
	active, match := newMatch(), newMatch()
	GetServer = func() Server { return disconnectMatchTestHost{world: active} }
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	match.GameFlags.Flags_5D53A4 = noxflags.GameModeKOTR
	active.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
	match.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams

	carrier := match.Objs.NewObject(&server.ObjectType{})
	crown := match.Objs.NewObject(&server.ObjectType{})
	if carrier == nil || crown == nil {
		t.Fatal("allocate Crown and carrier")
	}
	update := &server.CrownUpdateData{}
	crown.UpdateData = unsafe.Pointer(update)
	crown.TeamVal.ID = 2
	team := match.Teams.GetOrCreate(2)
	first, second := disconnectMatchTestPlayer(match, 7, 0).PlayerUnit, disconnectMatchTestPlayer(match, 8, 0).PlayerUnit
	first.UpdateDataPlayer().CrownPickupFrame = 40
	second.UpdateDataPlayer().CrownPickupFrame = 80
	match.Teams.AttachObject(first.TeamPtr(), team.ID())
	match.Teams.AttachObject(second.TeamPtr(), team.ID())
	point := &types.Pointf{}
	if result := DropCrown_4ED5E0(carrier, crown, point); result != 0 || update.PickupTarget != first {
		t.Errorf("Crown drop result %d and pickup target %p, want no drop and %p", result, update.PickupTarget, first)
	}

	active.GameFlags.Flags_5D53A4 = noxflags.GameModeKOTR
	match.GameFlags.GameplayFlags_654D60 = 0
	update.PickupTarget = nil
	if result := DropCrown_4ED5E0(carrier, crown, point); result != 0 || update.PickupTarget != nil {
		t.Errorf("Crown changed pickup target to %p while teams were disabled", update.PickupTarget)
	}
	runtime.KeepAlive(first)
	runtime.KeepAlive(second)
}
