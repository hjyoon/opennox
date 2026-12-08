package opennox

import (
	"encoding/binary"
	"fmt"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	noxplayer "github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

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
			consumed, ok = s.onPacketOp(playerIndex, opcode, packet, player, unit)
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

func (s *Server) onPacketOp(pli ntype.PlayerInd, op netmsg.Op, data []byte, pl *server.Player, u *server.Object) (int, bool) {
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
				msg.Flags = noxnet.TextUTF8
				msg.Data = []byte(text + "\x00")
				msg.Size = byte(len(text))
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
		tm := nox_xxx_objGetTeamByNetCode_418C80(netcode)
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
			msg.Flags = noxnet.TextUTF8 | noxnet.TextTeam
			msg.Data = []byte(text + "\x00")
			msg.Size = byte(len(text))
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
		nox_xxx_serverHandleClientConsole_443E90(pl, data[1], alloc.GoString16B(wtext))
		return 5 + 2*sz, true
	case netmsg.MSG_IMPORTANT_ACK:
		if len(data) < 5 {
			return 0, false
		}
		id := binary.LittleEndian.Uint32(data[1:])
		legacy.Nox_net_importantACK_4E55A0(pl.PlayerIndex(), id)
		return 5, true
	case netmsg.MSG_REQUEST_MAP:
		// GAME.EXE 0051C545, PE32 file offset 0x11C545.
		s.PlayerGoObserver(pl, true, true)
		if playerUnit := pl.PlayerUnit; playerUnit != nil {
			legacy.RemoveObjectTeamMembership_419570(playerUnit.TeamPtr(), pl.NetCodeVal)
		}
		s.MapSend.StartSendShared(pl.PlayerIndex())
		return 1, true
	case netmsg.MSG_REQUEST_SAVE_PLAYER:
		if len(data) < 3 {
			return 0, false
		}
		if noxflags.HasGame(noxflags.GameModeQuest) && pl.Index() != server.HostPlayerIndex && pl.IsActive() && u != nil && u.UpdateDataPlayer().QuestSavePending == 1 {
			s.PlayerDisconnect(pl, server.PlayerDisconnectNormal)
		} else {
			fname := datapath.Save("_temp_.dat")
			defer ifs.Remove(fname)
			if savePlayerServerData(fname, pl.PlayerIndex()) {
				sendPlayerSaveToClient_41CFA0(fname, pl.PlayerIndex())
			}
		}
		return 3, true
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
				pos := s.nox_xxx_mapFindPlayerStart_4F7AB0(u2)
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
			nox_xxx_playerSetState_4FA020(u, server.PlayerStateLaugh)
		case 2:
			nox_xxx_playerSetState_4FA020(u, server.PlayerStateShakeFist)
		case 4:
			nox_xxx_playerSetState_4FA020(u, server.PlayerStatePointStart) // GAME.EXE 0051C8AF starts the gesture.
		}
		return 2, true
	case netmsg.MSG_TRADE:
		if len(data) < 2 {
			return 0, false
		}
		switch data[1] {
		case 0x0e:
			session := u.UpdateDataPlayer().TradeSession
			if s.Server.IsTradeSessionNative(session) {
				if session.ShopMode == 0 {
					s.Server.CancelP2PTradeNative50F3A0(session, s.tradeP2PRuntime50F3A0())
				}
			}
			return 2, true
		case 0x0f:
			if len(data) < 4 {
				return 0, false
			}
			session := u.UpdateDataPlayer().TradeSession
			if s.Server.IsTradeSessionNative(session) {
				if session.ShopMode == 0 {
					wireCode := binary.LittleEndian.Uint16(data[2:4])
					code := s.Server.PacketDynamicUnitCode578B40(wireCode)
					item := server.EquippedItemByCode4F7920(u, code)
					if item != nil && s.Server.AddP2PTradeOfferNative50F820(session, u, item, s.tradeP2PRuntime50F3A0()) {
						legacy.DetachInventoryItem_4ED0C0(u, item)
					}
				}
			}
			return 4, true
		case 0x10:
			if len(data) < 4 {
				return 0, false
			}
			session := u.UpdateDataPlayer().TradeSession
			if s.Server.IsTradeSessionNative(session) {
				if session.ShopMode == 0 {
					wireCode := binary.LittleEndian.Uint16(data[2:4])
					code := s.Server.PacketDynamicUnitCode578B40(wireCode)
					s.Server.RemoveP2PTradeOfferNative50FE20(session, code, s.tradeP2PRuntime50F3A0())
				}
			}
			return 4, true
		case 0x11:
			session := u.UpdateDataPlayer().TradeSession
			if s.Server.IsTradeSessionNative(session) {
				if session.ShopMode == 0 {
					s.Server.AcceptP2PTradeNative50F5A0(session, u, s.tradeP2PRuntime50F3A0())
				}
			}
			return 2, true
		case 0x12:
			return int(server.NetworkTradeExit51BAD0(u.UpdateDataPlayer(), s.tradeExitNative50F4C0)), true
		case 0x15:
			if len(data) < server.NetworkTradeStartPacketSize51BAD0 {
				return 0, false
			}
			packet := (*[server.NetworkTradeStartPacketSize51BAD0]byte)(unsafe.Pointer(&data[0]))
			return int(s.Server.NetworkTradeStart51BAD0(
				u,
				u.UpdateDataPlayer(),
				packet,
				server.NetworkTradeStartRuntime51BAD0{
					GameBlocked: coopSaveRequested_4DB1B0,
					StartShop: func(player, merchant *server.Object) {
						s.tradeStartNative50EF10(player, merchant)
					},
				},
			)), true
		case 0x16:
			if len(data) < 4 {
				return 0, false
			}
			packet := (*[4]byte)(unsafe.Pointer(&data[0]))
			return int(server.NetworkTradeBuy51BAD0(u.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
				s.shopBuyNative5100C0(u, session, netCode)
			})), true
		case 0x17:
			if len(data) < server.NetworkTradeBuyByTypePacketSize51BAD0 {
				return 0, false
			}
			packet := (*[server.NetworkTradeBuyByTypePacketSize51BAD0]byte)(unsafe.Pointer(&data[0]))
			return int(server.NetworkTradeBuyByType51BAD0(u.UpdateDataPlayer(), packet, func(session *server.TradeSession, typeInd uint16, count uint8) {
				s.shopBuyByTypeNative510640(u, session, typeInd, count)
			})), true
		case 0x18:
			if len(data) < server.NetworkTradeSellPacketSize51BAD0 {
				return 0, false
			}
			packet := (*[4]byte)(unsafe.Pointer(&data[0]))
			return int(server.NetworkTradeSell51BAD0(u.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
				s.shopSellNative510BE0(u, session, netCode)
			})), true
		case 0x19:
			if len(data) < server.NetworkTradeSellByTypePacketSize51BAD0 {
				return 0, false
			}
			packet := (*[server.NetworkTradeSellByTypePacketSize51BAD0]byte)(unsafe.Pointer(&data[0]))
			return int(server.NetworkTradeSellByType51BAD0(u.UpdateDataPlayer(), packet, func(session *server.TradeSession, typeInd uint16, count uint8) {
				s.shopSellByTypeNative510D10(u, session, typeInd, count)
			})), true
		case 0x1a:
			if len(data) < server.NetworkTradeRepairPacketSize51BAD0 {
				return 0, false
			}
			packet := (*[4]byte)(unsafe.Pointer(&data[0]))
			return int(server.NetworkTradeRepair51BAD0(u.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
				s.shopRepairNative510AE0(u, session, netCode)
			})), true
		case 0x1c:
			if len(data) < server.NetworkTradeSellQuotePacketSize51BAD0 {
				return 0, false
			}
			packet := (*[4]byte)(unsafe.Pointer(&data[0]))
			return int(server.NetworkTradeSellQuote51BAD0(u.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
				s.shopSellQuoteNative5109C0(u, session, netCode)
			})), true
		case 0x1e:
			if len(data) < server.NetworkTradeRepairQuotePacketSize51BAD0 {
				return 0, false
			}
			packet := (*[4]byte)(unsafe.Pointer(&data[0]))
			return int(server.NetworkTradeRepairQuote51BAD0(u.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
				s.shopRepairQuoteNative5108D0(u, session, netCode)
			})), true
		}
		// Every supported trade subtype is decoded above. Do not fall back to
		// the PE32 C decoder: it truncates Player, Object, and update pointers.
		return 0, false
	case netmsg.MSG_DIALOG:
		if len(data) < 2 {
			return 0, false
		}
		typ := data[1]
		switch typ {
		case 1:
			if len(data) < 4 {
				return 0, false
			}
			if coopSaveRequested_4DB1B0() {
				return 4, true
			}
			if pl.StatusFlags&0x3 != 0 {
				return 4, true
			}
			id := binary.LittleEndian.Uint16(data[2:])
			if obj := legacy.ObjectFromNetCode_4ECCB0(int(id)); obj != nil {
				s.noxScript.StartNPCDialog_548CD0(u, obj)
			}
			return 4, true
		case 2:
			if len(data) < 3 {
				return 0, false
			}
			s.PlayerDialogClose548D30(u, data[2], server.PlayerDialogCloseRuntime548D30{
				Unfreeze: func(player *server.Object, force uint32) {
					legacy.Nox_xxx_unitUnFreeze_4E7A60(player, int(force))
				},
				Send: func(recipient byte, packet [2]byte) {
					s.QueueUnsequencedImportantPacket_4E5420(int(recipient), packet[:], nil, 1)
				},
				CallEnd: func(index int32, caller, trigger *server.Object) {
					if err := s.noxScript.CallByIndex(int(index), caller, trigger); err != nil {
						server.ScriptLog.Println(err)
					}
				},
			})
			return 3, true
		}
		return 0, false
	default:
		// All opcodes implemented by the old C switch have native-width paths
		// above. Unknown packets must remain unknown instead of crossing its
		// unconditional pointer-narrowing prologue.
		return 0, false
	}
}

