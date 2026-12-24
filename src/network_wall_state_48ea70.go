package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

const (
	magicWallChangeTileIndex = iota + 1
	magicWallChangeDirection
	magicWallChangeVariation
	magicWallChangeGridX
	magicWallChangeGridY
	magicWallChangeSize
)

// GAME.EXE 004FF7B0 and 004FF900 emit the format read at 0048FB90.
type magicWallChangePacket [magicWallChangeSize]byte

func newMagicWallChangePacket(tileIndex, direction, variation, gridX, gridY byte) magicWallChangePacket {
	return magicWallChangePacket{
		0:                        byte(netmsg.MSG_CHANGE_OR_ADD_WALL_MAGIC),
		magicWallChangeTileIndex: tileIndex,
		magicWallChangeDirection: direction,
		magicWallChangeVariation: variation,
		magicWallChangeGridX:     gridX,
		magicWallChangeGridY:     gridY,
	}
}

func (packet *magicWallChangePacket) gridPos() image.Point {
	return image.Pt(int(packet[magicWallChangeGridX]), int(packet[magicWallChangeGridY]))
}

const (
	magicWallRemoveGridX = iota + 1
	magicWallRemoveGridY
	magicWallRemoveSize
)

// GAME.EXE 004FF955 emits the format read at 0048FBE8.
type magicWallRemovePacket [magicWallRemoveSize]byte

func newMagicWallRemovePacket(gridX, gridY byte) magicWallRemovePacket {
	return magicWallRemovePacket{
		0:                    byte(netmsg.MSG_REMOVE_WALL_MAGIC),
		magicWallRemoveGridX: gridX,
		magicWallRemoveGridY: gridY,
	}
}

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
		if len(data) < magicWallChangeSize {
			return -1
		}
		if !hooks.connected() {
			return magicWallChangeSize
		}
		packet := (*magicWallChangePacket)(data)
		wallTile := hooks.wallAtGrid(packet.gridPos())
		if wallTile == nil {
			// GAME.EXE 0048FBB5 rereads the datagram after the failed lookup.
			wallTile = hooks.createAtGrid(packet.gridPos())
		}
		if wallTile != nil {
			wallTile.TileIndex = packet[magicWallChangeTileIndex]
			wallTile.Direction = packet[magicWallChangeDirection]
			wallTile.Variation = packet[magicWallChangeVariation]
		}
		return magicWallChangeSize

	case netmsg.MSG_REMOVE_WALL_MAGIC:
		if len(data) < magicWallRemoveSize {
			return -1
		}
		if !hooks.connected() {
			return magicWallRemoveSize
		}
		packet := (*magicWallRemovePacket)(data)
		pos := image.Pt(int(packet[magicWallRemoveGridX]), int(packet[magicWallRemoveGridY]))
		if wallTile := hooks.wallAtGrid(pos); wallTile != nil {
			hooks.deleteAtGrid(wallTile.GridPos())
		}
		return magicWallRemoveSize
	default:
		return -1
	}
}

func (c *Client) handleWallStatePacketNative48EA70(op netmsg.Op, data []byte) int {
	return handleWallStateNative48EA70(op, data, wallStateHooks48EA70{
		connected: nox_client_isConnected,
		host:      func() bool { return noxflags.HasGame(noxflags.GameHost) },
		secretByID: func(replicationID uint16) *server.Wall {
			return findSecretWallByReplicationID_410550(c.srv.Walls.FirstSecret_410780(), replicationID)
		},
		wallAtGrid:   c.srv.Walls.GetWallAtGrid,
		createAtGrid: c.srv.Walls.CreateAtGrid,
		deleteAtGrid: c.srv.Walls.DeleteAtGrid,
	})
}
