package server

import (
	"fmt"
	"reflect"
	"testing"
)

type refreshObjectFriendListObject4E8020 struct {
	name                                      string
	friendListDirtyMask, friendListPlayerMask uint32
}

type refreshObjectFriendListPlayer4E8020 struct {
	name string
	ind  uint8
	unit *refreshObjectFriendListObject4E8020
	next *refreshObjectFriendListPlayer4E8020
}

func refreshObjectFriendListTestHooks4E8020(
	events *[]string,
	first **refreshObjectFriendListPlayer4E8020,
	friendly func(*refreshObjectFriendListObject4E8020, *refreshObjectFriendListObject4E8020) int32,
) refreshObjectFriendListHooks4E8020[*refreshObjectFriendListObject4E8020, *refreshObjectFriendListPlayer4E8020] {
	return refreshObjectFriendListHooks4E8020[*refreshObjectFriendListObject4E8020, *refreshObjectFriendListPlayer4E8020]{
		firstPlayer: func() *refreshObjectFriendListPlayer4E8020 {
			*events = append(*events, "first")
			return *first
		},
		loadPlayerInd: func(player *refreshObjectFriendListPlayer4E8020) uint8 {
			*events = append(*events, "index:"+player.name)
			return player.ind
		},
		loadPlayerUnit: func(player *refreshObjectFriendListPlayer4E8020) *refreshObjectFriendListObject4E8020 {
			*events = append(*events, "unit:"+player.name)
			return player.unit
		},
		isFriendlyForSync: func(unit, obj *refreshObjectFriendListObject4E8020) int32 {
			*events = append(*events, "friendly:"+unit.name)
			return friendly(unit, obj)
		},
		loadFriendListPlayerMask: func(obj *refreshObjectFriendListObject4E8020) uint32 {
			*events = append(*events, "load36")
			return obj.friendListPlayerMask
		},
		loadFriendListDirtyMask: func(obj *refreshObjectFriendListObject4E8020) uint32 {
			*events = append(*events, "load35")
			return obj.friendListDirtyMask
		},
		storeFriendListPlayerMask: func(obj *refreshObjectFriendListObject4E8020, value uint32) {
			*events = append(*events, fmt.Sprintf("store36:%#x", value))
			obj.friendListPlayerMask = value
		},
		storeFriendListDirtyMask: func(obj *refreshObjectFriendListObject4E8020, value uint32) {
			*events = append(*events, fmt.Sprintf("store35:%#x", value))
			obj.friendListDirtyMask = value
		},
		nextPlayer: func(player *refreshObjectFriendListPlayer4E8020) *refreshObjectFriendListPlayer4E8020 {
			*events = append(*events, "next:"+player.name)
			return player.next
		},
	}
}

