package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

// PlayerState is the action byte at PE32 PlayerUpdateData +0x58.
// GAME.EXE 004F8487 dispatches actions and 004FA2CA selects their animations.
type PlayerState byte

const (
	PlayerStateWalk                 = PlayerState(0)  // GAME.EXE 004F8BC6 applies movement and 004FA2E9 selects WALK.
	PlayerStateAttack               = PlayerState(1)  // GAME.EXE 004F8807 calls the weapon attack update.
	PlayerStateCastSpell            = PlayerState(2)  // GAME.EXE 004FE550 starts book casting and 004F92E4 advances CAST_SPELL.
	PlayerStateDying                = PlayerState(3)  // GAME.EXE 0054D527 enters the DIE animation before the corpse state.
	PlayerStateDead                 = PlayerState(4)  // GAME.EXE 004F8FC1 enters the corpse state, dispatched at 004F904E.
	PlayerStateRun                  = PlayerState(5)  // GAME.EXE 004FA394 selects RUN for the movement update at 004F8BC6.
	PlayerStateChannelSpell         = PlayerState(10) // GAME.EXE 0052EB83 and 0052F1BF hold the CAST_SPELL starting pose.
	PlayerStateJump                 = PlayerState(12) // GAME.EXE 004F923E advances the JUMP animation.
	PlayerStateIdle                 = PlayerState(13) // GAME.EXE 004F848E updates the idle stance and checks whether to raise a shield.
	PlayerStateBowRecovery          = PlayerState(14) // GAME.EXE 004F8827 enters the held bow pose after firing.
	PlayerStateRaiseShield          = PlayerState(15) // GAME.EXE 004F8723 advances the RAISE_SHIELD animation.
	PlayerStateShieldRaised         = PlayerState(16) // GAME.EXE 004F8780 holds the final shield frame.
	PlayerStateLowerShield          = PlayerState(17) // GAME.EXE 004F87A5 plays the shield frames backward.
	PlayerStateGreatSwordBlockLeft  = PlayerState(18) // GAME.EXE 004F8669 advances GREAT_SWORD_BLOCK_LEFT.
	PlayerStateGreatSwordBlockRight = PlayerState(19) // GAME.EXE 004F86A7 advances GREAT_SWORD_BLOCK_RIGHT.
	PlayerStateGreatSwordParry      = PlayerState(20) // GAME.EXE 004F86E5 advances GREAT_SWORD_PARRY.
	PlayerStateStaffBlock           = PlayerState(21) // GAME.EXE 004F8629 advances STAFF_BLOCK.
	PlayerStateChannelWeaponSpell   = PlayerState(22) // GAME.EXE 0052FDF4 and 0053180C hold the weapon casting pose.
	PlayerStateElectricZap          = PlayerState(23) // GAME.EXE 004F8859 advances ELECTRIC_ZAP.
	PlayerStateTalk                 = PlayerState(24) // GAME.EXE 004F8B05 advances TALK.
	PlayerStateShakeFist            = PlayerState(25) // GAME.EXE 004F8930 advances TAUNT.
	PlayerStateLaugh                = PlayerState(26) // GAME.EXE 004F88F2 advances LAUGH.
	PlayerStatePointStart           = PlayerState(27) // GAME.EXE 0051C8AF begins the POINT animation from the social packet.
	PlayerStatePoint                = PlayerState(28) // GAME.EXE 004F89D6 holds the midpoint of POINT.
	PlayerStatePointEnd             = PlayerState(29) // GAME.EXE 004F8A2D advances the latter half of POINT.
	PlayerStateRecoil               = PlayerState(30) // GAME.EXE 004F8897 advances RECOIL.
	PlayerStateHarpoonThrow         = PlayerState(32) // GAME.EXE 00540079 starts the throw and 004F8A79 holds HARPOONTHROW.
	PlayerStateHarpoonRecovery      = PlayerState(33) // GAME.EXE 004F8AD0 times recovery after the held throw.
)

// These slots select the default update at 004F850B and idle animation at
// 004FA404 in GAME.EXE. Keep their published values for Go callers.
const (
	PlayerState6  = PlayerState(6)
	PlayerState7  = PlayerState(7)
	PlayerState8  = PlayerState(8)
	PlayerState9  = PlayerState(9)
	PlayerState11 = PlayerState(11)
	PlayerState31 = PlayerState(31)
)

