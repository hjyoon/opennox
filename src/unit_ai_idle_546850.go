package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type AIActionIdle struct{}

func (AIActionIdle) Type() ai.ActionType { return ai.ACTION_IDLE }

// Start stores the entry frame as GAME.EXE 00546820.
func (AIActionIdle) Start(unit *server.Object) {
	frame := unit.Server().Frame()
	unit.UpdateDataMonster().AIStackHead().Args[0] = uintptr(frame)
}

func (AIActionIdle) End(_ *server.Object)    {}
func (AIActionIdle) Cancel(_ *server.Object) {}

// Update processes an idle unit as GAME.EXE 00546850.
func (AIActionIdle) Update(unit *server.Object) {
	s := asObjectS(unit).getServer()
	frame := s.Frame()
	update := unit.UpdateDataMonster()
	// 00546873 sign-extends the map's delay before the DWORD comparison.
	elapsed := frame - update.AIStackHead().ArgU32(0)
	if int32(elapsed) == int32(int16(update.IdleCallbackDelayFrames)) {
		s.noxScript.ScriptCallback(&update.ScriptLookingForEnemy, nil, unit, server.NoxEventMonsterIdle)
	}
	if unit.Flags().Has(object.FlagEnabled) {
		if unit.HasModerateAggression_5343C0() || unit.Nox_xxx_monsterCanAttackAtWill_534390() {
			if update.CurrentEnemy != nil {
				if fight := unit.MonsterPushAction(ai.ACTION_FIGHT); fight != nil {
					// 005468D4 reloads the enemy after adding the action.
					fight.SetArgs(update.CurrentEnemy.WorldPosition, s.Frame())
				}
				return
			}
			if legacy.MonsterInvestigateSound_5466F0(unit) != 0 {
				return
			}
		}
		if !unit.HasLowAggression_534440() && unit.ReactToRecentDamage_545E60() != 0 {
			return
		}
	}
	if !s.IsMimic(unit) {
		if unit.MonsterLookAtDamager() {
			return
		}
		if s.Frame()-update.ActionResetFrame > s.TickRate()/2 {
			current, previous := unit.WorldPosition, unit.PreviousPosition
			// 0054695F and 0054696C face the old position for an ordered difference.
			if current.X < previous.X || current.X > previous.X || current.Y < previous.Y || current.Y > previous.Y {
				if face := unit.MonsterPushAction(ai.ACTION_FACE_LOCATION); face != nil {
					face.SetArgs(unit.PreviousPosition)
				}
				return
			}
		}
	}
	if !unit.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
		legacy.Nox_xxx_mobHealSomeone_5411A0(unit)
	}
}
