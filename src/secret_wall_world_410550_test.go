//go:build !server

package opennox

import (
	"encoding/binary"
	"image"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSecretWallPacketsUseReceivingWorld_410550(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_SECRET_WALL_PACKET_WORLD_CHILD") {
		return
	}
	guest, other := newWallMapTestClient(t), newWallMapTestClient(t)
	pos, nextPos := image.Pt(12, 14), image.Pt(14, 14)
	payload := taggedWallTestPayload(1, pos)
	binary.LittleEndian.PutUint16(payload[2:4], 2)
	payload = binary.LittleEndian.AppendUint32(payload, 4)
	payload = append(payload, 0) // Closed at load.
	payload = binary.LittleEndian.AppendUint32(payload, uint32(nextPos.X))
	payload = binary.LittleEndian.AppendUint32(payload, uint32(nextPos.Y))
	payload = binary.LittleEndian.AppendUint32(payload, 6)
	payload = append(payload, 0)
	mapPath := writeWallMapTestFile(t,
		wallMapTestSection{"WallMap", testWallGridPayload(7, 12, 14, 0xff)},
		wallMapTestSection{"SecretWalls", payload},
	)
	noxClient, noxServer = other, other.srv
	for _, c := range []*Client{guest, other} {
		for _, grid := range []image.Point{pos, nextPos} {
			if c.srv.Walls.CreateAtGrid(grid) == nil {
				t.Fatalf("create secret wall tile at %v", grid)
			}
		}
		loadWallMapForTest(t, c, mapPath, false)
	}
	received := guest.srv.Walls.GetWallAtGrid(pos).Secret()
	unrelated := other.srv.Walls.GetWallAtGrid(pos).Secret()
	if received == nil || unrelated == nil || received.State != server.SecretWallClosed || unrelated.State != server.SecretWallClosed {
		t.Fatal("both maps must start with a closed secret wall")
	}
	legacy.SetClientConnectionWord_43C720(1)
	t.Cleanup(func() { legacy.SetClientConnectionWord_43C720(0) })
	packet := []byte{byte(netmsg.MSG_OPEN_WALL), 0, 0}
	if got := guest.handleWallStatePacketNative48EA70(netmsg.MSG_OPEN_WALL, packet); got != len(packet) {
		t.Fatalf("opening packet consumed %d bytes, want %d", got, len(packet))
	}
	if received.State != server.SecretWallOpen || received.SlideProgress != server.SecretWallFullyOpenProgress {
		t.Errorf("receiving world's secret wall did not open: state %d, slide %d", received.State, received.SlideProgress)
	}
	if unrelated.State != server.SecretWallClosed || unrelated.SlideProgress != 0 {
		t.Errorf("opening packet changed the unrelated world: state %d, slide %d", unrelated.State, unrelated.SlideProgress)
	}
	packet[0] = byte(netmsg.MSG_CLOSE_WALL)
	if got := guest.handleWallStatePacketNative48EA70(netmsg.MSG_CLOSE_WALL, packet); got != len(packet) {
		t.Fatalf("closing packet consumed %d bytes, want %d", got, len(packet))
	}
	if received.State != server.SecretWallClosed || received.SlideProgress != 0 {
		t.Errorf("receiving world's secret wall did not close: state %d, slide %d", received.State, received.SlideProgress)
	}

	received.State, received.SlideProgress = server.SecretWallOpening, server.SecretWallFullyOpenProgress-1
	unrelated.State, unrelated.SlideProgress = server.SecretWallOpening, server.SecretWallFullyOpenProgress-1
	guest.srv.SetTickRate(27)
	other.srv.SetTickRate(35)
	legacy.UpdateSecretWallMotion_51B5D8(guest.srv.Server)
	if received.State != server.SecretWallOpen || received.DwellFramesRemaining != 4*27 {
		t.Errorf("receiving world's motion state %d, dwell %d", received.State, received.DwellFramesRemaining)
	}
	if unrelated.State != server.SecretWallOpening || unrelated.SlideProgress != server.SecretWallFullyOpenProgress-1 {
		t.Errorf("motion tick changed the unrelated world: state %d, slide %d", unrelated.State, unrelated.SlideProgress)
	}

	guestList, otherList := guest.srv.Walls.FirstSecret_410780(), other.srv.Walls.FirstSecret_410780()
	if guestList == nil || guestList.NextWall() != received || otherList == nil || otherList.NextWall() != unrelated {
		t.Fatal("each world's list should have its second record before its first")
	}
	guest.srv.Walls.RemoveSecret_4107A0(received)
	if guest.srv.Walls.FirstSecret_410780() != guestList || guestList.NextWall() != nil || otherList.NextWall() != unrelated {
		t.Error("removing the tail changed the list order or reached the other world")
	}
	guest.srv.Walls.ClearSecret_410730()
	if guest.srv.Walls.FirstSecret_410780() != nil || other.srv.Walls.FirstSecret_410780() != otherList {
		t.Error("clearing one world changed another world's secret wall list")
	}
}
