package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet"
	netmapsend "github.com/opennox/libs/noxnet/mapsend"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

func nox_xxx_netOnPacketRecvCli_48EA70(ind ntype.PlayerInd, buf *byte, sz int) int {
	return noxClient.receiveClientDatagram_48EA70(ind, unsafe.Slice(buf, sz))
}

func handleClientStreamPacket_43C860(_ netlib.StreamID, data []byte) int {
	op := netmsg.Op(data[0])
	noxPerfmon.packetSizeCli = len(data)
	if op == netmsg.MSG_SERVER_CLOSE_ACK {
		finishShutdown_446380()
	} else if op == netmsg.MSG_PING {
		noxPerfmon.ping = time.Duration(binary.LittleEndian.Uint32(data[1:])) * time.Millisecond
	} else if op >= netmsg.MSG_TIMESTAMP {
		noxClient.receiveClientDatagram_48EA70(server.HostPlayerIndex, data)
		if nox_client_isConnected() {
			legacy.DispatchClientSequencePackets_48D660()
		}
	}
	lastServerPacketTick_69B7F8 = platformTicks()
	if clientWaitingForPackets_69B7EC {
		legacy.ShowDisconnectIndicator_4AB4A0(0)
		clientWaitingForPackets_69B7EC = false
	}
	if clientTimestampResyncPending_69B7F0 {
		finishClientTimestampResync_43CF40()
	}
	return 1
}

// receiveLocalPlayerJoinIdentity_48F664 handles MSG_JOIN_DATA at PE32 file offset 0x8F664.
func (c *Client) receiveLocalPlayerJoinIdentity_48F664(packet []byte) int {
	var joinIdentity noxnet.MsgJoinData
	read, err := joinIdentity.Decode(packet[1:])
	if err != nil {
		return -1
	}
	playerNetCode := nox_xxx_netClearHighBit_578B30(uint16(joinIdentity.NetCode))
	legacy.ClientSetPlayerNetCode(int(playerNetCode))
	if player := c.srv.Players.NewRaw(int(playerNetCode)); player != nil {
		c.Log.Info("setting player", "netcode", playerNetCode)
		// GAME.EXE 0048F687 stores packet +0x03 in Player +0x814.
		player.PrivateTeamID = joinIdentity.Unk2
		setCurPlayer(player)
	} else {
		c.Log.Error("cannot set player", "netcode", playerNetCode)
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		legacy.ClearObjectAliasTable_57B920(memmap.PtrOff(0x5D4594, clientObjectAliasTableOffset_6F8D58))
	}
	legacy.SetMapChangeFrame_6F9838(0)
	noxPerfmon.serverFrameGapCount_853BA8 = 0
	*memmap.PtrUint32(0x85B3FC, rejectedServerTimestampCountOffset_85B474) = 0
	noxPerfmon.ping = 0
	legacy.SetClientNameChangeNoticePending_6F9854(0)
	legacy.Nox_xxx_cliSetSettingsAcquired_4169D0(0)
	return 1 + read
}

