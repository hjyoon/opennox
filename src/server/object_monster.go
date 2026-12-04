package server

import (
	"fmt"
	"image/color"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type AIStackItem struct {
	Action  uint32     // 0, 0
	Args    [4]uintptr // 1, 4 (8, 12, 16)
	Started uint32     // PE32 +0x14. 0050A311 clears the start flag on push and 0050A2CF checks it before cancellation.
}

func (s *AIStackItem) C() unsafe.Pointer {
	return unsafe.Pointer(s)
}

func (s *AIStackItem) Type() ai.ActionType {
	if s == nil {
		return ai.ACTION_INVALID
	}
	return ai.ActionType(s.Action)
}

func (s *AIStackItem) ArgU32(i int) uint32 {
	return uint32(s.Args[i])
}

func (s *AIStackItem) ArgF32(i int) float32 {
	return math.Float32frombits(uint32(s.Args[i]))
}

func (s *AIStackItem) ArgPos(i int) types.Pointf {
	return types.Pointf{
		X: math.Float32frombits(uint32(s.Args[i+0])),
		Y: math.Float32frombits(uint32(s.Args[i+1])),
	}
}

// ArgObj restores the native-width object pointer stored in an AI argument
// slot. Server object ownership keeps the allocation live for the lifetime of
// the action; the uintptr representation is required by the shared stack ABI.
//
//go:nocheckptr
func (s *AIStackItem) ArgObj(i int) *Object {
	return asObjectP(unsafe.Pointer(s.Args[i]))
}

func (s *AIStackItem) SetArgs(args ...any) {
	if s == nil {
		return
	}
	off := 0
	for _, v := range args {
		switch v := v.(type) {
		case int:
			s.Args[off] = uintptr(uint32(int32(v)))
		case uint:
			s.Args[off] = uintptr(uint32(v))
		case int32:
			s.Args[off] = uintptr(uint32(v))
		case uint32:
			s.Args[off] = uintptr(v)
		case unsafe.Pointer:
			s.Args[off] = uintptr(v)
		case float32:
			s.Args[off] = uintptr(math.Float32bits(v))
		case Obj:
			s.Args[off] = uintptr(ToObject(v).CObj())
		case types.Pointf:
			s.Args[off+0] = uintptr(math.Float32bits(v.X))
			s.Args[off+1] = uintptr(math.Float32bits(v.Y))
			off++
		default:
			panic(fmt.Errorf("unsupported arg: %T", v))
		}
		off++
	}
}

func AsColor3(cl color.Color) Color3 {
	switch cl := cl.(type) {
	case color.Alpha:
		if cl.A < 128 {
			return Color3{}
		}
		return Color3{R: 255, G: 255, B: 255}
	case color.NRGBA:
		if cl.A < 128 {
			return Color3{}
		}
		return Color3{R: cl.R, G: cl.G, B: cl.B}
	case color.RGBA:
		if cl.A < 128 {
			return Color3{}
		}
		return Color3{R: cl.R, G: cl.G, B: cl.B}
	case color.Gray:
		return Color3{R: cl.Y, G: cl.Y, B: cl.Y}
	}
	rgb := color.NRGBAModel.Convert(cl).(color.NRGBA)
	if rgb.A < 128 {
		return Color3{}
	}
	return Color3{R: rgb.R, G: rgb.G, B: rgb.B}
}

type Color3 struct {
	R, G, B byte
}

var _ = [1]struct{}{}[3-unsafe.Sizeof(Color3{})]

type MonsterUpdateData struct {
	CurrentPolygonID      uint32           // PE32 +0x000. Map polygon selected by 00421FF0, with 0xDEADFACE before the first lookup.
	DamageCarryBits       uint32           // PE32 +0x004. Binary32 fractional damage carried across hits at 004E2126 and 004E216D.
	DetailedPathCount     uint32           // PE32 offset 0x08.
	Path                  [32]types.Pointf // 3, 12
	DetailedPathIndex     uint32           // PE32 offset 0x10C.
	DetailedPathTarget    types.Pointf     // PE32 offset 0x110.
	DetailedPathFrame     uint32           // PE32 offset 0x118.
	DetailedPathStatus    uint32           // PE32 offset 0x11C. The low byte holds the path result.
	ReservedActionWord120 uint32           // PE32 +0x120. Cleared at 0054C6F9 and transferred in action save v4 at 0052A1CD.
	ReservedActionWord124 uint32           // PE32 +0x124. Cleared at 0054C6FF and transferred in action save v4 at 0052A1DB.
	WaypointCount         uint32           // PE32 offset 0x128.
	Waypoints             [16]*Waypoint    // 75, 300; PE32 pointers expand to native width
	WaypointIndex         uint32           // PE32 offset 0x16C.
	WaypointTargetXBits   uint32           // PE32 offset 0x170.
	WaypointTargetYBits   uint32           // PE32 offset 0x174.
	HomeDirection         uint32           // PE32 +0x178. The saved facing direction used by 00512A00.
	HomePosition          types.Pointf     // PE32 +0x17C. The saved destination used by 00512A00.
	HeardSoundID          uint32           // PE32 offset 0x184.
	HeardSourceNetCode    uint32           // PE32 offset 0x188.
	HeardSoundX           float32          // PE32 offset 0x18C.
	HeardSoundY           float32          // PE32 offset 0x190.
	HeardSoundFrame       uint32           // PE32 offset 0x194.
	HeardSoundScore       uint32           // PE32 offset 0x198.
	HealthSamples         [32]uint16       // PE32 +0x19C. Per-player health snapshots initialized by 004F027C.
	AnimationTable        *[16]MonsterAnim // PE32 offset 476. Monster animation table read at 00533E43.
	AnimationFrameCount   uint8            // PE32 +0x1E0. 0050A8A1 copies the selected animation's frame count.
	AnimationFrame        uint8            // PE32 +0x1E1. Runtime frame index advanced at 0050A8DB and sent at 00518A12.
	AnimationFrameTicks   uint8            // PE32 +0x1E2. Tick count within the current frame, advanced at 0050A8B8.
	AnimationFinished     uint8            // PE32 +0x1E3. 0050A902 marks an empty or completed one-shot animation.
	MonsterDef            *MonsterDef      // 121, 484
	SoundSet              unsafe.Pointer   // PE32 +0x1E8. Monster sound set returned by 00424318.

	ZombieReviveDelay        uint32 // PE32 offset 492. Delay before a downed zombie can rise, selected at 00544E23.
	MoveProgressFrame        uint32 // PE32 offset 496. Movement checkpoint frame stored at 00547B51.
	MoveProgressXBits        uint32 // PE32 offset 500. Binary32 X coordinate of the movement checkpoint, stored at 00547B5A.
	MoveProgressYBits        uint32 // PE32 offset 504. Binary32 Y coordinate of the movement checkpoint, stored at 00547B63.
	MoveAttemptFrame         uint32 // PE32 offset 508. Frame of the last movement retry, stored at 00547AC9.
	NextAttackFrame          uint32 // PE32 offset 512. Melee and missile cooldown deadline used by 00532130 and 00532540.
	HandledDamageFrame       uint32 // PE32 offset 516. Newest damage frame handled by the threat reaction at 00545E9B.
	PendingHitFrame          uint32 // PE32 offset 520. Frame of the first queued hit, latched at 0053289A.
	NearestEnemyDistanceBits uint32 // PE32 offset 524. Binary32 distance to the closest live enemy, stored at 0052848A.
	IdleSoundFrameOrAction   uint32 // PE32 offset 528. Idle sound deadline at 00546A10, also read as the action for signed stack head -1.
	NextHurtSoundFrame       uint32 // PE32 offset 532. Hurt sound deadline updated at 0053284B.
	NextEnemySightSoundFrame uint32 // PE32 offset 536. Enemy sight sound deadline updated at 005288EC.
	PathRetryFrame           uint32 // PE32 offset 540. Frame of path status 1, used to time retries at 005444C4.

	AIStackIndex            int8            // PE32 +0x220. Signed index of the top action, read by 00546862.
	AIStackIndexPaddingByte uint8           // PE32 +0x221. Alignment after the byte index read at 0050A02A.
	AIStackIndexPaddingWord uint16          // PE32 +0x222. Alignment before the frame stored at 0050A149.
	ActionResetFrame        uint32          // PE32 +0x224. The action reset records the game frame at 0050A149.
	AIStack                 [24]AIStackItem // 138, 552
	Stamina                 uint8           // 282, 1128; current monster stamina
	SeenEnemyCount          uint8           // PE32 offset 0x469.
	SeenEnemyCountPadding   uint16          // PE32 +0x46A. Alignment after the byte count written at 005285DB.
	SeenEnemies             [16]*Object     // 283, 1132; native pointers, PE32 size/layout is unchanged
	CurrentEnemy            *Object         // 299, 1196
	PreviousEnemyNetCode    uint32          // PE32 offset 0x4B0.
	LastEnemyScanFrame      uint32          // PE32 offset 0x4B4.
	NextEnemyScanFrame      uint32          // PE32 offset 0x4B8.
	EnemyInteractionFrame   uint32          // PE32 offset 0x4BC.
	PreferredEnemy          *Object         // 304, 1216; native pointer, PE32 size/layout is unchanged
	IdleCallbackDelayFrames uint32          // PE32 +0x4C4. 00546873 reads the signed low word as the idle callback delay.
	ScriptLookingForEnemy   ScriptCallback  // 306, 1224
	ScriptEnemySighted      ScriptCallback  // 308, 1232
	ScriptChangeFocus       ScriptCallback  // 310, 1240
	ScriptIsHit             ScriptCallback  // 312, 1248
	ScriptRetreat           ScriptCallback  // 314, 1256
	ScriptDeath             ScriptCallback  // 316, 1264
	ScriptCollision         ScriptCallback  // 318, 1272
	ScriptHearEnemy         ScriptCallback  // 320, 1280
	ScriptEndOfWaypoint     ScriptCallback  // 322, 1288
	ScriptLostEnemy         ScriptCallback  // 324, 1296
	Aggression              float32         // 326, 1304
	ConfiguredAggression    float32         // PE32 +0x51C. Script setter 0051599A and map loader 00529107 preserve the configured value.
	SightRange              float32         // 328, 1312
	FollowRange             float32         // PE32 +0x524. Distance used by the retreat and escort checks at 0054570D and 00546519.
	SpellAimAccuracy        float32         // PE32 +0x528. 005414AA computes aim variance as 1 minus this value.
	NPCStrength             uint32          // PE32 +0x52C. NPC strength is the low byte read by 004FA006.
	NPCSpeedSetting         float32         // PE32 +0x530. 004F02A0 scales it into the NPC's base movement speed.
	RoamFlags               uint32          // PE32 +0x534. The original SetRoamFlag 00515C80 writes the low byte.
	RetreatLevel            float32         // 334, 1336
	UseDefaultRetreatLevel  uint32          // PE32 +0x53C. Low byte 1 selects the definition's retreat level at 00529C9A.
	ResumeLevel             float32         // 336, 1344
	UseDefaultResumeLevel   uint32          // PE32 +0x544. Low byte 1 selects the definition's resume level at 00529CAB.
	InitialHealthScale      float32         // PE32 +0x548. Applied to full health during initialization at 004F025A.
	FleeRange               float32         // 339, 1356
	InitialAction           uint32          // PE32 +0x550. The requested startup action, read at 004F0154.
	// The 76-byte escort target name is transferred at 00529125 and resolved at 00546617.
	EscortTargetNameWord0  uint32               // PE32 +0x554.
	EscortTargetNameWord1  uint32               // PE32 +0x558.
	EscortTargetNameWord2  uint32               // PE32 +0x55C.
	EscortTargetNameWord3  uint32               // PE32 +0x560.
	EscortTargetNameWord4  uint32               // PE32 +0x564.
	EscortTargetNameWord5  uint32               // PE32 +0x568.
	EscortTargetNameWord6  uint32               // PE32 +0x56C.
	EscortTargetNameWord7  uint32               // PE32 +0x570.
	EscortTargetNameWord8  uint32               // PE32 +0x574.
	EscortTargetNameWord9  uint32               // PE32 +0x578.
	EscortTargetNameWord10 uint32               // PE32 +0x57C.
	EscortTargetNameWord11 uint32               // PE32 +0x580.
	EscortTargetNameWord12 uint32               // PE32 +0x584.
	EscortTargetNameWord13 uint32               // PE32 +0x588.
	EscortTargetNameWord14 uint32               // PE32 +0x58C.
	EscortTargetNameWord15 uint32               // PE32 +0x590.
	EscortTargetNameWord16 uint32               // PE32 +0x594.
	EscortTargetNameWord17 uint32               // PE32 +0x598.
	EscortTargetNameWord18 uint32               // PE32 +0x59C.
	StatusFlags            object.MonsterStatus // 360, 1440
	DefinitionLoadOptions  uint32               // PE32 +0x5A4. Byte 0 selects full definition status at 00529C1E. Byte 1 skips health initialization at 00529BEB for dormant records.

	InversionCooldownMin      uint16 // PE32 offset 0x5A8.
	InversionCooldownMax      uint16 // PE32 offset 0x5AA.
	InversionReadyFrame       uint32 // PE32 offset 0x5AC.
	SelfBuffCooldownMin       uint16 // PE32 offset 0x5B0.
	SelfBuffCooldownMax       uint16 // PE32 offset 0x5B2.
	SelfBuffReadyFrame        uint32 // PE32 offset 0x5B4.
	OffensiveSpellCooldownMin uint16 // PE32 offset 0x5B8.
	OffensiveSpellCooldownMax uint16 // PE32 offset 0x5BA.
	OffensiveSpellReadyFrame  uint32 // PE32 offset 0x5BC.
	RelatedSpellCooldownMin   uint16 // PE32 offset 0x5C0.
	RelatedSpellCooldownMax   uint16 // PE32 offset 0x5C2.
	RelatedSpellReadyFrame    uint32 // PE32 offset 0x5C4.
	RetreatSpellCooldownMin   uint16 // PE32 offset 0x5C8.
	RetreatSpellCooldownMax   uint16 // PE32 offset 0x5CA.
	RetreatSpellReadyFrame    uint32 // PE32 offset 0x5CC.

	// The casting flags follow the 137 spell IDs in the GAME.EXE table at 0x596FA8.
	// Each slot occupies one PE32 word in the same indexed range.
	SpellInvalidFlags                   uint32 // PE32 offset 0x5D0.
	SpellAnchorFlags                    uint32 // PE32 offset 0x5D4.
	SpellArachnaphobiaFlags             uint32 // PE32 offset 0x5D8.
	SpellBlindFlags                     uint32 // PE32 offset 0x5DC.
	SpellBlinkFlags                     uint32 // PE32 offset 0x5E0.
	SpellBurnFlags                      uint32 // PE32 offset 0x5E4.
	SpellCancelFlags                    uint32 // PE32 offset 0x5E8.
	SpellChainLightningBoltFlags        uint32 // PE32 offset 0x5EC.
	SpellChannelLifeFlags               uint32 // PE32 offset 0x5F0.
	SpellCharmFlags                     uint32 // PE32 offset 0x5F4.
	SpellCleansingFlameFlags            uint32 // PE32 offset 0x5F8.
	SpellCleansingManaFlameFlags        uint32 // PE32 offset 0x5FC.
	SpellConfuseFlags                   uint32 // PE32 offset 0x600.
	SpellCounterspellFlags              uint32 // PE32 offset 0x604.
	SpellCurePoisonFlags                uint32 // PE32 offset 0x608.
	SpellDeathFlags                     uint32 // PE32 offset 0x60C.
	SpellDeathRayFlags                  uint32 // PE32 offset 0x610.
	SpellDetectMagicFlags               uint32 // PE32 offset 0x614.
	SpellDetonateFlags                  uint32 // PE32 offset 0x618.
	SpellDetonateGlyphsFlags            uint32 // PE32 offset 0x61C.
	SpellDisenchantAllFlags             uint32 // PE32 offset 0x620.
	SpellTurnUndeadFlags                uint32 // PE32 offset 0x624.
	SpellDrainManaFlags                 uint32 // PE32 offset 0x628.
	SpellEarthquakeFlags                uint32 // PE32 offset 0x62C.
	SpellLightningFlags                 uint32 // PE32 offset 0x630.
	SpellExplosionFlags                 uint32 // PE32 offset 0x634.
	SpellFearFlags                      uint32 // PE32 offset 0x638.
	SpellFireballFlags                  uint32 // PE32 offset 0x63C.
	SpellFirewalkFlags                  uint32 // PE32 offset 0x640.
	SpellFistFlags                      uint32 // PE32 offset 0x644.
	SpellForceFieldFlags                uint32 // PE32 offset 0x648.
	SpellForceOfNatureFlags             uint32 // PE32 offset 0x64C.
	SpellFreezeFlags                    uint32 // PE32 offset 0x650.
	SpellFumbleFlags                    uint32 // PE32 offset 0x654.
	SpellGlyphFlags                     uint32 // PE32 offset 0x658.
	SpellGreaterHealFlags               uint32 // PE32 offset 0x65C.
	SpellHasteFlags                     uint32 // PE32 offset 0x660.
	SpellInfravisionFlags               uint32 // PE32 offset 0x664.
	SpellInversionFlags                 uint32 // PE32 offset 0x668.
	SpellInvisibilityFlags              uint32 // PE32 offset 0x66C.
	SpellInvulnerabilityFlags           uint32 // PE32 offset 0x670.
	SpellLesserHealFlags                uint32 // PE32 offset 0x674.
	SpellLightFlags                     uint32 // PE32 offset 0x678.
	SpellChainLightningFlags            uint32 // PE32 offset 0x67C.
	SpellLockFlags                      uint32 // PE32 offset 0x680.
	SpellMarkFlags                      uint32 // PE32 offset 0x684.
	SpellMark1Flags                     uint32 // PE32 offset 0x688.
	SpellMark2Flags                     uint32 // PE32 offset 0x68C.
	SpellMark3Flags                     uint32 // PE32 offset 0x690.
	SpellMark4Flags                     uint32 // PE32 offset 0x694.
	SpellMagicMissileFlags              uint32 // PE32 offset 0x698.
	SpellShieldFlags                    uint32 // PE32 offset 0x69C.
	SpellMeteorFlags                    uint32 // PE32 offset 0x6A0.
	SpellMeteorShowerFlags              uint32 // PE32 offset 0x6A4.
	SpellMoonglowFlags                  uint32 // PE32 offset 0x6A8.
	SpellNullifyFlags                   uint32 // PE32 offset 0x6AC.
	SpellManaBombFlags                  uint32 // PE32 offset 0x6B0.
	SpellPhantomFlags                   uint32 // PE32 offset 0x6B4.
	SpellPixieSwarmFlags                uint32 // PE32 offset 0x6B8.
	SpellPlasmaFlags                    uint32 // PE32 offset 0x6BC.
	SpellPoisonFlags                    uint32 // PE32 offset 0x6C0.
	SpellProtectionFromElectricityFlags uint32 // PE32 offset 0x6C4.
	SpellProtectionFromFireFlags        uint32 // PE32 offset 0x6C8.
	SpellProtectionFromMagicFlags       uint32 // PE32 offset 0x6CC.
	SpellProtectionFromPoisonFlags      uint32 // PE32 offset 0x6D0.
	SpellPullFlags                      uint32 // PE32 offset 0x6D4.
	SpellPushFlags                      uint32 // PE32 offset 0x6D8.
	SpellOvalShieldFlags                uint32 // PE32 offset 0x6DC.
	SpellRestoreHealthFlags             uint32 // PE32 offset 0x6E0.
	SpellRestoreManaFlags               uint32 // PE32 offset 0x6E4.
	SpellRunFlags                       uint32 // PE32 offset 0x6E8.
	SpellShockFlags                     uint32 // PE32 offset 0x6EC.
	SpellSlowFlags                      uint32 // PE32 offset 0x6F0.
	SpellSmallZapFlags                  uint32 // PE32 offset 0x6F4.
	SpellStunFlags                      uint32 // PE32 offset 0x6F8.
	SpellSummonBatFlags                 uint32 // PE32 offset 0x6FC.
	SpellSummonBlackBearFlags           uint32 // PE32 offset 0x700.
	SpellSummonBearFlags                uint32 // PE32 offset 0x704.
	SpellSummonBeholderFlags            uint32 // PE32 offset 0x708.
	SpellSummonBomberFlags              uint32 // PE32 offset 0x70C.
	SpellSummonCarnivorousPlantFlags    uint32 // PE32 offset 0x710.
	SpellSummonAlbinoSpiderFlags        uint32 // PE32 offset 0x714.
	SpellSummonSmallAlbinoSpiderFlags   uint32 // PE32 offset 0x718.
	SpellSummonEvilCherubFlags          uint32 // PE32 offset 0x71C.
	SpellSummonEmberDemonFlags          uint32 // PE32 offset 0x720.
	SpellSummonGhostFlags               uint32 // PE32 offset 0x724.
	SpellSummonGiantLeechFlags          uint32 // PE32 offset 0x728.
	SpellSummonImpFlags                 uint32 // PE32 offset 0x72C.
	SpellSummonMechanicalFlyerFlags     uint32 // PE32 offset 0x730.
	SpellSummonMechanicalGolemFlags     uint32 // PE32 offset 0x734.
	SpellSummonMimicFlags               uint32 // PE32 offset 0x738.
	SpellSummonOgreFlags                uint32 // PE32 offset 0x73C.
	SpellSummonOgreBruteFlags           uint32 // PE32 offset 0x740.
	SpellSummonOgreWarlordFlags         uint32 // PE32 offset 0x744.
	SpellSummonScorpionFlags            uint32 // PE32 offset 0x748.
	SpellSummonShadeFlags               uint32 // PE32 offset 0x74C.
	SpellSummonSkeletonFlags            uint32 // PE32 offset 0x750.
	SpellSummonSkeletonLordFlags        uint32 // PE32 offset 0x754.
	SpellSummonSpiderFlags              uint32 // PE32 offset 0x758.
	SpellSummonSmallSpiderFlags         uint32 // PE32 offset 0x75C.
	SpellSummonSpittingSpiderFlags      uint32 // PE32 offset 0x760.
	SpellSummonStoneGolemFlags          uint32 // PE32 offset 0x764.
	SpellSummonTrollFlags               uint32 // PE32 offset 0x768.
	SpellSummonUrchinFlags              uint32 // PE32 offset 0x76C.
	SpellSummonWaspFlags                uint32 // PE32 offset 0x770.
	SpellSummonWillowispFlags           uint32 // PE32 offset 0x774.
	SpellSummonWolfFlags                uint32 // PE32 offset 0x778.
	SpellSummonBlackWolfFlags           uint32 // PE32 offset 0x77C.
	SpellSummonWhiteWolfFlags           uint32 // PE32 offset 0x780.
	SpellSummonZombieFlags              uint32 // PE32 offset 0x784.
	SpellSummonVileZombieFlags          uint32 // PE32 offset 0x788.
	SpellSummonDemonFlags               uint32 // PE32 offset 0x78C.
	SpellSummonLichFlags                uint32 // PE32 offset 0x790.
	SpellSummonDryadFlags               uint32 // PE32 offset 0x794.
	SpellSummonUrchinShamanFlags        uint32 // PE32 offset 0x798.
	SpellSwapFlags                      uint32 // PE32 offset 0x79C.
	SpellTagFlags                       uint32 // PE32 offset 0x7A0.
	SpellTeleportOtherToMark1Flags      uint32 // PE32 offset 0x7A4.
	SpellTeleportOtherToMark2Flags      uint32 // PE32 offset 0x7A8.
	SpellTeleportOtherToMark3Flags      uint32 // PE32 offset 0x7AC.
	SpellTeleportOtherToMark4Flags      uint32 // PE32 offset 0x7B0.
	SpellTeleportPopFlags               uint32 // PE32 offset 0x7B4.
	SpellTeleportToMark1Flags           uint32 // PE32 offset 0x7B8.
	SpellTeleportToMark2Flags           uint32 // PE32 offset 0x7BC.
	SpellTeleportToMark3Flags           uint32 // PE32 offset 0x7C0.
	SpellTeleportToMark4Flags           uint32 // PE32 offset 0x7C4.
	SpellTeleportToTargetFlags          uint32 // PE32 offset 0x7C8.
	SpellTelekinesisFlags               uint32 // PE32 offset 0x7CC.
	SpellToxicCloudFlags                uint32 // PE32 offset 0x7D0.
	SpellTriggerGlyphFlags              uint32 // PE32 offset 0x7D4.
	SpellVampirismFlags                 uint32 // PE32 offset 0x7D8.
	SpellVillainFlags                   uint32 // PE32 offset 0x7DC.
	SpellWallFlags                      uint32 // PE32 offset 0x7E0.
	SpellWinkFlags                      uint32 // PE32 offset 0x7E4.
	SpellSummonCreatureFlags            uint32 // PE32 offset 0x7E8.
	SpellMarkLocationFlags              uint32 // PE32 offset 0x7EC.
	SpellTeleportToMarkerFlags          uint32 // PE32 offset 0x7F0.

	UseDefaultSpells              uint32            // PE32 +0x7F4. Low byte 1 selects automatic spell setup at 00529CBC.
	SpellPower                    uint32            // PE32 +0x7F8. The monster's cast power, read at 004FE828.
	BomberGlyphSpell1             uint32            // PE32 +0x7FC. 0050E0B2 starts copying these three spell IDs into the Bomber's Glyph.
	BomberGlyphSpell2             uint32            // PE32 +0x800.
	BomberGlyphSpell3             uint32            // PE32 +0x804.
	WeaponEquipFlags              uint32            // 514, 2056
	ArmorEquipFlags               uint32            // 515, 2060
	EquippedWeaponPE32            uint32            // PE32 +0x810. Equipped weapon pointer read by 005389C7.
	UnarmedAttackAnimationWord    uint32            // PE32 +0x814. 00538A62 stores the chosen unarmed attack index in the low byte.
	ArmorAbsorptionBits           uint32            // PE32 +0x818. Binary32 damage absorption from equipped armor, read at 004E1898.
	Color                         [6]Color3         // 519, 2076
	ElectricHitTicks              uint8             // PE32 +0x82E. 004E0E88 sets two ticks for the shock animation selected at 00518A23.
	ElectricHitPadding            uint8             // PE32 +0x82F. Alignment after the shock timer written at 004E0E88.
	DialogStartFunc               int32             // 524, 2096
	DialogEndFunc                 int32             // 525, 2100
	DialogFlags                   byte              // 526, 2104
	DialogResult                  byte              // 526, 2105
	DialogPortraitBuf             [30]byte          // PE32 +0x83A. Inline NUL-terminated portrait name copied by 00514E63.
	DialogPortraitTailWord        uint32            // PE32 +0x858. Tail of the space before the path traversal table. 004FABE3 can read this word.
	PathTraversalNetCodes         [8]uint32         // PE32 offset 0x85C.
	PathTraversalCount            byte              // PE32 offset 0x87C.
	PathTraversalCountPaddingByte byte              // PE32 +0x87D. Alignment after the byte count written at 0050C3C4.
	PathTraversalCountPaddingWord uint16            // PE32 +0x87E. Alignment before the target stored at 005280E1.
	BombCollideTarget             *Object           // 544, 2176
	BotPlayerUpdate               *PlayerUpdateData // PE32 +0x884. Set by 004FA74B and read by the bot morph at 004FAB05.
	LastHitCode                   uint32            // PE32 +0x888. Thing type index at 004E1B19 or damage type at 004E0FD3.
	LastHitKind                   uint32            // PE32 +0x88C. 0 is clear, 1 selects a thing type, and 2 selects a damage type. Read at 0050A53D.
	SpawnGenerator                *Object           // PE32 +0x890. Owning MonsterGenerator, recorded at 0050E08D.
	SpawnRegistryLink             *MonsterSpawnLink // PE32 +0x894. Active spawn list entry, recorded at 0050E087.
}

func (ud *MonsterUpdateData) GetAIStack() []AIStackItem {
	ind := ud.AIStackIndex
	if ind < 0 {
		return nil
	}
	return ud.AIStack[:ind+1]
}

func (ud *MonsterUpdateData) AIStackHead() *AIStackItem {
	ind := ud.AIStackIndex
	if ind < 0 {
		return nil
	}
	return &ud.AIStack[ind]
}

func (ud *MonsterUpdateData) PrintAIStack(frame uint32, event string) {
	ai.Log.Printf("%d: stack (%s):\n", frame, event)
	defer ai.Log.Println("----------------------------------------")
	stack := ud.GetAIStack()
	if len(stack) == 0 {
		return
	}
	for i := len(stack) - 1; i >= 0; i-- {
		typ := stack[i].Type()
		ai.Log.Printf("  %s", typ.String())
	}
}

func (ud *MonsterUpdateData) SetAggression(v float32) {
	ud.Aggression = v
	ud.ConfiguredAggression = v
}

func (ud *MonsterUpdateData) DialogPortrait() string {
	return alloc.GoStringS(ud.DialogPortraitBuf[:])
}

func (ud *MonsterUpdateData) HasAction(act ai.ActionType) bool { // nox_xxx_checkMobAction_50A0D0
	if ud == nil {
		return false
	}
	for i := ud.AIStackIndex; i >= 0; i-- {
		if ud.AIStack[i].Type() == act {
			return true
		}
	}
	return false
}

// HasScheduledAction reports whether act is queued below the currently
// executing action. Unlike HasAction (0050A0D0), the original 0050A090 starts
// at AIStackInd-1 and deliberately excludes the stack head.
func (ud *MonsterUpdateData) HasScheduledAction(act ai.ActionType) bool { // nox_xxx_monsterIsActionScheduled_50A090
	if ud == nil {
		return false
	}
	for i := int(ud.AIStackIndex) - 1; i >= 0; i-- {
		if ud.AIStack[i].Type() == act {
			return true
		}
	}
	return false
}

func (obj *Object) AIStackEmptyAndIdle() bool {
	ud := obj.UpdateDataMonster()
	return ud.AIStackIndex == 0 && ai.ActionType(ud.AIStack[0].Action) == ai.ACTION_IDLE
}

func (obj *Object) HasModerateAggression_5343C0() bool {
	ud := obj.UpdateDataMonster()
	return ud.Aggression < 0.66000003 && ud.Aggression > 0.33000001
}

func (obj *Object) Nox_xxx_monsterCanAttackAtWill_534390() bool {
	return obj.UpdateDataMonster().Aggression > 0.66000003
}

func (obj *Object) HasLowAggression_534440() bool {
	// 00534458 tests x87 C0 alone, including unordered aggression.
	value := obj.UpdateDataMonster().Aggression
	return !(value >= 0.079999998)
}

// Nox_xxx_setNPCColor_4E4A90 applies the state-changing part of the original
// function. The legacy C wrapper preserves its pointer past RecipientSyncFlags.
func (obj *Object) Nox_xxx_setNPCColor_4E4A90(ind byte, cl *Color3) {
	ud := obj.UpdateDataMonster()
	obj.NeedSync()
	ud.Color[ind] = *cl
	if obj.Class().HasAny(object.ClassClientPersist | object.ClassImmobile | object.ClassPlayer) {
		for i, v := range obj.RecipientSyncFlags {
			obj.RecipientSyncFlags[i] = v&0xFFFFF000 | 0x4000000
		}
	} else {
		val := obj.HasSyncData(0x400)
		obj.UpdateSyncFlags_4E4500(0x4000000, 1024, val)
	}
}

// SetNPCItemEquipFlags applies the state-changing part of
// nox_xxx_npcSetItemEquipFlags_4E4B20. The callbacks preserve the original
// ordering: NeedSync runs before the selected item flag lookup.
func (obj *Object) SetNPCItemEquipFlags(item *Object, equipped bool, weaponFlags, armorFlags func(*Object) uint32) {
	ud := obj.UpdateDataMonster()
	obj.NeedSync()
	if item.Class().HasAny(object.ClassWeapon | object.ClassWand) {
		flags := weaponFlags(item)
		if equipped {
			ud.WeaponEquipFlags |= flags
		} else {
			ud.WeaponEquipFlags &^= flags
		}
	} else {
		flags := armorFlags(item)
		if equipped {
			ud.ArmorEquipFlags |= flags
		} else {
			ud.ArmorEquipFlags &^= flags
		}
	}
	if obj.Class().HasAny(object.ClassClientPersist | object.ClassImmobile | object.ClassPlayer) {
		for i, v := range obj.RecipientSyncFlags {
			obj.RecipientSyncFlags[i] = v&0xFFFFF000 | 0x4000000
		}
	} else {
		obj.UpdateSyncFlags_4E4500(0x4000000, 0x400, true)
	}
}

// NPCEquippedWeapon538960 reconstructs the native-width equivalent of the
// original MonsterUpdateData.EquippedWeaponPE32 weapon pointer used by player attack.
// EquippedWeaponPE32 must remain a fixed-width PE32 compatibility field, so 64-bit NPC
// loads keep the inventory links and FlagEquipped bits as authoritative state.
func (obj *Object) NPCEquippedWeapon538960() *Object {
	if obj == nil || !obj.Class().Has(object.ClassMonster) || !obj.MonsterClass().Has(object.MonsterNPC) {
		return nil
	}
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if !item.Flags().Has(object.FlagEquipped) ||
			!item.Class().HasAny(object.ClassWeapon|object.ClassWand) ||
			uint32(item.SubClass())&uint32(object.WeaponQuiver) != 0 {
			continue
		}
		return item
	}
	return nil
}

