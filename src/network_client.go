package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"unsafe"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
)

// GAME.EXE VA 0x48EA70, PE32 file offset 0x08EA70.
func dispatchClientDatagram_48EA70(senderIndex ntype.PlayerInd, packet *byte, length int) int {
	return noxClient.receiveClientDatagram_48EA70(senderIndex, unsafe.Slice(packet, length))
}

const (
	mapAnnouncementFilenameOffset_491A26 = 0x01
	mapAnnouncementCRCOffset_491A2F      = 0x21
	mapAnnouncementFrameOffset_491A0C    = 0x25
	mapAnnouncementSize_491A94           = 0x29
)

// receiveMapAnnouncement_491A0C handles MSG_USE_MAP. GAME.EXE PE32 file offset
// 0x91A0C compares the announced frame with the last map change before changing state.
func (c *Client) receiveMapAnnouncement_491A0C(packet []byte) int {
	if len(packet) < mapAnnouncementSize_491A94 {
		return -1
	}
	announcedFrame := binary.LittleEndian.Uint32(packet[mapAnnouncementFrameOffset_491A0C:])
	if announcedFrame <= uint32(legacy.MapChangeFrame_6F9838()) {
		return mapAnnouncementSize_491A94
	}
	mapFilename := binenc.CString(packet[mapAnnouncementFilenameOffset_491A26:mapAnnouncementCRCOffset_491A2F])
	mapCRC := binary.LittleEndian.Uint32(packet[mapAnnouncementCRCOffset_491A2F:])
	setMapAnnouncementFrame_40A360(int(announcedFrame))
	c.clearClientMapState_467DF0(true)
	c.srv.setCurrentMapFilename_409D70(mapFilename)
	setCurrentMapCRC_409B10(mapCRC)
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.UnsetGame(noxflags.GameRoundEnded)
		if legacy.InternetGameFlag_85B7B0() != 0 {
			legacy.ReportWOLLadderResults_41D6C0()
		}
	}
	noxflags.SetGame(noxflags.GameMapChangePending)
	legacy.SetMapChangeFrame_6F9838(c.srv.Frame()) // GAME.EXE 00491A70 saves the local frame.
	setClientConnected_43C720(false)
	legacy.DismissClientGameHelp_49C7A0()
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
	dismissActiveDialog_44A400()
	return mapAnnouncementSize_491A94
}

