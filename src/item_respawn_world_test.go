package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestMapCleanupKeepsTheOtherWorldsItemRespawns(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	handles.Init()
	t.Cleanup(handles.Release)
	priorServer := noxServer
	t.Cleanup(func() { noxServer = priorServer })

	active, departing := NewServer(nil, noxConsole, strman.New()), NewServer(nil, noxConsole, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(departing.Close)
	noxServer = active
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	departing.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()

	for _, s := range []*Server{active, departing} {
		s.Map.Init()
		t.Cleanup(s.Map.Free)
		if s.Walls.Init() == 0 {
			t.Fatal("could not initialize wall grid")
		}
		t.Cleanup(s.Walls.Free)
	}
	if legacy.Nox_xxx_allocItemRespawnArray_4ECA60() == 0 {
		t.Fatal("could not initialize the item respawn registry")
	}
	active.SetTickRate(20)
	active.SetFrame(40)
	spawn := types.Ptf(150, 175)
	pickup := placeRespawnTestPickup(t, active, spawn)
	legacy.UpdateItemRespawns_4EC720()

	departing.clearDepartingMapServices_4D14DD()

	active.SetFrame(639)
	legacy.UpdateItemRespawns_4EC720()
	if active.Objs.FirstPending() != nil {
		t.Error("pickup respawned before the 30-second delay")
	}
	active.SetFrame(640)
	legacy.UpdateItemRespawns_4EC720()
	replacement := active.Objs.FirstPending()
	if replacement == nil || replacement == pickup || replacement.TypeInd != pickup.TypeInd || replacement.WorldPosition != spawn {
		t.Fatalf("active pickup respawn after another world's cleanup = %p", replacement)
	}

	// Start a pickup in the other world while the active app runs Quest at another frame and FPS.
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
	active.SetTickRate(50)
	active.SetFrame(500_000)
	if departing.ItemRespawns().Init_4ECA60() == 0 {
		t.Fatal("could not initialize the other world's respawn registry")
	}
	departing.SetTickRate(10)
	departing.SetFrame(100)
	otherSpawn := types.Ptf(200, 225)
	otherPickup := placeRespawnTestPickup(t, departing, otherSpawn)
	legacy.UpdateItemRespawnsInServer_4EC720(departing)
	departing.SetFrame(399)
	legacy.UpdateItemRespawnsInServer_4EC720(departing)
	if departing.Objs.FirstPending() != nil {
		t.Error("the other world's pickup respawned before its deadline")
	}
	departing.SetFrame(400)
	legacy.UpdateItemRespawnsInServer_4EC720(departing)
	otherReplacement := departing.Objs.FirstPending()
	if otherReplacement == nil || otherReplacement == otherPickup || otherReplacement.TypeInd != otherPickup.TypeInd ||
		otherReplacement.WorldPosition != otherSpawn || active.Objs.FirstPending() != replacement {
		t.Error("respawn did not use the other world's clock, mode, and object list")
	}
}

func placeRespawnTestPickup(t *testing.T, s *Server, position types.Pointf) *server.Object {
	t.Helper()
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	if !s.Objs.Init(4) {
		t.Fatal("could not initialize the object pool")
	}
	t.Cleanup(s.Objs.FreeObjects)
	s.FreeObjectTypes()
	t.Cleanup(s.FreeObjectTypes)
	const pickupName = "RespawnTestPickup"
	if err := s.Types.ReadObjectType(&things.Thing{Name: pickupName}); err != nil {
		t.Fatal(err)
	}
	pickupType := s.Types.ByID(pickupName)
	pickupType.SetAllowed(true)
	pickup := s.Objs.NewObject(pickupType)
	pickup.ObjFlags |= object.FlagRespawn
	s.CreateObjectAt(pickup, nil, position)
	s.ObjectsAddPending()
	pickup.InvHolder = s.Objs.NewObject(pickupType)
	return pickup
}
