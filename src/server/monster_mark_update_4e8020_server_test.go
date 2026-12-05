package server

import "testing"

func TestMonsterMarkUpdateNative4E8020UsesNativeFields(t *testing.T) {
	obj := &Object{StateFrame: 0x11223344, FriendListDirtyMask: 0x11, FriendListPlayerMask: 0x1, KnownPlayerMask: 0x55667788}
	friendlyUnit := &Object{TypeInd: 17}
	second := &Player{PlayerInd: 34, PlayerUnit: friendlyUnit}
	first := &Player{PlayerInd: 32}
	refreshObjectFriendListNative4E8020(obj, refreshObjectFriendListNativeDeps4E8020{
		firstPlayer: func() *Player { return first },
		nextPlayer: func(player *Player) *Player {
			switch player {
			case first:
				return second
			case second:
				return nil
			default:
				t.Fatalf("unexpected player %p", player)
				return nil
			}
		},
		isFriendlyForSync: func(unit, marked *Object) int32 {
			if unit != friendlyUnit || marked != obj {
				t.Fatalf("friend-list relation args = (%p, %p), want (%p, %p)", unit, marked, friendlyUnit, obj)
			}
			return 1
		},
	})
	if obj.FriendListDirtyMask != 0x14 || obj.FriendListPlayerMask != 0x4 {
		t.Fatalf("masks = (%#x, %#x), want (0x14, 0x4)", obj.FriendListDirtyMask, obj.FriendListPlayerMask)
	}
	if obj.StateFrame != 0x11223344 || obj.KnownPlayerMask != 0x55667788 || first.PlayerInd != 32 || second.PlayerInd != 34 {
		t.Fatal("native adapter changed an unrelated field")
	}
}

func TestServerMonsterMarkUpdate4E8020EmptyListDoesNotTouchNilObject(t *testing.T) {
	s := &Server{}
	s.RefreshObjectFriendList_4E8020(nil)
}

func TestServerMonsterMarkUpdate4E8020UsesActualPlayerList(t *testing.T) {
	s := &Server{}
	s.Players.list = []Player{{Active: 1, PlayerInd: 63}}
	obj := &Object{FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xffffffff}
	s.RefreshObjectFriendList_4E8020(obj)
	if obj.FriendListDirtyMask != 0x7fffffff || obj.FriendListPlayerMask != 0x7fffffff {
		t.Fatalf("masks = (%#x, %#x), want both 0x7fffffff", obj.FriendListDirtyMask, obj.FriendListPlayerMask)
	}
}