func (s *Server) queueShopSound(id sound.ID, unit *server.Object, kind int, code uint32) uintptr {
	s.Audio.EventObj(id, unit, kind, code)
	return 0
}

func (s *Server) reportShopGold(recipient *server.Player, owner *server.Object) {
	if owner == nil || !owner.Class().Has(object.ClassPlayer) || owner.UpdateData == nil {
		return
	}
	current := owner.UpdateDataPlayer().Player
	if current == nil {
		return
	}
	packet := server.BuildShopGoldReportPacket4D8870(current.GoldVal)
	s.QueueUnsequencedImportantPacket_4E5420(recipient.Index(), packet[:], nil, 1)
}

func (s *Server) shopBuyRuntime5100C0() server.ShopBuyRuntime5100C0 {
	return s.shopBuyRuntimeWithSound5100C0(s.queueShopSound)
}

func (s *Server) shopBuyRuntimeWithSound5100C0(play func(sound.ID, *server.Object, int, uint32) uintptr) server.ShopBuyRuntime5100C0 {
	quest := noxflags.HasGame(noxflags.GameModeQuest)
	isType := func(item *server.Object, id string) bool {
		if item == nil {
			return false
		}
		typ := s.Types.ByID(id)
		return typ != nil && item.TypeInd == uint16(typ.Ind())
	}
	return server.ShopBuyRuntime5100C0{
		ExpandedFoodLimit:  noxflags.HasGame(noxflags.GameModeQuest | noxflags.GameModeCoop),
		QuestMode:          quest,
		MaxExtraLives:      float32(s.Server.Balance.Float("MaxExtraLives")),
		ForceOfNatureLimit: float32(s.Server.Balance.Float("ForceOfNatureStaffLimit")),
		QuestPersistent: func(item *server.Object) bool {
			if !quest {
				return false
			}
			for _, id := range [...]string{"Diamond", "Ruby", "Emerald", "AnkhTradable"} {
				if isType(item, id) {
					return true
				}
			}
			return false
		},
		ClonePersistent: func(item *server.Object) *server.Object {
			if item == nil {
				return nil
			}
			return s.Server.NewObjectByTypeInd(int(item.TypeInd))
		},
		ItemIsAnkhTradable: func(item *server.Object) bool {
			return isType(item, "AnkhTradable")
		},
		PutInventory: func(player, item *server.Object) {
			legacy.PutInventoryItem_4F3070(player, item, 1)
		},
		CallPickup: func(player, item *server.Object) {
			_ = item.CallPickup(player, 1, 1)
		},
		PlayPickupSound: func(player *server.Object) {
			// GAME.EXE 005102C7 uses the coin effect for direct purchases.
			play(sound.SoundTreasurePickup, player, 2, player.NetCode)
		},
		PlayRejectSound: func(player *server.Object) uintptr {
			return play(sound.SoundNoCanDo, player, 0, 0)
		},
		ProtectGold: legacy.Nox_xxx_protectGoldDelta_56F920,
		SendItemRemoved: func(player *server.Player, item *server.Object) {
			packet := server.BuildShopItemRemovePacket50E820(item)
			s.QueueSequencedImportantPacket_4E5390(player.Index(), packet[:], nil, 1)
		},
		ReportGold: s.reportShopGold,
		ReportMissingGold: func(player *server.Player, amount uint16) int {
			packet := server.BuildShopMissingGoldPacket5104F0(amount)
			return s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
		},
		ReportMaxSameItem: func(player *server.Object) bool {
			message := s.Strings().GetString("pickup.c:MaxSameItem")
			return legacy.Nox_xxx_netSendLineMessage_4D9EB0(player, message)
		},
		ReportMaxForceOfNature: func(player *server.Object) {
			s.NetPriMsgToPlayer(player, "pickup.c:MaxSameItem", 0)
		},
		ReportMaxTradableAnkh: func(player *server.Object) {
			s.NetPriMsgToPlayer(player, "pickup.c:MaxTradableAnkhsReached", 0)
		},
	}
}

