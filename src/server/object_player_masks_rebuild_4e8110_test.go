package server

import (
	"fmt"
	"reflect"
	"testing"
)

type rebuildPlayerFriendListStateObject4E8110 struct {
	name                                      string
	classLow                                  uint8
	friendListDirtyMask, friendListPlayerMask uint32
	next                                      *rebuildPlayerFriendListStateObject4E8110
}

type rebuildPlayerFriendListStatePlayer4E8110 struct {
	name string
	unit *rebuildPlayerFriendListStateObject4E8110
}

func rebuildPlayerFriendListStateTestHooks4E8110(
	events *[]string,
	player **rebuildPlayerFriendListStatePlayer4E8110,
	first **rebuildPlayerFriendListStateObject4E8110,
	friendly func(*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStateObject4E8110) int32,
) rebuildPlayerFriendListStateHooks4E8110[*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStatePlayer4E8110] {
	return rebuildPlayerFriendListStateHooks4E8110[*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStatePlayer4E8110]{
		playerByInd: func(ind int32) *rebuildPlayerFriendListStatePlayer4E8110 {
			*events = append(*events, fmt.Sprintf("player:%d", ind))
			return *player
		},
		firstObject: func() *rebuildPlayerFriendListStateObject4E8110 {
			*events = append(*events, "first")
			return *first
		},
		loadFriendListPlayerMask: func(obj *rebuildPlayerFriendListStateObject4E8110) uint32 {
			*events = append(*events, "load36:"+obj.name)
			return obj.friendListPlayerMask
		},
		loadFriendListDirtyMask: func(obj *rebuildPlayerFriendListStateObject4E8110) uint32 {
			*events = append(*events, "load35:"+obj.name)
			return obj.friendListDirtyMask
		},
		loadClassLow: func(obj *rebuildPlayerFriendListStateObject4E8110) uint8 {
			*events = append(*events, "class:"+obj.name)
			return obj.classLow
		},
		storeFriendListPlayerMask: func(obj *rebuildPlayerFriendListStateObject4E8110, value uint32) {
			*events = append(*events, fmt.Sprintf("store36:%s:%#x", obj.name, value))
			obj.friendListPlayerMask = value
		},
		storeFriendListDirtyMask: func(obj *rebuildPlayerFriendListStateObject4E8110, value uint32) {
			*events = append(*events, fmt.Sprintf("store35:%s:%#x", obj.name, value))
			obj.friendListDirtyMask = value
		},
		loadPlayerUnit: func(player *rebuildPlayerFriendListStatePlayer4E8110) *rebuildPlayerFriendListStateObject4E8110 {
			*events = append(*events, "unit:"+player.name)
			return player.unit
		},
		isFriendlyForSync: func(unit, obj *rebuildPlayerFriendListStateObject4E8110) int32 {
			*events = append(*events, "friendly:"+unit.name+":"+obj.name)
			return friendly(unit, obj)
		},
		nextObject: func(obj *rebuildPlayerFriendListStateObject4E8110) *rebuildPlayerFriendListStateObject4E8110 {
			*events = append(*events, "next:"+obj.name)
			return obj.next
		},
	}
}

func TestObjectPlayerMasksRebuild4E8110LookupAndEmptyListOrder(t *testing.T) {
	t.Run("missing player", func(t *testing.T) {
		var player *rebuildPlayerFriendListStatePlayer4E8110
		var first *rebuildPlayerFriendListStateObject4E8110
		var events []string
		got := rebuildPlayerFriendListState4E8110(-2147483648, rebuildPlayerFriendListStateTestHooks4E8110(
			&events, &player, &first, func(*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStateObject4E8110) int32 {
				t.Fatal("missing player reached friend-list relation callback")
				return 0
			},
		))
		if got != nil {
			t.Fatalf("result = %p, want nil", got)
		}
		if want := []string{"player:-2147483648"}; !reflect.DeepEqual(events, want) {
			t.Fatalf("events = %v, want %v", events, want)
		}
	})

	t.Run("empty object list", func(t *testing.T) {
		playerValue := &rebuildPlayerFriendListStatePlayer4E8110{name: "player"}
		player := playerValue
		var first *rebuildPlayerFriendListStateObject4E8110
		var events []string
		got := rebuildPlayerFriendListState4E8110(7, rebuildPlayerFriendListStateTestHooks4E8110(
			&events, &player, &first, func(*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStateObject4E8110) int32 {
				t.Fatal("empty list reached friend-list relation callback")
				return 0
			},
		))
		if got != nil {
			t.Fatalf("result = %p, want nil", got)
		}
		if want := []string{"player:7", "first"}; !reflect.DeepEqual(events, want) {
			t.Fatalf("events = %v, want %v", events, want)
		}
	})
}

