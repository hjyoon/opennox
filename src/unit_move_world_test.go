package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestUnitMoveResyncUsesTheMovingPlayersWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer := noxServer
	oldOverride := server.MonsterSightScanOverrideFrame_833B18()
	t.Cleanup(func() {
		noxServer = oldServer
		server.SetMonsterSightScanOverrideFrame_833B18(oldOverride)
	})
	newMatch := func(t *testing.T) *Server {
		t.Helper()
		s := NewServer(nil, console.NewMultiPrinter(), strman.New())
		t.Cleanup(s.Close)
		s.Map.Init()
		t.Cleanup(s.Map.Free)
		if !s.Objs.Init(6) {
			t.Fatal("could not initialize the world object pool")
		}
		return s
	}
	for _, tc := range []struct {
		name        string
		otherOnline bool
	}{
		{name: "local movement beside online match"},
		{name: "online movement beside local match", otherOnline: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, other := newMatch(t), newMatch(t)
			noxServer = active
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			game := noxflags.GameHost | noxflags.GameModeArena
			active.GameFlags.Flags_5D53A4, other.GameFlags.Flags_5D53A4 = game, game
			if tc.otherOnline {
				other.GameFlags.Flags_5D53A4 |= noxflags.GameOnline
			} else {
				active.GameFlags.Flags_5D53A4 |= noxflags.GameOnline
			}
			const slot, frame = 7, 0x11223344
			const known, pending = 0x380, 0x10000
			other.SetFrame(frame)
			mover := other.Objs.NewObject(&server.ObjectType{})
			player := other.Players.ResetInd(slot)
			player.PlayerInd, player.PlayerUnit = slot, mover
			update := &server.PlayerUpdateData{Player: player, DrawableResetFrame: 0x55}
			mover.ObjClass, mover.UpdateData = object.ClassPlayer, unsafe.Pointer(update)
			start, dest := types.Ptf(250, 260), types.Ptf(420, 440)
			other.CreateObjectAt(mover, nil, start)
			peer := other.Objs.NewObject(&server.ObjectType{})
			other.CreateObjectAt(peer, nil, types.Ptf(270, 280))
			sentinel := active.Objs.NewObject(&server.ObjectType{})
			active.CreateObjectAt(sentinel, nil, types.Ptf(270, 280))
			active.ObjectsAddPending()
			other.ObjectsAddPending()
			mover.KnownPlayerMask = known
			peer.KnownPlayerMask, peer.PendingSyncMask = known, pending
			sentinel.KnownPlayerMask, sentinel.PendingSyncMask = known, pending
			active.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int {
				t.Error("the active match sent a packet for another match's movement")
				return 0
			}
			var reports [][]byte
			other.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				if recipient != slot || related != nil || remove != 0 || sequence != server.ImportantPacketSequenced {
					t.Errorf("unexpected send to %d, object %p, remove %d and sequence mode %d", recipient, related, remove, sequence)
				}
				reports = append(reports, bytes.Clone(packet))
				return 1
			}
			asObjectS(mover).SetPos(dest)
			if mover.WorldPosition != dest || mover.NextPosition != dest || mover.PreviousPosition != dest || player.ViewCenterPos != dest {
				t.Error("movement did not update the position and camera")
			}
			if tc.otherOnline {
				want := []byte{0xea, 0x44, 0x33, 0x22, 0x11}
				if update.DrawableResetFrame != frame || len(reports) != 1 || !bytes.Equal(reports[0], want) {
					t.Errorf("unexpected drawable reset at %#x with packets %x", update.DrawableResetFrame, reports)
				}
				if peer.KnownPlayerMask != 0x300 || peer.PendingSyncMask != 0x10080 {
					t.Errorf("recipient resync bits = %#x/%#x, want 0x300/0x10080", peer.KnownPlayerMask, peer.PendingSyncMask)
				}
			} else if update.DrawableResetFrame != 0x55 || len(reports) != 0 || peer.KnownPlayerMask != known || peer.PendingSyncMask != pending {
				t.Errorf("offline movement queued a drawable reset at %#x, packets %x, resync bits %#x/%#x", update.DrawableResetFrame, reports, peer.KnownPlayerMask, peer.PendingSyncMask)
			}
			if mover.KnownPlayerMask != known || sentinel.KnownPlayerMask != known || sentinel.PendingSyncMask != pending {
				t.Error("movement cleared a player or another match's visibility bits")
			}
		})
	}
}
