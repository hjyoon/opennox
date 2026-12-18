package server

import (
	"fmt"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	RegisterObjectUseParse("ConsumeUse", parseUseConsume)
	RegisterObjectUseParse("ConsumeConfuseUse", parseUseConsume)
	RegisterObjectUseParse("CastUse", parseUseCast)
	RegisterObjectUseParse("EnchantUse", parseUseEnchant)
	RegisterObjectUseParse("PotionUse", parseUsePotion)
}

// UseByNetCode53F8E0 checks the callback slot before the save-loading gate,
// then resolves the live callback and returns its signed DWORD result.
func (s *Server) UseByNetCode53F8E0(owner, item *Object) int32 {
	if item == nil || item.Use.Ptr == nil || s.Players.IsPlayerSaveLoading_419E60(owner) {
		return 1
	}
	use := objUse.Get(item.Use.Ptr)
	if use == nil {
		return 1
	}
	return use(owner, item)
}

type UseData interface {
	UseDataPtr() unsafe.Pointer
}

func useDataPtrAs[T any, P interface {
	*T
	UseData
}](p UseDataPtr) P {
	if alloc.IsDead(p.Ptr) {
		panic("object already deleted")
	}
	return (*T)(p.Ptr)
}

type UseDataPtr struct {
	Ptr unsafe.Pointer
}

// Free releases an owned use record. A live Object's field is a view of its
// instance data. The object pool releases that object's allocation.
func (p *UseDataPtr) Free() {
	if p.Ptr != nil {
		alloc.FreePtr(p.Ptr)
		p.Ptr = nil
	}
}

func (p *UseDataPtr) SetPtr(ptr unsafe.Pointer) {
	if ptr == nil {
		p.Free()
		return
	}
	if p.Ptr != ptr {
		p.Free()
	}
	p.Ptr = ptr
}

func (p *UseDataPtr) Set(data UseData) {
	if data == nil {
		p.SetPtr(nil)
		return
	}
	p.SetPtr(data.UseDataPtr())
}

func (p UseDataPtr) AsCast() *CastUseData {
	return useDataPtrAs[CastUseData](p)
}

func (p UseDataPtr) AsPotion() *PotionUseData {
	return useDataPtrAs[PotionUseData](p)
}

func (p UseDataPtr) AsAmmo() *AmmoUseData {
	return useDataPtrAs[AmmoUseData](p)
}

func (p UseDataPtr) AsBow() *BowUseData {
	return useDataPtrAs[BowUseData](p)
}

func (p UseDataPtr) AsConsume() *ConsumeUseData {
	return useDataPtrAs[ConsumeUseData](p)
}

func (p UseDataPtr) AsEnchant() *EnchantUseData {
	return useDataPtrAs[EnchantUseData](p)
}

func (p UseDataPtr) AsSpellReward() *SpellRewardUseData {
	return useDataPtrAs[SpellRewardUseData](p)
}

func (p UseDataPtr) AsAbilityReward() *AbilityRewardUseData {
	return useDataPtrAs[AbilityRewardUseData](p)
}

func (p UseDataPtr) AsFieldGuide() *FieldGuideUseData {
	return useDataPtrAs[FieldGuideUseData](p)
}

func (p UseDataPtr) AsWand() *WandUseData {
	return useDataPtrAs[WandUseData](p)
}

func (p UseDataPtr) AsReadable() *ReadableUseData {
	return useDataPtrAs[ReadableUseData](p)
}

type ConsumeUseData struct {
	Value int32
}

