package opennox

import (
	"image"
	"time"

	"github.com/opennox/libs/client/keybind"
)

func (sc *e2eScenario) scheduleRenderingStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "check-ground-item-tooltip":
		sc.Wait(dt, "")
		sc.CheckGroundItemTooltip(step.Item, step.Creature, step.Text, step.TextID, step.Amount, image.Pt(step.X, step.Y), step.Name)
	case "check-object-tooltip-cleared":
		sc.Wait(dt, "")
		sc.CheckObjectTooltipCleared(step.Name)
	case "check-object-hover-cursor":
		sc.Wait(dt, "")
		sc.CheckObjectHoverCursor(step.Item, step.Mode, step.Name)
	case "audit-npc-clothing":
		sc.Wait(dt, "")
		sc.AuditNPCClothing(step.Name)
	case "check-clothing-death":
		sc.Wait(dt, "")
		sc.CheckClothingDeath(step.Mode == 1, step.Item, step.Name)
	case "minimap":
		sc.Wait(dt, "")
		sc.Key(keybind.KeyTab, step.Name)
	case "check-minimap-clipping":
		sc.Wait(dt, "")
		sc.CheckMinimapClipping(step.Name)
	case "assert-npc-equipment-visible":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertNPCEquipmentVisible(step.Name)
	case "assert-equipment-colors":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckEquipmentColors(step.Mode, step.Name)
	case "arm-player-hud-bars":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmPlayerHUDBars(step.Name)
	case "assert-player-hud-bars":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerHUDBars(step.Name)
	case "check-player-status-animation":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerStatusAnimation(step.Text, step.Name)
	case "check-spike-switch-visual":
		sc.Wait(dt, "")
		sc.CheckSpikeSwitchVisual(step.Name)
	case "check-wall-switch-minimap":
		sc.Wait(dt, "")
		sc.CheckWallSwitchMinimap(step.Mode, step.Name)
	case "assert-player-hud-poisoned":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerHUDPoisoned(step.Name)
	case "assert-player-hud-poison-cleared":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerHUDPoisonCleared(step.Name)
	case "arm-duration-ray-draws":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmDurationRayDraws(step.Name)
	case "assert-duration-ray-draws-and-cleanup":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertDurationRayDrawsAndCleanup(step.Name)
	case "arm-moonglow":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmMoonglow(step.Name)
	case "assert-moonglow-and-cancel":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertMoonglowAndCancel(step.Name)
	case "assert-moonglow-destroyed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertMoonglowDestroyed(step.Name)
	case "arm-color-light":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmColorLight(step.Name)
	case "assert-color-light-rendered-and-cleanup":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertColorLightRenderedAndCleanup(step.Name)
	case "assert-polygons":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPolygons(step.Name)
	case "smoke-blast":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SmokeBlast(step.Name)
	case "damage-poof":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.DamagePoof(step.Name)
	case "mana-bomb-cancel":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ManaBombCancel(step.Name)
	case "turn-undead-fx":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.TurnUndeadFX(step.Name)
	case "projectile-fx":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ProjectileFX(step.Name)
	case "misc-spell-fx":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.MiscSpellFX(step.Name)
	default:
		return false
	}
	return true
}