const (
	// Deprecated: Use PlayerStateWalk.
	PlayerState0 = PlayerStateWalk
	// Deprecated: Use PlayerStateAttack.
	PlayerState1 = PlayerStateAttack
	// Deprecated: Use PlayerStateCastSpell.
	PlayerState2 = PlayerStateCastSpell
	// Deprecated: Use PlayerStateDying.
	PlayerState3 = PlayerStateDying
	// Deprecated: Use PlayerStateDead.
	PlayerState4 = PlayerStateDead
	// Deprecated: Use PlayerStateRun.
	PlayerState5 = PlayerStateRun
	// Deprecated: Use PlayerStateChannelSpell.
	PlayerState10 = PlayerStateChannelSpell
	// Deprecated: Use PlayerStateJump.
	PlayerState12 = PlayerStateJump
	// Deprecated: Use PlayerStateIdle.
	PlayerState13 = PlayerStateIdle
	// Deprecated: Use PlayerStateBowRecovery.
	PlayerState14 = PlayerStateBowRecovery
	// Deprecated: Use PlayerStateRaiseShield.
	PlayerState15 = PlayerStateRaiseShield
	// Deprecated: Use PlayerStateShieldRaised.
	PlayerState16 = PlayerStateShieldRaised
	// Deprecated: Use PlayerStateLowerShield.
	PlayerState17 = PlayerStateLowerShield
	// Deprecated: Use PlayerStateGreatSwordBlockLeft.
	PlayerState18 = PlayerStateGreatSwordBlockLeft
	// Deprecated: Use PlayerStateGreatSwordBlockRight.
	PlayerState19 = PlayerStateGreatSwordBlockRight
	// Deprecated: Use PlayerStateGreatSwordParry.
	PlayerState20 = PlayerStateGreatSwordParry
	// Deprecated: Use PlayerStateStaffBlock.
	PlayerState21 = PlayerStateStaffBlock
	// Deprecated: Use PlayerStateChannelWeaponSpell.
	PlayerState22 = PlayerStateChannelWeaponSpell
	// Deprecated: Use PlayerStateElectricZap.
	PlayerState23 = PlayerStateElectricZap
	// Deprecated: Use PlayerStateTalk.
	PlayerState24 = PlayerStateTalk
	// Deprecated: Use PlayerStatePointStart.
	PlayerState27 = PlayerStatePointStart
	// Deprecated: Use PlayerStatePointEnd.
	PlayerState29 = PlayerStatePointEnd
	// Deprecated: Use PlayerStateHarpoonThrow.
	PlayerState32 = PlayerStateHarpoonThrow
	// Deprecated: Use PlayerStateHarpoonRecovery.
	PlayerState33 = PlayerStateHarpoonRecovery
)

// QuestSoulGate keeps the domain meaning of PlayerUpdateData.SoulGate while
// retaining Object's native pointer representation.
type QuestSoulGate = Object