// receiveNewPlayerAnnouncement_491D3C handles MSG_NEW_PLAYER at PE32 file offset 0x91D3C.
func (c *Client) receiveNewPlayerAnnouncement_491D3C(packet []byte) int {
	if len(packet) < server.NewPlayerPacketSize {
		return -1
	}
	playerNetCode := nox_xxx_netClearHighBit_578B30(binary.LittleEndian.Uint16(packet[server.NewPlayerNetCodeOffset:]))
	player := c.srv.Players.NewRaw(int(playerNetCode))
	if player == nil {
		return server.NewPlayerPacketSize
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		player.NetCodeVal = uint32(playerNetCode)
		player.Score = int32(int16(binary.LittleEndian.Uint16(packet[server.NewPlayerScoreOffset:])))
		player.DeathCount = uint32(int32(int16(binary.LittleEndian.Uint16(packet[server.NewPlayerDeathCountOffset:]))))
		player.ArmorEquip = binary.LittleEndian.Uint32(packet[server.NewPlayerArmorMaskOffset:])
		player.WeaponEquip = binary.LittleEndian.Uint32(packet[server.NewPlayerWeaponMaskOffset:])
		player.TreasureCount = uint32(packet[server.NewPlayerTreasureCountOffset])
		player.TreasureGoal = uint32(packet[server.NewPlayerTreasureGoalOffset])
		player.SetWOLLoginName(alloc.GoStringS(packet[server.NewPlayerWOLLoginOffset:server.NewPlayerPacketSize]))
		player.StatusFlags |= binary.LittleEndian.Uint32(packet[server.NewPlayerStatusFlagsOffset:])
		if err := player.Info().UnmarshalBinary(packet[server.NewPlayerInfoOffset:server.NewPlayerScoreOffset]); err != nil {
			return -1
		}
		player.SetName(player.Info().Name() + player.Info().NameSuff())
		if legacy.InternetGameFlag_85B7B0() != 0 {
			player.WOLLadderRankWord = 0
			legacy.RequestWOLPlayerLadder_41D670(player.WOLLoginName())
		}
		player.InitSpriteMaterialColors_461460()
	}
	legacy.AddServerRosterPlayer_457140(int(playerNetCode), &player.NameFinal[0])
	legacy.AddServerAccessUser_455920(&player.NameFinal[0])
	if gameGetPlayState() == 3 {
		format := c.Strings().GetStringInFile("PlayerJoined", "cdecode.c")
		nox_xxx_printCentered_445490(fmt.Sprintf(format, player.Name()))
	}
	if uint32(playerNetCode) == uint32(legacy.ClientPlayerNetCode()) && alloc.GoString16(&clientPlayerInfo().NameBuf[0]) != player.Name() {
		legacy.SetClientNameChangeNoticePending_6F9854(1)
	}
	return server.NewPlayerPacketSize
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
		var useMap noxnet.MsgUseMap
		read, err := useMap.Decode(data[1:])
		if err != nil {
			return -1
		}
		if mapFrame := uint32(useMap.T); mapFrame > uint32(legacy.MapChangeFrame_6F9838()) {
			noxSetUseMapFrame(int(mapFrame))
			c.clearClientMapState_467DF0(true)
			c.srv.setCurrentMapFilename_409D70(useMap.MapName.Value)
			setCurrentMapCRC_409B10(useMap.CRC)
			if !noxflags.HasGame(noxflags.GameHost) {
				noxflags.UnsetGame(noxflags.GameRoundEnded)
				if legacy.InternetGameFlag_85B7B0() != 0 {
					legacy.ReportWOLLadderResults_41D6C0()
				}
			}
			noxflags.SetGame(noxflags.GameMapChangePending)
			legacy.SetMapChangeFrame_6F9838(c.srv.Frame())
			setClientConnected_43C720(false)
			legacy.DismissClientGameHelp_49C7A0()
			legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
			dismissActiveDialog_44A400()
		}
		return 1 + read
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
		if len(data) < 3 {
			return -1
		}
		if !nox_client_isConnected() {
			return 3
		}

		playerID := nox_xxx_netClearHighBit_578B30(binary.LittleEndian.Uint16(data[1:]))
		pl := c.srv.Players.ByID(int(playerID))
		var msg string
		if pl != nil {
			legacy.RemoveServerRosterPlayer_456DF0(int(playerID))
			legacy.RemoveServerAccessUser_455950(&pl.NameFinal[0])
			format := c.Strings().GetStringInFile("PlayerLeft", "cdecode.c")
			msg = fmt.Sprintf(format, pl.Name())

			pl.Active = 0
			tobj := nox_xxx_objGetTeamByNetCode_418C80(int(playerID))
			if tobj != nil && tobj.Has() {
				legacy.Nox_xxx_netChangeTeamMb_419570(tobj, uint32(playerID))
			}
		} else {
			msg = c.Strings().GetStringInFile("UnknownLeft", "cdecode.c")
		}
		if gameGetPlayState() == 3 {
			nox_xxx_printCentered_445490(msg)
		}
		return 3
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
		if len(data) < 88 {
			return -1
		}
		sz := binary.LittleEndian.Uint32(data[4:])
		name := alloc.GoStringS(data[8:88])
		c.mapsend.onMapDownloadStart(name, uint(sz))
		return 88
	case netmsg.MSG_MAP_SEND_PACKET:
		var p netmapsend.MsgMapSendPacket
		n, err := p.Decode(data[1:])
		if err != nil {
			return -1
		}
		c.mapsend.onMapDownloadPart(uint(p.Block), p.Data)
		return 1 + n
	case netmsg.MSG_MAP_SEND_ABORT:
		if len(data) < 2 {
			return -1
		}
		c.mapsend.onMapDownloadAbort()
		return 2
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
		if len(data) < 2 {
			return -1
		}
		typ := data[1]
		switch typ {
		case 3:
			if len(data) < 135 {
				return -1
			}
			if nox_client_isConnected() {
				str := strman.ID(alloc.GoStringS(data[2:34]))
				title := alloc.GoString16B(data[34:98])
				snd := sound.ID(binary.LittleEndian.Uint32(data[98:]))
				pic := alloc.GoStringS(data[102:134])
				flags := server.DialogFlags(data[134])
				guiOpenNPCDialogID(title, snd, str, pic, flags)
				if pl := getCurPlayer(); pl != nil {
					legacy.SetPlayerStatus_4174F0(pl, 512)
				}
			}
			return 135
		case 4:
			if nox_client_isConnected() {
				closeNPCDialog_47A1F0()
				if pl := getCurPlayer(); pl != nil {
					legacy.Nox_xxx_playerUnsetStatus_417530(pl, 512)
				}
			}
			return 2
		}
		return -1
	case netmsg.MSG_TEXT_MESSAGE:
		var p noxnet.MsgText
		n, err := p.Decode(data[1:])
		if err != nil {
			return -1
		}
		netcode := p.NetCode

		// Buffer size in vanilla: 636
		text := p.Text()
		var textSource strman.ID
		if p.Flags.Has(noxnet.TextLocalized) { // Localized
			textSource = strman.ID(text)
			text = c.Strings().GetStringInFile(textSource, "cdecode.c")
		} else {
			if p.Flags.Has(noxnet.TextTeam) { // Team chat
				tstr := c.Strings().GetStringInFile("Guirank.c:team", "cdecode.c")
				text = fmt.Sprintf("%s: %s", tstr, text)
			}
		}
		msz := 1 + n
		if !nox_client_isConnected() {
			return msz
		}
		if gameGetPlayState() != 3 {
			return msz
		}
		if p.Flags.Has(noxnet.TextNotice) { // Notice
			str := c.Strings().GetStringInFile("guiserv.c:Notice", "cdecode.c")
			NewDialogWindow(nil, str, text, gui.DialogCloseOnResponse|gui.DialogOKButton, nil, nil)
			return msz
		}
		if netcode == 0 { // From server
			if text != "" {
				legacy.PrintCenteredMessage_445490(text, textSource)
			}
			return msz
		}
		pl := c.Server.Players.ByID(int(netcode))
		if pl != nil { // From player
			if !nox_xxx_playerCantTalkMB_57A160(pl) {
				c.Printf(console.ColorYellow, "%s> %s", pl.Name(), text)
				legacy.Nox_xxx_createTextBubble_48D880(data, text)
			}
			return msz
		}
		// From object
		legacy.Nox_xxx_createTextBubble_48D880(data, text)
		if dr := c.Objs.ByNetCode(netcode); dr != nil {
			var pname string
			if t := c.Things.TypeByInd(int(dr.TypeIDVal)); t != nil {
				pname = alloc.GoString16(t.PrettyName)
			}
			c.Printf(console.ColorRed, "%s(%d)> %s", pname, netcode, text)
		}
		return msz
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
