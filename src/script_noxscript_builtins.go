package opennox

import (
	"fmt"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// GAME.EXE 00542904 through 0054292C recognize the builtins whose last operand is a function index.
func hasTrailingBuiltinCallbackOperand_542904(builtin asm.Builtin) bool {
	switch builtin {
	case asm.BuiltinSecondTimer, asm.BuiltinFrameTimer, asm.BuiltinSecondTimerWithArg,
		asm.BuiltinFrameTimerWithArg, asm.BuiltinSetCallback, asm.BuiltinSetDialog:
		return true
	default:
		return false
	}
}

// GAME.EXE 0054297F selects SetDialog for relocation of its opening callback as well.
func hasDialogStartCallbackOperand_54297F(builtin asm.Builtin) bool {
	return builtin == asm.BuiltinSetDialog
}

func (s *noxScript) callBuiltinNative(builtinIndex asm.Builtin) error {
	var status int
	if builtinIndex >= 0 && int(builtinIndex) < len(noxScriptBuiltins) && noxScriptBuiltins[builtinIndex] != nil {
		status = noxScriptBuiltins[builtinIndex](s)
	} else {
		var ok bool
		status, ok = noxscript.CallBuiltin(s, builtinIndex)
		if !ok {
			status, ok = s.PanicScriptCall(builtinIndex)
		}
		if !ok {
			status, ok = legacy.CallScriptBuiltin(builtinIndex)
		}
		if !ok {
			return fmt.Errorf("noxscript: invalid builtin index: %d (%x)", builtinIndex, builtinIndex)
		}
	}
	switch status {
	case 0:
		return nil
	case 1:
		return server.ErrStopClassicScript
	default:
		return fmt.Errorf("noxscript: builtin %v failed", builtinIndex)
	}
}

// The classic bytecode VM can override generic NoxScript calls with the
// original operand stack and return-word behavior.
var noxScriptBuiltins = [asm.BuiltinGetScore + 1]noxscript.Builtin{
	asm.BuiltinWallGroupOpen:        openScriptWallGroup_512010,
	asm.BuiltinWallGroupClose:       closeScriptWallGroup_512100,
	asm.BuiltinWallGroupToggle:      toggleScriptWallGroup_512260,
	asm.BuiltinWallGroupBreak:       breakScriptWallGroup_5122F0,
	asm.BuiltinSecondTimer:          nsSecondTimer_512320,
	asm.BuiltinFrameTimer:           nsFrameTimer_512350,
	asm.BuiltinMove:                 moveScriptObjectToWaypoint_512370,
	asm.BuiltinGroupMove:            moveScriptGroupToWaypoint_512500,
	asm.BuiltinGroupLookAtDirection: lookScriptGroupInDirection_512610,
	asm.BuiltinObjectGroupOn:        enableScriptObjectGroup_512690,
	asm.BuiltinObjectGroupOff:       disableScriptObjectGroup_512750,
	asm.BuiltinObjectGroupToggle:    toggleScriptObjectGroup_512810,
	asm.BuiltinGroupDelete:          deleteScriptObjectGroup_5128D0,
	asm.BuiltinGroupWander:          wanderScriptObjectGroup_512990,
	asm.BuiltinAudioEvent:           emitScriptWaypointSound_512AC0,
	asm.BuiltinPrint:                printScriptLine_512B10,
	asm.BuiltinPrintToAll:           broadcastScriptLine_512B60,
	asm.BuiltinChat:                 chatScriptObject_512B90,
	asm.BuiltinUnlockDoor:           unlockScriptDoor_512C20,
	asm.BuiltinLockDoor:             lockScriptDoor_512C60,
	asm.BuiltinIsLocked:             isScriptDoorLocked_512D20,
	asm.BuiltinRandomFloat:          randomScriptFloat_512D70,
	asm.BuiltinRandom:               randomScriptInt_512DB0,
	asm.BuiltinSecondTimerWithArg:   nsSecondTimerWithArg_512DE0,
	asm.BuiltinFrameTimerWithArg:    nsFrameTimerWithArg_512E10,
	asm.BuiltinCreateObject:         createScriptObjectAtWaypoint_512F10,
	asm.BuiltinDamage:               nsDamage_512F80,
	asm.BuiltinGroupDamage:          nsGroupDamage_513010,
	asm.BuiltinCreateMover:          createScriptObjectMover_513070,
	asm.BuiltinGroupCreateMover:     createScriptGroupMovers_513160,
	asm.BuiltinAwardSpell:           awardScriptSpell_5131C0,
	asm.BuiltinGroupAwardSpell:      awardScriptGroupSpell_513230,
	asm.BuiltinEnchant:              enchantScriptObject_5132E0,
	asm.BuiltinGroupEnchant:         enchantScriptGroup_5133B0,
	asm.BuiltinGetHost:              readScriptHostHandle_513460,
	asm.BuiltinGetDirection:         readScriptObjectDirection_513670,
	asm.BuiltinLookWithAngle:        setScriptObjectAngle_513780,
	asm.BuiltinPushObjectTo:         addScriptObjectForce_5137D0,
	asm.BuiltinPushObject:           pushScriptObjectAwayFromPoint_513820,
	asm.BuiltinGetLastItem:          readScriptInventoryHead_5138B0,
	asm.BuiltinGetPreviousItem:      readScriptNextInventoryItem_5138E0,
	asm.BuiltinHasItem:              scriptInventoryContainsItem_513910,
	asm.BuiltinGetHolder:            readScriptItemHolder_513960,
	asm.BuiltinPickup:               pickUpScriptInventoryItem_5139A0,
	asm.BuiltinDrop:                 dropScriptInventoryItem_513C10,
	asm.BuiltinHasEnchant:           hasScriptObjectEnchant_513C70,
	asm.BuiltinEnchantOff:           clearScriptObjectEnchant_513D00,
	asm.BuiltinRestoreHealth:        restoreScriptObjectHealth_513DF0,
	asm.BuiltinDistance:             distanceBetweenScriptPoints_513E20,
	asm.BuiltinIsVisibleTo:          isScriptObjectVisible_513E80,
	asm.BuiltinGetCharacterData:     readScriptCharacterData_513FA0,
	asm.BuiltinLookAtObject:         turnScriptObjectTowardTarget_514050,
	asm.BuiltinWalk:                 walkScriptObjectToPosition_5140B0,
	asm.BuiltinGroupWalk:            walkScriptGroupToPosition_514170,
	asm.BuiltinCancelTimer:          nsCancelTimer_5141F0,
	asm.BuiltinEffect:               emitScriptEffect_514210,
	asm.BuiltinSetOwner:             setScriptObjectOwner_514490,
	asm.BuiltinGroupSetOwner:        setScriptObjectGroupOwner_5144C0,
	asm.BuiltinSetOwners:            setScriptObjectOwners_514510,
	asm.BuiltinGroupSetOwners:       setScriptObjectGroupOwners_514570,
	asm.BuiltinIsOwnedBy:            isScriptObjectOwnedBy_5145F0,
	asm.BuiltinGroupIsOwnedBy:       isScriptObjectGroupOwnedBy_514630,
	asm.BuiltinIsOwnedByAny:         isScriptObjectOwnedByAny_5146B0,
	asm.BuiltinGroupIsOwnedByAny:    isScriptObjectGroupOwnedByAny_514730,
	asm.BuiltinClearOwner:           clearScriptObjectOwner_5147E0,
	asm.BuiltinChatTimerSeconds:     chatScriptObjectSeconds_514A80,
	asm.BuiltinChatTimer:            chatScriptObjectFrames_514B10,
	asm.BuiltinDestroyChat:          clearScriptObjectChat_514BB0,
	asm.BuiltinDestroyEveryChat:     clearAllScriptObjectChats_514BD0,
	asm.BuiltinIsTrigger:            isScriptObjectTrigger_514CB0,
	asm.BuiltinIsCaller:             isScriptObjectCaller_514CF0,
	asm.BuiltinGetTrigger:           readScriptTriggerHandle_514D30,
	asm.BuiltinGetCaller:            readScriptCallerHandle_514D60,
	asm.BuiltinSetDialog:            configureScriptObjectDialog_514D90,
	asm.BuiltinTellStory:            tellScriptStory_514E90,
	asm.BuiltinStartDialog:          startScriptObjectDialog_514ED0,

	asm.BuiltinCastSpellObjectObject:     castScriptSpellObjectToObject_514F10,
	asm.BuiltinCastSpellObjectLocation:   castScriptSpellObjectToLocation_514FC0,
	asm.BuiltinCastSpellLocationObject:   castScriptSpellLocationToObject_515060,
	asm.BuiltinCastSpellLocationLocation: castScriptSpellLocationToLocation_515130,
	asm.BuiltinWideScreen:                setClassicCinemaMode_515240,

	asm.BuiltinGetElevatorStatus: readScriptElevatorState_5154A0,
	asm.BuiltinJournalEntry:      addScriptJournalEntry_5154E0,
	asm.BuiltinJournalDelete:     deleteScriptJournalEntry_515550,
	asm.BuiltinJournalEdit:       editScriptJournalEntry_5155A0,

	asm.BuiltinCreatureGuard:        guardScriptObject_515600,
	asm.BuiltinCreatureGroupGuard:   guardScriptObjectGroup_515700,
	asm.BuiltinCreatureGroupHunt:    huntScriptObjectGroup_5157D0,
	asm.BuiltinCreatureGroupIdle:    idleScriptObjectGroup_515850,
	asm.BuiltinCreatureFollow:       followScriptObject_515880,
	asm.BuiltinCreatureGroupFollow:  followScriptObjectGroup_515910,
	asm.BuiltinAggressionLevel:      setScriptObjectAggression_515950,
	asm.BuiltinGroupAggressionLevel: setScriptObjectGroupAggression_5159B0,
	asm.BuiltinHitLocation:          scriptMeleeAttackAtPosition_5159E0,
	asm.BuiltinGroupHitLocation:     scriptGroupMeleeAttackAtPosition_515AE0,
	asm.BuiltinHitFarLocation:       scriptMissileAttackAtPosition_515B30,
	asm.BuiltinGroupHitFarLocation:  scriptGroupMissileAttackAtPosition_515BF0,
	asm.BuiltinSetRoamFlag:          nsSetRoamFlag515C40,
	asm.BuiltinGroupSetRoamFlag:     nsGroupSetRoamFlag515CB0,
	asm.BuiltinAttack:               attackScriptObject_515CF0,
	asm.BuiltinGroupAttack:          attackScriptObjectGroup_515DB0,
	asm.BuiltinRetreatLevel:         setScriptObjectRetreatLevel_515DF0,
	asm.BuiltinGroupRetreatLevel:    setScriptObjectGroupRetreatLevel_515E50,
	asm.BuiltinResumeLevel:          setScriptObjectResumeLevel_515E80,
	asm.BuiltinGroupResumeLevel:     setScriptObjectGroupResumeLevel_515EE0,
	asm.BuiltinRunAway:              fleeScriptObjectFromTarget_515F10,
	asm.BuiltinGroupRunAway:         fleeScriptObjectGroupFromTarget_516000,
	asm.BuiltinPauseObject:          pauseScriptObject_516060,
	asm.BuiltinGroupPauseObject:     pauseScriptObjectGroup_5160F0,
	asm.BuiltinGetGold:              readScriptObjectGold_516120,
	asm.BuiltinChangeGold:           changeScriptObjectGold_516160,
	asm.BuiltinIsAttackedBy:         isScriptObjectHostileTo_5161C0,
	asm.BuiltinHasClass:             hasScriptObjectClass_516210,
	asm.BuiltinHasSubclass:          hasScriptObjectSubclass_5162D0,
	asm.BuiltinStartupScreen:        startClassicChapterScreen_516600,
	asm.BuiltinDeathScreen:          startClassicDeathScreen_516680,
	asm.BuiltinMakeFriendly:         makeScriptObjectFriendly_516720,
	asm.BuiltinMakeEnemy:            makeScriptObjectEnemy_516760,
	asm.BuiltinBecomePet:            becomeScriptPet_5167D0,
	asm.BuiltinBecomeEnemy:          releaseScriptPet_516810,
	asm.BuiltinUnknownb8:            readScriptMigrateSubclassFlag_516790,
	asm.BuiltinUnknownb9:            readScriptMonitorSubclassFlag_516850,
	asm.BuiltinSetHalberd:           replaceScriptHostHalberd_516890,
	asm.BuiltinSetCallback:          setScriptMonsterCallback_516970,
	asm.BuiltinDeleteObjectTimer:    scheduleScriptObjectDecay_516A50,
	asm.BuiltinTrapSpells:           setScriptBomberSpells_516B40,
	asm.BuiltinClearMessages:        clearScriptPlayerMessages_516BC0,
	asm.BuiltinSetShopkeeperText:    setScriptShopkeeperText_516BE0,
	asm.BuiltinIsSummoned:           isScriptObjectSummoned_516C30,
	asm.BuiltinZombieStayDown:       keepScriptMonsterDown_516C70,
	asm.BuiltinZombieGroupStayDown:  keepScriptMonsterGroupDown_516CB0,
	asm.BuiltinRaiseZombie:          raiseScriptZombie_516CE0,
	asm.BuiltinRaiseZombieGroup:     raiseScriptZombieGroup_516D40,
	asm.BuiltinIsGameBall:           isScriptGameBall_516D70,
	asm.BuiltinIsCrown:              isScriptCrown_516DC0,
	asm.BuiltinEndGame:              endClassicCampaign_516E10,
	asm.BuiltinChangeScore:          changeScriptPlayerScore_516E30,
	asm.BuiltinGetScore:             readScriptPlayerScore_516EA0,
}

// builtinOffsetTableScanWord_508C92 returns the original ECX word for
// builtins outside the map offset table. Unqualified calls enter with zero
// at 00508C16. Qualified calls enter with the end of the five-entry table
// at 005C3408. GAME.EXE PE32 file offset 0x108C92.
func (s *noxScript) builtinOffsetTableScanWord_508C92() uint32 {
	const classicBuiltinMapOffsetTableEnd_5C3408 = 0x005C3408
	if s.NameSuff() != "" {
		return classicBuiltinMapOffsetTableEnd_5C3408
	}
	return 0
}

// GAME.EXE PE32 file offset 0x112320. The seconds word is multiplied by
// the tick rate at 0085B3FC with a 32-bit result.
func nsSecondTimer_512320(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	delaySeconds := int(s.PopI32())
	delayFrames := int(s.s.SecToFrames(delaySeconds))
	s.PushU32(s.s.NewTimer(delayFrames, callback, 0))
	return 0
}

// GAME.EXE PE32 file offset 0x112350.
func nsFrameTimer_512350(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	delayFrames := int(s.PopI32())
	s.PushU32(s.s.NewTimer(delayFrames, callback, 0))
	return 0
}

// GAME.EXE PE32 file offset 0x112DE0.
func nsSecondTimerWithArg_512DE0(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	argument := s.PopU32()
	delaySeconds := int(s.PopI32())
	delayFrames := int(s.s.SecToFrames(delaySeconds))
	s.PushU32(s.s.NewTimer(delayFrames, callback, argument))
	return 0
}

// GAME.EXE PE32 file offset 0x112E10.
func nsFrameTimerWithArg_512E10(vm noxscript.VM) int {
	s := vm.(*noxScript)
	callback := int(s.PopI32())
	argument := s.PopU32()
	delayFrames := int(s.PopI32())
	s.PushU32(s.s.NewTimer(delayFrames, callback, argument))
	return 0
}

// GAME.EXE PE32 file offset 0x1141F0.
func nsCancelTimer_5141F0(vm noxscript.VM) int {
	s := vm.(*noxScript)
	timerID := s.PopU32()
	s.PushBool(s.s.Activators.Cancel(timerID))
	return 0
}
