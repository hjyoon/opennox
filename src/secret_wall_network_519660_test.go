package opennox

import (
	"image"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func TestSyncSecretWallOpenState519660(t *testing.T) {
	core := server.New(nil, nil, strman.New())
	t.Cleanup(core.Close)
	if core.Walls.Init() == 0 {
		t.Fatal("initialize wall grid")
	}
	t.Cleanup(core.Walls.Free)
	srv := &Server{Server: core}
	tile := core.Walls.CreateAtGrid(image.Pt(48, 62))
	if tile == nil {
		t.Fatal("create secret wall tile")
	}
	secret := &server.SecretWall{GridX: 48, GridY: 62, State: server.SecretWallOpen}
	tile.AttachSecret(secret, 0x1234)

	addPlayerUnit := func(slot ntype.PlayerInd) *server.Player {
		player := core.Players.ResetInd(slot)
		update := &server.PlayerUpdateData{Player: player}
		player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
		return player
	}
	observer := addPlayerUnit(2)
	core.Players.ResetInd(7) // Active without a unit.
	last := addPlayerUnit(31)
	last.Active = 0

	var recipients []int
	var packets [][3]byte
	opcode := netmsg.MSG_OPEN_WALL
	core.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
		if len(packet) != 3 || related != nil || remove != 1 || sequence != 0 {
			t.Fatalf("wall packet routing: %x related %p remove %d sequence %d", packet, related, remove, sequence)
		}
		recipients = append(recipients, recipient)
		packets = append(packets, [3]byte(packet))
		if recipient == observer.Index() {
			if opcode == netmsg.MSG_OPEN_WALL {
				last.Active = 1
			} else {
				last.Active = 0
			}
		}
		return 0
	}
	check := func(wantRecipients []int, wantMask uint32) {
		t.Helper()
		if !slices.Equal(recipients, wantRecipients) || secret.OpenStateRecipientMask != wantMask {
			t.Fatalf("recipients %v, mask %08x, want %v and %08x",
				recipients, secret.OpenStateRecipientMask, wantRecipients, wantMask)
		}
		for _, packet := range packets {
			if want := [3]byte{byte(opcode), 0x34, 0x12}; packet != want {
				t.Fatalf("wall packet %x, want %x", packet, want)
			}
		}
		recipients, packets = nil, nil
	}

	srv.syncSecretWallOpenState_519660(secret, observer.PlayerUnit)
	check([]int{2, 31}, 1<<2)
	srv.syncSecretWallOpenState_519660(secret, observer.PlayerUnit)
	check(nil, 1<<2)

	opcode = netmsg.MSG_CLOSE_WALL
	secret.State = server.SecretWallClosed
	srv.syncSecretWallOpenState_519660(secret, observer.PlayerUnit)
	check([]int{2}, 0)

	// GAME.EXE 005196AC broadcasts for an unrecognized state even with a set bit.
	opcode = netmsg.MSG_OPEN_WALL
	secret.State, secret.OpenStateRecipientMask = 255, 1<<2
	srv.syncSecretWallOpenState_519660(secret, observer.PlayerUnit)
	check([]int{2, 31}, 1<<2)

	secret.GridX++
	srv.syncSecretWallOpenState_519660(secret, observer.PlayerUnit)
	check(nil, 1<<2)
}

func TestEachSecretWallInWorldBounds517F00(t *testing.T) {
	last := &server.SecretWall{GridX: 2, GridY: 2}
	first := &server.SecretWall{Next: last, GridX: 1, GridY: 1}
	bounds := types.Rectf{Min: types.Ptf(23, 22), Max: types.Ptf(float32(math.NaN()), 47)}
	var seen []*server.SecretWall
	eachSecretWallInWorldBounds_517F00(first, bounds, func(secret *server.SecretWall) {
		seen = append(seen, secret)
	})
	if !slices.Equal(seen, []*server.SecretWall{last}) {
		t.Fatalf("secret wall selection %p, want %p", seen, last)
	}
}

func TestSeedSecretWallRecipientState4DF2A0(t *testing.T) {
	closed := &server.SecretWall{State: server.SecretWallOpen, OpenStateRecipientMask: ^uint32(0)}
	open := &server.SecretWall{Next: closed, Flags: server.SecretWallFlagDefaultOpen, State: server.SecretWallClosed}
	seedSecretWallRecipientState_4DF2A0(open, 63)
	if open.OpenStateRecipientMask != 1<<31 || closed.OpenStateRecipientMask != 0x7fffffff {
		t.Fatalf("default open mask %08x, default closed mask %08x", open.OpenStateRecipientMask, closed.OpenStateRecipientMask)
	}
}
