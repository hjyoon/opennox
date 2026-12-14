package opennox

import (
	"encoding/binary"
	"fmt"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// handleTradePacket_51BAD0 routes MSG_TRADE subtypes from the original
// server packet dispatcher at GAME.EXE 0051BAD0, PE32 offset 0x11BAD0.
func (s *Server) handleTradePacket_51BAD0(unit *server.Object, packetData []byte) (int, bool) {
	if len(packetData) < 2 {
		return 0, false
	}
	switch packetData[1] {
	case 0x0e:
		session := unit.UpdateDataPlayer().TradeSession
		if s.Server.IsTradeSessionNative(session) {
			if session.ShopMode == 0 {
				s.Server.CancelP2PTradeNative50F3A0(session, s.tradeP2PRuntime50F3A0())
			}
		}
		return 2, true
	case 0x0f:
		if len(packetData) < 4 {
			return 0, false
		}
		session := unit.UpdateDataPlayer().TradeSession
		if s.Server.IsTradeSessionNative(session) {
			if session.ShopMode == 0 {
				wireCode := binary.LittleEndian.Uint16(packetData[2:4])
				code := s.Server.PacketDynamicUnitCode578B40(wireCode)
				item := server.EquippedItemByCode4F7920(unit, code)
				if item != nil && s.Server.AddP2PTradeOfferNative50F820(session, unit, item, s.tradeP2PRuntime50F3A0()) {
					legacy.DetachInventoryItem_4ED0C0(unit, item)
				}
			}
		}
		return 4, true
	case 0x10:
		if len(packetData) < 4 {
			return 0, false
		}
		session := unit.UpdateDataPlayer().TradeSession
		if s.Server.IsTradeSessionNative(session) {
			if session.ShopMode == 0 {
				wireCode := binary.LittleEndian.Uint16(packetData[2:4])
				code := s.Server.PacketDynamicUnitCode578B40(wireCode)
				s.Server.RemoveP2PTradeOfferNative50FE20(session, code, s.tradeP2PRuntime50F3A0())
			}
		}
		return 4, true
	case 0x11:
		session := unit.UpdateDataPlayer().TradeSession
		if s.Server.IsTradeSessionNative(session) {
			if session.ShopMode == 0 {
				s.Server.AcceptP2PTradeNative50F5A0(session, unit, s.tradeP2PRuntime50F3A0())
			}
		}
		return 2, true
	case 0x12:
		return int(server.NetworkTradeExit51BAD0(unit.UpdateDataPlayer(), s.tradeExitNative50F4C0)), true
	case 0x15:
		if len(packetData) < server.NetworkTradeStartPacketSize51BAD0 {
			return 0, false
		}
		packet := (*[server.NetworkTradeStartPacketSize51BAD0]byte)(packetData)
		return int(s.Server.NetworkTradeStart51BAD0(
			unit,
			unit.UpdateDataPlayer(),
			packet,
			server.NetworkTradeStartRuntime51BAD0{
				GameBlocked: coopSaveRequested_4DB1B0,
				StartShop: func(player, merchant *server.Object) {
					s.tradeStartNative50EF10(player, merchant)
				},
			},
		)), true
	case 0x16:
		if len(packetData) < 4 {
			return 0, false
		}
		packet := (*[4]byte)(packetData)
		return int(server.NetworkTradeBuy51BAD0(unit.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
			s.shopBuyNative5100C0(unit, session, netCode)
		})), true
	case 0x17:
		if len(packetData) < server.NetworkTradeBuyByTypePacketSize51BAD0 {
			return 0, false
		}
		packet := (*[server.NetworkTradeBuyByTypePacketSize51BAD0]byte)(packetData)
		return int(server.NetworkTradeBuyByType51BAD0(unit.UpdateDataPlayer(), packet, func(session *server.TradeSession, typeInd uint16, count uint8) {
			s.shopBuyByTypeNative510640(unit, session, typeInd, count)
		})), true
	case 0x18:
		if len(packetData) < server.NetworkTradeSellPacketSize51BAD0 {
			return 0, false
		}
		packet := (*[4]byte)(packetData)
		return int(server.NetworkTradeSell51BAD0(unit.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
			s.shopSellNative510BE0(unit, session, netCode)
		})), true
	case 0x19:
		if len(packetData) < server.NetworkTradeSellByTypePacketSize51BAD0 {
			return 0, false
		}
		packet := (*[server.NetworkTradeSellByTypePacketSize51BAD0]byte)(packetData)
		return int(server.NetworkTradeSellByType51BAD0(unit.UpdateDataPlayer(), packet, func(session *server.TradeSession, typeInd uint16, count uint8) {
			s.shopSellByTypeNative510D10(unit, session, typeInd, count)
		})), true
	case 0x1a:
		if len(packetData) < server.NetworkTradeRepairPacketSize51BAD0 {
			return 0, false
		}
		packet := (*[4]byte)(packetData)
		return int(server.NetworkTradeRepair51BAD0(unit.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
			s.shopRepairNative510AE0(unit, session, netCode)
		})), true
	case 0x1c:
		if len(packetData) < server.NetworkTradeSellQuotePacketSize51BAD0 {
			return 0, false
		}
		packet := (*[4]byte)(packetData)
		return int(server.NetworkTradeSellQuote51BAD0(unit.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
			s.shopSellQuoteNative5109C0(unit, session, netCode)
		})), true
	case 0x1e:
		if len(packetData) < server.NetworkTradeRepairQuotePacketSize51BAD0 {
			return 0, false
		}
		packet := (*[4]byte)(packetData)
		return int(server.NetworkTradeRepairQuote51BAD0(unit.UpdateDataPlayer(), packet, func(session *server.TradeSession, netCode uint16) {
			s.shopRepairQuoteNative5108D0(unit, session, netCode)
		})), true
	}
	// Every supported trade subtype is decoded above. Do not fall back to
	// the PE32 C decoder: it truncates Player, Object, and update pointers.
	return 0, false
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
