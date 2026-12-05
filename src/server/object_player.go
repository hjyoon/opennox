package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

type PlayerState byte

const (
	PlayerState0         = PlayerState(0)
	PlayerState1         = PlayerState(1)
	PlayerState2         = PlayerState(2)
	PlayerState3         = PlayerState(3)
	PlayerState4         = PlayerState(4)
	PlayerState5         = PlayerState(5)
	PlayerState6         = PlayerState(6)
	PlayerState7         = PlayerState(7)
	PlayerState8         = PlayerState(8)
	PlayerState9         = PlayerState(9)
	PlayerState10        = PlayerState(10)
	PlayerState11        = PlayerState(11)
	PlayerState12        = PlayerState(12)
	PlayerState13        = PlayerState(13)
	PlayerState14        = PlayerState(14)
	PlayerState15        = PlayerState(15)
	PlayerState16        = PlayerState(16)
	PlayerState17        = PlayerState(17)
	PlayerState18        = PlayerState(18)
	PlayerState19        = PlayerState(19)
	PlayerState20        = PlayerState(20)
	PlayerState21        = PlayerState(21)
	PlayerState22        = PlayerState(22)
	PlayerState23        = PlayerState(23)
	PlayerState24        = PlayerState(24)
	PlayerStateShakeFist = PlayerState(25)
	PlayerStateLaugh     = PlayerState(26)
	PlayerState27        = PlayerState(27)
	PlayerStatePoint     = PlayerState(28)
	PlayerState29        = PlayerState(29)
	PlayerStateRecoil    = PlayerState(30)
	PlayerState31        = PlayerState(31)
	PlayerState32        = PlayerState(32)
	PlayerState33        = PlayerState(33)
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
	HealthSamples               [32]uint16   // 3..18, 12..75; initialized by GAME.EXE 004EE730
	HealthSampleCur             uint16       // 19, 76; separately reloaded trailing sample
	HealthSampleCooldown        uint16       // PE32 offset 78. Set to seven after a positive damage sample at 004F8200.
	InsufficientManaCost        uint16       // PE32 offset 0x50. Type 1 spell cost stored on insufficient mana at 004FD005.
	InsufficientManaFrames      uint16       // PE32 offset 0x52. Initialized from the tick rate at 004FD014 and decremented at 004F827D.
	DamageCarryBits             uint32       // PE32 offset 0x54. Binary32 fractional damage carried across hits at 004E2113 and 004E2157.
	State                       PlayerState  // 22, 88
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
	ActiveGlyphCount            uint32       // PE32 +0xF4. The wizard's placed-glyph count is incremented at 00538239.
	CampPreviousXBits           uint32       // PE32 offset 0xF8. Binary32 X coordinate sampled at 004D7D5F.
	CampPreviousYBits           uint32       // PE32 offset 0xFC. Binary32 Y coordinate sampled at 004D7D68.
	CampStationaryFrame         uint32       // PE32 offset 0x100. Frame of the latest position sample inside the camping radius, stored at 004D7D56.
	IsCamping                   uint32       // 65, 260
	CrownPickupFrame            uint32       // PE32 offset 0x108. Crown pickup at 004F344C starts the scoring interval read at 004ED64F.

	LastTrackedObjectRefreshFrame uint32 // PE32 offset 0x10C. Set after an offscreen tracked object update at 0051980A.
	DrawableResetFrame            uint32 // PE32 offset 0x110. Set at 004E7107 before MSG_FORGET_DRAWABLES.

	Player                *Player            // 69, 276
	TradeSession          *TradeSession      // PE32 offset 280. Current shop or player trade, read by 0050E870.
	DialogWith            *Object            // 71, 284
	CursorTarget          *Object            // PE32 offset 288. Target read by 004F9DC0.
	BotMonsterUpdate      *MonsterUpdateData // PE32 offset 292. Monster update data allocated at 004FA700.
	CollisionWall         *Wall              // 74, 296; last wall recorded by movement collision
	LastHitCode           uint32             // PE32 offset 0x12C. Thing type index at 004E1AAC or damage type at 004E1E49.
	LastHitKind           uint32             // PE32 offset 0x130. 0 is clear, 1 selects a thing type, and 2 selects a damage type. Read at 0054D40A.
	SoulGate              *QuestSoulGate     // 77, 308
	QuestExit             *Object            // 78, 312; Quest exit currently occupied by the player
	QuestWarpGate         *Object            // 79, 316; Quest warp gate currently occupied by the player
	ExtraLives            uint32             // 80, 320; tradable Ankhs currently held
	QuestPlayerState      [32]uint32         // 81..112, 324..451; indexed by PlayerInd
	RespawnMarkers        [32]byte           // 113..120, 452..483; indexed by PlayerInd in Quest respawn
	QuestPlayerFlagsA     [32]byte           // 121..128, 484..515; indexed by PlayerInd
	QuestPlayerFlagsB     [32]byte           // 129..136, 516..547; indexed by PlayerInd
	QuestEliminationFrame uint32             // PE32 offset 548. Elimination frame set at 0054D6D0 and read by 004F7EF0.
	QuestSavePending      uint32             // PE32 offset 552. Set at 004DDF9D while the incoming character save is pending.
}

func (obj *Object) ChangeScore(val int) {
	if !obj.Class().Has(object.ClassPlayer) {
		return
	}
	obj.changeScore(val)
	s := obj.Server()
	if tm := obj.Team(); tm != nil {
		s.TeamChangeLessons(tm, val+int(tm.Lessons))
	}
	s.ReportPlayerScore_4D8EF0(obj)
}

func (obj *Object) changeScore(val int) { // nox_xxx_playerSubLessons_4D8EC0(-v), nox_xxx_changeScore_4D8E90(v)
	if !obj.Class().Has(object.ClassPlayer) {
		return
	}
	pl := obj.ControllingPlayer()
	pl.Lessons += int32(val)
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