func TestMonsterMarkUpdate4E8020EmptyListDoesNotTouchObject(t *testing.T) {
	var first *refreshObjectFriendListPlayer4E8020
	var events []string
	refreshObjectFriendList4E8020((*refreshObjectFriendListObject4E8020)(nil), refreshObjectFriendListTestHooks4E8020(
		&events, &first, func(*refreshObjectFriendListObject4E8020, *refreshObjectFriendListObject4E8020) int32 {
			t.Fatal("empty list reached friend-list relation callback")
			return 0
		},
	))
	if want := []string{"first"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestMonsterMarkUpdate4E8020NilUnitOrderMaskedShiftAndCachedLoads(t *testing.T) {
	obj := &refreshObjectFriendListObject4E8020{name: "obj", friendListDirtyMask: 3, friendListPlayerMask: 3}
	player := &refreshObjectFriendListPlayer4E8020{name: "player", ind: 32}
	first := player
	var events []string
	hooks := refreshObjectFriendListTestHooks4E8020(&events, &first,
		func(*refreshObjectFriendListObject4E8020, *refreshObjectFriendListObject4E8020) int32 {
			t.Fatal("nil unit reached friend-list relation callback")
			return 0
		},
	)
	baseStore36 := hooks.storeFriendListPlayerMask
	hooks.storeFriendListPlayerMask = func(obj *refreshObjectFriendListObject4E8020, value uint32) {
		baseStore36(obj, value)
		obj.friendListDirtyMask = 0xffffffff
	}

	refreshObjectFriendList4E8020(obj, hooks)
	if obj.friendListPlayerMask != 2 || obj.friendListDirtyMask != 2 {
		t.Fatalf("masks = (%#x, %#x), want (2, 2)", obj.friendListDirtyMask, obj.friendListPlayerMask)
	}
	want := []string{
		"first", "index:player", "unit:player", "load36", "load35",
		"store36:0x2", "store35:0x2", "next:player",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestMonsterMarkUpdate4E8020ExactOneAndConditionalField35(t *testing.T) {
	unit := &refreshObjectFriendListObject4E8020{name: "unit"}
	tests := []struct {
		name                 string
		friendly             int32
		friendListPlayerMask uint32
		wantField35          uint32
		wantField36          uint32
		wantMiddle           []string
	}{
		{name: "negative with absent bit", friendly: -1, wantField35: 0x10, wantField36: 0, wantMiddle: []string{"friendly:unit", "load36"}},
		{name: "zero with present bit", friendly: 0, friendListPlayerMask: 8, wantField35: 0x18, wantField36: 0, wantMiddle: []string{"friendly:unit", "load36", "store36:0x0", "load35", "store35:0x18"}},
		{name: "exact one with absent bit", friendly: 1, wantField35: 0x18, wantField36: 8, wantMiddle: []string{"friendly:unit", "load36", "store36:0x8", "load35", "store35:0x18"}},
		{name: "exact one with present bit", friendly: 1, friendListPlayerMask: 8, wantField35: 0x10, wantField36: 8, wantMiddle: []string{"friendly:unit", "load36"}},
		{name: "two with absent bit", friendly: 2, wantField35: 0x10, wantField36: 0, wantMiddle: []string{"friendly:unit", "load36"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			obj := &refreshObjectFriendListObject4E8020{name: "obj", friendListDirtyMask: 0x10, friendListPlayerMask: tc.friendListPlayerMask}
			player := &refreshObjectFriendListPlayer4E8020{name: "player", ind: 3, unit: unit}
			first := player
			var events []string
			refreshObjectFriendList4E8020(obj, refreshObjectFriendListTestHooks4E8020(
				&events, &first, func(*refreshObjectFriendListObject4E8020, *refreshObjectFriendListObject4E8020) int32 {
					return tc.friendly
				},
			))
			if obj.friendListDirtyMask != tc.wantField35 || obj.friendListPlayerMask != tc.wantField36 {
				t.Fatalf("masks = (%#x, %#x), want (%#x, %#x)", obj.friendListDirtyMask, obj.friendListPlayerMask, tc.wantField35, tc.wantField36)
			}
			want := append([]string{"first", "index:player", "unit:player"}, tc.wantMiddle...)
			want = append(want, "next:player")
			if !reflect.DeepEqual(events, want) {
				t.Fatalf("events = %v, want %v", events, want)
			}
		})
	}
}

func TestMonsterMarkUpdate4E8020UsesLiveCallbackStateAndSuccessor(t *testing.T) {
	obj := &refreshObjectFriendListObject4E8020{name: "obj", friendListDirtyMask: 0x10}
	unit := &refreshObjectFriendListObject4E8020{name: "unit"}
	stale := &refreshObjectFriendListPlayer4E8020{name: "stale"}
	replacement := &refreshObjectFriendListPlayer4E8020{name: "replacement", ind: 4}
	player := &refreshObjectFriendListPlayer4E8020{name: "player", ind: 3, unit: unit, next: stale}
	first := player
	var events []string
	hooks := refreshObjectFriendListTestHooks4E8020(&events, &first,
		func(_ *refreshObjectFriendListObject4E8020, marked *refreshObjectFriendListObject4E8020) int32 {
			marked.friendListPlayerMask = 8
			player.next = replacement
			return 0
		},
	)
	baseStore36 := hooks.storeFriendListPlayerMask
	hooks.storeFriendListPlayerMask = func(obj *refreshObjectFriendListObject4E8020, value uint32) {
		baseStore36(obj, value)
		obj.friendListDirtyMask = 0x40
	}

	refreshObjectFriendList4E8020(obj, hooks)
	if obj.friendListPlayerMask != 0 || obj.friendListDirtyMask != 0x48 {
		t.Fatalf("masks = (%#x, %#x), want (0x48, 0)", obj.friendListDirtyMask, obj.friendListPlayerMask)
	}
	if containsMonsterMarkEvent4E8020(events, "index:stale") || !containsMonsterMarkEvent4E8020(events, "index:replacement") {
		t.Fatalf("successor events = %v, want live replacement only", events)
	}
	wantPrefix := []string{
		"first", "index:player", "unit:player", "friendly:unit", "load36",
		"store36:0x0", "load35", "store35:0x48", "next:player",
	}
	if len(events) < len(wantPrefix) || !reflect.DeepEqual(events[:len(wantPrefix)], wantPrefix) {
		t.Fatalf("event prefix = %v, want %v", events, wantPrefix)
	}
}

func TestMonsterMarkUpdate4E8020NilObjectFaultsAfterPlayerFields(t *testing.T) {
	player := &refreshObjectFriendListPlayer4E8020{name: "player", ind: 7}
	first := player
	var events []string
	defer func() {
		if recover() == nil {
			t.Fatal("nonempty list with nil object returned without a panic")
		}
		want := []string{"first", "index:player", "unit:player", "load36"}
		if !reflect.DeepEqual(events, want) {
			t.Fatalf("events = %v, want %v", events, want)
		}
	}()
	refreshObjectFriendList4E8020((*refreshObjectFriendListObject4E8020)(nil), refreshObjectFriendListTestHooks4E8020(
		&events, &first, func(*refreshObjectFriendListObject4E8020, *refreshObjectFriendListObject4E8020) int32 { return 0 },
	))
}

func containsMonsterMarkEvent4E8020(events []string, want string) bool {
	for _, event := range events {
		if event == want {
			return true
		}
	}
	return false
}