func (obj *Object) ScriptCancelDialog() {
	if obj == nil {
		return
	}
	if !obj.Class().Has(object.ClassMonster) {
		return
	}
	ud := obj.UpdateDataMonster()
	ud.DialogStartFunc = -1
	ud.DialogEndFunc = -1
	obj.UnsetXStatus(0x10)
}

func (obj *Object) ScriptSetDialog(flags DialogFlags, start, end int) {
	if obj == nil {
		return
	}
	if !obj.Class().Has(object.ClassMonster) {
		return
	}
	ud := obj.UpdateDataMonster()
	if start == -1 || end == -1 {
		return
	}
	ud.DialogStartFunc = int32(start)
	ud.DialogEndFunc = int32(end)
	ud.DialogFlags = byte(flags)
	obj.SetXStatus(0x10)
}

type DialogAnswer int

const (
	AnswerGoodbye = DialogAnswer(0)
	AnswerYes     = DialogAnswer(1)
	AnswerNo      = DialogAnswer(2)
)

func (obj *Object) ScriptDialogResult() DialogAnswer {
	if obj == nil {
		return 0
	}
	if !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	ud := obj.UpdateDataMonster()
	return DialogAnswer(ud.DialogResult)
}

func (obj *Object) MonsterCast(spellInd spell.ID, target *Object) {
	s := obj.Server()
	ud := obj.UpdateDataMonster()
	obj.MonsterPushAction(ai.DEPENDENCY_UNINTERRUPTABLE)
	sp := s.Spells.DefByInd(spellInd)
	if sp.Def.Flags.Has(things.SpellDuration) {
		ts := s.Frame() + uint32(s.Rand.Logic.IntClamp(int(s.TickRate()/2), int(2*s.TickRate())))
		obj.MonsterPushAction(ai.DEPENDENCY_TIME, ts)
		obj.MonsterPushAction(ai.ACTION_CAST_DURATION_SPELL, uint32(spellInd), 0, target)
	} else {
		obj.MonsterPushAction(ai.ACTION_CAST_SPELL_ON_OBJECT, uint32(spellInd), 0, target)
	}
	if target != obj && !obj.MonsterActionIsScheduled(ai.ACTION_FLEE) {
		if !sp.Def.Flags.Has(things.SpellTargeted) { // TODO: looks like the flag name is incorrect on our side
			obj.MonsterPushAction(ai.ACTION_FACE_OBJECT, target)
			obj.MonsterPushAction(ai.DEPENDENCY_BLOCKED_LINE_OF_FIRE, target)
		}
		obj.MonsterPushAction(ai.DEPENDENCY_OBJECT_FARTHER_THAN, ud.MonsterDef.MissileAttackRange212, 0, target)
		obj.MonsterPushAction(ai.DEPENDENCY_OR)
		obj.MonsterPushAction(ai.ACTION_MOVE_TO, target.Pos(), target)
	}
}