func TestObjectPlayerMasksRebuild4E8110MasksShiftCount(t *testing.T) {
	tests := []struct {
		playerInd int32
		want      uint32
	}{
		{playerInd: 0, want: 0xfffffffe},
		{playerInd: 31, want: 0x7fffffff},
		{playerInd: 32, want: 0xfffffffe},
		{playerInd: 34, want: 0xfffffffb},
		{playerInd: 63, want: 0x7fffffff},
		{playerInd: -1, want: 0x7fffffff},
		{playerInd: -2147483648, want: 0xfffffffe},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("index_%d", tc.playerInd), func(t *testing.T) {
			playerValue := &rebuildPlayerFriendListStatePlayer4E8110{name: "player"}
			player := playerValue
			obj := &rebuildPlayerFriendListStateObject4E8110{name: "obj", friendListDirtyMask: ^uint32(0), friendListPlayerMask: ^uint32(0)}
			first := obj
			var events []string
			got := rebuildPlayerFriendListState4E8110(tc.playerInd, rebuildPlayerFriendListStateTestHooks4E8110(
				&events, &player, &first, func(*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStateObject4E8110) int32 {
					t.Fatal("non-unit object reached friend-list relation callback")
					return 0
				},
			))
			if got != nil {
				t.Fatalf("result = %p, want nil", got)
			}
			if obj.friendListDirtyMask != tc.want || obj.friendListPlayerMask != tc.want {
				t.Fatalf("masks = (%#x, %#x), want both %#x", obj.friendListDirtyMask, obj.friendListPlayerMask, tc.want)
			}
		})
	}
}

