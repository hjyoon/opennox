package opennox

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	noxplayer "github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// setScriptChatText sends rewritten text using the wide message format that
// GAME.EXE also reads at 00491B4B. The count includes the final zero word.
func setScriptChatText(msg *noxnet.MsgText, text string) {
	text, _, _ = strings.Cut(text, "\x00")
	units := utf16.Encode([]rune(text))
	const maxUnits = 254
	if len(units) > maxUnits {
		units = units[:maxUnits]
		if last := units[len(units)-1]; last >= 0xd800 && last <= 0xdbff {
			units = units[:len(units)-1]
		}
	}
	msg.Flags = noxnet.TextUTF16 | msg.Flags&noxnet.TextTeam
	msg.Size = byte(len(units) + 1)
	msg.Data = make([]byte, 2*int(msg.Size))
	for i, unit := range units {
		binary.LittleEndian.PutUint16(msg.Data[2*i:], unit)
	}
}

// processClientPacket_51BAD0 dispatches input from a client, the local host or
// the replay stream. GAME.EXE PE32 file offset 0x11BAD0.
func (s *Server) processClientPacket_51BAD0(playerIndex ntype.PlayerInd, packet []byte) bool {
	return s.processClientPacketWithTrace(playerIndex, packet, nil)
}

func (s *Server) processClientPacketWithTrace(playerIndex ntype.PlayerInd, packet []byte, marks []inputtrace.ControlMark) bool {
	player := s.Players.ByInd(playerIndex)
	if len(packet) == 0 {
		if player != nil {
			player.LastPacketFrame = s.Frame()
		}
		return true
	}
	if noxflags.HasEngine(noxflags.EngineReplayWrite) {
		s.recordReplayClientPacket_4D3450(player, packet)
	}
	opcode := netmsg.Op(packet[0])
	switch opcode {
	case netmsg.MSG_CLIENT_ACCEPT:
		if s.newPlayerFromPacket(playerIndex, packet[1:]) == 0 {
			s.NetStr.ConnByPlayerInd(playerIndex).SendServerClose()
		}
		return true
	case netmsg.MSG_CLIENT_CLOSE_ACK:
		legacy.ReleaseDisconnectedPlayer_4DE7C0(playerIndex)
		return true
	case netmsg.MSG_CODE37: // 0051CE77 refreshes the receive frame without a unit.
		if player != nil {
			player.LastPacketFrame = s.Frame()
		}
		return true
	}
	if player == nil {
		return true
	}
	unit := player.PlayerUnit
	if unit == nil {
		return true
	}
	// GAME.EXE 0051BB8F reads the player's update record before dispatch.
	packetUpdate := unit.UpdateDataPlayer()
	streamSize := len(packet)
	for len(packet) > 0 {
		opcode = netmsg.Op(packet[0])
		var consumed int
		var ok bool
		if opcode == netmsg.MSG_PLAYER_INPUT && len(marks) != 0 && noxClient != nil && noxClient.mouseInputTrace != nil {
			trace := noxClient.mouseInputTrace
			packetStart := streamSize - len(packet)
			n, err := s.Server.ReceivePlayerInputWithTrace(player, packet[1:], func(offset int, code noxplayer.CtrlCode) uint64 {
				offset += packetStart + 1 // Account for the opcode.
				for len(marks) != 0 && marks[0].Offset < offset {
					marks = marks[1:]
				}
				if len(marks) == 0 || marks[0].Offset != offset {
					return 0
				}
				id := marks[0].ID
				marks = marks[1:]
				trace.recordControl("control_host_queued", id, s.Frame(), code, "")
				return id
			})
			consumed, ok = 1+n, err == nil
		} else {
			consumed, ok = s.onPacketOp(playerIndex, opcode, packet, player, unit, packetUpdate)
		}
		if !ok {
			netstr.Log.Printf("SERVER: ERR: op=%d (%s) [%d:???]\n%02x %x", int(opcode), opcode.String(), opcode.Len(), packet[0], packet[1:])
			return false
		}
		if s.NetStr.Debug && consumed != 0 {
			netstr.Log.Printf("SERVER: op=%d (%s) [%d:%d]\n%02x %x", int(opcode), opcode.String(), consumed-1, opcode.Len(), packet[0], packet[1:])
		}
		if consumed > len(packet) {
			panic(fmt.Errorf("incorrect length returned for op: %v", opcode))
		}
		packet = packet[consumed:]
	}
	player.LastPacketFrame = s.Frame()
	return true
}

