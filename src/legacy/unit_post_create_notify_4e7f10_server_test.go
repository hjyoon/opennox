package legacy

import (
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestUnitPostCreateNotifyNative4E7F10(t *testing.T) {
	created := &server.Object{FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xaaaaaaaa, KnownPlayerMask: 0x11223344}
	enemyUnit := &server.Object{TypeInd: 17}
	friendlyUnit := &server.Object{TypeInd: 18}
	second := &server.Player{PlayerInd: 0x22, PlayerUnit: friendlyUnit}
	first := &server.Player{PlayerInd: 0x21, PlayerUnit: enemyUnit}
	var events []string
	got := initObjectFriendListNative4E7F10(created, initObjectFriendListNativeDeps4E7F10{
		firstPlayer: func() *server.Player {
			events = append(events, "first")
			return first
		},
		nextPlayer: func(player *server.Player) *server.Player {
			switch player {
			case first:
				events = append(events, "next:first")
				return second
			case second:
				events = append(events, "next:second")
				return nil
			default:
				t.Fatalf("unexpected next player %p", player)
				return nil
			}
		},
		isFriendlyForSync: func(unit, obj *server.Object) int32 {
			events = append(events, "friendly")
			if obj != created {
				t.Fatalf("created object = %p, want %p", obj, created)
			}
			if unit == friendlyUnit {
				return 1
			}
			return 0
		},
	})
	if got != nil {
		t.Fatalf("return = %p, want nil", got)
	}
	if created.FriendListDirtyMask != 4 || created.FriendListPlayerMask != 4 {
		t.Fatalf("masks = (%#x, %#x), want (4, 4)", created.FriendListDirtyMask, created.FriendListPlayerMask)
	}
	if created.KnownPlayerMask != 0x11223344 || first.PlayerInd != 0x21 || second.PlayerInd != 0x22 {
		t.Fatal("native adapter changed an unrelated field")
	}
	wantEvents := []string{"first", "friendly", "next:first", "friendly", "next:second"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
}

func TestUnitPostCreateNotifyNative4E7F10NilFaultsBeforeFirstPlayer(t *testing.T) {
	firstCalled := false
	defer func() {
		if recover() == nil {
			t.Fatal("nil object returned without a panic")
		}
		if firstCalled {
			t.Fatal("player list was read before the first object store fault")
		}
	}()
	initObjectFriendListNative4E7F10(nil, initObjectFriendListNativeDeps4E7F10{
		firstPlayer: func() *server.Player {
			firstCalled = true
			return nil
		},
	})
}
