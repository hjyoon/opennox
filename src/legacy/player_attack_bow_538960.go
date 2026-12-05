package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

// Player bow attacks share projectile modifiers with NPCs, but additionally
// maintain the player deadline, quiver charges, reload messages and state.
type playerAttackBowRuntime538960 struct {
	playerAttackProjectileRuntime538960
	Direction     func(server.Dir16) types.Pointf
	ReportCharges func(uint8, *server.Object, uint8, uint8)
	ReloadQuiver  func(*server.Object) int
	Priority      func(*server.Object, strman.ID, byte)
	SetState      func(*server.Object, server.PlayerState) bool
}

var playerAttackBowRuntimeFactory538960 = func() playerAttackBowRuntime538960 {
	return playerAttackBowRuntime538960{
		playerAttackProjectileRuntime538960: playerAttackProjectileRuntimeFactory538960(),
		Direction: func(direction server.Dir16) types.Pointf {
			offset := uintptr(int(int16(direction)) * 8)
			return types.Ptf(memmap.Float32(0x587000, 194136+offset), memmap.Float32(0x587000, 194140+offset))
		},
		ReportCharges: Nox_xxx_netReportCharges_4D82B0,
		ReloadQuiver:  func(owner *server.Object) int { return int(reloadPlayerQuiver(owner)) },
		Priority:      GetServer().S().NetPriMsgToPlayer,
		SetState:      Nox_xxx_playerSetState_4FA020,
	}
}

// GAME.EXE 00539D80 caches the quiver use record before tracing/creation,
// and consumes a charge even if allocation fails after a successful trace.
func playerAttackBowShoot2_539D80(owner, quiver, weapon *server.Object, flags uint32, h playerAttackBowRuntime538960) {
	radius := owner.Shape.Circle.Radius
	var ammo *server.AmmoUseData
	if quiver != nil {
		ammo = (*server.AmmoUseData)(quiver.UseData.Ptr)
	}
	direction := h.Direction(owner.FacingDirection)
	from := owner.WorldPosition
	spawn := server.PlayerAttackBowSpawn539D80(from, radius, direction)
	if !h.Trace(from, spawn, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
		return
	}
	name := "WeakArcherArrow"
	if quiver != nil {
		name = "ArcherBolt"
		if flags == uint32(object.WeaponBow) {
			name = "ArcherArrow"
		}
	}
	if projectile := h.NewObject(name); projectile != nil {
		(*server.ArrowCollideData)(projectile.CollideData).FiringOwner = owner
		h.CreateAt(projectile, owner, spawn)
		if quiver != nil {
			h.ApplyModifierAttrs(projectile, (*server.ModifierInitData)(quiver.InitData))
		}
		playerAttackProjectileApplyEffects539F40(owner, weapon, projectile, h.playerAttackProjectileRuntime538960)
		projectile.HorizontalVelocity.X = server.PlayerAttackBowVelocity539D80(h.Direction(owner.FacingDirection).X, projectile.MovementSpeed)
		projectile.HorizontalVelocity.Y = server.PlayerAttackBowVelocity539D80(h.Direction(owner.FacingDirection).Y, projectile.MovementSpeed)
		projectile.FacingDirection, projectile.NextFacingDirection = owner.FacingDirection, owner.FacingDirection
	}
	if quiver != nil && ammo.InfiniteAmmo == 0 && owner.Class().Has(object.ClassPlayer) {
		update := owner.UpdateDataPlayer()
		ammo.RemainingCharges--
		h.ReportCharges(update.Player.PlayerInd, quiver, ammo.RemainingCharges, ammo.CapacityOrReloadCount)
		if ammo.RemainingCharges == 0 {
			h.DelayedDelete(quiver)
		}
	}
	id := sound.ID(886)
	if flags == uint32(object.WeaponBow) {
		id = 885
	}
	h.AudioEvent(id, owner)
}

// GAME.EXE 00539BD0 distinguishes a usable equipped quiver from a new
// quiver to auto-equip, and retains the Quest weak-arrow fallback.
func playerAttackBowShoot1_539BD0(owner, weapon *server.Object, h playerAttackBowRuntime538960) int {
	flags := h.WeaponInventoryFlags(weapon)
	ammo := (*server.AmmoUseData)(weapon.UseData.Ptr)
	if ammo.CapacityOrReloadCount != 0 {
		h.Priority(owner, "pattack.c:ReloadingQuiver", 0)
		if flags == uint32(object.WeaponBow) {
			if !h.QuestMode() {
				h.AudioEvent(887, owner)
			}
		} else if flags == uint32(object.WeaponCrossbow) {
			h.AudioEvent(888, owner)
		}
		ammo.CapacityOrReloadCount--
		return 0
	}
	for quiver := owner.InvFirstItem; quiver != nil; quiver = quiver.InvNextItem {
		if !quiver.Flags().Has(object.FlagEquipped) || h.WeaponInventoryFlags(quiver) != 2 {
			continue
		}
		use := (*server.AmmoUseData)(quiver.UseData.Ptr)
		if use.RemainingCharges != 0 || use.InfiniteAmmo == 1 {
			playerAttackBowShoot2_539D80(owner, quiver, weapon, flags, h)
			return 1
		}
	}
	if h.QuestMode() && flags == uint32(object.WeaponBow) {
		playerAttackBowShoot2_539D80(owner, nil, weapon, flags, h)
	}
	if !owner.Class().Has(object.ClassPlayer) {
		return 0
	}
	if h.ReloadQuiver(owner) == 1 {
		h.Priority(owner, "pattack.c:ReloadQuiver", 0)
		ammo.CapacityOrReloadCount = 0
	} else if !h.QuestMode() || flags != uint32(object.WeaponBow) {
		h.Priority(owner, "pattack.c:NoQuiver", 0)
	}
	if flags == uint32(object.WeaponBow) {
		if !h.QuestMode() {
			h.AudioEvent(887, owner)
		}
	} else if flags == uint32(object.WeaponCrossbow) {
		h.AudioEvent(888, owner)
	}
	h.SetState(owner, server.PlayerStateIdle)
	return 0
}

func playerAttackBowNative538960(owner, weapon *server.Object, update *server.PlayerUpdateData, equipment uint32, previous uint8, h playerAttackBowRuntime538960) int {
	action := 34
	if equipment&uint32(object.WeaponBow) != 0 {
		action = 33
	}
	frames, duration := h.AnimFrames(action)
	step := uint32(duration) + 1
	if owner.Class().Has(object.ClassPlayer) && update.NextAttackFrame == 0 {
		readiness := h.Readiness(weapon)
		update.NextAttackFrame = h.Frame() + uint32(frames)*step - uint32(readiness)
	}
	var current uint8
	if action == 33 {
		base := (h.Frame() - owner.StateFrame) / step
		adjusted := int32(base) + h.Readiness(weapon)
		current = uint8(adjusted)
		if adjusted >= int32(frames)-1 && adjusted > int32(previous) {
			playerAttackBowShoot1_539BD0(owner, weapon, h)
			current = uint8(frames)
		}
	} else {
		current = uint8((h.Frame() - owner.StateFrame) / step)
		if current == 1 && previous == 0 {
			playerAttackBowShoot1_539BD0(owner, weapon, h)
		}
		if current >= 1 {
			current += uint8(h.Readiness(weapon))
		}
	}
	return playerAttackThrownFinish538960(owner, update, current, frames)
}