func (obj *Object) Nox_xxx_monsterResetEnemy_5346F0() {
	obj.UpdateDataMonster().CurrentEnemy = nil
}

func (obj *Object) SetMonsterStatus(v object.MonsterStatus) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().StatusFlags = v
		obj.Nox_xxx_monsterMarkUpdate_4E8020()
	}
}

func (obj *Object) MonsterStatusEnable(v object.MonsterStatus) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().StatusFlags |= v
		obj.Nox_xxx_monsterMarkUpdate_4E8020()
	}
}

func (obj *Object) MonsterStatusDisable(v object.MonsterStatus) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().StatusFlags &^= v
		obj.Nox_xxx_monsterMarkUpdate_4E8020()
	}
}

func (obj *Object) SummonSize() int {
	return int(controlledCreatureSize500D50(uint8(obj.ObjSubClass)))
}

type MonsterDef struct {
	Name0                        [64]byte             // 0, 0, TODO: size is a guess
	Experience64                 uint32               // 16, 64
	Health68                     uint32               // 17, 68
	HealthQuest72                uint32               // 18, 72
	Speed76                      uint32               // 19, 76
	RetreatRatio80               float32              // 20, 80
	ResumeRatio84                float32              // 21, 84
	FleeRange88                  float32              // 22, 88
	StatusFlags92                object.MonsterStatus // 23, 92
	RunMultiplier96              float32              // 24, 96
	MoveSndFrameA100             uint32               // 25, 100
	MoveSndFrameB104             uint32               // 26, 104
	MeleeAttackFrame108          uint32               // 27, 108
	MeleeAttackRange112          float32              // 28, 112
	MeleeAttackDamage116         uint32               // 29, 116
	MeleeAttackImpact120         float32              // 30, 120
	MeleeAttackDamageType124     uint32               // 31, 124
	MeleeAttackDelayMin128       uint32               // 32, 128
	MeleeAttackDelayMax132       uint32               // 33, 132
	MeleeAttackPoisonChange136   uint32               // 34, 136
	MeleeAttackPoisonStrength140 uint32               // 35, 140
	MeleeAttackPoisonMax144      uint32               // 36, 144
	MissileName148               [64]byte             // 37, 148, TODO: size is a guess
	MissileAttackRange212        float32              // 53, 212
	MissileAttackFrame216        uint32               // 54, 216
	MissileAttackDelayMin220     uint32               // 55, 220
	MissileAttackDelayMax224     uint32               // 56, 224
	DieFunc228                   unsafe.Pointer       // 57, 228
	DeadFunc232                  unsafe.Pointer       // 58, 232
	MeleeStrikeFunc236           unsafe.Pointer       // 59, 236
	TypeInd240                   uint32               // 60, 240
	Next244                      *MonsterDef          // 61, 244
}