func (d *ConsumeUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

type PotionUseData struct {
	Value int32
}

func (d *PotionUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// AmmoUseData is the three-byte AmmoUse record found at Object.UseData (PE32 +0x2E0).
// Both charge bytes wrap on pickup. 004F3BAC skips a merge when the destination has infinite ammo.
type AmmoUseData struct {
	CapacityOrReloadCount uint8 // PE32 +0x00, capacity at 004F3BB9 and reload at 00539BED.
	RemainingCharges      uint8 // PE32 +0x01, updated on firing at 00539EC8.
	InfiniteAmmo          uint8 // PE32 +0x02, value 1 permits firing with zero charges at 00539C8E.
}

func (d *AmmoUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// BowUseData is the one-byte BowUse record from GAME.EXE 005C8DD8.
type BowUseData struct {
	ReloadCount uint8 // PE32 +0x00. Read and decremented in 00539BD0.
}

func (d *BowUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

type CastUseData struct {
	Spell int32
}

func (d *CastUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

type EnchantUseData struct {
	Enchant int32
	Dur     int32
}

func (d *EnchantUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

type SpellRewardUseData struct {
	Spell byte
}

func (d *SpellRewardUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

type AbilityRewardUseData struct {
	Ability byte
}

func (d *AbilityRewardUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

type FieldGuideUseData struct {
	CreatureBuf [64]byte
}

func (d *FieldGuideUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

func (d *FieldGuideUseData) Creature() string {
	return alloc.GoStringS(d.CreatureBuf[:])
}

func (d *FieldGuideUseData) SetCreature(name string) {
	alloc.StrCopyZero(d.CreatureBuf[:], name)
}

// WandUseData is the exact fixed-width 116-byte payload shared by WandUse
// and WandCastUse. The record contains no native pointers, so these offsets
// are identical on every supported architecture.
type WandUseData struct {
	Kind           uint32
	ProjectileName [80]byte
	ProjectileType uint32
	Sound          uint32
	Spell          uint32
	Flags          uint32
	Cooldown       uint32
	LastUsed       uint32
	Charge         uint8
	MaxCharge      uint8
	Reserved       [2]uint8
	Progress       uint32
}

// WandCooldownFrames5361B0 models the startup x87 quotient and the low
// DWORD returned by the signed QWORD conversion in GAME.EXE 00536224.
func WandCooldownFrames5361B0(fps uint32, shotsPerSecond float64) uint32 {
	frames := monsterMoveForceDivChop53_50D581(float64(fps), shotsPerSecond)
	return uint32(x87TruncSignedQwordLow566DCC(frames))
}

func (d *WandUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

func (d *WandUseData) Projectile() string {
	return alloc.GoStringS(d.ProjectileName[:])
}

var (
	_ = [1]struct{}{}[116-unsafe.Sizeof(WandUseData{})]
	_ = [1]struct{}{}[4-unsafe.Offsetof(WandUseData{}.ProjectileName)]
	_ = [1]struct{}{}[84-unsafe.Offsetof(WandUseData{}.ProjectileType)]
	_ = [1]struct{}{}[88-unsafe.Offsetof(WandUseData{}.Sound)]
	_ = [1]struct{}{}[92-unsafe.Offsetof(WandUseData{}.Spell)]
	_ = [1]struct{}{}[96-unsafe.Offsetof(WandUseData{}.Flags)]
	_ = [1]struct{}{}[100-unsafe.Offsetof(WandUseData{}.Cooldown)]
	_ = [1]struct{}{}[104-unsafe.Offsetof(WandUseData{}.LastUsed)]
	_ = [1]struct{}{}[108-unsafe.Offsetof(WandUseData{}.Charge)]
	_ = [1]struct{}{}[109-unsafe.Offsetof(WandUseData{}.MaxCharge)]
	_ = [1]struct{}{}[112-unsafe.Offsetof(WandUseData{}.Progress)]
)

// ReadableUseData is the exact 260-byte payload consumed by GAME.EXE
// ReadableXfer 004F4AB0. Text is a NUL-terminated byte sequence and the
// trailing dword is cleared after a successful map-object read.
type ReadableUseData struct {
	Text               [256]byte
	TransientReadState uint32
}

func (d *ReadableUseData) UseDataPtr() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// TextString reads the same NUL-terminated sequence passed by ReadUse to the
// legacy primary-message service. Valid readable data always terminates within
// Text; keeping pointer-style termination here preserves the original call.
func (d *ReadableUseData) TextString() string {
	return alloc.GoString(&d.Text[0])
}

func parseUseConsume(objt *ObjectType, args []string) error {
	use := objt.UseData.AsConsume()
	var s string
	if len(args) != 0 {
		s = args[0]
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	use.Value = int32(v)
	return nil
}

func parseUsePotion(objt *ObjectType, args []string) error {
	use := objt.UseData.AsPotion()
	var s string
	if len(args) != 0 {
		s = args[0]
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	use.Value = int32(v)
	return nil
}

func parseUseCast(objt *ObjectType, args []string) error {
	use := objt.UseData.AsCast()
	var s string
	if len(args) != 0 {
		s = args[0]
	}
	ind := spell.ParseID(s)
	if ind <= 0 {
		return fmt.Errorf("unsupported spell: %q", s)
	}
	use.Spell = int32(ind)
	return nil
}

func parseUseEnchant(objt *ObjectType, args []string) error {
	use := objt.UseData.AsEnchant()
	var s1, s2 string
	if len(args) >= 1 {
		s1 = args[0]
	}
	if len(args) >= 2 {
		s2 = args[1]
	}
	id, ok := ParseEnchant(s1)
	if !ok {
		return fmt.Errorf("unsupported enchant: %q", s1)
	}
	use.Enchant = int32(id)

	dur, err := strconv.Atoi(s2)
	if err != nil {
		return err
	}
	use.Dur = int32(dur)
	return nil
}