func (s *Server) shopBuyNative5100C0(playerUnit *server.Object, session *server.TradeSession, netCode uint16) server.ShopBuyResult5100C0 {
	return s.Server.BuyShopItemNative5100C0(playerUnit, session, netCode, s.shopBuyRuntime5100C0())
}

func (s *Server) shopBuyByTypeNative510640(playerUnit *server.Object, session *server.TradeSession, typeInd uint16, count uint8) int {
	return s.Server.BuyShopItemsByTypeNative510640(playerUnit, session, typeInd, count, s.shopBuyRuntime5100C0())
}

func (s *Server) shopSellRuntime5109C0() server.ShopSellRuntime5109C0 {
	return s.shopSellRuntimeWithSound5109C0(s.queueShopSound)
}

func (s *Server) shopSellRuntimeWithSound5109C0(play func(sound.ID, *server.Object, int, uint32) uintptr) server.ShopSellRuntime5109C0 {
	return server.ShopSellRuntime5109C0{
		ItemIsQuest: func(item *server.Object) bool {
			return s.Server.ItemIsDroppable53EBF0(item) == 1
		},
		ItemIsGlyph: func(item *server.Object) bool {
			glyph := s.Types.ByID("Glyph")
			return glyph != nil && item != nil && int(item.TypeInd) == glyph.Ind()
		},
		DetachInventory: legacy.DetachInventoryItem_4ED0C0,
		DelayedDelete:   s.DelayedDelete,
		ProtectGold:     legacy.Nox_xxx_protectGoldDelta_56F920,
		SendQuote:       s.Server.SendShopSellQuoteNative5109C0,
		ReportGold:      s.reportShopGold,
		ReportCannotSellQuest: func(player *server.Object) {
			message := s.Strings().GetStringInFile("CantSellQuestItem", "Trade.c")
			legacy.Nox_xxx_netSendLineMessage_4D9EB0(player, message)
		},
		ReportCannotSellItem: func(player *server.Object) {
			message := s.Strings().GetStringInFile("CantSellItem", "Trade.c")
			legacy.Nox_xxx_netSendLineMessage_4D9EB0(player, message)
		},
		PlayRejectSound: func(player *server.Object) uintptr {
			return play(sound.SoundNoCanDo, player, 2, player.NetCode)
		},
		PlaySellSound: func(player *server.Object) uintptr {
			return play(sound.SoundTreasurePickup, player, 2, player.NetCode)
		},
	}
}

