package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

type wallStateHooks48EA70 struct {
	connected    func() bool
	host         func() bool
	secretByID   func(uint16) *server.Wall
	wallAtGrid   func(image.Point) *server.Wall
	createAtGrid func(image.Point) *server.Wall
	deleteAtGrid func(image.Point)
}

// findSecretWallByReplicationID_410550 walks the map list using the wire ID.
// GAME.EXE PE32 offset 0x00F550.
func findSecretWallByReplicationID_410550(first *server.SecretWall, replicationID uint16) *server.Wall {
	for secret := first; secret != nil; secret = secret.NextWall() {
		if secret.Wall.ReplicationID == replicationID {
			return secret.Wall
		}
	}
	return nil
}

func handleWallStateNative48EA70(op netmsg.Op, data []byte, hooks wallStateHooks48EA70) int {
	switch op {
	case netmsg.MSG_OPEN_WALL, netmsg.MSG_CLOSE_WALL:
		// GAME.EXE 0048FC58 and 0048FCA6, PE32 0x08FC58 and 0x08FCA6.
		const size = 3
		if len(data) < size {
			return -1
		}
		if !hooks.connected() || hooks.host() {
			return size
		}
		replicationID := binary.LittleEndian.Uint16(data[1:size])
		wallTile := hooks.secretByID(replicationID)
		secret := wallTile.Secret()
		if secret == nil {
			return size
		}
		if op == netmsg.MSG_OPEN_WALL {
			secret.SlideProgress = server.SecretWallFullyOpenProgress
			secret.State = server.SecretWallOpen
		} else {
			secret.SlideProgress = 0
			secret.State = server.SecretWallClosed
		}
		return size

	case netmsg.MSG_CHANGE_OR_ADD_WALL_MAGIC:
		const size = 6
		if len(data) < size {
			return -1
		}
		if !hooks.connected() {
			return size
		}
		pos := image.Pt(int(data[4]), int(data[5]))
		wl := hooks.wallAtGrid(pos)
		if wl == nil {
			wl = hooks.createAtGrid(pos)
		}
		if wl != nil {
			wl.TileIndex = data[1]
			wl.Direction = data[2]
			wl.Variation = data[3]
		}
		return size

	case netmsg.MSG_REMOVE_WALL_MAGIC:
		const size = 3
		if len(data) < size {
			return -1
		}
		if !hooks.connected() {
			return size
		}
		if wl := hooks.wallAtGrid(image.Pt(int(data[1]), int(data[2]))); wl != nil {
			hooks.deleteAtGrid(wl.GridPos())
		}
		return size
	default:
		return -1
	}
}

func (c *Client) handleWallStatePacketNative48EA70(op netmsg.Op, data []byte) int {
	return handleWallStateNative48EA70(op, data, wallStateHooks48EA70{
		connected: nox_client_isConnected,
		host:      func() bool { return noxflags.HasGame(noxflags.GameHost) },
		secretByID: func(replicationID uint16) *server.Wall {
			return findSecretWallByReplicationID_410550(firstSecretWall_410780(), replicationID)
		},
		wallAtGrid:   c.srv.Walls.GetWallAtGrid,
		createAtGrid: c.srv.Walls.CreateAtGrid,
		deleteAtGrid: c.srv.Walls.DeleteAtGrid,
	})
}
