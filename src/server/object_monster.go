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
	Action  uint32     // PE32 +0x00. Action or condition ID read by 00546AB7.
	Args    [4]uintptr // PE32 +0x04 through +0x10. Four operands defined by the action or condition.
	Started uint32     // PE32 +0x14. 0050A311 clears the start flag on push and 0050A2CF checks it before cancellation.
}

func (entry *AIStackItem) C() unsafe.Pointer {
	return unsafe.Pointer(entry)
}

func (entry *AIStackItem) Type() ai.ActionType {
	if entry == nil {
		return ai.ACTION_INVALID
	}
	return ai.ActionType(entry.Action)
}

func (entry *AIStackItem) ArgU32(argumentIndex int) uint32 {
	return uint32(entry.Args[argumentIndex])
}

func (entry *AIStackItem) ArgF32(argumentIndex int) float32 {
	return math.Float32frombits(uint32(entry.Args[argumentIndex]))
}

func (entry *AIStackItem) ArgPos(argumentIndex int) types.Pointf {
	return types.Pointf{
		X: math.Float32frombits(uint32(entry.Args[argumentIndex+0])),
		Y: math.Float32frombits(uint32(entry.Args[argumentIndex+1])),
	}
}

// ArgObj restores the native-width object pointer stored in an AI argument
// slot. Server object ownership keeps the allocation live for the lifetime of
// the action; the uintptr representation is required by the shared stack ABI.
//
//go:nocheckptr
func (entry *AIStackItem) ArgObj(argumentIndex int) *Object {
	return asObjectP(unsafe.Pointer(entry.Args[argumentIndex]))
}