type PlayerUpdateData struct {
	NextAttackFrame             uint32       // PE32 offset 0x00. Earliest frame another attack can start, checked at 004FA0F2.
	ManaCur                     uint16       // 1, 4
	ManaPrev                    uint16       // 1, 6
	ManaMax                     uint16       // 2, 8
	ReportedHealth              uint16       // PE32 +0x0A. Last health value reported to the client, cached at 004D9BE8 and 005280D7.
	HealthSamples               [32]uint16   // PE32 +0x0C. Per-recipient health samples initialized by 004EE730 and updated at 00518CAA.
	HealthSampleCur             uint16       // 19, 76; separately reloaded trailing sample
	HealthSampleCooldown        uint16       // PE32 offset 78. Set to seven after a positive damage sample at 004F8200.
	InsufficientManaCost        uint16       // PE32 offset 0x50. Type 1 spell cost stored on insufficient mana at 004FD005.
	InsufficientManaFrames      uint16       // PE32 offset 0x52. Initialized from the tick rate at 004FD014 and decremented at 004F827D.
	DamageCarryBits             uint32       // PE32 offset 0x54. Binary32 fractional damage carried across hits at 004E2113 and 004E2157.
	State                       PlayerState  // PE32 +0x58. The current action written at 004FA215.
	PreviousState               PlayerState  // PE32 offset 0x59. Saved during a state change at 004FA212.
	StatePaddingBeforeStamina   uint8        // PE32 +0x5A. Between PreviousState, stored at 004FA212, and Stamina.
	Stamina                     uint8        // 22, 91; current player stamina
	ReservedBeforeWeaponWord1   uint32       // PE32 +0x5C. Start of reserved_to_equipped_weapon in nox_player_update_data_t.
	ReservedBeforeWeaponWord2   uint32       // PE32 +0x60.
	ReservedBeforeWeaponWord3   uint32       // PE32 +0x64. Last word before EquippedWeapon.
	EquippedWeapon              *Object      // 26, 104; current player weapon
	SecondaryWeaponPE32         uint32       // PE32 +0x6C. Secondary weapon pointer word stored at 0053ABEE.
	SecondaryWeaponReservedWord uint32       // PE32 +0x70. Between the 0053ABEE secondary weapon store and the marker array read at 0052CB13.
	TeleportMarkers             [4]*Object   // PE32 offset 116. Four marker objects populated by 0052CA80.
	HarpoonTarget               *Object      // PE32 +0x84. The tethered target stored by 004EB742.
	HarpoonBolt                 *Object      // PE32 +0x88. The fired bolt stored by 00538938.
	HarpoonFirstReportFrame     uint32       // PE32 +0x8C. 0054F707 records the first rope report. 0054F570 checks the lifetime from it.
	HarpoonSampledTargetX       float32      // PE32 +0x90. 0054F5FC stores the target X for the next motion check.
	HarpoonSampledTargetY       float32      // PE32 +0x94. 0054F605 stores the target Y for the next motion check.
	HarpoonLastMotionCheckFrame uint32       // PE32 +0x98. Initialized at 004EB760 and renewed at 0054F5B5.
	TeleportMarkerCharges       uint32       // PE32 offset 156. One byte per marker, set at 0052CB83.
	ElectricZapFrames           uint16       // PE32 offset 0xA0. Set by electric damage at 004E0E6D and decremented at 004F8263.
	ElectricZapPadding          uint16       // PE32 +0xA2. Alignment before RecoilStartFrame.
	RecoilStartFrame            uint32       // PE32 offset 0xA4. Set on entry to recoil at 004FA235 and read by MSG_PLAYER_OBJ at 00518DE1.
	CustomWaypoints             [3]*Object   // 42..44, 168; PlayerWaypoint objects
	CustomWaypointWrite         uint8        // 45, 180
	CustomWaypointRead          uint8        // 45, 181
	CustomWaypointPadding       uint16       // PE32 +0xB6. Alignment before SpellPhonemeLeaf.
	SpellPhonemeLeaf            *PhonemeLeaf // 46, 184
	BookCastInProgress          uint8        // PE32 +0xBC. Book casting flag set at 004FE55B.
	BookCastPaddingByte         uint8        // PE32 +0xBD. First byte of the alignment gap before PreparedSpellIDs.
	BookCastPaddingWord         uint16       // PE32 +0xBE. Last two bytes of the alignment gap before PreparedSpellIDs.
	PreparedSpellIDs            [5]uint32    // PE32 +0xC0. Five spell IDs read by 004FB0E0, 004FB1D0 and 005381B2.
	PreparedSpellCount          uint32       // PE32 +0xD4. The original prepared-spell count uses the low byte.
	SpellCastStartFrame         uint32       // PE32 +0xD8. Cast start frame stored at 004FE562.
	SpellTargetX                int          // PE32 offset 220.
	SpellTargetY                int          // PE32 offset 224.
	ArmorAbsorptionBits         uint32       // PE32 offset 0xE4. Binary32 damage absorption from equipped armor, read at 004E185F.
	ReportedArmorAbsorptionBits uint32       // PE32 offset 0xE8. Binary32 armor value last reported by 004D9900.
	AnimationFrame              uint8        // PE32 offset 236.
	AnimationPaddingByte        uint8        // PE32 +0xED. First byte of the alignment gap before MovementFlags.
	AnimationPaddingWord        uint16       // PE32 +0xEE. Last two bytes of the alignment gap before MovementFlags.
	MovementFlags               uint32       // 60, 240; movement modifier and direction bits
	ActiveGlyphCount            uint32       // PE32 +0xF4. 00538239 increments the placed-glyph count. 004E6A78 clears its low byte.
	CampPreviousXBits           uint32       // PE32 offset 0xF8. Binary32 X coordinate sampled at 004D7D5F.
	CampPreviousYBits           uint32       // PE32 offset 0xFC. Binary32 Y coordinate sampled at 004D7D68.
	CampStationaryFrame         uint32       // PE32 offset 0x100. Frame of the latest position sample inside the camping radius, stored at 004D7D56.
	IsCamping                   uint32       // 65, 260
	CrownPickupFrame            uint32       // PE32 offset 0x108. Crown pickup at 004F344C starts the scoring interval read at 004ED64F.

	LastTrackedObjectRefreshFrame uint32 // PE32 offset 0x10C. Set after an offscreen tracked object update at 0051980A.
	DrawableResetFrame            uint32 // PE32 offset 0x110. Set at 004E7107 before MSG_FORGET_DRAWABLES.

	Player                  *Player            // PE32 +0x114. 004DDEA4 reloads the player after leaving observer mode.
	TradeSession            *TradeSession      // PE32 +0x118. Read at 004D1394 and 004D22D8 for map cleanup. 004D22ED clears it during map handoff.
	DialogWith              *Object            // 71, 284
	CursorTarget            *Object            // PE32 offset 288. Target read by 004F9DC0.
	BotMonsterUpdate        *MonsterUpdateData // PE32 offset 292. Monster update data allocated at 004FA700.
	CollisionWall           *Wall              // PE32 +0x128. Last wall recorded by movement collision, cleared at 004D1389.
	LastHitCode             uint32             // PE32 offset 0x12C. Thing type index at 004E1AAC or damage type at 004E1E49.
	LastHitKind             uint32             // PE32 offset 0x130. 0 is clear, 1 selects a thing type, and 2 selects a damage type. Read at 0054D40A.
	SoulGate                *QuestSoulGate     // 77, 308
	QuestExit               *Object            // 78, 312; Quest exit currently occupied by the player
	QuestWarpGate           *Object            // 79, 316; Quest warp gate currently occupied by the player
	ExtraLives              uint32             // 80, 320; tradable Ankhs currently held
	QuestPeerResetWords     [32]uint32         // PE32 +0x144. 004D7A16 and 004DE97C zero the departing recipient's word.
	ReportedQuestExtraLives [32]byte           // PE32 +0x1C4. 004D9A17 reads the last reported count. 004F7F74 invalidates it after respawn.
	ReportedQuestSilverKey  [32]byte           // PE32 +0x1E4. 004D9AB5 saves the reported SilverKey presence for a recipient.
	ReportedQuestGoldKey    [32]byte           // PE32 +0x204. 004D9B37 saves the reported GoldKey presence for a recipient.
	QuestEliminationFrame   uint32             // PE32 offset 548. Elimination frame set at 0054D6D0 and read by 004F7EF0.
	QuestSavePending        uint32             // PE32 offset 552. Set at 004DDF9D while the incoming character save is pending.
}

