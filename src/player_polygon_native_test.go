package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerPolygonPositionUnchanged421C70(t *testing.T) {
	nan := float32(math.NaN())
	tests := []struct {
		current, previous types.Pointf
		want              bool
	}{
		{types.Ptf(120, 108), types.Ptf(120, 108), true},
		{types.Ptf(121, 108), types.Ptf(120, 108), false},
		{types.Ptf(120, 107), types.Ptf(120, 108), false},
		{types.Ptf(nan, 108), types.Ptf(120, 108), true},
		{types.Ptf(120, nan), types.Ptf(120, 108), true},
		{types.Ptf(nan, 107), types.Ptf(120, 108), false},
		{types.Ptf(121, nan), types.Ptf(120, 108), false},
	}
	for _, tc := range tests {
		if got := playerPolygonPositionUnchanged421C70(tc.current, tc.previous); got != tc.want {
			t.Errorf("unchanged(%v, %v) = %t, want %t", tc.current, tc.previous, got, tc.want)
		}
	}
}

func newPlayerPolygonFixture421C70(t *testing.T) (*Server, *server.Object, *server.PlayerUpdateData) {
	t.Helper()
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	world.noxScript.Init(world)
	world.Map.Polygons.EnsureTable()
	if !world.Objs.InitHigh(1) {
		t.Fatal("initialize object pool")
	}
	t.Cleanup(world.Objs.FreeObjects)
	unit := world.Objs.NewObject(&server.ObjectType{})
	if unit == nil {
		t.Fatal("allocate player unit")
	}
	unit.ObjClass = object.ClassPlayer
	player, freePlayer := alloc.NewHigh(server.Player{})
	t.Cleanup(freePlayer)
	player.PlayerInd = server.HostPlayerIndex
	update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
	t.Cleanup(freeUpdate)
	update.Player = player
	unit.UpdateData = unsafe.Pointer(update)
	t.Cleanup(func() { unit.UpdateData = nil })
	return world, unit, update
}

func TestPlayerPolygonReadsIDAfterEnterHandler421C70(t *testing.T) {
	world, unit, update := newPlayerPolygonFixture421C70(t)
	player := update.Player

	const initialID, nextID = 42, 99
	player.SetLocalPolygonID(initialID)
	polygon := world.polygonByIDNative4214A0(initialID)
	saved := *polygon
	t.Cleanup(func() { *polygon = saved })
	*polygon = legacy.Nox_player_polygon_check_data{}
	polygon.Words[legacy.MapPolygonIndexWord] = initialID
	polygon.Words[legacy.MapPolygonEnterFunctionWord] = uint32(world.noxScript.AsFuncIndex("ChangePolygonID", func() {
		polygon.Words[legacy.MapPolygonIndexWord] = nextID
		polygon.Words[legacy.MapPolygonVertexCountAndZoneWord] = 213 << legacy.MapPolygonAudioZoneShift
	}))

	world.questCheckSecretAreaNative421C70(unit)
	if id, zone := player.CurrentPolygonID(), player.AudioZone(); id != nextID || zone != 213 {
		t.Fatalf("polygon/zone = %d/%d, want %d/213", id, zone, nextID)
	}
}

func TestUnitsShareAudioZone533610(t *testing.T) {
	world, first, update := newPlayerPolygonFixture421C70(t)
	_, second, other := newPlayerPolygonFixture421C70(t)
	update.Player.SetCurrentPolygonID(12)
	other.Player.SetCurrentPolygonID(13)
	a, b := world.polygonByIDNative4214A0(12), world.polygonByIDNative4214A0(13)
	a.Words[legacy.MapPolygonVertexCountAndZoneWord] = 213 << legacy.MapPolygonAudioZoneShift
	if world.unitsShareAudioZone_533610(first, second) {
		t.Fatal("different zones were treated as equal")
	}
	b.Words[legacy.MapPolygonVertexCountAndZoneWord] = 213 << legacy.MapPolygonAudioZoneShift
	if !world.unitsShareAudioZone_533610(first, second) {
		t.Fatal("matching zone rejected")
	}
	for _, class := range []object.Class{object.ClassMonster, object.ClassWeapon} {
		untracked := &server.Object{ObjClass: class}
		if !world.unitsShareAudioZone_533610(first, untracked) || !world.unitsShareAudioZone_533610(untracked, first) {
			t.Fatal("absent polygon rejected")
		}
	}
}

func TestQuestSecretCreditsPlayerAfterLeaveHandler421DC3(t *testing.T) {
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameModeQuest)
	world, unit, update := newPlayerPolygonFixture421C70(t)
	world.NetList.Init()
	t.Cleanup(world.NetList.Free)
	previous := update.Player
	current, free := alloc.NewHigh(server.Player{})
	t.Cleanup(free)
	t.Cleanup(func() { update.Player = previous })
	current.PlayerInd = previous.PlayerInd

	const oldID, secretID = 41, 42
	previous.SetCurrentPolygonID(oldID)
	previous.SetLocalPolygonID(secretID)
	left, entered := world.polygonByIDNative4214A0(oldID), world.polygonByIDNative4214A0(secretID)
	oldLeft, oldEntered := *left, *entered
	t.Cleanup(func() { *left, *entered = oldLeft, oldEntered })
	*left, *entered = legacy.Nox_player_polygon_check_data{}, legacy.Nox_player_polygon_check_data{}
	left.Words[legacy.MapPolygonExitFunctionWord] = uint32(world.noxScript.AsFuncIndex("ReplacePlayerOnLeave", func() {
		update.Player = current
	}))
	entered.Words[legacy.MapPolygonIndexWord] = secretID
	entered.Words[legacy.MapPolygonFlagsWord] = legacy.MapPolygonSecretFlag
	entered.Words[legacy.MapPolygonEnterFunctionWord] = ^uint32(0)

	world.questCheckSecretAreaNative421C70(unit)
	if update.Player != current || entered.Words[legacy.MapPolygonFlagsWord]&legacy.MapPolygonSecretFlag != 0 {
		t.Fatal("fixture did not switch players and reveal the secret")
	}
	const secretsFoundColumn = 5
	if before, after := previous.QuestStatsReportColumns()[secretsFoundColumn], current.QuestStatsReportColumns()[secretsFoundColumn]; before != 0 || after != 1 {
		t.Fatalf("secret credit = previous %d, current %d; GAME.EXE = previous 0, current 1", before, after)
	}
}