func TestObjectPlayerMasksRebuild4E8110CachesInitialReadsAndUsesLiveSuccessor(t *testing.T) {
	playerValue := &rebuildPlayerFriendListStatePlayer4E8110{name: "player"}
	player := playerValue
	stale := &rebuildPlayerFriendListStateObject4E8110{name: "stale", friendListDirtyMask: 0xffffffff, friendListPlayerMask: 0xffffffff}
	replacement := &rebuildPlayerFriendListStateObject4E8110{name: "replacement", friendListDirtyMask: 0x16, friendListPlayerMask: 0x1e}
	obj := &rebuildPlayerFriendListStateObject4E8110{name: "obj", friendListDirtyMask: 0x0f, friendListPlayerMask: 0x1f, next: stale}
	first := obj
	var events []string
	hooks := rebuildPlayerFriendListStateTestHooks4E8110(
		&events, &player, &first, func(*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStateObject4E8110) int32 {
			t.Fatal("cached non-unit class reached friend-list relation callback")
			return 0
		},
	)
	baseStore36 := hooks.storeFriendListPlayerMask
	hooks.storeFriendListPlayerMask = func(current *rebuildPlayerFriendListStateObject4E8110, value uint32) {
		baseStore36(current, value)
		if current == obj {
			current.friendListDirtyMask = 0xffffffff
			current.classLow = 0x6
			current.next = replacement
		}
	}

	got := rebuildPlayerFriendListState4E8110(3, hooks)
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if obj.friendListPlayerMask != 0x17 || obj.friendListDirtyMask != 0x07 {
		t.Fatalf("first masks = (%#x, %#x), want (0x7, 0x17)", obj.friendListDirtyMask, obj.friendListPlayerMask)
	}
	if replacement.friendListPlayerMask != 0x16 || replacement.friendListDirtyMask != 0x16 {
		t.Fatalf("replacement masks = (%#x, %#x), want both 0x16", replacement.friendListDirtyMask, replacement.friendListPlayerMask)
	}
	if stale.friendListPlayerMask != 0xffffffff || stale.friendListDirtyMask != 0xffffffff {
		t.Fatalf("stale successor was visited: masks = (%#x, %#x)", stale.friendListDirtyMask, stale.friendListPlayerMask)
	}
	want := []string{
		"player:3", "first",
		"load36:obj", "load35:obj", "class:obj", "store36:obj:0x17", "store35:obj:0x7", "next:obj",
		"load36:replacement", "load35:replacement", "class:replacement", "store36:replacement:0x16", "store35:replacement:0x16", "next:replacement",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestObjectPlayerMasksRebuild4E8110ExactOneAndReloadBranches(t *testing.T) {
	tests := []struct {
		name       string
		friendly   int32
		callback36 uint32
		mutate     bool
		want35     uint32
		want36     uint32
		wantSuffix []string
	}{
		{name: "exact one absent", friendly: 1, want35: 0x18, want36: 0x18, wantSuffix: []string{"load36:obj", "store36:obj:0x18", "load35:obj", "store35:obj:0x18", "next:obj"}},
		{name: "exact one callback present", friendly: 1, callback36: 0x18, mutate: true, want35: 0x10, want36: 0x18, wantSuffix: []string{"load36:obj", "next:obj"}},
		{name: "non-one absent", friendly: 2, want35: 0x10, want36: 0x10, wantSuffix: []string{"load36:obj", "next:obj"}},
		{name: "negative absent", friendly: -1, want35: 0x10, want36: 0x10, wantSuffix: []string{"load36:obj", "next:obj"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unit := &rebuildPlayerFriendListStateObject4E8110{name: "unit"}
			playerValue := &rebuildPlayerFriendListStatePlayer4E8110{name: "player", unit: unit}
			player := playerValue
			obj := &rebuildPlayerFriendListStateObject4E8110{name: "obj", classLow: 0x2, friendListDirtyMask: 0x18, friendListPlayerMask: 0x18}
			first := obj
			var events []string
			hooks := rebuildPlayerFriendListStateTestHooks4E8110(&events, &player, &first,
				func(gotUnit, gotObj *rebuildPlayerFriendListStateObject4E8110) int32 {
					if gotUnit != unit || gotObj != obj {
						t.Fatalf("friend-list relation args = (%p, %p), want (%p, %p)", gotUnit, gotObj, unit, obj)
					}
					if tc.mutate {
						gotObj.friendListPlayerMask = tc.callback36
					}
					return tc.friendly
				},
			)
			rebuildPlayerFriendListState4E8110(3, hooks)
			if obj.friendListDirtyMask != tc.want35 || obj.friendListPlayerMask != tc.want36 {
				t.Fatalf("masks = (%#x, %#x), want (%#x, %#x)", obj.friendListDirtyMask, obj.friendListPlayerMask, tc.want35, tc.want36)
			}
			prefix := []string{
				"player:3", "first", "load36:obj", "load35:obj", "class:obj",
				"store36:obj:0x10", "store35:obj:0x10", "unit:player", "friendly:unit:obj",
			}
			want := append(prefix, tc.wantSuffix...)
			if !reflect.DeepEqual(events, want) {
				t.Fatalf("events = %v, want %v", events, want)
			}
		})
	}
}

func TestObjectPlayerMasksRebuild4E8110NonOneReloadsField36(t *testing.T) {
	unit := &rebuildPlayerFriendListStateObject4E8110{name: "unit"}
	playerValue := &rebuildPlayerFriendListStatePlayer4E8110{name: "player", unit: unit}
	player := playerValue
	obj := &rebuildPlayerFriendListStateObject4E8110{name: "obj", classLow: 0x4, friendListDirtyMask: 0x18, friendListPlayerMask: 0x18}
	first := obj
	var events []string
	hooks := rebuildPlayerFriendListStateTestHooks4E8110(&events, &player, &first,
		func(*rebuildPlayerFriendListStateObject4E8110, *rebuildPlayerFriendListStateObject4E8110) int32 {
			obj.friendListPlayerMask = 0x18
			return 0
		},
	)
	baseLoad36 := hooks.loadFriendListPlayerMask
	loads := 0
	hooks.loadFriendListPlayerMask = func(current *rebuildPlayerFriendListStateObject4E8110) uint32 {
		value := baseLoad36(current)
		loads++
		if loads == 2 {
			current.friendListPlayerMask = 0x1f
		}
		return value
	}

	rebuildPlayerFriendListState4E8110(3, hooks)
	if loads != 3 {
		t.Fatalf("Field36 loads = %d, want 3", loads)
	}
	if obj.friendListPlayerMask != 0x17 || obj.friendListDirtyMask != 0x18 {
		t.Fatalf("masks = (%#x, %#x), want (0x18, 0x17)", obj.friendListDirtyMask, obj.friendListPlayerMask)
	}
	wantSuffix := []string{
		"friendly:unit:obj", "load36:obj", "load36:obj", "store36:obj:0x17",
		"load35:obj", "store35:obj:0x18", "next:obj",
	}
	if len(events) < len(wantSuffix) || !reflect.DeepEqual(events[len(events)-len(wantSuffix):], wantSuffix) {
		t.Fatalf("event suffix = %v, want %v", events, wantSuffix)
	}
}

func TestObjectPlayerMasksRebuild4E8110LoadsLiveUnitAfterInitialStores(t *testing.T) {
	stale := &rebuildPlayerFriendListStateObject4E8110{name: "stale"}
	replacement := &rebuildPlayerFriendListStateObject4E8110{name: "replacement"}
	playerValue := &rebuildPlayerFriendListStatePlayer4E8110{name: "player", unit: stale}
	player := playerValue
	obj := &rebuildPlayerFriendListStateObject4E8110{name: "obj", classLow: 0x6}
	first := obj
	var events []string
	hooks := rebuildPlayerFriendListStateTestHooks4E8110(&events, &player, &first,
		func(unit, _ *rebuildPlayerFriendListStateObject4E8110) int32 {
			if unit != replacement {
				t.Fatalf("unit = %p, want live replacement %p", unit, replacement)
			}
			return 0
		},
	)
	baseStore35 := hooks.storeFriendListDirtyMask
	hooks.storeFriendListDirtyMask = func(current *rebuildPlayerFriendListStateObject4E8110, value uint32) {
		baseStore35(current, value)
		playerValue.unit = replacement
	}

	rebuildPlayerFriendListState4E8110(3, hooks)
	if !containsObjectPlayerMasksRebuildEvent4E8110(events, "unit:player") ||
		!containsObjectPlayerMasksRebuildEvent4E8110(events, "friendly:replacement:obj") ||
		containsObjectPlayerMasksRebuildEvent4E8110(events, "friendly:stale:obj") {
		t.Fatalf("events = %v, want live replacement only", events)
	}
}

func containsObjectPlayerMasksRebuildEvent4E8110(events []string, want string) bool {
	for _, event := range events {
		if event == want {
			return true
		}
	}
	return false
}
