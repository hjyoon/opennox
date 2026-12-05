package server

import "testing"

func TestGoldTypeCacheUsesPlacementGate4DAA50(t *testing.T) {
	objectTypes := serverObjTypes{
		byID: map[string]*ObjectType{
			"questgoldpile":  {ind: 31},
			"questgoldchest": {ind: 32},
		},
	}
	if got := objectTypes.GoldID(); got != 0 {
		t.Fatalf("absent Gold index = %d, want 0", got)
	}
	if gotPile, gotChest := objectTypes.fast.questGoldPileTypeIndex_750718, objectTypes.fast.questGoldChestTypeIndex_75071C; gotPile != 31 || gotChest != 32 {
		t.Fatalf("cache with Gold absent = pile:%d chest:%d, want 31 and 32", gotPile, gotChest)
	}
	objectTypes.byID["gold"] = &ObjectType{ind: 33}
	objectTypes.byID["questgoldpile"] = &ObjectType{ind: 35}
	delete(objectTypes.byID, "questgoldchest")
	if got := objectTypes.GoldID(); got != 33 {
		t.Fatalf("new Gold index = %d, want 33", got)
	}
	if gotPile, gotChest := objectTypes.fast.questGoldPileTypeIndex_750718, objectTypes.fast.questGoldChestTypeIndex_75071C; gotPile != 35 || gotChest != 0 {
		t.Fatalf("cache after retry = pile:%d chest:%d, want 35 and 0", gotPile, gotChest)
	}
	objectTypes.byID["gold"] = &ObjectType{ind: 99}
	objectTypes.byID["questgoldpile"] = &ObjectType{ind: 88}
	if got := objectTypes.GoldID(); got != 33 || objectTypes.GoldPileID() != 35 {
		t.Fatalf("a nonzero Gold index did not keep the cached types")
	}
}