func (s *Server) shopSellQuoteNative5109C0(playerUnit *server.Object, session *server.TradeSession, netCode uint16) server.ShopSellResult5109C0 {
	return s.Server.QuoteShopSellNative5109C0(playerUnit, session, netCode, s.shopSellRuntime5109C0())
}

func (s *Server) shopSellNative510BE0(playerUnit *server.Object, session *server.TradeSession, netCode uint16) server.ShopSellResult5109C0 {
	return s.Server.SellShopItemNative510BE0(playerUnit, session, netCode, s.shopSellRuntime5109C0())
}

func (s *Server) shopSellByTypeNative510D10(playerUnit *server.Object, session *server.TradeSession, typeInd uint16, count uint8) int {
	return s.Server.SellShopItemsByTypeNative510D10(playerUnit, session, typeInd, count, s.shopSellRuntime5109C0())
}

func (s *Server) shopRepairRuntime5108D0() server.ShopRepairRuntime5108D0 {
	return s.shopRepairRuntimeWithSound5108D0(s.queueShopSound)
}

func (s *Server) shopRepairRuntimeWithSound5108D0(play func(sound.ID, *server.Object, int, uint32) uintptr) server.ShopRepairRuntime5108D0 {
	return server.ShopRepairRuntime5108D0{
		RepairCoefficient: float32(s.Server.Balance.Float("RepairCoefficient")),
		SetHealth:         legacy.Nox_xxx_unitSetHP_4E4560,
		ProtectGold:       legacy.Nox_xxx_protectGoldDelta_56F920,
		SendQuote:         s.Server.SendShopRepairQuoteNative5108D0,
		ReportHealth: func(player *server.Player, item *server.Object) {
			packet := server.BuildShopItemHealthPacket4D87A0(item)
			s.QueueSequencedImportantPacket_4E5390(player.Index(), packet[:], nil, 0)
		},
		ReportCharges: func(player *server.Player, item *server.Object, charge, maximum uint8) {
			legacy.Nox_xxx_netReportCharges_4D82B0(player.PlayerInd, item, charge, maximum)
		},
		ReportGold: s.reportShopGold,
		PlayRejectSound: func(player *server.Object) uintptr {
			return play(sound.SoundNoCanDo, player, 0, 0)
		},
		PlayRepairSound: func(player *server.Object) uintptr {
			return play(sound.SoundShopRepairItem, player, 2, player.NetCode)
		},
	}
}

