package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

func serverUpdateRate_40A6C0() int {
	return int(memmap.Uint32(0x587000, 4728))
}

func nox_netlist_addToMsgListSrv(ind ntype.PlayerInd, buf []byte) bool {
	c := noxClient
	s := noxServer
	return s.NetList.AddToMsgListSrv(ind, buf, func(ind ntype.PlayerInd) {
		// Flush old data to network.
		if ind == server.HostPlayerIndex {
			c.nox_netlist_receiveCli_494E90()
		} else {
			s.NetStr.ByPlayer(s.Players.ByInd(ind)).FlushAndPoll()
		}
	})
}

func (c *Client) nox_netlist_receiveCli_494E90() int {
	const ind = server.HostPlayerIndex
	// GAME.EXE decodes both queues even when empty. A successful empty
	// update lets the host keep drawing during the round-end pause.
	c.nox_xxx_netOnPacketRecvCli48EA70(ind, c.srv.NetList.CopyPacketsB(ind))
	res := c.nox_xxx_netOnPacketRecvCli48EA70(ind, c.srv.NetList.CopyPacketsA(ind, netlist.Kind1))
	if res != 0 {
		legacy.DispatchClientSequencePackets_48D660()
	}
	return res
}

func writeNextObjectUpdate_4DF8F0(recipient ntype.PlayerInd, output []byte) int {
	s := noxServer
	if s.NetList.ByInd(recipient, netlist.Kind2).Count() == 0 {
		return 0
	}
	maxDelta := 127
	objectPacket := findQueuedObjectPosition_4DF5E0(recipient, 127)
	fullPosition := false
	prefixBytes := 0
	if objectPacket == nil {
		for {
			maxDelta += 127
			if maxDelta > 4064 {
				return 0
			}
			objectPacket = findQueuedObjectPosition_4DF5E0(recipient, maxDelta)
			if objectPacket != nil {
				if maxDelta <= 127 {
					break
				}
				output[0] = 0
				fullPosition = true
				prefixBytes++
				break
			}
		}
	}
	recordBytes := writeObjectUpdateRecord_4DF9B0(output[prefixBytes:], objectPacket, fullPosition)
	if recordBytes == -1 {
		return prefixBytes
	}
	s.NetList.ByInd(recipient, netlist.Kind2).FindAndFreeBuf(objectPacket)
	return prefixBytes + recordBytes
}

func findQueuedObjectPosition_4DF5E0(recipient ntype.PlayerInd, maxDelta int) []byte {
	s := noxServer
	previousX := outgoingUpdatePreviousX_752030
	previousY := outgoingUpdatePreviousY_752034
	var matchingPacket []byte
	s.NetList.ByInd(recipient, netlist.Kind2).Each(func(packet []byte) bool {
		if len(packet) < 9 {
			return false
		}
		var distanceX int
		if worldX := int(binary.LittleEndian.Uint16(packet[5:])); worldX-int(previousX) >= 0 {
			distanceX = worldX - int(previousX)
		} else {
			distanceX = int(previousX) - worldX
		}
		if distanceX >= maxDelta {
			return false
		}
		var distanceY int
		if worldY := int(binary.LittleEndian.Uint16(packet[7:])); worldY-int(previousY) >= 0 {
			distanceY = worldY - int(previousY)
		} else {
			distanceY = int(previousY) - worldY
		}
		if distanceY >= maxDelta {
			return false
		}
		matchingPacket = packet
		return true
	})
	return matchingPacket
}

func findObjectAlias_57B930(aliases *[255]server.PlayerObjectAlias, netCode, typeID uint16, currentFrame uint32) byte {
	firstAlias := int(byte(netCode))
	if firstAlias == 255 || firstAlias == 0 {
		firstAlias = 1
	}
	alias := firstAlias
	for {
		entry := &aliases[alias]
		if entry.NetCode == netCode && entry.TypeID == typeID {
			if entry.ValidThroughFrame >= currentFrame {
				return byte(alias)
			}
			break
		}
		alias++
		if alias == 255 {
			alias = 1
		}
		if alias == firstAlias {
			break
		}
	}
	return 255
}

func isUpdateTimestamp_4DF7F0(b []byte) bool {
	return len(b) != 0 && (b[0] == byte(netmsg.MSG_TIMESTAMP) || b[0] == byte(netmsg.MSG_FULL_TIMESTAMP))
}

func writeServerUpdateMessage_4DFAF0(dst []byte, src []byte) int {
	if len(dst) < len(src) {
		return 0
	}
	copy(dst, src)
	return len(src)
}

func writeUpdateStreamTerminator_4DF8C0(b []byte) int {
	if len(b) < 3 {
		return 0
	}
	b[0] = 0
	b[1] = 0
	b[2] = 0
	return 3
}

var (
	outgoingObjectAliases_75203C    *[255]server.PlayerObjectAlias
	serverUpdateBytesWritten_752044 int
	outgoingUpdatePreviousX_752030  uint16
	outgoingUpdatePreviousY_752034  uint16
)

func getServerUpdateBytesWritten_4DFB20() int {
	return serverUpdateBytesWritten_752044
}

