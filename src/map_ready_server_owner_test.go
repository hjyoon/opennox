package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapReceiptSyncUsesItsOwningServer4DE410(t *testing.T) {
	first := NewServer(nil, nil, strman.New())
	t.Cleanup(first.Close)
	other := &Server{Server: &server.Server{}}

	const recipient = 7
	player := first.Players.ByIndRaw(recipient)
	player.Active, player.PlayerInd = 1, 2
	first.MapSend.ResetMapTransferTable_519870()

	owned := &server.Object{
		ObjClass: object.ClassWeapon, PendingSyncMask: 0x10, KnownPlayerMask: 0xffff,
	}
	foreign := &server.Object{
		ObjClass: object.ClassWeapon, PendingSyncMask: 0x20, KnownPlayerMask: 0xffff,
	}
	owned.RecipientSyncFlags[recipient] = 0xfedc0123
	foreign.RecipientSyncFlags[recipient] = 0xfedc0456
	first.Objs.SetObjects(owned)
	other.Objs.SetObjects(foreign)
	t.Cleanup(func() {
		first.Objs.SetObjects(nil)
		other.Objs.SetObjects(nil)
	})
	previousServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return other }
	t.Cleanup(func() { legacy.GetServer = previousServer })

	first.MapSend.EndReceive(recipient)

	const bit = 1 << recipient
	if player.Index() != recipient || owned.PendingSyncMask != 0x10|bit ||
		owned.KnownPlayerMask != 0xffff&^bit || owned.RecipientSyncFlags[recipient] != 0x123 ||
		foreign.PendingSyncMask != 0x20 || foreign.KnownPlayerMask != 0xffff ||
		foreign.RecipientSyncFlags[recipient] != 0xfedc0456 {
		t.Fatalf("player=%d, owner masks=%#x/%#x/%#x, unrelated masks=%#x/%#x/%#x", player.Index(),
			owned.PendingSyncMask, owned.KnownPlayerMask, owned.RecipientSyncFlags[recipient],
			foreign.PendingSyncMask, foreign.KnownPlayerMask, foreign.RecipientSyncFlags[recipient])
	}
}
