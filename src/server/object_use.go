package server

import (
	"bytes"
	"errors"
	"fmt"
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	RegisterObjectUseParse("ConsumeUse", parseConsumeUseValue_536390)
	RegisterObjectUseParse("ConsumeConfuseUse", parseConsumeUseValue_536390)
	RegisterObjectUseParse("CastUse", parseCastUseSpell_536180)
	RegisterObjectUseParse("EnchantUse", parseEnchantUseParameters_536130)
	RegisterObjectUseParse("PotionUse", parsePotionUseValue_5363C0)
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

// TextString reads the NUL-terminated key from the fixed-width text field.
// A field without a terminator still exceeds the primary-message length limit.
func (d *ReadableUseData) TextString() string {
	text, _, _ := bytes.Cut(d.Text[:], []byte{0})
	return string(text)
}

// Consume, Potion, Cast and Enchant use a literal space as the delimiter.
// Tabs within the resulting fields belong to the token.
func nextUseArgument(args []string) (string, []string) {
	for index, argument := range args {
		if argument != "" {
			return argument, args[index+1:]
		}
	}
	return "", nil
}

func parseUseDecimal(args []string) (int32, error) {
	argument, _ := nextUseArgument(args)
	if argument == "" {
		return 0, errors.New("missing USE value")
	}
	value, _ := ParseCRTDecimal32(argument)
	return value, nil
}

func parseConsumeUseValue_536390(objt *ObjectType, args []string) error {
	value, err := parseUseDecimal(args)
	if err != nil {
		return err
	}
	objt.UseData.AsConsume().Value = value
	return nil
}

func parsePotionUseValue_5363C0(objt *ObjectType, args []string) error {
	value, err := parseUseDecimal(args)
	if err != nil {
		return err
	}
	objt.UseData.AsPotion().Value = value
	return nil
}

func parseCastUseSpell_536180(objt *ObjectType, args []string) error {
	name, _ := nextUseArgument(args)
	if name == "" {
		return errors.New("missing USE spell name")
	}
	objt.UseData.AsCast().Spell = int32(spell.ParseID(name))
	return nil
}

func parseEnchantUseParameters_536130(objt *ObjectType, args []string) error {
	name, remaining := nextUseArgument(args)
	if name == "" {
		return errors.New("missing USE enchantment name")
	}
	use := objt.UseData.AsEnchant()
	id, ok := ParseEnchant(name)
	if !ok {
		use.Enchant = -1
		return fmt.Errorf("unsupported enchant: %q", name)
	}
	use.Enchant = int32(id)
	duration, err := parseUseDecimal(remaining)
	if err != nil {
		return err
	}
	use.Dur = duration
	return nil
}