func (c *Client) decodeClientPacket_48EA70(ind ntype.PlayerInd, op netmsg.Op, data []byte, timestamps *clientDatagramTimestamps48EA70) int {
	if len(data) == 0 {
		return 0
	}
	if n, ok, err := c.Client.OnClientPacketOpSub(ind, op, data, &timestamps.reconstructedFrame, &timestamps.lastShortFrame, client.CurPlayerInfo{
		Connected: nox_client_isConnected(),
		Class:     clientPlayerInfo().PlayerClass(),
	}); err != nil {
		return -1
	} else if ok {
		return n
	}
	if used, handled := c.handleNativeClientPacket(op, data); handled {
		return used
	}
	switch op {
	case netmsg.MSG_SEQ_IMPORTANT:
		return legacy.QueueClientSequencePacket_48D5A0(data, nox_client_isConnected())
	case netmsg.MSG_REPORT_MUNDANE_ARMOR_EQUIP,
		netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP,
		netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP,
		netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP,
		netmsg.MSG_REPORT_ARMOR_DEQUIP,
		netmsg.MSG_REPORT_WEAPON_DEQUIP:
		return c.handleEquipmentPacketNative48EA70(op, data)
	case netmsg.MSG_UPDATE_STREAM:
		return c.handleUpdateStreamPacketNative494A60(ind, data)
	case netmsg.MSG_GAUNTLET:
		if n, ok := c.handleGauntletPacketNative48EA70(data); ok {
			return n
		}
	case netmsg.MSG_FULL_TIMESTAMP:
		return c.receiveFullServerTimestamp_48EADF(data, timestamps)
	case netmsg.MSG_SIMULATED_TIMESTAMP:
		return c.receiveSimulatedServerTimestamp_48EBE4(data, timestamps)
	case netmsg.MSG_TIMESTAMP:
		return c.receiveShortServerTimestamp_48EB1E(data, timestamps)
	case netmsg.MSG_RATE_CHANGE:
		return receiveServerUpdateInterval_49045A(data)
	case netmsg.MSG_SERVER_QUIT:
		var buf [1]byte
		buf[0] = byte(netmsg.MSG_SERVER_QUIT_ACK)
		c.Conn.SendUnreliable(buf[:1], true)
		finishShutdown_446380()
		return 1
	case netmsg.MSG_USE_MAP:
		return c.receiveMapAnnouncement_491A0C(data)
	case netmsg.MSG_JOIN_DATA:
		return c.receiveLocalPlayerJoinIdentity_48F664(data)
	case netmsg.MSG_DESTROY_OBJECT:
		if len(data) < 3 {
			return -1
		}
		if !nox_client_isConnected() {
			return 3
		}
		code := binary.LittleEndian.Uint16(data[1:])
		c.DestroyDrawable(code)
		return 3
	case netmsg.MSG_PLAYER_OBJ:
		return c.handlePlayerObjectPacketNative518C30(data)
	case netmsg.MSG_NEW_PLAYER:
		return c.receiveNewPlayerAnnouncement_491D3C(data)
	case netmsg.MSG_PLAYER_QUIT:
		return c.receivePlayerQuit_48EA70(data)
	case netmsg.MSG_REPORT_SPELL_START:
		if len(data) < 2 {
			return -1
		}
		legacy.StartClientSpellGesture_49BB80(data[1])
		return 2
	case netmsg.MSG_REPORT_INVENTORY_LOADED:
		legacy.ResetInventoryScrollWhenClosed_467CA0()
		return 1
	case netmsg.MSG_FX_DEATH_RAY:
		if len(data) < 9 {
			return -1
		}
		p1x := binary.LittleEndian.Uint16(data[1:])
		p1y := binary.LittleEndian.Uint16(data[3:])
		p2x := binary.LittleEndian.Uint16(data[5:])
		p2y := binary.LittleEndian.Uint16(data[7:])
		c.clientFXDeathRay(image.Pt(int(p1x), int(p1y)), image.Pt(int(p2x), int(p2y)))
		return 9
	case netmsg.MSG_FX_PARTICLEFX:
		if len(data) < 14 {
			return -1
		}
		if nox_client_isConnected() {
			dr := c.Objs.ByNetCode(binary.LittleEndian.Uint16(data[8:]))
			c.r.partfx.onParticleFx(data[1], dr, int(binary.LittleEndian.Uint16(data[2:])), binary.LittleEndian.Uint16(data[4:]) != 0, int(binary.LittleEndian.Uint16(data[6:])))
		}
		return 14
	case netmsg.MSG_IMPORTANT:
		// GAME.EXE 0048FA25, PE32 file offset 0x8FA25.
		packetSize := 1
		localHost := noxflags.HasGame(noxflags.GameHost)
		if localHost {
			packetSize = 5
		}
		if len(data) < packetSize {
			return -1
		}
		if nox_client_isConnected() {
			frameToAcknowledge := timestamps.reconstructedFrame
			if localHost {
				frameToAcknowledge = binary.LittleEndian.Uint32(data[1:])
			}
			var acknowledgment [5]byte
			acknowledgment[0] = byte(netmsg.MSG_IMPORTANT_ACK)
			binary.LittleEndian.PutUint32(acknowledgment[1:], frameToAcknowledge)
			c.srv.NetList.AddToMsgListCli(ind, netlist.Kind0, acknowledgment[:])
		}
		return packetSize
	case netmsg.MSG_MAP_SEND_START:
		return c.mapsend.receiveMapDownloadOffer_4929C4(data)
	case netmsg.MSG_MAP_SEND_PACKET:
		return c.mapsend.receiveMapDownloadBlock_4929F6(data)
	case netmsg.MSG_MAP_SEND_ABORT:
		return c.mapsend.receiveMapDownloadAbort_492A1D(data)
	case netmsg.MSG_FADE_BEGIN:
		var p noxnet.MsgFadeBegin
		n, err := p.Decode(data[1:])
		if err != nil {
			return -1
		}
		if nox_client_isConnected() && !noxflags.HasEngine(noxflags.EngineNoRendering) {
			if p.Out == 1 {
				c.Log.Info("fade out packet", "menu", p.Menu)
				legacy.SetWorldDrawSuppressed_85B7C4(0)
				setCoopPaused_413A00(1)
			}
			c.clientPacketFade(p.Menu == 1, p.Out == 1)
		}
		return 1 + n
	case netmsg.MSG_DIALOG:
		return receiveClientDialogPacket_48EA70(data)
	case netmsg.MSG_TEXT_MESSAGE:
		return c.receiveClientTextPacket_48EA70(data)
	}
	return legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(ind, op, data)
}

func (c *Client) HandleMessage(ind ntype.PlayerInd, msg netmsg.Message) int {
	// TODO: avoid re-encoding
	buf, err := netmsg.Append(nil, msg)
	if err != nil {
		panic(err)
	}
	return c.receiveClientDatagram_48EA70(ind, buf)
}

// receiveClientDatagram_48EA70 dispatches the messages in one server datagram.
// GAME.EXE PE32 file offset 0x8EA70.
func (c *Client) receiveClientDatagram_48EA70(playerIndex ntype.PlayerInd, data []byte) int {
	datagram := data
	var decodedPackets [][]byte
	c.guiFPS.noteReceivedPacket_470A80()
	var timestamps clientDatagramTimestamps48EA70
	for len(data) > 0 {
		op := netmsg.Op(data[0])
		consumed := c.decodeClientPacket_48EA70(playerIndex, op, data, &timestamps)
		if consumed == 0 {
			return 1 // GAME.EXE 004942B5 finishes this datagram successfully.
		}
		if consumed < 0 {
			return 0 // GAME.EXE 004942C5 reports a failed decode.
		}
		if consumed > len(data) {
			var buf bytes.Buffer
			fmt.Fprintf(&buf, "overflow when handling net packet: [%d:%d]\n", consumed, len(data))
			fmt.Fprintf(&buf, "PACKET: (%d bytes)\n", len(datagram))
			buf.WriteString(hex.EncodeToString(datagram))
			buf.WriteString("\n")
			buf.WriteString("SPLIT:\n")
			for _, packet := range decodedPackets {
				buf.WriteString(hex.EncodeToString(packet))
				buf.WriteString("\n")
			}
			buf.WriteString(hex.EncodeToString(data))
			buf.WriteString("\n")
			panic(errors.New(buf.String()))
		}
		decodedPackets = append(decodedPackets, data[:consumed])
		noxOnCliPacketDebug(op, data[:consumed])
		data = data[consumed:]
	}
	return 1
}
