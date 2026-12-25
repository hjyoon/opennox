package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

func nox_netlist_addToMsgListSrv(ind ntype.PlayerInd, buf []byte) bool {
	return noxServer.queueWorldUpdatePacket_40EF40(ind, buf)
}

// queueWorldUpdatePacket_40EF40 uses this server's stream and flushes the
// recipient on overflow. GAME.EXE PE32 file offset 0xEF40.
func (s *Server) queueWorldUpdatePacket_40EF40(recipient ntype.PlayerInd, packet []byte) bool {
	return s.NetList.AddToMsgListSrv(recipient, packet, func(recipient ntype.PlayerInd) {
		if recipient == server.HostPlayerIndex {
			if client := noxClient; client != nil && client.srv == s {
				client.receiveLocalHostPackets_494E90()
			}
		} else {
			s.NetStr.ByPlayer(s.Players.ByInd(recipient)).FlushAndPoll()
		}
	})
}

// receiveLocalHostPackets_494E90 decodes the world batch before the ordinary
// batch. GAME.EXE uses the same packing buffer at 00607208 for both calls.
func (c *Client) receiveLocalHostPackets_494E90() int {
	const ind = server.HostPlayerIndex
	buffer := &c.localHostPacketBuffer
	if c.receivingLocalHostPackets {
		// A handler can flush another batch while the current one is being decoded.
		buffer = new(netlist.PacketBuffer)
	} else {
		c.receivingLocalHostPackets = true
		defer func() { c.receivingLocalHostPackets = false }()
	}
	// GAME.EXE decodes both queues even when empty. A successful empty
	// update lets the host keep drawing during the round-end pause.
	world := c.srv.NetList.CopyWorldUpdatesInto_40F120(ind, buffer)
	c.receiveClientDatagram_48EA70(ind, world[:len(world):len(world)])
	messages := c.srv.NetList.CopyPacketsAInto(ind, netlist.Kind1, buffer)
	res := c.receiveClientDatagram_48EA70(ind, messages[:len(messages):len(messages)])
	if res != 0 {
		c.receivedSequences.Dispatch_48D660(c.receiveClientDatagram_48EA70)
	}
	return res
}

// writeNextObjectUpdate_4DF8F0 finds the next queued position using the
// expanding search at PE32 file offset 0xDF8F0. The absolute-position
// marker and its record are published together.
func (s *Server) writeNextObjectUpdate_4DF8F0(recipient ntype.PlayerInd, output []byte, stream *serverUpdateStream4DF630) int {
	const (
		maxRelativeDistance = 127  // GAME.EXE 004DF923 and 004DF934.
		maxSearchDistance   = 4064 // GAME.EXE 004DF937.
	)
	objects := s.NetList.ByInd(recipient, netlist.Kind2)
	for objects.Count() != 0 {
		var objectPacket []byte
		distanceLimit := maxRelativeDistance
		for ; distanceLimit <= maxSearchDistance; distanceLimit += maxRelativeDistance {
			objectPacket = s.findQueuedObjectPosition_4DF5E0(recipient, distanceLimit, stream)
			if objectPacket != nil {
				break
			}
		}
		if objectPacket == nil {
			return 0
		}
		absolutePosition := distanceLimit > maxRelativeDistance
		markerSize := 0
		if absolutePosition {
			markerSize = 1
		}
		if len(output) < markerSize {
			return 0
		}
		recordSize := s.writeObjectUpdateRecord_4DF9B0(output[markerSize:], objectPacket, absolutePosition, stream)
		if recordSize < 0 {
			return 0
		}
		objects.FindAndFreeBuf(objectPacket)
		if recordSize == 0 {
			continue
		}
		if absolutePosition {
			output[0] = updateStreamAbsolutePosition
		}
		return markerSize + recordSize
	}
	return 0
}

// findQueuedObjectPosition_4DF5E0 uses the first packet within both strict
// distance limits, as in the queue callback at 004DF580.
func (s *Server) findQueuedObjectPosition_4DF5E0(recipient ntype.PlayerInd, distanceLimit int, stream *serverUpdateStream4DF630) []byte {
	previousX := int(stream.previousX)
	previousY := int(stream.previousY)
	var matchingPacket []byte
	s.NetList.ByInd(recipient, netlist.Kind2).Each(func(objectPacket []byte) bool {
		if len(objectPacket) < 9 {
			return false
		}
		deltaX := int(binary.LittleEndian.Uint16(objectPacket[5:])) - previousX
		if deltaX <= -distanceLimit || deltaX >= distanceLimit {
			return false
		}
		deltaY := int(binary.LittleEndian.Uint16(objectPacket[7:])) - previousY
		if deltaY <= -distanceLimit || deltaY >= distanceLimit {
			return false
		}
		matchingPacket = objectPacket
		return true
	})
	return matchingPacket
}

