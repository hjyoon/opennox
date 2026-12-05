package legacy

import (
	"fmt"
	"reflect"
	"testing"
)

type initObjectFriendListObject4E7F10 struct {
	name                                      string
	friendListDirtyMask, friendListPlayerMask uint32
}

type initObjectFriendListPlayer4E7F10 struct {
	name string
	ind  uint8
	unit *initObjectFriendListObject4E7F10
	next *initObjectFriendListPlayer4E7F10
}

func initObjectFriendListTestHooks4E7F10(
	events *[]string,
	first **initObjectFriendListPlayer4E7F10,
	friendly func(*initObjectFriendListObject4E7F10, *initObjectFriendListObject4E7F10) int32,
) initObjectFriendListHooks4E7F10[*initObjectFriendListObject4E7F10, *initObjectFriendListPlayer4E7F10] {
	return initObjectFriendListHooks4E7F10[*initObjectFriendListObject4E7F10, *initObjectFriendListPlayer4E7F10]{
		storeFriendListDirtyMask: func(obj *initObjectFriendListObject4E7F10, value uint32) {
			*events = append(*events, fmt.Sprintf("store35:%#x", value))
			obj.friendListDirtyMask = value
		},
		storeFriendListPlayerMask: func(obj *initObjectFriendListObject4E7F10, value uint32) {
			*events = append(*events, fmt.Sprintf("store36:%#x", value))
			obj.friendListPlayerMask = value
		},
		firstPlayer: func() *initObjectFriendListPlayer4E7F10 {
			*events = append(*events, "first")
			return *first
		},
		loadPlayerInd: func(player *initObjectFriendListPlayer4E7F10) uint8 {
			*events = append(*events, "index:"+player.name)
			return player.ind
		},
		loadPlayerUnit: func(player *initObjectFriendListPlayer4E7F10) *initObjectFriendListObject4E7F10 {
			*events = append(*events, "unit:"+player.name)
			return player.unit
		},
		isFriendlyForSync: func(unit, obj *initObjectFriendListObject4E7F10) int32 {
			*events = append(*events, "friendly:"+unit.name+":"+obj.name)
			return friendly(unit, obj)
		},
		loadFriendListDirtyMask: func(obj *initObjectFriendListObject4E7F10) uint32 {
			*events = append(*events, "load35")
			return obj.friendListDirtyMask
		},
		loadFriendListPlayerMask: func(obj *initObjectFriendListObject4E7F10) uint32 {
			*events = append(*events, "load36")
			return obj.friendListPlayerMask
		},
		nextPlayer: func(player *initObjectFriendListPlayer4E7F10) *initObjectFriendListPlayer4E7F10 {
			*events = append(*events, "next:"+player.name)
			return player.next
		},
	}
}

