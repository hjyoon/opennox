package server

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	// DurationSpellPendingRemoval marks a record for the next cleanup pass.
	// GAME.EXE 004FEA3C sets this bit and 004FEF0C tests it.
	DurationSpellPendingRemoval = 0x01
	// DurationSpellCastFromWand is set by 0052EF6A, 0052F881, and 005315E4.
	// Counterspell tests it at 0052BBFF.
	DurationSpellCastFromWand = 0x02
	// Swap at 00530CAC and Plasma at 0053163F end their update on this bit.
	durationSpellAbortUpdate = 0x20
)

// DurSpell is the native counterpart of the 120-byte GAME.EXE duration record.
// Pointer fields use native width. Offsets refer to the PE32 record.
//
// EffectData0 through EffectData3 form the spell-specific storage at PE32
// offsets 0x48 through 0x57. Firewalk stores two points there, Summon packs
// its effect payload across all four words, and ray spells store state such
// as fractional damage or a facing countdown. The native effect tables
// carry the full-width pointers formerly stored in this area.
type DurSpell struct {
	ID                   uint16         // PE32 offset 0x00. 004FE973 stores the last issued sequence number.
	_                    uint16         // PE32 offset 0x02. Alignment before Spell.
	Spell                uint32         // PE32 offset 0x04. Spell ID.
	Level                uint32         // PE32 offset 0x08. Spell power level.
	Source               *Object        // PE32 offset 0x0C.
	Caster               *Object        // PE32 offset 0x10.
	GlyphCastMode        uint32         // PE32 offset 0x14.
	GlyphAnchor          *Object        // PE32 offset 0x18.
	CastOrigin           types.Pointf   // PE32 offset 0x1C. Caster or Glyph position sampled at creation.
	PlasmaRayTargetPE32  uint32         // PE32 offset 0x24. Original active Plasma ray target at 00531775. Native targets live in the ray table.
	Reserved28           uint32         // PE32 offset 0x28. Preserved word before the effect target.
	Reserved2C           uint32         // PE32 offset 0x2C. Preserved word before the effect target.
	Target               *Object        // PE32 offset 0x30.
	AimPos               types.Pointf   // PE32 offset 0x34. Position passed in the spell acceptance argument.
	StartFrame           uint32         // PE32 offset 0x3C. Frame sampled when the duration record starts.
	InitializationMarker uint32         // PE32 offset 0x40. Initially a frame sample. Firewalk increments it after recording its first position.
	ExpirationFrame      uint32         // PE32 offset 0x44. Expiry check is disabled when this equals StartFrame.
	EffectData0          int32          // PE32 offset 0x48. Shared effect data, including Shield health at 0052F644 and the start of the packed Summon payload.
	EffectData1          uintptr        // PE32 offset 0x4C. Shared effect data, including the Plasma facing countdown at 0053169E.
	EffectData2          uint32         // PE32 offset 0x50. Shared effect data, including the Mana Bomb caster mass snapshot at 0053105D.
	EffectData3          uint32         // PE32 offset 0x54. Shared effect data, including the Mana Bomb detonation marker at 00531222.
	StateFlags           uint32         // PE32 offset 0x58. 004FECD4 clears the low byte when initializing the record.
	Create               unsafe.Pointer // PE32 offset 0x5C. Creation callback.
	Update               unsafe.Pointer // PE32 offset 0x60. Per-frame callback.
	Destroy              unsafe.Pointer // PE32 offset 0x64. Cleanup callback.
	PreviousRayHead      *DurSpell      // PE32 offset 0x68.
	CurrentRayHead       *DurSpell      // PE32 offset 0x6C.
	Prev                 *DurSpell      // PE32 offset 0x70. 004FED4E links the previous record on insertion.
	Next                 *DurSpell      // PE32 offset 0x74. 004FE944 reads the next record.
}

func (sp *DurSpell) C() unsafe.Pointer {
	return unsafe.Pointer(sp)
}

func (record *DurSpell) stateFlagsLowByte() byte {
	return byte(record.StateFlags)
}

func (record *DurSpell) setStateFlagsLowByte(flags byte) {
	record.StateFlags = record.StateFlags&^0xff | uint32(flags)
}

type SpellsDuration struct {
	s                   *Server
	recordPool_753950   alloc.ClassT[DurSpell] // GAME.EXE 004FE86B stores the duration-record allocation class.
	ListHead_753954     *DurSpell              // GAME.EXE 004FED61 publishes the first record, including pending removals.
	lastIssuedID_753958 uint16                 // GAME.EXE 004FE96C stores the last issued 16-bit ID.
}

func (sp *SpellsDuration) init(s *Server) {
	sp.s = s
}

func (sp *SpellsDuration) Init() bool {
	return sp.SpellCreateDurations4FE850() != 0
}

func (sp *SpellsDuration) Free() {
	sp.SpellFreeDurations4FE880()
}

func (sp *SpellsDuration) NewRaw() *DurSpell {
	return sp.SpellDurationNew4FE950()
}

func (sp *SpellsDuration) PrependChainLightningRay_52FFD0(record *DurSpell, from, to *Object) {
	ray := sp.NewRaw()
	if ray == nil {
		return
	}
	ray.Target = to
	ray.Caster = from
	ray.Spell = uint32(spell.SPELL_CHAIN_LIGHTNING_BOLT)
	ray.CurrentRayHead = nil
	ray.PreviousRayHead = nil
	ray.Prev = nil
	ray.Next = record.CurrentRayHead
	if next := record.CurrentRayHead; next != nil {
		next.Prev = ray
	}
	record.CurrentRayHead = ray
}

func (sp *SpellsDuration) FreeRecursive(record *DurSpell) {
	sp.SpellDurationFreeRecursive4FE980(record)
}

func (sp *SpellsDuration) Add(record *DurSpell) {
	sp.SpellDurationInsert4FED40(record)
}

func (sp *SpellsDuration) Unlink(record *DurSpell) {
	sp.SpellDurationUnlink4FE900(record)
}

// Sub4FEE50 provides the boolean view of the original 004FEE50 predicate.
//
// Deprecated: Use SpellDurationDuplicate4FEE50.
func (sp *SpellsDuration) Sub4FEE50(spellID spell.ID, caster *Object) bool {
	return sp.SpellDurationDuplicate4FEE50(int32(spellID), caster) != 0
}

func (sp *SpellsDuration) CancelOffensiveFor(caster *Object) {
	sp.SpellDurationCancelOffensive4FF310(caster)
}

func (sp *SpellsDuration) CancelFor(spellID spell.ID, caster Obj) {
	sp.SpellCancelDurSpell4FEB10(int32(spellID), ToObject(caster))
}

func (sp *SpellsDuration) CancelSpell(record *DurSpell) {
	_ = sp.SpellDurationCancel4FE9D0(record)
}