// findObjectAlias_57B930 uses the first matching identity and its deadline.
// GAME.EXE PE32 file offset 0x17B930.
func findObjectAlias_57B930(aliases *[netalias.Count]server.PlayerObjectAlias, netCode, typeID uint16, currentFrame uint32) byte {
	firstAlias := int(byte(netCode))
	if firstAlias == netalias.Count || firstAlias == 0 {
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
		if alias == netalias.Count {
			alias = 1
		}
		if alias == firstAlias {
			break
		}
	}
	return netalias.NoAlias
}

func isUpdateTimestamp_4DF7F0(b []byte) bool {
	return len(b) != 0 && (b[0] == byte(netmsg.MSG_TIMESTAMP) || b[0] == byte(netmsg.MSG_FULL_TIMESTAMP))
}

func writeServerUpdateMessage_4DFAF0(output, queuedPacket []byte) int {
	if len(output) < len(queuedPacket) {
		return 0
	}
	return copy(output, queuedPacket)
}

const updateStreamTerminatorSize = 3                           // GAME.EXE 004DF8CD and 00494C65.
const serverUpdateResetWordOffset_752040 = 0x752040 - 0x5D4594 // GAME.EXE 004DF657 clears this word.

func writeUpdateStreamTerminator_4DF8C0(output []byte) int {
	if len(output) < updateStreamTerminatorSize {
		return 0
	}
	clear(output[:updateStreamTerminatorSize])
	return updateStreamTerminatorSize
}

type serverUpdateStream4DF630 struct {
	aliases   *[netalias.Count]server.PlayerObjectAlias // 0x75203C. GAME.EXE 004DF663 selects the recipient table.
	previousX uint16                                    // 0x752030. GAME.EXE 004DFA99 saves the next horizontal origin.
	previousY uint16                                    // 0x752034. GAME.EXE 004DFAA2 saves the next vertical origin.
}