func TestUnitPostCreateNotify4E7F10ClearsBeforeEmptyList(t *testing.T) {
	obj := &initObjectFriendListObject4E7F10{name: "created", friendListDirtyMask: 0xffffffff, friendListPlayerMask: 0xaaaaaaaa}
	var first *initObjectFriendListPlayer4E7F10
	var events []string
	got := initObjectFriendList4E7F10(obj, initObjectFriendListTestHooks4E7F10(
		&events, &first, func(*initObjectFriendListObject4E7F10, *initObjectFriendListObject4E7F10) int32 {
			t.Fatal("friendly callback called for an empty list")
			return 0
		},
	))
	if got != nil {
		t.Fatalf("return = %p, want nil", got)
	}
	if obj.friendListDirtyMask != 0 || obj.friendListPlayerMask != 0 {
		t.Fatalf("masks = (%#x, %#x), want zero", obj.friendListDirtyMask, obj.friendListPlayerMask)
	}
	want := []string{"store35:0x0", "store36:0x0", "first"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestUnitPostCreateNotify4E7F10ReadOrderExactOneAndMaskedShift(t *testing.T) {
	created := &initObjectFriendListObject4E7F10{name: "created"}
	nonExact := &initObjectFriendListObject4E7F10{name: "non-exact"}
	exact := &initObjectFriendListObject4E7F10{name: "exact"}
	third := &initObjectFriendListPlayer4E7F10{name: "third", ind: 34, unit: exact}
	second := &initObjectFriendListPlayer4E7F10{name: "second", ind: 33, unit: nonExact, next: third}
	firstPlayer := &initObjectFriendListPlayer4E7F10{name: "first", ind: 0xff, next: second}
	first := firstPlayer
	var events []string
	hooks := initObjectFriendListTestHooks4E7F10(&events, &first, func(unit, obj *initObjectFriendListObject4E7F10) int32 {
		switch unit {
		case nonExact:
			obj.friendListDirtyMask = 0x100
			obj.friendListPlayerMask = 0x200
			return 2
		case exact:
			obj.friendListDirtyMask = 0x100
			obj.friendListPlayerMask = 0x200
			return 1
		default:
			t.Fatalf("unexpected friendly unit %q", unit.name)
			return 0
		}
	})

	if got := initObjectFriendList4E7F10(created, hooks); got != nil {
		t.Fatalf("return = %p, want nil", got)
	}
	// Player index 34 is masked to x86 shift count 2.
	if created.friendListDirtyMask != 0x104 || created.friendListPlayerMask != 0x204 {
		t.Fatalf("masks = (%#x, %#x), want (0x104, 0x204)", created.friendListDirtyMask, created.friendListPlayerMask)
	}
	want := []string{
		"store35:0x0", "store36:0x0", "first",
		"index:first", "unit:first", "next:first",
		"index:second", "unit:second", "friendly:non-exact:created", "next:second",
		"index:third", "unit:third", "friendly:exact:created",
		"load35", "load36", "store35:0x104", "store36:0x204", "next:third",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestUnitPostCreateNotify4E7F10CachesBothMasksBeforeStoresAndUsesLiveNext(t *testing.T) {
	created := &initObjectFriendListObject4E7F10{name: "created"}
	matched := &initObjectFriendListObject4E7F10{name: "matched"}
	stale := &initObjectFriendListPlayer4E7F10{name: "stale"}
	replacement := &initObjectFriendListPlayer4E7F10{name: "replacement"}
	current := &initObjectFriendListPlayer4E7F10{name: "current", ind: 3, unit: matched, next: stale}
	first := current
	var events []string
	hooks := initObjectFriendListTestHooks4E7F10(&events, &first, func(_ *initObjectFriendListObject4E7F10, obj *initObjectFriendListObject4E7F10) int32 {
		obj.friendListDirtyMask = 0x10
		obj.friendListPlayerMask = 0x20
		current.next = replacement
		return 1
	})
	baseLoad35 := hooks.loadFriendListDirtyMask
	hooks.loadFriendListDirtyMask = func(obj *initObjectFriendListObject4E7F10) uint32 {
		value := baseLoad35(obj)
		obj.friendListPlayerMask = 0x40
		return value
	}
	baseStore35 := hooks.storeFriendListDirtyMask
	hooks.storeFriendListDirtyMask = func(obj *initObjectFriendListObject4E7F10, value uint32) {
		baseStore35(obj, value)
		obj.friendListPlayerMask = 0x80
	}

	initObjectFriendList4E7F10(created, hooks)
	// load36 observes load35's mutation (0x40), while store36 uses its cached
	// value and overwrites store35's later 0x80 mutation.
	if created.friendListDirtyMask != 0x18 || created.friendListPlayerMask != 0x48 {
		t.Fatalf("masks = (%#x, %#x), want (0x18, 0x48)", created.friendListDirtyMask, created.friendListPlayerMask)
	}
	if containsEvent4E7F10(events, "index:stale") || !containsEvent4E7F10(events, "index:replacement") {
		t.Fatalf("successor events = %v, want live replacement only", events)
	}
}

func TestUnitPostCreateNotify4E7F10NilObjectFaultsOnFirstStore(t *testing.T) {
	var first *initObjectFriendListPlayer4E7F10
	var events []string
	defer func() {
		if recover() == nil {
			t.Fatal("nil object returned without a panic")
		}
		if want := []string{"store35:0x0"}; !reflect.DeepEqual(events, want) {
			t.Fatalf("events = %v, want %v", events, want)
		}
	}()
	initObjectFriendList4E7F10(
		(*initObjectFriendListObject4E7F10)(nil),
		initObjectFriendListTestHooks4E7F10(&events, &first, func(*initObjectFriendListObject4E7F10, *initObjectFriendListObject4E7F10) int32 { return 0 }),
	)
}

func containsEvent4E7F10(events []string, want string) bool {
	for _, event := range events {
		if event == want {
			return true
		}
	}
	return false
}