func (s *Server) onPacketOp(pli ntype.PlayerInd, op netmsg.Op, data []byte, pl *server.Player, u *server.Object, packetUpdate *server.PlayerUpdateData) (int, bool) {
	if n, ok, err := s.Server.OnPacketOpSub(pli, op, data, pl, u); err != nil {
		return n, false
	} else if ok {
		return n, true
	}
	if n, handled, valid := s.onPacketInventoryNative51BAD0(op, data, u, u.UpdateDataPlayer()); handled {
		return n, valid
	}
	if n, handled, valid := s.onPacketControlNative51BAD0(op, data, u, u.UpdateDataPlayer()); handled {
		return n, valid
	}
	switch op {
	case netmsg.MSG_TRY_CREATURE_COMMAND:
		if len(data) < server.NetworkTryCreatureCommandPacketSize51BAD0 {
			return 0, false
		}
		packet := (*[server.NetworkTryCreatureCommandPacketSize51BAD0]byte)(unsafe.Pointer(&data[0]))
		return int(s.Server.NetworkTryCreatureCommand51BAD0(
			u,
			u.UpdateDataPlayer(),
			packet,
			server.NetworkTryCreatureCommandRuntime51BAD0{
				NetDebug: func() bool {
					return noxflags.HasEngine(noxflags.EngineNetDebug)
				},
				TestHighBit: func(code uint16) {
					_ = code & 0x8000
				},
				OrderUnit: legacy.Nox_xxx_orderUnit_533900,
			},
		)), true
	case netmsg.MSG_TRY_SPELL:
		return s.onPacketTrySpell51BAD0(data, pl, u)
	case netmsg.MSG_NEED_TIMESTAMP:
		legacy.SetPlayerStatus_4174F0(pl, server.PlayerStatusFullTimestampPending)
		return 1, true
	case netmsg.MSG_TRY_ABILITY:
		if len(data) < 2 {
			return 0, false
		}
		if !noxflags.HasGame(noxflags.GameModeChat) && pl.StatusFlags&0x3 == 0 {
			s.abilities.Do(u, server.Ability(data[1]))
		}
		return 2, true
	case netmsg.MSG_CLIENT_READY:
		// GAME.EXE 0051C7BA, PE32 file offset 0x11C7BA.
		s.Log.Info("player ready", "ind", pl.Index(), "name", pl.Name())
		legacy.FinishPlayerMapLoad_4DD180(int32(pl.Index()))
		s.SendIncomingExt(pl.PlayerIndex())
		return 1, true
	case netmsg.MSG_SERVER_QUIT_ACK:
		acknowledgeServerQuit_446070()
		return 1, true
	case netmsg.MSG_INCOMING_CLIENT:
		s.Log.Info("incoming player", "ind", pl.Index(), "name", pl.Name())
		legacy.Nox_xxx_netPlayerIncomingServ_4DDF60(pl.Index())
		return 1, true
	case netmsg.MSG_OUTGOING_CLIENT:
		s.Log.Info("outgoing player", "ind", pl.Index(), "name", pl.Name())
		s.preparePlayerDeparture_4DE530(pl.PlayerIndex(), server.PlayerDisconnectNormal)
		return 1, true
	case netmsg.MSG_REQUEST_TIMER_STATUS:
		// GAME.EXE 0051C279 (PE32 file offset 0x11C279) replies to the requesting player.
		sendMatchTimerStatus_4D8F50(pli, legacy.MatchTimerEnabled_40A220())
		return 1, true
	case netmsg.MSG_NEW_ALIAS:
		if len(data) < server.NetworkNewAliasPacketSize51BAD0 {
			return 0, false
		}
		packet := (*[server.NetworkNewAliasPacketSize51BAD0]byte)(unsafe.Pointer(&data[0]))
		return int(s.Server.NetworkNewAlias51BAD0(pl, packet)), true
	case netmsg.MSG_REPORT_SECONDARY_WEAPON:
		if len(data) < server.NetworkReportSecondaryWeaponPacketSize51BAD0 {
			return 0, false
		}
		packet := (*[server.NetworkReportSecondaryWeaponPacketSize51BAD0]byte)(unsafe.Pointer(&data[0]))
		return int(s.Server.NetworkReportSecondaryWeapon51BAD0(
			u,
			packet,
			server.NetworkReportSecondaryWeaponRuntime51BAD0{
				NetDebug: func() bool {
					return noxflags.HasEngine(noxflags.EngineNetDebug)
				},
				TestHighBit: func(code uint16) {
					_ = code & 0x8000
				},
				Report: func(owner, item *server.Object) {
					s.Server.SecondaryWeaponReport53AB90(
						owner,
						item,
						playerClassCanUseItem_57B3D0,
						legacy.PlayerMeetsItemStrength_4F3180,
						func(index byte) {
							response := [4]byte{byte(netmsg.MSG_REPORT_SECONDARY_WEAPON), 0, 0, 1}
							s.QueueSequencedImportantPacket_4E5390(int(index), response[:], nil, 0)
						},
					)
				},
			},
		)), true
	case netmsg.MSG_TEXT_MESSAGE:
		var msg noxnet.MsgText
		n, err := msg.Decode(data[1:])
		if err != nil {
			return 0, false
		}
		text := msg.Text()
		msz := 1 + n
		if pl != nil && (pl.StatusFlags>>2)&0x1 != 0 {
			return msz, true
		}
		var pu *server.Object
		if pl != nil {
			pu = pl.PlayerUnit
		}
		orig := text
		if !msg.Flags.Has(noxnet.TextTeam) { // global chat
			text = s.CallOnChat(nil, pl, pu, text)
			if text == "" {
				return msz, true // mute
			}
			if text != orig {
				setScriptChatText(&msg, text)
			}
			for it := s.Players.First(); it != nil; it = s.Players.Next(it) {
				if noxflags.HasGame(noxflags.GameClient) && it.Index() == server.HostPlayerIndex {
					noxClient.HandleMessage(server.HostPlayerIndex, &msg)
				} else {
					conn := s.NetStr.ByPlayer(it)
					conn.SendUnreliableMsg(&msg, false)
					conn.Flush()
				}
			}
			return msz, true
		}
		// team message
		netcode := int(msg.NetCode)
		tm := teamMembershipByNetCode_418C80(netcode)
		if tm == nil || !tm.Has() {
			return msz, true
		}
		tcl := s.Teams.ByID(tm.ID)
		if tcl == nil {
			return msz, true
		}
		text = s.CallOnChat(tcl, pl, pu, text)
		if text == "" {
			return msz, true // mute
		}
		if text != orig {
			setScriptChatText(&msg, text)
		}
		for it := s.Players.First(); it != nil; it = s.Players.Next(it) {
			uit := it.PlayerUnit
			if uit == nil {
				continue
			}
			if legacy.Nox_xxx_teamCompare2_419180(uit.TeamPtr(), tcl.ID()) != 0 {
				if noxflags.HasGame(noxflags.GameClient) && int(uit.NetCode) == legacy.ClientPlayerNetCode() {
					noxClient.HandleMessage(it.PlayerIndex(), &msg)
				} else {
					conn := s.NetStr.ByPlayer(it)
					conn.SendUnreliableMsg(&msg, false)
					conn.Flush()
				}
			}
		}
		return msz, true
	case netmsg.MSG_SYSOP_PW:
		if len(data) < 21 {
			return 0, false
		}
		var buf [2]byte
		buf[0] = byte(netmsg.MSG_SYSOP_RESULT)
		pass := legacy.SysopPassword_40A630()
		got := alloc.GoString16B(data[1:])
		if pass == "" || pass != got {
			buf[1] = 0
		} else {
			buf[1] = 1
			if legacy.HasRemoteConsoleAccess_4D12A0(pl.Index()) == 0 {
				legacy.GrantRemoteConsoleAccess_4D1210(pl.Index())
				str := s.Strings().GetStringInFile("sysopAccessGranted", "sdecode.c")
				s.Printf(console.ColorRed, str, pl.Name())
			}
		}
		s.QueueUnsequencedImportantPacket_4E5420(pl.Index(), buf[:2], nil, 1)
		return 1 + 20, true
	case netmsg.MSG_SERVER_CMD:
		if len(data) < 7 {
			return 0, false
		}
		sz := int(data[4])
		wtext := data[5:]
		if len(wtext) < 2*sz {
			return 0, false
		}
		wtext = wtext[:2*sz]
		handleRemoteConsoleCommand_443E90(pl, data[1], alloc.GoString16B(wtext))
		return 5 + 2*sz, true
	case netmsg.MSG_IMPORTANT_ACK:
		if len(data) < 5 {
			return 0, false
		}
		id := binary.LittleEndian.Uint32(data[1:])
		legacy.Nox_net_importantACK_4E55A0(pl.PlayerIndex(), id)
		return 5, true
	case netmsg.MSG_REQUEST_MAP:
		s.beginRequestedMapTransfer_51C545(pl)
		return 1, true
	case netmsg.MSG_REQUEST_SAVE_PLAYER:
		return s.handlePlayerSaveRequest_51C5BB(data, pl, packetUpdate)
	case netmsg.MSG_TEAM_MSG:
		if len(data) < 10 {
			return 0, false
		}
		switch data[1] {
		case 10:
			ti := server.TeamID(binary.LittleEndian.Uint32(data[2:]))
			tm := s.Teams.ByID(ti)
			if tm == nil {
				return 10, true
			}
			netcode := int(binary.LittleEndian.Uint16(data[6:]))
			obj := s.getObjectFromNetCode(netcode)
			legacy.Nox_xxx_createAtImpl_4191D0(tm.ID(), obj.TeamPtr(), 1, netcode, 1)
			return 10, true
		case 11:
			netcode := int(binary.LittleEndian.Uint16(data[6:]))
			u2 := s.getObjectFromNetCode(netcode)
			if u2 == nil {
				return 10, true
			}
			if !noxflags.HasGame(noxflags.GameModeChat) {
				pos := s.findPlayerStartPosition_4F7AB0(u2)
				asObjectS(u2).SetPos(pos)
			}
			ti := server.TeamID(binary.LittleEndian.Uint32(data[2:]))
			tm := s.Teams.ByID(ti)
			if tm == nil {
				return 10, true
			}
			legacy.ChangeTeamMembership_4196D0(unsafe.Pointer(u2.TeamPtr()), tm.C(), netcode, 1)
			return 10, true
		default:
			return 0, false
		}
	case netmsg.MSG_SOCIAL:
		if len(data) < 2 {
			return 0, false
		}
		switch data[1] {
		case 1:
			setPlayerState_4FA020(u, server.PlayerStateLaugh)
		case 2:
			setPlayerState_4FA020(u, server.PlayerStateShakeFist)
		case 4:
			setPlayerState_4FA020(u, server.PlayerStatePointStart) // GAME.EXE 0051C8AF starts the gesture.
		}
		return 2, true
	case netmsg.MSG_TRADE:
		return s.handleTradePacket_51BAD0(u, data)
	case netmsg.MSG_DIALOG:
		return s.handleDialogPacket_51BAD0(pl, u, data)
	default:
		// All opcodes implemented by the old C switch have native-width paths
		// above. Unknown packets must remain unknown instead of crossing its
		// unconditional pointer-narrowing prologue.
		return 0, false
	}
}
