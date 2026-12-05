package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

const monsterPolygonUninitialized421FF0 = uint32(0xdeadface)

type MonsterPolygonRuntime421FF0 struct {
	Find     func([2]int32, uint32) *Nox_player_polygon_check_data
	ByID     func(uint32) *Nox_player_polygon_check_data
	Callback func(*Nox_player_polygon_check_data, int, *server.Object, server.ScriptEventType)
}

func polygonCoordinateEqual421FF0(a, b float32) bool {
	// The x87 C3 flag is set for equal and unordered comparisons.
	return !(a < b || a > b)
}

func MonsterPolygonTransition421FF0(unit *server.Object, r MonsterPolygonRuntime421FF0) {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) {
		return
	}
	update := unit.UpdateDataMonster()
	current := update.CurrentPolygonID
	pos, previous := unit.WorldPosition, unit.PreviousPosition
	if current != monsterPolygonUninitialized421FF0 &&
		polygonCoordinateEqual421FF0(pos.X, previous.X) && polygonCoordinateEqual421FF0(pos.Y, previous.Y) {
		return
	}
	point := [2]int32{server.X87TruncateSignedDWORD419A70(pos.X), server.X87TruncateSignedDWORD419A70(pos.Y)}
	next := r.Find(point, current)
	current = update.CurrentPolygonID
	if next != nil {
		if current == next.Words[MapPolygonIndexWord] {
			return
		}
		if current != monsterPolygonUninitialized421FF0 {
			if current != 0 {
				if old := r.ByID(current); old != nil && old.Words[MapPolygonExitFunctionWord] != ^uint32(0) {
					r.Callback(old, MapPolygonExitHandlerWord, unit, server.NoxEventPolygonMonsterLeaveForAnother)
				}
			}
			if next.Words[MapPolygonEnterFunctionWord] != ^uint32(0) {
				r.Callback(next, MapPolygonEnterHandlerWord, unit, server.NoxEventPolygonMonsterEnter)
			}
		}
		update.CurrentPolygonID = next.Words[MapPolygonIndexWord]
		return
	}
	if current == 0 || current == monsterPolygonUninitialized421FF0 {
		return
	}
	if old := r.ByID(current); old != nil && old.Words[MapPolygonActiveWord] != 0 && old.Words[MapPolygonExitFunctionWord] != ^uint32(0) {
		r.Callback(old, MapPolygonExitHandlerWord, unit, server.NoxEventPolygonMonsterExit)
	}
	update.CurrentPolygonID = 0
}