// writeServerUpdate_4DF630 packs the timestamp, camera stream and other
// queued updates. GAME.EXE PE32 file offset 0xDF630.
func (s *Server) writeServerUpdate_4DF630(conn netlib.StreamID, output []byte) int {
	recipient := conn.Player()
	player := s.Players.ByInd(recipient)
	*memmap.PtrUint32(0x5D4594, serverUpdateResetWordOffset_752040) = 0
	s.NetList.SetPackedServerUpdateBytes(0)
	stream := serverUpdateStream4DF630{aliases: &player.ObjectAliases}
	timestampPacket := s.NetList.ByInd(recipient, netlist.Kind2).Get()
	var written int
	if isUpdateTimestamp_4DF7F0(timestampPacket) {
		written = writeServerUpdateMessage_4DFAF0(output, timestampPacket)
		if written == 0 {
			return 0
		}
		if playerPacket := s.NetList.ByInd(recipient, netlist.Kind2).Get(); len(playerPacket) != 0 {
			if written == len(output) {
				return written
			}
			packetBytes := s.writePlayerUpdateStreamStart_4DF810(output[written+1:], playerPacket, &stream)
			if packetBytes == 0 {
				return written
			}
			output[written] = byte(netmsg.MSG_UPDATE_STREAM)
			written += 1 + packetBytes
			// Reserve the terminator before allowing a queued object to consume the tail.
			recordsEnd := len(output) - updateStreamTerminatorSize
			for {
				packetBytes := s.writeNextObjectUpdate_4DF8F0(recipient, output[written:recordsEnd], &stream)
				if packetBytes == 0 {
					break
				}
				written += packetBytes
			}
			written += writeUpdateStreamTerminator_4DF8C0(output[written:])
		}
	}
	for packet := s.NetList.ByInd(recipient, netlist.Kind1).Get(); len(packet) != 0; packet = s.NetList.ByInd(recipient, netlist.Kind1).Get() {
		if packet[0] != byte(netmsg.MSG_FX_SENTRY_RAY) || legacy.InternetGameFlag_85B7B0() != 1 || (s.Frame()%legacy.ServerUpdateRate_40A6C0() == 0) {
			packetBytes := writeServerUpdateMessage_4DFAF0(output[written:], packet)
			if packetBytes == 0 {
				return written
			}
			written += packetBytes
		}
	}
	s.NetList.SetPackedServerUpdateBytes(written)
	if legacy.InternetGameFlag_85B7B0() == 0 || (s.Frame()%legacy.ServerUpdateRate_40A6C0() == 0) || noxflags.HasGame(noxflags.GameRoundEnded) {
		s.ImportantPackets().Flush_4E5770(byte(recipient), int(netlist.Kind1))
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

// writePlayerUpdateStreamStart_4DF810 writes the camera anchor and seeds the
// two delta coordinates. GAME.EXE PE32 file offset 0xDF810.
func (s *Server) writePlayerUpdateStreamStart_4DF810(output, playerPacket []byte, stream *serverUpdateStream4DF630) int {
	if len(output) < 16 || len(playerPacket) < server.PlayerObjectPacketSize ||
		playerPacket[0] != byte(netmsg.MSG_PLAYER_OBJ) {
		return 0
	}
	netCode := binary.LittleEndian.Uint16(playerPacket[1:])
	typeID := binary.LittleEndian.Uint16(playerPacket[3:])
	worldX := binary.LittleEndian.Uint16(playerPacket[5:])
	worldY := binary.LittleEndian.Uint16(playerPacket[7:])
	worldX &^= 1 // 004DF83B and 004DF83F align the camera anchor to even coordinates.
	worldY &^= 1
	binary.LittleEndian.PutUint16(playerPacket[5:], worldX)
	binary.LittleEndian.PutUint16(playerPacket[7:], worldY)
	alias := findObjectAlias_57B930(stream.aliases, netCode, typeID, s.Frame())
	output[0] = alias
	written := 1
	if alias == netalias.NoAlias {
		written += copy(output[written:written+4], playerPacket[1:5])
	}
	written += copy(output[written:written+4], playerPacket[5:9])
	written += writeUpdateStreamAnimation(output[written:], playerPacket[9], playerPacket[10])
	output[written] = playerPacket[11]
	written++
	stream.previousX, stream.previousY = worldX, worldY
	return written
}

// writeObjectUpdateRecord_4DF9B0 writes the alias, coordinates and optional
// animation. Its caller retains a queued record when the output is full.
func (s *Server) writeObjectUpdateRecord_4DF9B0(output, objectPacket []byte, absolutePosition bool, stream *serverUpdateStream4DF630) int {
	if len(output) < 8 || absolutePosition && len(output) < 10 {
		return -1
	}
	if len(objectPacket) < 9 {
		return 0
	}
	netCode := binary.LittleEndian.Uint16(objectPacket[1:])
	typeID := binary.LittleEndian.Uint16(objectPacket[3:])
	worldX := binary.LittleEndian.Uint16(objectPacket[5:])
	worldY := binary.LittleEndian.Uint16(objectPacket[7:])
	if absolutePosition && (worldX > updateStreamCoordinateMaximum || worldY > updateStreamCoordinateMaximum) {
		return 0
	}
	alias := findObjectAlias_57B930(stream.aliases, netCode, typeID, s.Frame())
	identitySize := 1
	if alias == netalias.NoAlias {
		identitySize += 4
	}
	coordinatesSize := 2
	if absolutePosition {
		coordinatesSize = 4
	}
	playerObject := objectPacket[0] == byte(netmsg.MSG_PLAYER_OBJ)
	hasAnimation := playerObject || objectPacket[0] == byte(netmsg.MSG_COMPLEX_OBJ)
	animationSize := 0
	if hasAnimation {
		if len(objectPacket) < 11 || playerObject && len(objectPacket) < server.PlayerObjectPacketSize {
			return 0
		}
		animationSize++
		if objectPacket[10] != server.PlayerObjectNoAnimationFrame {
			animationSize++
		}
		if playerObject {
			animationSize++
		}
	}
	if len(output) < identitySize+coordinatesSize+animationSize {
		return -1
	}

	output[0] = alias
	if alias == netalias.NoAlias {
		copy(output[1:identitySize], objectPacket[1:5])
	}
	written := identitySize
	if absolutePosition {
		binary.LittleEndian.PutUint16(output[written+0:], worldX)
		binary.LittleEndian.PutUint16(output[written+2:], worldY)
	} else {
		output[written+0] = byte(int(worldX) - int(stream.previousX))
		output[written+1] = byte(int(worldY) - int(stream.previousY))
	}
	written += coordinatesSize
	stream.previousX, stream.previousY = worldX, worldY
	if hasAnimation {
		written += writeUpdateStreamAnimation(output[written:], objectPacket[9], objectPacket[10])
		if playerObject {
			output[written] = objectPacket[11]
			written++
		}
	}
	return written
}

func writeUpdateStreamAnimation(output []byte, animationControl, frameIndex byte) int {
	output[0] = animationControl
	if frameIndex == server.PlayerObjectNoAnimationFrame {
		return 1
	}
	output[0] |= updateStreamFramePresent
	output[1] = frameIndex
	return 2
}
