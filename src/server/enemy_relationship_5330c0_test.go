package server

import (
	"testing"

	"github.com/opennox/libs/object"
)

func TestEnemyTypeIndices5330C0UsePlantAsInitializationGate(t *testing.T) {
	var host Server
	host.Types.byID = map[string]*ObjectType{
		"carnivorousplant": {ind: 7, id: "CarnivorousPlant"},
	}
	if host.IsEnemyTo(nil, nil) {
		t.Fatal("missing objects were treated as enemies")
	}
	if got := host.Types.fast.enemyPlantType_833E54; got != 7 {
		t.Fatalf("CarnivorousPlant cache after a nil call = %d, want 7", got)
	}

	host.Types.byID["polyp"] = &ObjectType{ind: 8, id: "Polyp"}
	host.Types.byID["willowisp"] = &ObjectType{ind: 9, id: "WillOWisp"}
	player := &Object{TypeInd: 10, ObjClass: object.ClassPlayer}
	polyp := &Object{TypeInd: 8, ObjOwner: player}
	if host.IsEnemyTo(player, polyp) {
		t.Fatal("late Polyp definition changed the relationship with an initialized plant cache")
	}

	host.Types.fast.enemyPlantType_833E54 = 0
	if !host.IsEnemyTo(player, polyp) {
		t.Fatal("a zero plant cache did not reload the Polyp type")
	}
	if got := host.Types.fast.enemyWispType_833E5C; got != 9 {
		t.Fatalf("WillOWisp cache = %d, want 9", got)
	}
}
