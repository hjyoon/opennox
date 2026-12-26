package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectDecayTickUsesTheTickingWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	active := &Server{Server: server.New(nil, nil, nil)}
	world := &Server{Server: server.New(nil, nil, nil)}
	t.Cleanup(active.Server.Close)
	t.Cleanup(world.Server.Close)
	noxServer = active
	active.SetFrame(100)
	world.SetFrame(10)

	activeDue := &server.Object{XStatusFlags: 1}
	held := &server.Object{InvHolder: &server.Object{}, XStatusFlags: 2}
	due := &server.Object{XStatusFlags: 4}
	future := &server.Object{XStatusFlags: 8}
	active.DeleteAfter(activeDue, 0)
	world.DeleteAfter(held, 0)
	world.DeleteAfter(due, 0)
	world.DeleteAfter(future, 1)

	world.updateWorldObjects_51B100()
	if active.Objs.PendingDeletionList != nil || activeDue.XStatusFlags != 1 {
		t.Error("a secondary tick processed the active decay queue")
	}
	if world.Objs.PendingDeletionList != due || !due.Flags().Has(object.FlagDestroyed) ||
		due.DeletionMarkedFrame != 10 || due.XStatusFlags != 0x84 {
		t.Errorf("due object = head %p, flags %#x, frame %d, status %#x",
			world.Objs.PendingDeletionList, uint32(due.Flags()), due.DeletionMarkedFrame, due.XStatusFlags)
	}
	if held.Flags().Has(object.FlagDestroyed) || future.Flags().Has(object.FlagDestroyed) ||
		held.XStatusFlags != 2 || future.XStatusFlags != 8 || due.NextPendingDeletion != nil {
		t.Error("held or future object was marked for deletion")
	}

	world.SetFrame(11)
	world.updateWorldObjects_51B100()
	if world.Objs.PendingDeletionList != future || future.NextPendingDeletion != due || future.DeletionMarkedFrame != 11 {
		t.Error("future object did not expire at the next frame")
	}
	active.updateWorldObjects_51B100()
	if active.Objs.PendingDeletionList != activeDue || activeDue.DeletionMarkedFrame != 100 || activeDue.XStatusFlags != 0x81 {
		t.Error("the active decay queue did not run on its own frame")
	}
}
