package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	mapAnnouncementFilenameOffset_491A26 = 0x01
	mapAnnouncementCRCOffset_491A2F      = 0x21
	mapAnnouncementFrameOffset_491A0C    = 0x25
	mapAnnouncementSize_491A94           = 0x29
)

func (c *Client) mapChangeFrame_6F9838() uint32 {
	if c == noxClient {
		return uint32(legacy.MapChangeFrame_6F9838())
	}
	return c.lastMapChangeFrame_6F9838
}

func (c *Client) setMapChangeFrame_6F9838(frame uint32) {
	if c == noxClient {
		legacy.SetMapChangeFrame_6F9838(frame)
		return
	}
	c.lastMapChangeFrame_6F9838 = frame
}

// receiveMapAnnouncement_491A0C handles MSG_USE_MAP. GAME.EXE PE32 file offset
// 0x91A0C compares the announced frame with the last map change before changing state.
func (c *Client) receiveMapAnnouncement_491A0C(packet []byte) int {
	if len(packet) < mapAnnouncementSize_491A94 {
		return -1
	}
	announcedFrame := binary.LittleEndian.Uint32(packet[mapAnnouncementFrameOffset_491A0C:])
	if announcedFrame <= c.mapChangeFrame_6F9838() {
		return mapAnnouncementSize_491A94
	}
	c.srv.setMapAnnouncementFrame_40A360(announcedFrame)
	c.clearClientMapState_467DF0(true)
	// GAME.EXE 00491A26 and 00491A2F read each field after the preceding call.
	mapFilename := binenc.CString(packet[mapAnnouncementFilenameOffset_491A26:mapAnnouncementCRCOffset_491A2F])
	c.srv.setCurrentMapFilename_409D70(mapFilename)
	c.srv.publishMapCRC_409B10(binary.LittleEndian.Uint32(packet[mapAnnouncementCRCOffset_491A2F:]))
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.UnsetGame(noxflags.GameRoundEnded)
		if hasWestwoodPlayerLadder() {
			legacy.RequestWOLPlayerLadders_41D6C0()
		}
	}
	c.srv.markClientMapPending(noxflags.GameMapChangePending)
	c.setMapChangeFrame_6F9838(c.srv.Frame()) // GAME.EXE 00491A70 saves the local frame.
	c.setClientConnected_43C720(false)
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
		Connected: c.isConnected_43C700(),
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
	case netmsg.MSG_IMPORTANT_ACK:
		return c.srv.ImportantPackets().ReceiveClientAcknowledgment_48EA70(ind, data, c.isConnected_43C700)
	case netmsg.MSG_SEQ_IMPORTANT:
		return c.receivedSequences.Queue_48D5A0(data, c.isConnected_43C700())
	case netmsg.MSG_TIMER_STATUS:
		return c.srv.ImportantPackets().ReceiveMatchTimerStatus_48F229(data, c.isConnected_43C700)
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
		return c.receiveServerUpdateInterval_49045A(data)
	case netmsg.MSG_GAME_SETTINGS, netmsg.MSG_GAME_SETTINGS_2, netmsg.MSG_UPDATE_GUI_GAME_SETTINGS:
		if c.srv != nil {
			consumed, _ := legacy.DispatchClientSettingsPacketInWorld_48EA70(c.srv.Server, op, data)
			return consumed
		}
	case netmsg.MSG_SERVER_QUIT:
		// GAME.EXE 0048F202 sends the response before applying shutdown.
		packet := [...]byte{byte(netmsg.MSG_SERVER_QUIT_ACK)}
		_, _ = c.Conn.SendUnreliableBeforeClose(packet[:])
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
		if !c.isConnected_43C700() {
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
		return c.receivePlayerQuit_491ED1(data)
	case netmsg.MSG_REPORT_SPELL_START:
		if len(data) < 2 {
			return -1
		}
		legacy.StartClientSpellGesture_49BB80(data[1])
		return 2
	case netmsg.MSG_REPORT_INVENTORY_LOADED:
		legacy.ResetInventoryScrollWhenClosed_467CA0()
		return 1
	case netmsg.MSG_IMPORTANT:
		return c.acknowledgeServerImportantPacket_48FA25(ind, data, timestamps.reconstructedFrame)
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
		if c.isConnected_43C700() && !noxflags.HasEngine(noxflags.EngineNoRendering) {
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
	// Only the overflow diagnostic needs the boundaries of decoded messages.
	var packetSizes [32]int
	decodedSizes := packetSizes[:0]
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
			rest := datagram
			for _, size := range decodedSizes {
				buf.WriteString(hex.EncodeToString(rest[:size]))
				buf.WriteString("\n")
				rest = rest[size:]
			}
			buf.WriteString(hex.EncodeToString(data))
			buf.WriteString("\n")
			panic(errors.New(buf.String()))
		}
		decodedSizes = append(decodedSizes, consumed)
		c.srv.logReceivedClientPacket(op, data[:consumed])
		data = data[consumed:]
	}
	return 1
}