func (s *Server) writeServerUpdate_4DF630(conn netlib.StreamID, output []byte) int {
	recipient := conn.Player()
	player := s.Players.ByInd(recipient)
	*memmap.PtrUint32(0x5D4594, 1563308) = 0
	serverUpdateBytesWritten_752044 = 0
	outgoingObjectAliases_75203C = &player.ObjectAliases
	timestampPacket := s.NetList.ByInd(recipient, netlist.Kind2).Get()
	var written int
	if isUpdateTimestamp_4DF7F0(timestampPacket) {
		written += copy(output[written:written+len(timestampPacket)], timestampPacket)
		if playerPacket := s.NetList.ByInd(recipient, netlist.Kind2).Get(); len(playerPacket) != 0 {
			output[written] = byte(netmsg.MSG_UPDATE_STREAM)
			written++
			packetBytes := writePlayerUpdateStreamStart_4DF810(output[written:], playerPacket)
			if packetBytes == 0 {
				written--
				return written
			}
			written += packetBytes
			for {
				packetBytes := writeNextObjectUpdate_4DF8F0(recipient, output[written:])
				written += packetBytes
				if packetBytes == 0 {
					break
				}
			}
			written += writeUpdateStreamTerminator_4DF8C0(output[written:])
		}
	}
	for packet := s.NetList.ByInd(recipient, netlist.Kind1).Get(); len(packet) != 0; packet = s.NetList.ByInd(recipient, netlist.Kind1).Get() {
		if packet[0] != byte(netmsg.MSG_FX_SENTRY_RAY) || legacy.InternetGameFlag_85B7B0() != 1 || (s.Frame()%uint32(serverUpdateRate_40A6C0()) == 0) {
			packetBytes := writeServerUpdateMessage_4DFAF0(output[written:], packet)
			if packetBytes == 0 {
				return written
			}
			written += packetBytes
		}
	}
	serverUpdateBytesWritten_752044 = written
	if legacy.InternetGameFlag_85B7B0() == 0 || (s.Frame()%uint32(serverUpdateRate_40A6C0()) == 0) || noxflags.HasGame(noxflags.GameRoundEnded) {
		legacy.FlushImportantPackets_4E5770(byte(recipient), int(netlist.Kind1))
		for packet := s.NetList.ByInd(recipient, netlist.Kind1).Get(); len(packet) != 0; packet = s.NetList.ByInd(recipient, netlist.Kind1).Get() {
			packetBytes := writeServerUpdateMessage_4DFAF0(output[written:], packet)
			if packetBytes == 0 {
				break
			}
			written += packetBytes
		}
	}
	return written
}

func writePlayerUpdateStreamStart_4DF810(output []byte, playerPacket []byte) int {
	if len(output) < 16 || playerPacket[0] != byte(netmsg.MSG_PLAYER_OBJ) {
		return 0
	}
	netCode := binary.LittleEndian.Uint16(playerPacket[1:])
	typeID := binary.LittleEndian.Uint16(playerPacket[3:])
	worldX := binary.LittleEndian.Uint16(playerPacket[5:])
	worldY := binary.LittleEndian.Uint16(playerPacket[7:])
	worldX &= 0xFFFE
	worldY &= 0xFFFE
	binary.LittleEndian.PutUint16(playerPacket[5:], worldX)
	binary.LittleEndian.PutUint16(playerPacket[7:], worldY)
	alias := findObjectAlias_57B930(outgoingObjectAliases_75203C, netCode, typeID, noxServer.Frame())
	output[0] = alias
	written := 1
	if alias == 255 {
		written += copy(output[written:written+4], playerPacket[1:5])
	}
	written += copy(output[written:written+4], playerPacket[5:9])
	output[written] = playerPacket[9]
	if playerPacket[10] != 255 {
		output[written] |= 0x80
		written++
		output[written] = playerPacket[10]
	}
	written++
	output[written] = playerPacket[11]
	written++
	outgoingUpdatePreviousX_752030 = worldX
	outgoingUpdatePreviousY_752034 = worldY
	return written
}

func writeObjectUpdateRecord_4DF9B0(output, objectPacket []byte, fullPosition bool) int {
	if len(output) < 8 || fullPosition && len(output) < 10 {
		return -1
	}
	netCode := binary.LittleEndian.Uint16(objectPacket[1:])
	typeID := binary.LittleEndian.Uint16(objectPacket[3:])
	worldX := binary.LittleEndian.Uint16(objectPacket[5:])
	worldY := binary.LittleEndian.Uint16(objectPacket[7:])
	alias := findObjectAlias_57B930(outgoingObjectAliases_75203C, netCode, typeID, noxServer.Frame())
	output[0] = alias
	written := 1
	if alias == 255 {
		written += copy(output[written:written+4], objectPacket[1:5])
	}
	if fullPosition {
		if worldX > 6000 || worldY > 6000 {
			return 0
		}
		binary.LittleEndian.PutUint16(output[written+0:], worldX)
		binary.LittleEndian.PutUint16(output[written+2:], worldY)
		written += 4
	} else {
		output[written+0] = byte(int(worldX) - int(outgoingUpdatePreviousX_752030))
		output[written+1] = byte(int(worldY) - int(outgoingUpdatePreviousY_752034))
		written += 2
	}
	outgoingUpdatePreviousX_752030 = worldX
	outgoingUpdatePreviousY_752034 = worldY
	if objectPacket[0] == byte(netmsg.MSG_COMPLEX_OBJ) || objectPacket[0] == byte(netmsg.MSG_PLAYER_OBJ) {
		output[written] = objectPacket[9]
		if objectPacket[10] != 255 {
			output[written] |= 0x80
			written++
			output[written] = objectPacket[10]
		}
		if objectPacket[0] == byte(netmsg.MSG_PLAYER_OBJ) {
			written++
			output[written] = objectPacket[11]
		}
		written++
	}
	return written
}