func (s *Server) shopRepairQuoteNative5108D0(playerUnit *server.Object, session *server.TradeSession, netCode uint16) server.ShopRepairResult5108D0 {
	return s.Server.QuoteShopRepairNative5108D0(playerUnit, session, netCode, s.shopRepairRuntime5108D0())
}

func (s *Server) shopRepairNative510AE0(playerUnit *server.Object, session *server.TradeSession, netCode uint16) server.ShopRepairResult5108D0 {
	return s.Server.RepairShopItemNative510AE0(playerUnit, session, netCode, s.shopRepairRuntime5108D0())
}

func (s *Server) shopItemLoadRuntime50E970() server.ShopItemLoadRuntime50E970 {
	return server.ShopItemLoadRuntime50E970{
		ConfigureParam: func(item *server.Object, param uint32) bool {
			if item == nil {
				return false
			}
			typ := s.Types.ByInd(int(item.TypeInd))
			if typ == nil {
				return false
			}
			switch typ.XferFunc() {
			case legacy.Get_nox_xxx_XFerSpellReward_4F5F30():
				if item.UseData.Ptr == nil {
					return false
				}
				item.UseDataSpellReward().Spell = byte(param)
			case legacy.Get_nox_xxx_XFerAbilityReward_4F6240():
				if item.UseData.Ptr == nil {
					return false
				}
				item.UseDataAbilityReward().Ability = byte(param)
			case legacy.Get_nox_xxx_XFerFieldGuide_4F6390():
				if item.UseData.Ptr == nil {
					return false
				}
				creature := s.Types.ByInd(int(param))
				if creature == nil {
					return false
				}
				item.UseDataFieldGuide().SetCreature(creature.ID())
			}
			return true
		},
	}
}

func (s *Server) tradeP2PRuntime50F3A0() server.TradeP2PRuntime50F3A0 {
	return server.TradeP2PRuntime50F3A0{
		Send: func(player *server.Player, packet []byte) {
			if player != nil {
				s.QueueSequencedImportantPacket_4E5390(player.Index(), packet, nil, 1)
			}
		},
		SendClose: func(player *server.Player, packet []byte) {
			if player != nil {
				s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet, nil, 1)
			}
		},
		PutInventory: func(player, item *server.Object) {
			legacy.PutInventoryItem_4F3070(player, item, 1)
		},
		AddGold: func(player *server.Object, amount uint32) {
			legacy.Nox_xxx_playerAddGold_4FA590(player, int(amount))
		},
	}
}

