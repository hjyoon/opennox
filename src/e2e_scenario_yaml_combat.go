package opennox

import (
	"image"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/opennox/v1/server"
)

func (sc *e2eScenario) scheduleCombatStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "check-warrior-ability":
		sc.Wait(dt, "")
		sc.CheckWarriorAbility(server.Ability(step.Spell), step.Name, step.Text)
	case "check-warrior-charge-collision":
		sc.Wait(dt, "")
		sc.CheckWarriorChargeCollision(step.Text, step.Name)
	case "check-warrior-flagball-charge":
		sc.Wait(dt, "")
		sc.CheckWarriorFlagBallCharge(step.Name)
	case "strike-named-monster":
		sc.Wait(dt, "")
		sc.StrikeNamedMonster(step.Item, image.Pt(step.X, step.Y), step.Name)
	case "strike-nearest-monster":
		sc.Wait(dt, "")
		sc.StrikeNearestMonster(step.Item, image.Pt(step.X, step.Y), step.Name)
	case "cast-at-nearest-monster-input":
		sc.Wait(dt, "")
		sc.CastAtNearestMonsterInput(step.Item, image.Pt(step.X, step.Y), step.Slot, step.Count, step.Name)
	case "melee":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.Melee(step.Ang, step.Name)
	case "assert-wizard1-lightning-kills":
		sc.AssertWizard1LightningKills(step.Name)
	case "wait-wizard1-multiple-lightning-hits":
		sc.WaitWizard1MultipleLightningHits(step.Name)
	case "place-player-on-lava":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.PlacePlayerOnLava(step.Name)
	case "assert-player-lava-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerLavaDamage(step.Name)
	case "arm-player-flame-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmPlayerFlameDamage(step.Name)
	case "assert-player-flame-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerFlameDamage(step.Name)
	case "arm-player-poison":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmPlayerPoison(step.Name)
	case "check-player-status-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerStatusSpell(step.Text, step.Name)
	case "check-mutual-status-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckMutualStatusSpell(step.Text, step.Name)
	case "check-fist-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckFistSpell(step.Count, step.Name)
	case "check-meteor-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckMeteorSpell(step.Count, step.Text, step.Name)
	case "check-restore-spell":
		sc.Wait(dt, "")
		sc.CheckRestoreSpell(step.Count, step.Text, step.Name)
	case "check-toxic-cloud-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckToxicCloudSpell(step.Count, step.Text, step.Name)
	case "check-trigger-glyph-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckTriggerGlyphSpell(step.Count, step.Text, step.Name)
	case "check-telekinesis-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckTelekinesisSpell(step.Count, step.Text, step.Name)
	case "check-lock-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckLockSpell(step.Count, step.Name)
	case "check-mark-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckMarkSpell(step.Count, step.Name)
	case "check-mark-slots-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckMarkSlotsSpell(step.Count, step.Name)
	case "check-earthquake-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckEarthquakeSpell(step.Count, step.Text, step.Name)
	case "check-npc-earthquake-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckNPCEarthquakeSpell(step.Count, step.Name)
	case "check-cleansing-flame-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckCleansingFlameSpell(step.Count, step.Text, step.Name)
	case "check-meteor-player-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckMeteorPlayerDamage(step.Count, step.Text, step.Name)
	case "check-meteor-shower-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckMeteorShowerSpell(step.Count, step.Text, step.Name)
	case "check-fist-unit-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckFistUnitDamage(step.Count, step.Text, step.Name)
	case "check-sentry-globe":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckSentryGlobe(step.Text, step.Name)
	case "check-player-spike-collision":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerSpikeCollision(step.Item, step.Name)
	case "check-player-bow":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerBow(step.Item, step.Name)
	case "check-player-plasma":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerPlasma(step.Name)
	case "check-raw-regeneration-native":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckRawRegenerationNative(step.Name)
	case "check-modifier-native":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckModifierPredicatesNative(step.Text, step.Name)
	case "check-fireball-unit-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckFireballUnitDamage(step.Count, step.Text, step.Name)
	case "check-powder-barrel-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPowderBarrelDamage(step.Item, step.Name)
	case "check-environment-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckEnvironmentDamage(step.Item, step.Name)
	case "check-spell-unit-matrix":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckSpellUnitMatrix(step.Text, step.Name)
	case "check-trap-projectile-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckTrapProjectileDamage(step.Item, step.Name)
	case "check-greatsword-missile-defense":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckGreatSwordMissileDefense(step.Count, step.Text, step.Name)
	case "check-magic-missile-unit-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckMagicMissileUnitDamage(step.Count, step.Text, step.Name)
	case "check-push-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPushSpell(step.Count, step.Text, step.Name)
	case "check-pull-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPullSpell(step.Count, step.Text, step.Name)
	case "check-fumble-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckFumbleSpell(step.Count, step.Text, step.Name)
	case "check-poison-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPoisonSpell(step.Count, step.Text, step.Name)
	case "check-shock-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckShockSpell(step.Count, step.Text, step.Name)
	case "check-shock-retaliation":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckShockRetaliation(step.Text, step.Name)
	case "check-player-thrown-weapon":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerThrownWeapon(step.Item, step.Name)
	case "check-player-hammer":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerHammer(step.Name)
	case "assert-player-poison-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerPoisonDamage(step.Name)
	case "cure-player-poison":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CurePlayerPoison(step.Item, step.Name)
	case "arm-oval-shield":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmOvalShield(step.Name)
	case "assert-oval-shield-update":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertOvalShieldUpdate(step.Name)
	case "assert-shield-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertShieldDamage(step.Name)
	case "arm-channel-life":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmChannelLife(step.Name)
	case "assert-channel-life-update":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertChannelLifeUpdate(step.Name)
	case "arm-firewalk":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmFirewalk(step.Name)
	case "assert-firewalk-update":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertFirewalkUpdate(step.Name)
	case "arm-greater-heal":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmGreaterHeal(step.Name)
	case "assert-greater-heal-update":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertGreaterHealUpdate(step.Name)
	case "arm-force-of-nature":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmForceOfNature(step.Name)
	case "assert-force-of-nature-charge-removed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertForceOfNatureChargeRemoved(step.Name)
	case "assert-force-of-nature-launched":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertForceOfNatureLaunched(step.Name)
	case "assert-force-of-nature-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertForceOfNatureCompleted(step.Name)
	case "arm-death-ball-fragment":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmDeathBallFragment(step.Name)
	case "assert-death-ball-fragment-lifetime-boundary":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertDeathBallFragmentLifetimeBoundary(step.Name)
	case "assert-death-ball-fragment-expired":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertDeathBallFragmentExpired(step.Name)
	case "arm-mana-bomb":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmManaBomb(step.Name)
	case "assert-mana-bomb-update-and-cancel":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertManaBombUpdateAndCancel(step.Name)
	case "assert-mana-bomb-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertManaBombCompleted(step.Name)
	case "arm-chain-lightning":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmChainLightning(step.Name)
	case "assert-chain-lightning-update-and-cancel":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertChainLightningUpdateAndCancel(step.Name)
	case "assert-chain-lightning-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertChainLightningCompleted(step.Name)
	case "arm-energy-bolt":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmEnergyBolt(step.Name)
	case "assert-energy-bolt-update-and-cancel":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertEnergyBoltUpdateAndCancel(step.Name)
	case "assert-energy-bolt-stem":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertEnergyBoltStem(step.Name)
	case "assert-energy-bolt-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertEnergyBoltCompleted(step.Name)
	case "arm-drain-mana":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmDrainMana(step.Name)
	case "assert-drain-mana-update-and-cancel":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertDrainManaUpdateAndCancel(step.Name)
	case "assert-drain-mana-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertDrainManaCompleted(step.Name)
	case "arm-turn-undead":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmTurnUndead(step.Name)
	case "assert-turn-undead-active-and-cancel":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertTurnUndeadActiveAndCancel(step.Name)
	case "assert-turn-undead-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertTurnUndeadCompleted(step.Name)
	case "arm-blink":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmBlink(step.Name)
	case "assert-blink-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertBlinkCompleted(step.Name)
	case "arm-swap":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmSwap(step.Name)
	case "assert-swap-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertSwapCompleted(step.Name)
	case "arm-teleport-to-target":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmTeleportToTarget(step.Name)
	case "assert-teleport-to-target-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertTeleportToTargetCompleted(step.Name)
	case "arm-teleport-pop":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmTeleportPop(step.Name)
	case "assert-teleport-pop-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertTeleportPopCompleted(step.Name)
	case "arm-teleport-to-mark":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmTeleportToMark(step.Name)
	case "assert-teleport-to-mark-completed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertTeleportToMarkCompleted(step.Name)
	case "place-ground-item-on-lava":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.PlaceGroundItemOnLava(step.Name)
	case "assert-ground-item-lava-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertGroundItemLavaDamage(step.Name)
	case "object-death-spawns":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ObjectDeathSpawns(step.Name)
	case "spawn-monster":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SpawnMonster(step.Item, image.Pt(step.X, step.Y), step.Name)
	case "select-placed-monster":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SelectPlacedMonster(step.Item, image.Pt(step.X, step.Y), step.Name)
	case "assert-monster-encounter":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertMonsterEncounter(step.Name)
	case "prepare-urchin-ranged-attack":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.PrepareUrchinRangedAttack(step.Name)
	case "wait-urchin-projectile-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitUrchinProjectileDamage(step.Name)
	case "prepare-urchin-pixie-swarm":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.PrepareUrchinPixieSwarm(step.Name)
	case "wait-urchin-pixie-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitUrchinPixieDamage(step.Name)
	case "prepare-urchin-magic-missile":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.PrepareUrchinMagicMissile(step.Name)
	case "wait-urchin-magic-missile-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitUrchinMagicMissileDamage(step.Name)
	case "assert-monster-shield-wear":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertMonsterShieldWear(step.Name)
	case "wait-monster-dead":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitMonsterDead(step.Name)
	case "kill-zombie-for-raise":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.KillZombieForRaise(step.Name)
	case "arm-zombie-raise":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmZombieRaise(step.Name)
	case "wait-zombie-raised":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitZombieRaised(step.Name)
	case "wait-player-dead":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitPlayerDead(step.Name)
	case "assert-monster-world-damage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertMonsterWorldDamage(step.Name)
	case "check-player-regeneration":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerRegeneration(step.Name)
	case "cast":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		switch step.Slot {
		default:
			fallthrough
		case 1:
			sc.Key(keybind.KeyA, step.Name)
		case 2:
			sc.Key(keybind.KeyS, step.Name)
		case 3:
			sc.Key(keybind.KeyD, step.Name)
		case 4:
			sc.Key(keybind.KeyF, step.Name)
		case 5:
			sc.Key(keybind.KeyG, step.Name)
		}
	default:
		return false
	}
	return true
}
