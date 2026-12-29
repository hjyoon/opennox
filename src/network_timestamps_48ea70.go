package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	shortServerTimestampQuarterShift         = 14      // GAME.EXE 0048EAF5 and 0048EB5D.
	shortServerTimestampQuarterMask          = 3       // GAME.EXE 0048EB65.
	shortServerTimestampCycleFrames          = 1 << 16 // GAME.EXE 0048EB75.
	simulatedTimestampPacketSize             = 5       // GAME.EXE 0048EC03.
	importantAcknowledgmentPacketSize_48FA66 = 1 + 4
)

const defaultReceivedServerFrameInterval_59D6E4 uint32 = 1

func (c *Client) receivedServerUpdateInterval_43C790() uint32 {
	return c.serverUpdateInterval_59D6E4
}

func (c *Client) setReceivedServerUpdateInterval_43C7A0(frameInterval uint32) {
	c.serverUpdateInterval_59D6E4 = frameInterval
}

type clientDatagramTimestamps48EA70 struct {
	reconstructedFrame uint32 // 0048EA8F initializes this slot and 0048EBA6 updates it.
	lastShortFrame     uint16 // 0048EB2C saves the timestamp packet read by 0048EBEA.
	hasShortFrame      bool
}

// GAME.EXE PE32 0x08FA25 consumes an inline frame on the local host and
// acknowledges the datagram's reconstructed frame on a remote client.
func (c *Client) acknowledgeServerImportantPacket_48FA25(sender ntype.PlayerInd, packet []byte, reconstructedFrame uint32) int {
	packetSize := 1
	host := noxflags.HasGame(noxflags.GameHost)
	if host {
		packetSize = importantAcknowledgmentPacketSize_48FA66
	}
	if len(packet) < packetSize {
		return -1
	}
	if c.isConnected_43C700() {
		frame := reconstructedFrame
		if host {
			frame = binary.LittleEndian.Uint32(packet[1:])
		}
		var acknowledgment [importantAcknowledgmentPacketSize_48FA66]byte
		acknowledgment[0] = byte(netmsg.MSG_IMPORTANT_ACK)
		binary.LittleEndian.PutUint32(acknowledgment[1:], frame)
		c.srv.NetList.AddToMsgListCli(sender, netlist.Kind0, acknowledgment[:])
	}
	return packetSize
}

// receiveFullServerTimestamp_48EADF establishes a new frame and quarter
// reference. GAME.EXE PE32 file offset 0x8EADF.
func (c *Client) receiveFullServerTimestamp_48EADF(packet []byte, timestamps *clientDatagramTimestamps48EA70) int {
	var timestamp noxnet.MsgFullTimestamp
	read, err := timestamp.Decode(packet[1:])
	if err != nil {
		return -1
	}
	frame := uint32(timestamp.T)
	c.srv.SetFrame(frame)
	c.lastAppliedServerTimestamp_6F9834 = frame
	timestamps.reconstructedFrame = frame
	c.serverTimestampQuarter_6F983C = uint32(uint16(frame)) >> shortServerTimestampQuarterShift
	if localPlayer := c.currentPlayer_853BB0(); localPlayer != nil {
		legacy.Nox_xxx_playerUnsetStatus_417530(localPlayer, server.PlayerStatusFullTimestampPending)
	}
	c.serverTimestamps.Record_43C650()
	return 1 + read
}

// receiveShortServerTimestamp_48EB27 reconstructs the frame relative to the
// current cycle after the opcode check. GAME.EXE PE32 file offset 0x8EB27.
func (c *Client) receiveShortServerTimestamp_48EB27(packet []byte, timestamps *clientDatagramTimestamps48EA70) int {
	var timestamp noxnet.MsgTimestamp
	read, err := timestamp.Decode(packet[1:])
	if err != nil {
		return -1
	}
	timestamps.lastShortFrame = timestamp.T
	timestamps.hasShortFrame = true
	if localPlayer := c.currentPlayer_853BB0(); localPlayer != nil && localPlayer.StatusFlags&server.PlayerStatusFullTimestampPending != 0 {
		return 0 // GAME.EXE 0048EB3B ends the datagram while waiting for a full timestamp.
	}

	previousFrame := c.srv.Frame()
	timestampFrame := previousFrame&0xffff0000 | uint32(timestamp.T)
	wireQuarter := uint32(timestamp.T) >> shortServerTimestampQuarterShift
	validTimestamp := true
	if wireQuarter != c.serverTimestampQuarter_6F983C {
		nextQuarter := (c.serverTimestampQuarter_6F983C + 1) & shortServerTimestampQuarterMask
		if wireQuarter == nextQuarter {
			// 0048EB6E updates the quarter before the monotonic frame test.
			c.serverTimestampQuarter_6F983C = wireQuarter
			if wireQuarter == 0 {
				timestampFrame += shortServerTimestampCycleFrames
			}
		} else {
			validTimestamp = false
		}
	}
	if timestampFrame < previousFrame {
		validTimestamp = false
	}
	timestamps.reconstructedFrame = timestampFrame
	if !noxflags.HasGame(noxflags.GameHost) {
		if !validTimestamp {
			c.networkDiagnostics.serverFrameGapCount_853BA8--
			c.networkDiagnostics.rejectedServerTimestamps_85B474++
			return 0 // GAME.EXE 0049429D counts the rejection and ends the datagram.
		}
		c.srv.SetFrame(timestampFrame)
		c.lastAppliedServerTimestamp_6F9834 = timestampFrame
	}
	if currentFrame := c.srv.Frame(); currentFrame > previousFrame+1 {
		c.networkDiagnostics.serverFrameGapCount_853BA8 += int32(currentFrame - previousFrame)
	}
	c.serverTimestamps.Record_43C650()
	return 1 + read
}

// receiveSimulatedServerTimestamp_48EBE4 uses the preceding short timestamp
// in this datagram. GAME.EXE PE32 file offset 0x8EBE4.
func (c *Client) receiveSimulatedServerTimestamp_48EBE4(packet []byte, timestamps *clientDatagramTimestamps48EA70) int {
	if len(packet) < simulatedTimestampPacketSize {
		return -1
	}
	if timestamps.hasShortFrame {
		frame := uint32(timestamps.lastShortFrame)
		if frame < c.lastAppliedServerTimestamp_6F9834+c.receivedServerUpdateInterval_43C790() {
			c.srv.SetFrame(frame)
		}
	}
	return simulatedTimestampPacketSize
}

// receiveServerUpdateInterval_49045A applies MSG_RATE_CHANGE when connected.
// GAME.EXE PE32 file offset 0x9045A.
func (c *Client) receiveServerUpdateInterval_49045A(packet []byte) int {
	var updateInterval noxnet.MsgRateChange
	read, err := updateInterval.Decode(packet[1:])
	if err != nil {
		return -1
	}
	if c.isConnected_43C700() {
		c.setReceivedServerUpdateInterval_43C7A0(uint32(updateInterval.Rate))
	}
	return 1 + read
}