func (obj *Object) ChangeScore(val int) {
	if !obj.Class().Has(object.ClassPlayer) {
		return
	}
	obj.addPlayerScore_4D8E90(val)
	s := obj.Server()
	if tm := obj.Team(); tm != nil {
		s.SetTeamScore_419090(tm, val+int(tm.Score))
	}
	s.ReportPlayerScore_4D8EF0(obj)
}

// GAME.EXE 004D8E90 (PE32 file offset 0xD8E90) adds the signed score delta.
func (obj *Object) addPlayerScore_4D8E90(delta int) {
	if !obj.Class().Has(object.ClassPlayer) {
		return
	}
	pl := obj.ControllingPlayer()
	pl.Score += int32(delta)
}

func (obj *Object) PlayerSpellPhoneme(ph spell.Phoneme, aud sound.ID, resetTimer bool) {
	s := obj.Server()
	ud := obj.UpdateDataPlayer()
	if ud.SpellCastStartFrame == 0 {
		ud.SpellPhonemeLeaf = s.Spells.PhonemeTree()
		ud.SpellCastStartFrame = s.Frame()
	} else if resetTimer {
		ud.SpellCastStartFrame = s.Frame()
	}
	ud.SpellPhonemeLeaf = ud.SpellPhonemeLeaf.Next(ph)
	s.Audio.EventObj(aud, obj, 0, 0)
	ud.BookCastInProgress = 0
}

func (obj *Object) PlayerActionPhoneme(cc player.CtrlCode, resetTimer bool) {
	if noxflags.HasGame(noxflags.GameModeChat) {
		return
	}
	switch cc {
	case player.CCSpellGestureUp:
		obj.PlayerSpellPhoneme(spell.PhonUN, sound.SoundSpellPhonemeUp, resetTimer)
	case player.CCSpellGestureDown:
		obj.PlayerSpellPhoneme(spell.PhonZO, sound.SoundSpellPhonemeDown, resetTimer)
	case player.CCSpellGestureLeft:
		obj.PlayerSpellPhoneme(spell.PhonET, sound.SoundSpellPhonemeLeft, resetTimer)
	case player.CCSpellGestureRight:
		obj.PlayerSpellPhoneme(spell.PhonCHA, sound.SoundSpellPhonemeRight, resetTimer)
	case player.CCSpellGestureUpperRight:
		obj.PlayerSpellPhoneme(spell.PhonIN, sound.SoundSpellPhonemeUpRight, resetTimer)
	case player.CCSpellGestureUpperLeft:
		obj.PlayerSpellPhoneme(spell.PhonKA, sound.SoundSpellPhonemeUpLeft, resetTimer)
	case player.CCSpellGestureLowerRight:
		obj.PlayerSpellPhoneme(spell.PhonDO, sound.SoundSpellPhonemeDownRight, resetTimer)
	case player.CCSpellGestureLowerLeft:
		obj.PlayerSpellPhoneme(spell.PhonRO, sound.SoundSpellPhonemeDownLeft, resetTimer)
	}
}