type monsterFieldKind int

const (
	monsterFieldInt        = monsterFieldKind(0)
	monsterFieldFloat      = monsterFieldKind(1)
	monsterFieldSound      = monsterFieldKind(2)
	monsterFieldStrikeFunc = monsterFieldKind(3)
	monsterFieldDieFunc    = monsterFieldKind(4)
	monsterFieldDeadFunc   = monsterFieldKind(5)
	monsterFieldStatus     = monsterFieldKind(6)
	monsterFieldString     = monsterFieldKind(7)
	monsterFieldDamageType = monsterFieldKind(8)
)

type monsterDefField struct {
	Name string
	Kind monsterFieldKind
	Off  int
}

var monsterDefFields = []monsterDefField{
	{Name: "EXPERIENCE", Kind: monsterFieldInt, Off: 64},
	{Name: "HEALTH", Kind: monsterFieldInt, Off: 68},
	{Name: "SPEED", Kind: monsterFieldInt, Off: 76},
	{Name: "RUN_MULTIPLIER", Kind: monsterFieldFloat, Off: 96},
	{Name: "RETREAT_RATIO", Kind: monsterFieldFloat, Off: 80},
	{Name: "RESUME_RATIO", Kind: monsterFieldFloat, Off: 84},
	{Name: "STATUS", Kind: monsterFieldStatus, Off: 92},
	{Name: "MOVE_SOUND_FRAME_A", Kind: monsterFieldInt, Off: 100},
	{Name: "MOVE_SOUND_FRAME_B", Kind: monsterFieldInt, Off: 104},
	{Name: "FLEE_RANGE", Kind: monsterFieldFloat, Off: 88},
	{Name: "MELEE_ATTACK_DAMAGE", Kind: monsterFieldInt, Off: 116},
	{Name: "MELEE_ATTACK_DAMAGE_TYPE", Kind: monsterFieldDamageType, Off: 124},
	{Name: "MELEE_ATTACK_IMPACT", Kind: monsterFieldFloat, Off: 120},
	{Name: "MELEE_ATTACK_RANGE", Kind: monsterFieldFloat, Off: 112},
	{Name: "MELEE_ATTACK_FRAME", Kind: monsterFieldInt, Off: 108},
	{Name: "MELEE_ATTACK_MIN_DELAY", Kind: monsterFieldInt, Off: 128},
	{Name: "MELEE_ATTACK_MAX_DELAY", Kind: monsterFieldInt, Off: 132},
	{Name: "MELEE_ATTACK_POISON_CHANCE", Kind: monsterFieldInt, Off: 136},
	{Name: "MELEE_ATTACK_POISON_STRENGTH", Kind: monsterFieldInt, Off: 140},
	{Name: "MELEE_ATTACK_POISON_MAX", Kind: monsterFieldInt, Off: 144},
	{Name: "MISSILE_NAME", Kind: monsterFieldString, Off: 148},
	{Name: "MISSILE_ATTACK_RANGE", Kind: monsterFieldFloat, Off: 212},
	{Name: "MISSILE_ATTACK_FRAME", Kind: monsterFieldInt, Off: 216},
	{Name: "MISSILE_ATTACK_MIN_DELAY", Kind: monsterFieldInt, Off: 220},
	{Name: "MISSILE_ATTACK_MAX_DELAY", Kind: monsterFieldInt, Off: 224},
	{Name: "MELEE_STRIKE_FUNCTION", Kind: monsterFieldStrikeFunc, Off: 236},
	{Name: "DIE_FUNCTION", Kind: monsterFieldDieFunc, Off: 228},
	{Name: "DEAD_FUNCTION", Kind: monsterFieldDeadFunc, Off: 232},
	{Name: "QUESTHEALTH", Kind: monsterFieldInt, Off: 72},
}
