package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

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

func TestPlayerPolygonReadsIDAfterEnterHandler421C70(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	world.noxScript.Init(world)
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

	const initialID, nextID = 42, 99
	player.SetLocalPolygonID(initialID)
	polygon := polygonByIDNative4214A0(initialID)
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