func (entry *AIStackItem) SetArgs(args ...any) {
	if entry == nil {
		return
	}
	argumentIndex := 0
	for _, argument := range args {
		switch argument := argument.(type) {
		case int:
			entry.Args[argumentIndex] = uintptr(uint32(int32(argument)))
		case uint:
			entry.Args[argumentIndex] = uintptr(uint32(argument))
		case int32:
			entry.Args[argumentIndex] = uintptr(uint32(argument))
		case uint32:
			entry.Args[argumentIndex] = uintptr(argument)
		case unsafe.Pointer:
			entry.Args[argumentIndex] = uintptr(argument)
		case float32:
			entry.Args[argumentIndex] = uintptr(math.Float32bits(argument))
		case Obj:
			entry.Args[argumentIndex] = uintptr(ToObject(argument).CObj())
		case types.Pointf:
			entry.Args[argumentIndex+0] = uintptr(math.Float32bits(argument.X))
			entry.Args[argumentIndex+1] = uintptr(math.Float32bits(argument.Y))
			argumentIndex++
		default:
			panic(fmt.Errorf("unsupported arg: %T", argument))
		}
		argumentIndex++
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

// Search results stored in the low byte of MonsterUpdateData.DetailedPathStatus.
const (
	DetailedPathComplete = iota // The search reached the requested cell.
	DetailedPathRetry           // The build was deferred, exhausted storage, or truncated its output.
	DetailedPathFallback        // The search stopped short of the requested cell.
)

type MonsterUpdateData struct {
	CurrentPolygonID      uint32           // PE32 +0x000. Map polygon selected by 00421FF0, with 0xDEADFACE before the first lookup.
	DamageCarryBits       uint32           // PE32 +0x004. Binary32 fractional damage carried across hits at 004E2126 and 004E216D.
	DetailedPathCount     uint32           // PE32 +0x008. 0050D279 stores the point count. 0050D4BE clears it on arrival.
	DetailedPathPoints    [32]types.Pointf // PE32 +0x00C. 0050D267 passes this buffer to the detailed path search.
	DetailedPathIndex     uint32           // PE32 +0x10C. 0050D234 resets the cursor. 0050D4E0 stores the chosen point.
	DetailedPathTarget    types.Pointf     // PE32 +0x110. The destination copied by 0050D25E and 0050D26A.
	DetailedPathFrame     uint32           // PE32 +0x118. The build frame stored at 0050D28D.
	DetailedPathStatus    uint32           // PE32 +0x11C. Only the low byte is written at 0050D24A and 0050D281.
	ReservedActionWord120 uint32           // PE32 +0x120. Cleared at 0054C6F9 and transferred in action save v4 at 0052A1CD.
	ReservedActionWord124 uint32           // PE32 +0x124. Cleared at 0054C6FF and transferred in action save v4 at 0052A1DB.
	WaypointCount         uint32           // PE32 +0x128. 0050D2CA stores the number of nodes in the waypoint route.
	Waypoints             [16]*Waypoint    // PE32 +0x12C. Route nodes at 00547F20 and roaming history at 00545B00.
	WaypointIndex         uint32           // PE32 +0x16C. Route cursor at 0050D355 and roaming history cursor at 00545B00.
	WaypointTargetXBits   uint32           // PE32 +0x170. 0050D2B3 saves the waypoint route target X as binary32.
	WaypointTargetYBits   uint32           // PE32 +0x174. 0050D2BC saves the waypoint route target Y as binary32.
	HomeDirection         uint32           // PE32 +0x178. The saved facing direction used by 00512A00.
	HomePosition          types.Pointf     // PE32 +0x17C. The saved destination used by 00512A00.
	HeardSoundID          uint32           // PE32 +0x184. 0050D127 records the selected sound. 00546BEB clears it after ALIVE fails.
	HeardSourceNetCode    uint32           // PE32 +0x188. 0050D149 stores the emitting object's net code.
	HeardSoundX           float32          // PE32 +0x18C. 0050D19A stores the sound's X coordinate.
	HeardSoundY           float32          // PE32 +0x190. 0050D19F stores the sound's Y coordinate.
	HeardSoundFrame       uint32           // PE32 +0x194. 0050D133 stamps the current frame. 00546BFE defers hearing after ALIVE fails.
	HeardSoundScore       uint32           // PE32 +0x198. 0050D139 stores the selected audibility score.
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

	AIStackIndex            int8            // PE32 +0x220. Signed index of the top action, read by 00546862 and 00546A8D.
	AIStackIndexPaddingByte uint8           // PE32 +0x221. Alignment after the byte index read at 0050A02A.
	AIStackIndexPaddingWord uint16          // PE32 +0x222. Alignment before the frame stored at 0050A149.
	ActionResetFrame        uint32          // PE32 +0x224. The action reset records the game frame at 0050A149.
	AIStack                 [24]AIStackItem // PE32 +0x228. 00546ABA indexes 0x18-byte action and condition entries.
	Stamina                 uint8           // 282, 1128; current monster stamina
	SightTargetCount        uint8           // PE32 +0x469. 00528870 increments the retained target count.
	SightTargetCountPadding uint16          // PE32 +0x46A. Alignment after the byte count written at 005285DB.
	SightTargets            [16]*Object     // PE32 +0x46C. Holds hostile units and visible friends. 0052885B appends a pointer.
	CurrentEnemy            *Object         // PE32 +0x4AC. The target selected at 0052869A or 005286BF.
	PreviousEnemyNetCode    uint32          // PE32 +0x4B0. Saved on target loss at 005285CB or a change at 0052841D.
	LastEnemyScanFrame      uint32          // PE32 +0x4B4. 005283D7 stamps the completed circle scan.
	NextEnemyScanFrame      uint32          // PE32 +0x4B8. 005284C5, 00528503, 0052851A and 00528544 schedule the next scan.
	LastSightTraceFrame     uint32          // PE32 +0x4BC. Stamped at 00528295 before periodic traces or after a circle scan at 005283E2.
	PreferredEnemy          *Object         // PE32 +0x4C0. Scripted fight target given priority by 00528648.
	IdleCallbackDelayFrames uint32          // PE32 +0x4C4. 00546873 reads the signed low word as the idle callback delay.
	ScriptLookingForEnemy   ScriptCallback  // PE32 +0x4C8. Function DWORD written at GAME.EXE 005169BC.
	ScriptEnemySighted      ScriptCallback  // PE32 +0x4D0. Function DWORD written at GAME.EXE 005169B1.
	ScriptChangeFocus       ScriptCallback  // PE32 +0x4D8. Function DWORD written at GAME.EXE 005169D2.
	ScriptIsHit             ScriptCallback  // PE32 +0x4E0. Function DWORD written at GAME.EXE 005169DD.
	ScriptRetreat           ScriptCallback  // PE32 +0x4E8. Function DWORD written at GAME.EXE 005169E8.
	ScriptDeath             ScriptCallback  // PE32 +0x4F0. Function DWORD written at GAME.EXE 005169C7.
	ScriptCollision         ScriptCallback  // PE32 +0x4F8. Function DWORD written at GAME.EXE 005169F3.
	ScriptHearEnemy         ScriptCallback  // PE32 +0x500. 0050D184 dispatches the hearing callback.
	ScriptEndOfWaypoint     ScriptCallback  // PE32 +0x508. Function DWORD written at GAME.EXE 00516A09.
	ScriptLostEnemy         ScriptCallback  // PE32 +0x510. Function DWORD written at GAME.EXE 00516A14.
	Aggression              float32         // PE32 +0x518. Active value written by 005159A2.
	ConfiguredAggression    float32         // PE32 +0x51C. Script setter 0051599A and map loader 00529107 preserve the configured value.
	SightRange              float32         // PE32 +0x520. The guard request copies its range at 005156EF.
	FollowRange             float32         // PE32 +0x524. Distance used by the retreat and escort checks at 0054570D and 00546519.
	SpellAimAccuracy        float32         // PE32 +0x528. 005414AA computes aim variance as 1 minus this value.
	NPCStrength             uint32          // PE32 +0x52C. NPC strength is the low byte read by 004FA006.
	NPCSpeedSetting         float32         // PE32 +0x530. 004F02A0 scales it into the NPC's base movement speed.
	RoamFlags               uint32          // PE32 +0x534. The original SetRoamFlag 00515C80 writes the low byte.
	RetreatLevel            float32         // PE32 +0x538. Script setter 00515E3E writes the retreat health threshold.
	UseDefaultRetreatLevel  uint32          // PE32 +0x53C. Low byte 1 selects the definition's retreat level at 00529C9A.
	ResumeLevel             float32         // PE32 +0x540. Script setter 00515ECE writes the resume health threshold.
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
	DialogStartFunc               int32             // PE32 +0x830. Written at GAME.EXE 00548CA7.
	DialogEndFunc                 int32             // PE32 +0x834. Written at GAME.EXE 00548CB4.
	DialogFlags                   byte              // PE32 +0x838. Written at GAME.EXE 00548CBA.
	DialogResult                  byte              // PE32 +0x839. Read at GAME.EXE 00548F56.
	DialogPortraitBuf             [30]byte          // PE32 +0x83A. First 30 bytes of the portrait copied at 00514E63.
	DialogPortraitTailWord        uint32            // PE32 +0x858. The low two bytes finish the portrait name before two padding bytes.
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

func (update *MonsterUpdateData) DetailedPathResult() uint8 {
	return uint8(update.DetailedPathStatus)
}

// SetDetailedPathResult writes the PE32 status byte at +0x11C.
func (update *MonsterUpdateData) SetDetailedPathResult(result uint8) {
	update.DetailedPathStatus = update.DetailedPathStatus&^0xff | uint32(result)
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

func (update *MonsterUpdateData) SetAggression(level float32) {
	update.ConfiguredAggression = level
	update.Aggression = level
}

func (ud *MonsterUpdateData) DialogPortrait() string {
	name := ud.dialogPortraitName_514E63()
	return alloc.GoStringS(name[:])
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

// SetNPCColor_4E4A90 writes a material color and schedules the NPC appearance
// report. GAME.EXE at PE32 file offset 0xE4A90 writes the RGB triplet at
// MonsterUpdateData +0x81C + 3*materialIndex.
func (obj *Object) SetNPCColor_4E4A90(materialIndex byte, color *Color3) {
	monsterUpdate := obj.UpdateDataMonster()
	obj.NeedSync()
	monsterUpdate.Color[materialIndex] = *color
	obj.markSyncField(objectSyncFieldNPCAppearance)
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
	const pendingAppearance = objectSyncFieldNPCAppearance << ObjectSyncPendingShift
	if obj.Class().HasAny(objectAllRecipientSyncClasses) {
		obj.markSyncFieldForAllRecipients(pendingAppearance)
	} else {
		obj.UpdateSyncFlags_4E4500(pendingAppearance, objectSyncFieldNPCAppearance, true)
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
	obj.UnsetXStatus(objectXStatusScriptDialog_548CC0)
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
	obj.SetXStatus(objectXStatusScriptDialog_548CC0)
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
		obj.MonsterPushAction(ai.DEPENDENCY_OBJECT_FARTHER_THAN, ud.MonsterDef.MissileAttackRange, 0, target)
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
		obj.RefreshObjectFriendList_4E8020()
	}
}

func (obj *Object) MonsterStatusEnable(v object.MonsterStatus) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().StatusFlags |= v
		obj.RefreshObjectFriendList_4E8020()
	}
}

func (obj *Object) MonsterStatusDisable(v object.MonsterStatus) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().StatusFlags &^= v
		obj.RefreshObjectFriendList_4E8020()
	}
}

func (obj *Object) SummonSize() int {
	return int(controlledCreatureSize500D50(uint8(obj.ObjSubClass)))
}

// MonsterDef is a monster.bin definition. GAME.EXE 0051717A allocates its
// 0xF8-byte PE32 record, and the descriptor table at 005C3980 (PE32 file offset
// 0x1C3980) specifies the field offsets. Callbacks and Next use native pointers.
type MonsterDef struct {
	ThingName                 [64]byte             // PE32 +0x00. Object type name resolved at 0051752C.
	ExperienceAward           uint32               // PE32 +0x40.
	BaseHealth                uint32               // PE32 +0x44.
	QuestHealth               uint32               // PE32 +0x48.
	SpeedSetting              uint32               // PE32 +0x4C. 0054C50D scales this value by 1/32.
	RetreatHealthRatio        float32              // PE32 +0x50.
	ResumeHealthRatio         float32              // PE32 +0x54.
	FleeRange                 float32              // PE32 +0x58.
	DefaultStatusFlags        object.MonsterStatus // PE32 +0x5C. 0051743F writes the low word.
	RunSpeedMultiplier        float32              // PE32 +0x60.
	MoveSoundFrameA           uint32               // PE32 +0x64.
	MoveSoundFrameB           uint32               // PE32 +0x68.
	MeleeAttackFrame          uint32               // PE32 +0x6C.
	MeleeAttackRange          float32              // PE32 +0x70.
	MeleeAttackDamage         uint32               // PE32 +0x74.
	MeleeAttackImpact         float32              // PE32 +0x78.
	MeleeAttackDamageType     uint32               // PE32 +0x7C.
	MeleeAttackMinDelay       uint32               // PE32 +0x80.
	MeleeAttackMaxDelay       uint32               // PE32 +0x84.
	MeleeAttackPoisonChance   uint32               // PE32 +0x88. 00549690 uses a roll from 1 through 100.
	MeleeAttackPoisonStrength uint32               // PE32 +0x8C.
	MeleeAttackPoisonMax      uint32               // PE32 +0x90.
	MissileThingName          [64]byte             // PE32 +0x94. 00517449 reads the missile type name here.
	MissileAttackRange        float32              // PE32 +0xD4.
	MissileAttackFrame        uint32               // PE32 +0xD8.
	MissileAttackMinDelay     uint32               // PE32 +0xDC.
	MissileAttackMaxDelay     uint32               // PE32 +0xE0.
	DieCallback               unsafe.Pointer       // PE32 +0xE4. Stored at 00549171.
	DeadCallback              unsafe.Pointer       // PE32 +0xE8. Stored at 00549211.
	MeleeStrikeCallback       unsafe.Pointer       // PE32 +0xEC. Stored at 005490D1.
	ThingTypeIndex            uint32               // PE32 +0xF0. Resolved from ThingName at 00517534.
	Next                      *MonsterDef          // PE32 +0xF4. Linked at 005174AC.
}
