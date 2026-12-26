package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var (
	cheatAllowAll = false
)

func placeInventoryItem_4F36F0(owner *server.Object, item *server.Object, reportPickup int, reportEquip int) bool {
	s := noxServer
	return placeInventoryItemRaw_4F36F0(
		s,
		owner,
		item,
		int32(reportPickup),
		int32(reportEquip),
	) != 0
}

func placeInventoryItemRaw_4F36F0(
	s *Server,
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return s.S().PlaceInventoryItem4F36F0(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.InventoryServPlaceRuntime4F36F0{
			DefaultPickup: pickupDefaultRuntime4F31E0(s),
			RefreshCollide: func(item *server.Object) {
				legacy.QueueUnitCollision_5117F0(item)
			},
			ScriptPickup: func(callback *server.ScriptCallback, owner, item *server.Object) {
				s.noxScript.ScriptCallback(callback, owner, item, server.NoxEventInventoryPlace)
			},
		},
	)
}

func pickupDefault_4F31E0(owner, item *server.Object, reportPickup, reportEquip int) bool {
	s := noxServer
	if ownerServer := serverHostFromWorld(owner.Server()); ownerServer != nil {
		s = ownerServer
	}
	return s.pickupDefault_4F31E0(owner, item, reportPickup, reportEquip)
}

func (s *Server) pickupDefault_4F31E0(owner, item *server.Object, reportPickup, reportEquip int) bool {
	return s.S().PickupDefault4F31E0(
		owner,
		item,
		int32(reportPickup),
		int32(reportEquip),
		pickupDefaultRuntime4F31E0(s),
	) != 0
}

func pickupDefaultRuntime4F31E0(s *Server) server.PickupDefaultRuntime4F31E0 {
	return server.PickupDefaultRuntime4F31E0{
		DeleteWorldObject: s.ObjectDeleteLast,
		InventoryPut: func(owner, item *server.Object, reportPickup int32) {
			legacy.PutInventoryItemInWorld_4F3070(s.Server, owner, item, reportPickup)
		},
	}
}

func pickupFood_4F3350(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupFood4F3350(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupFoodRuntime4F3350{
			DefaultPickup: pickupDefaultRuntime4F31E0(s),
		},
	)
}

func pickupUseItem_4F34D0(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupUse4F34D0(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupUseRuntime4F34D0{
			DefaultPickup: pickupDefaultRuntime4F31E0(s),
		},
	)
}

func pickupTrap_4F3510(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupTrap4F3510(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupTrapRuntime4F3510{
			DefaultPickup: pickupDefaultRuntime4F31E0(s),
		},
	)
}

func pickupTreasure_4F3580(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupTreasure4F3580(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupTreasureRuntime4F3580{
			DefaultPickup:      pickupDefaultRuntime4F31E0(s),
			TreasureMax:        legacy.ScavengerTreasureGoal_4D1600,
			IncrementElimDeath: s.playerIncrementElimDeath4D8D40,
		},
	)
}

// playerIncrementElimDeath4D8D40 is the native-pointer form of the nested
// service TreasurePickup uses when an unteamed player completes Scavenger.
// The match supplies the round words, player list and status reports.
func (s *Server) playerIncrementElimDeath4D8D40(playerUnit *server.Object) {
	class := uint8(playerUnit.ObjClass)
	update := (*server.PlayerUpdateData)(playerUnit.UpdateData)
	if class&uint8(object.ClassPlayer) == 0 {
		return
	}
	update.Player.DeathCount++
	world := s.Server
	if !legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeElimination) {
		return
	}

	if legacy.EliminationGraceElapsedInWorld_40AA00(world) != 0 && legacy.EliminationDeathStatusReportedInWorld_40AA20(world) == 0 {
		for current := s.Players.First(); current != nil; current = s.Players.Next(current) {
			if current.StatusFlags&1 != 0 {
				legacy.SetPlayerStatusInWorld_4174F0(world, current, server.PlayerStatusRoundEntryRestricted)
			}
		}
		legacy.SetEliminationDeathStatusReportedInWorld_40AA30(world, 1)
	}
	if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameSuddenDeath) ||
		s.MatchCountdownOverrideActive_40A300() || legacy.EliminationGraceElapsedInWorld_40AA00(world) == 0 {
		return
	}

	s.maybeStartEliminationCountdown_4D2EA3()
}

// PlayerIncrementElimDeath4D8D40 exposes the native-pointer service to the
// legacy ABI bridge without routing Object through the original IA-32 int.
func (s *Server) PlayerIncrementElimDeath4D8D40(playerUnit *server.Object) {
	s.playerIncrementElimDeath4D8D40(playerUnit)
}

func pickupAudioEventItem_4F3D50(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().AudEventPickup4F3D50(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.AudEventPickupRuntime4F3D50{
			DefaultPickup: func(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
				return s.S().PickupDefault4F31E0(owner, item, reportPickup, reportEquip, pickupDefaultRuntime4F31E0(s))
			},
		},
	)
}

