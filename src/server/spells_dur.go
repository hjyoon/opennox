package server

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// DurSpell is the native counterpart of the 120-byte GAME.EXE duration record.
// Pointer fields use native width. Offsets refer to the PE32 record.
type DurSpell struct {
	ID                   uint16         // 0, 0
	_                    uint16         // 0, 2
	Spell                uint32         // 1, 4
	Level                uint32         // 2, 8
	Source               *Object        // PE32 offset 0x0C.
	Caster               *Object        // PE32 offset 0x10.
	GlyphCastMode        uint32         // PE32 offset 0x14.
	GlyphAnchor          *Object        // PE32 offset 0x18.
	Pos                  types.Pointf   // 7, 28
	Field36              uint32         // 9, 36
	Field40              uint32         // 10, 40
	Field44              uint32         // 11, 44
	Target               *Object        // PE32 offset 0x30.
	AimPos               types.Pointf   // PE32 offset 0x34. Position passed in the spell acceptance argument.
	StartFrame           uint32         // PE32 offset 0x3C. Frame sampled when the duration record starts.
	InitializationMarker uint32         // PE32 offset 0x40. Initially a frame sample. Firewalk increments it after recording its first position.
	ExpirationFrame      uint32         // PE32 offset 0x44. Expiry check is disabled when this equals StartFrame.
	Field72              int32          // 18, 72
	Field76              uintptr        // 19, 76
	Field80              uint32         // 20, 80
	Field84              uint32         // 21, 84
	StateFlags           uint32         // PE32 offset 0x58. The low byte holds lifecycle and spell-specific flags.
	Create               unsafe.Pointer // 23, 92
	Update               unsafe.Pointer // 24, 96
	Destroy              unsafe.Pointer // 25, 100
	PreviousRayHead      *DurSpell      // PE32 offset 0x68.
	CurrentRayHead       *DurSpell      // PE32 offset 0x6C.
	Prev                 *DurSpell      // 28, 112
	Next                 *DurSpell      // 29, 116
}

func (sp *DurSpell) C() unsafe.Pointer {
	return unsafe.Pointer(sp)
}

type SpellsDuration struct {
	s      *Server
	alloc  alloc.ClassT[DurSpell]
	List   *DurSpell
	lastID uint16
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

func (sp *SpellsDuration) FreeRecursive(p *DurSpell) {
	sp.SpellDurationFreeRecursive4FE980(p)
}

func (sp *SpellsDuration) Add(p *DurSpell) {
	sp.SpellDurationInsert4FED40(p)
}

func (sp *SpellsDuration) Unlink(p *DurSpell) {
	sp.SpellDurationUnlink4FE900(p)
}

// Sub4FEE50 is retained as a source-compatible bool view of the restored
// canonical dword predicate. Production callers use the descriptive method.
func (sp *SpellsDuration) Sub4FEE50(spellID spell.ID, caster *Object) bool {
	return sp.SpellDurationDuplicate4FEE50(int32(spellID), caster) != 0
}

func (sp *SpellsDuration) CancelOffensiveFor(u *Object) {
	sp.SpellDurationCancelOffensive4FF310(u)
}

func (sp *SpellsDuration) CancelFor(sid spell.ID, obj Obj) {
	sp.SpellCancelDurSpell4FEB10(int32(sid), ToObject(obj))
}

func (sp *SpellsDuration) CancelSpell(sd *DurSpell) {
	_ = sp.SpellDurationCancel4FE9D0(sd)
}
