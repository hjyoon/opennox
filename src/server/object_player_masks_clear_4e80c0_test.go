package server

import (
	"fmt"
	"reflect"
	"testing"
)

type clearPlayerFriendListStateObject4E80C0 struct {
	name                                      string
	friendListDirtyMask, friendListPlayerMask uint32
	next                                      *clearPlayerFriendListStateObject4E80C0
}

func clearPlayerFriendListStateTestHooks4E80C0(
	events *[]string,
	first **clearPlayerFriendListStateObject4E80C0,
) clearPlayerFriendListStateHooks4E80C0[*clearPlayerFriendListStateObject4E80C0] {
	return clearPlayerFriendListStateHooks4E80C0[*clearPlayerFriendListStateObject4E80C0]{
		firstObject: func() *clearPlayerFriendListStateObject4E80C0 {
			*events = append(*events, "first")
			return *first
		},
		loadFriendListPlayerMask: func(obj *clearPlayerFriendListStateObject4E80C0) uint32 {
			*events = append(*events, "load36:"+obj.name)
			return obj.friendListPlayerMask
		},
		loadFriendListDirtyMask: func(obj *clearPlayerFriendListStateObject4E80C0) uint32 {
			*events = append(*events, "load35:"+obj.name)
			return obj.friendListDirtyMask
		},
		storeFriendListPlayerMask: func(obj *clearPlayerFriendListStateObject4E80C0, value uint32) {
			*events = append(*events, fmt.Sprintf("store36:%s:%#x", obj.name, value))
			obj.friendListPlayerMask = value
		},
		storeFriendListDirtyMask: func(obj *clearPlayerFriendListStateObject4E80C0, value uint32) {
			*events = append(*events, fmt.Sprintf("store35:%s:%#x", obj.name, value))
			obj.friendListDirtyMask = value
		},
		nextObject: func(obj *clearPlayerFriendListStateObject4E80C0) *clearPlayerFriendListStateObject4E80C0 {
			*events = append(*events, "next:"+obj.name)
			return obj.next
		},
	}
}

func TestObjectPlayerMasksClear4E80C0EmptyListStopsAfterHead(t *testing.T) {
	var first *clearPlayerFriendListStateObject4E80C0
	var events []string
	got := clearPlayerFriendListState4E80C0(7, clearPlayerFriendListStateTestHooks4E80C0(&events, &first))
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if want := []string{"first"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestObjectPlayerMasksClear4E80C0MasksShiftCount(t *testing.T) {
	tests := []struct {
		playerInd uint32
		want      uint32
	}{
		{playerInd: 0, want: 0xfffffffe},
		{playerInd: 31, want: 0x7fffffff},
		{playerInd: 32, want: 0xfffffffe},
		{playerInd: 34, want: 0xfffffffb},
		{playerInd: 63, want: 0x7fffffff},
		{playerInd: ^uint32(0), want: 0x7fffffff},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("index_%08x", tc.playerInd), func(t *testing.T) {
			obj := &clearPlayerFriendListStateObject4E80C0{name: "obj", friendListDirtyMask: ^uint32(0), friendListPlayerMask: ^uint32(0)}
			first := obj
			var events []string
			got := clearPlayerFriendListState4E80C0(tc.playerInd, clearPlayerFriendListStateTestHooks4E80C0(&events, &first))
			if got != nil {
				t.Fatalf("result = %p, want nil", got)
			}
			if obj.friendListDirtyMask != tc.want || obj.friendListPlayerMask != tc.want {
				t.Fatalf("masks = (%#x, %#x), want both %#x", obj.friendListDirtyMask, obj.friendListPlayerMask, tc.want)
			}
		})
	}
}

func TestObjectPlayerMasksClear4E80C0CachesLoadsAndUsesLiveSuccessor(t *testing.T) {
	stale := &clearPlayerFriendListStateObject4E80C0{name: "stale", friendListDirtyMask: 0xffffffff, friendListPlayerMask: 0xffffffff}
	replacement := &clearPlayerFriendListStateObject4E80C0{name: "replacement", friendListDirtyMask: 0x16, friendListPlayerMask: 0x1e}
	obj := &clearPlayerFriendListStateObject4E80C0{name: "obj", friendListDirtyMask: 0x0f, friendListPlayerMask: 0x1f, next: stale}
	first := obj
	var events []string
	hooks := clearPlayerFriendListStateTestHooks4E80C0(&events, &first)
	baseStore36 := hooks.storeFriendListPlayerMask
	hooks.storeFriendListPlayerMask = func(current *clearPlayerFriendListStateObject4E80C0, value uint32) {
		baseStore36(current, value)
		if current == obj {
			current.friendListDirtyMask = 0xffffffff
			current.next = replacement
		}
	}

	got := clearPlayerFriendListState4E80C0(3, hooks)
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
		"first",
		"load36:obj", "load35:obj", "store36:obj:0x17", "store35:obj:0x7", "next:obj",
		"load36:replacement", "load35:replacement", "store36:replacement:0x16", "store35:replacement:0x16", "next:replacement",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}