func pickupTradableAnkh_4F3DD0(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupAnkhTradable4F3DD0(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupAnkhTradableRuntime4F3DD0{
			DelayedDelete: s.DelayedDelete,
		},
	)
}

func pickupOblivion_53A9C0(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	return noxServer.S().PickupOblivion53A9C0(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupOblivionRuntime53A9C0{
			WeaponPickup: legacy.PickupWeapon_53A720,
			PauseFX:      legacy.PauseFXStart57AF30,
			TryEquip: func(owner, item *server.Object) {
				legacy.Nox_xxx_playerTryEquip_4F2F70(owner, item)
			},
		},
	)
}

// GAME.EXE 0057B370 (PE32 file offset 0x17B370) reads the equipment class mask
// from Modifier +0x3E. The food branch tests the mana potion bit at 0057B3B5.
func itemAllowedClassMask_57B370(itemClass object.Class, itemSubclass object.SubClass, typeIndex int) byte {
	s := noxServer
	if itemClass.HasAny(object.ClassWeapon | object.ClassWand) {
		definition := s.Modif.WeaponDefinitionByType_413250(typeIndex)
		if definition == nil {
			return 0
		}
		return definition.AllowedClassMask
	}
	if itemClass.Has(object.ClassArmor) {
		definition := s.Modif.ArmorDefinitionByType_413270(typeIndex)
		if definition == nil {
			return 0
		}
		return definition.AllowedClassMask
	}
	if itemClass.Has(object.ClassFood) && itemSubclass.AsFood().Has(object.FoodManaPotion) {
		return 0xFF &^ (1 << player.Warrior)
	}
	return 0xFF
}

// GAME.EXE 0057B3D0 (PE32 file offset 0x17B3D0) tests the class bit for a server object.
func playerClassCanUseItem_57B3D0(item *server.Object, playerClass player.Class) bool {
	if cheatAllowAll {
		return true
	}
	// The PE32 SHL at 0057B3EE masks the byte shift count to its low five bits.
	classBit := byte(1 << (playerClass & 31))
	return classBit&itemAllowedClassMask_57B370(item.Class(), item.SubClass(), int(item.TypeInd)) != 0
}

func tryPickupItem_51BAD0(unit, item *server.Object) {
	// GAME.EXE 0051BF53 calls inventoryServPlace directly. Do not apply the
	// later GameEx library-notice class filter to the original pickup packet.
	placeInventoryItem_4F36F0(unit, item, 1, 1)
}

func pickupPotion_4F37D0(owner *server.Object, potion *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupPotion4F37D0(
		owner,
		potion,
		reportPickup,
		reportEquip,
		server.PickupPotionRuntime4F37D0{
			DefaultPickup: pickupDefaultRuntime4F31E0(s),
			PlayerClassCanUse: func(item *server.Object, class uint8) int32 {
				if playerClassCanUseItem_57B3D0(item, player.Class(class)) {
					return 1
				}
				return 0
			},
			AdjustHealth: func(owner *server.Object, amount int32) {
				legacy.AdjustUnitHP_4EE460(owner, int(amount))
			},
			AddMana: func(owner *server.Object, amount int32) {
				legacy.Nox_xxx_playerManaAdd_4EEB80(owner, int(amount))
			},
			DelayedDelete: s.DelayedDelete,
		},
	)
}

func pickupGold_4F3A60(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupGold4F3A60(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupGoldRuntime4F3A60{
			DefaultPickup:   pickupDefaultRuntime4F31E0(s),
			ProtectGold:     legacy.Nox_xxx_protectGoldDelta_56F920,
			DelayedDelete:   s.DelayedDelete,
			SendLineMessage: legacy.SendGoldPickupMessage_4F3A60,
		},
	)
}

func pickupAmmo_4F3B00(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupAmmo4F3B00(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupAmmoRuntime4F3B00{
			WeaponPickup:  legacy.PickupWeapon_53A720,
			ReportCharges: legacy.Nox_xxx_netReportCharges_4D82B0,
			DelayedDelete: s.DelayedDelete,
			PickupAudio:   legacy.PlayWeaponPickupSound_53A6C0,
		},
	)
}

func pickupSpellBook_4F3C60(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupSpellBook4F3C60(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupSpellBookRuntime4F3C60{
			DefaultPickup: pickupDefaultRuntime4F31E0(s),
		},
	)
}

func pickupAbilityBook_4F3CE0(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	s := noxServer
	return s.S().PickupAbilityBook4F3CE0(
		owner,
		item,
		reportPickup,
		reportEquip,
		server.PickupAbilityBookRuntime4F3CE0{
			DefaultPickup: pickupDefaultRuntime4F31E0(s),
		},
	)
}
