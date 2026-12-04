package server

import "testing"

func TestMonsterMarkUpdateNative4E8020UsesNativeFields(t *testing.T) {
	obj := &Object{StateFrame: 0x11223344, HostilityDirtyMask: 0x11, HostilityMask: 0x1, KnownPlayerMask: 0x55667788}
	hostileUnit := &Object{TypeInd: 17}
	second := &Player{PlayerInd: 34, PlayerUnit: hostileUnit}
	first := &Player{PlayerInd: 32}
	monsterMarkUpdateNative4E8020(obj, monsterMarkUpdateNativeDeps4E8020{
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
		isHostile: func(unit, marked *Object) int32 {
			if unit != hostileUnit || marked != obj {
				t.Fatalf("hostility args = (%p, %p), want (%p, %p)", unit, marked, hostileUnit, obj)
			}
			return 1
		},
	})
	if obj.HostilityDirtyMask != 0x14 || obj.HostilityMask != 0x4 {
		t.Fatalf("masks = (%#x, %#x), want (0x14, 0x4)", obj.HostilityDirtyMask, obj.HostilityMask)
	}
	if obj.StateFrame != 0x11223344 || obj.KnownPlayerMask != 0x55667788 || first.PlayerInd != 32 || second.PlayerInd != 34 {
		t.Fatal("native adapter changed an unrelated field")
	}
}

func TestServerMonsterMarkUpdate4E8020EmptyListDoesNotTouchNilObject(t *testing.T) {
	s := &Server{}
	s.Nox_xxx_monsterMarkUpdate_4E8020(nil)
}

func TestServerMonsterMarkUpdate4E8020UsesActualPlayerList(t *testing.T) {
	s := &Server{}
	s.Players.list = []Player{{Active: 1, PlayerInd: 63}}
	obj := &Object{HostilityDirtyMask: 0xffffffff, HostilityMask: 0xffffffff}
	s.Nox_xxx_monsterMarkUpdate_4E8020(obj)
	if obj.HostilityDirtyMask != 0x7fffffff || obj.HostilityMask != 0x7fffffff {
		t.Fatalf("masks = (%#x, %#x), want both 0x7fffffff", obj.HostilityDirtyMask, obj.HostilityMask)
	}
}