func (s *Server) tradeStartNative50EF10(starter, target *server.Object) *server.TradeSession {
	session, result := s.Server.StartTradeNative50EF10(starter, target, s.Frame(), s.openShopNative50E8F0, func(player *server.Object) {
		if shopMovementFrozen50EF10(noxflags.GetGame()) {
			legacy.Nox_xxx_unitFreeze_4E79C0(player, 0)
		}
	})
	// A successful queue operation can disconnect a participant. Only the
	// pre-allocation busy outcomes need the actors for a line message.
	if result != server.TradeP2PStartStarterBusy50EF10 && result != server.TradeP2PStartOtherBusy50EF10 {
		return session
	}
	if !starter.Class().Has(object.ClassPlayer) {
		return session
	}
	otherName := ""
	if result == server.TradeP2PStartOtherBusy50EF10 {
		otherName = target.UpdateDataPlayer().Player.Name()
	}
	message := tradeP2PStartFailureMessage50EF10(result, otherName, func(key string) string {
		return s.Strings().GetStringInFile(strman.ID(key), "C:\\NoxPost\\src\\Server\\System\\Trade.c")
	})
	if message != "" {
		legacy.Nox_xxx_netSendLineMessage_4D9EB0(starter, message)
	}
	return session
}

func tradeP2PStartFailureMessage50EF10(
	result server.TradeP2PStartResult50EF10,
	otherName string,
	loadString func(string) string,
) string {
	if loadString == nil {
		return ""
	}
	switch result {
	case server.TradeP2PStartStarterBusy50EF10:
		return loadString("StarterAlreadyTrading")
	case server.TradeP2PStartOtherBusy50EF10:
		format := loadString("OtherAlreadyTrading")
		if format != "" {
			return fmt.Sprintf(format, otherName)
		}
	}
	return ""
}

func (s *Server) tradeExitNative50F4C0(session *server.TradeSession) {
	if session == nil || !s.Server.IsTradeSessionNative(session) {
		return
	}
	if session.ShopMode == 0 {
		s.Server.CancelP2PTradeNative50F3A0(session, s.tradeP2PRuntime50F3A0())
		return
	}
	s.shopExitNative50F4C0(session)
}

// openShopNative50E8F0 reopens a Quest cache entry or generates stock for a
// new player and merchant session using the original 50E970 item rules.
func (s *Server) openShopNative50E8F0(playerUnit, merchant *server.Object) *server.TradeSession {
	if !merchant.SubClass().AsMonster().Has(object.MonsterShopkeeper) || merchant.InitData == nil {
		return nil
	}
	quest := noxflags.HasGame(noxflags.GameModeQuest)
	playerIndex := -1
	if quest {
		if !playerUnit.Class().Has(object.ClassPlayer) {
			return nil
		}
		update := playerUnit.UpdateDataPlayer()
		if update == nil || update.Player == nil {
			return nil
		}
		playerIndex = update.Player.Index()
	}
	session, reused := s.Server.OpenShopSessionNative50E8F0(playerUnit, merchant, quest, playerIndex)
	if !reused && !s.loadShopItemsNative50E970(session) {
		netstr.Log.Printf("SERVER SHOP: merchant %q inventory generation was incomplete", merchant.ID())
	}
	return session
}

func (s *Server) loadShopItemsNative50E970(session *server.TradeSession) bool {
	if !s.Server.IsTradeSessionNative(session) {
		return false
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		_, complete := s.Server.LoadQuestShopItemsNative50E970(session, server.QuestShopItemLoadRuntime50E970{
			CurrentQuestStage: func() int32 { return int32(s.nox_game_getQuestStage_4E3CC0()) },
			AnkhCutoffStage:   float32(s.Server.Balance.Float("ShopAnkhCutoffStage")),
			DelayedDelete:     s.DelayedDelete,
		})
		return complete
	}
	_, complete := s.Server.LoadRegularShopItemsNative50E970(session, s.shopItemLoadRuntime50E970())
	return complete
}

// shopExitNative50F4C0 is the native-width half of the original shop-exit
// routine. It clears the active player link, unfreezes the player, emits the
// exact client close acknowledgement, and either caches the session in Quest
// mode or reclaims it in other modes.
func (s *Server) shopExitNative50F4C0(session *server.TradeSession) {
	s.Server.CloseShopNative50F4C0(session, legacy.Nox_xxx_unitUnFreeze_4E7A60)
}

// ShopCancelSessionNative510DC0 handles sessions owned by the native-width
// trade allocator. The ownership check intentionally precedes every session
// dereference so the legacy C entry point can safely offer arbitrary PE32
// pointers to this method on 64-bit hosts.
func (s *Server) ShopCancelSessionNative510DC0(session *server.TradeSession) bool {
	if session == nil || !s.Server.IsTradeSessionNative(session) {
		return false
	}
	s.tradeExitNative50F4C0(session)
	return true
}
