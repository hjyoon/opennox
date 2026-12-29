package server

import (
	"fmt"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/modifiers"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	registerObjectInitRecord[ModifierInitData]("ModifierInit", nil)
}

type ModifierInitData struct {
	Modifiers    [4]*ModifierEff // PE32 +0x00. 004E49B5 scans these four slots.
	TrailingWord uint32          // PE32 +0x10. 004E4A0C copies this DWORD with the four slots.
}

// MaterialModifierSlot selects the descriptor at PE32 +0x04.
const MaterialModifierSlot = 1

// ItemHasMaterial7Modifier4133D0 uses the item's owning server for its lookup.
func ItemHasMaterial7Modifier4133D0(item *Object) bool {
	s := item.Server()
	return s != nil && s.Modif.ItemHasMaterial7Modifier_4133D0(item)
}

// ItemHasMaterial7Modifier_4133D0 resolves the cached descriptor at PE32
// 00611C78 before checking the item class and then compares the material slot
// by identity. A missing definition leaves the cache eligible for a retry.
func (s *serverModifiers) ItemHasMaterial7Modifier_4133D0(item *Object) bool {
	if item == nil {
		return false
	}
	effect := s.material7Effect_611C78
	if effect == nil {
		effect = s.ModifierEffectByIndex_413330(s.ModifierEffectIndexByName_413290("Material7"))
		s.material7Effect_611C78 = effect
	}
	if !item.Class().HasAny(object.ClassFlag|object.ClassWeapon|object.ClassArmor|object.ClassWand) ||
		item.InitData == nil {
		return false
	}
	return item.InitDataModifier().Modifiers[MaterialModifierSlot] == effect
}

func (p *ModifierInitData) HasModifiers() bool {
	for _, mod := range p.Modifiers {
		if mod != nil {
			return true
		}
	}
	return false
}

var (
	modDamageEffects = make(map[string]modifierEffectRegistration)
	modDefendEffects = make(map[string]modifierEffectRegistration)
	modUpdateEffects = make(map[string]modifierEffectRegistration)
	modEngageEffects = make(map[string]modifierEffectRegistration)

	modNativeDamageEffects = make(map[unsafe.Pointer]ModifierAttackFunc)
	modNativeUpdateEffects = make(map[unsafe.Pointer]func(*ModifierEff, *Object))
	modNativeEngageEffects = make(map[unsafe.Pointer]func(*ModifierEff, *Object, *Object))
)

func registerModifierEffect(registry map[string]modifierEffectRegistration, name string, callback unsafe.Pointer, parse ModifierParseFunc) {
	if _, ok := registry[name]; ok {
		panic("already registered")
	}
	registry[name] = modifierEffectRegistration{Callback: callback, Parse: parse}
}

func RegisterModifDamageEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc) {
	registerModifierEffect(modDamageEffects, name, fnc, parse)
}

type ModifierAttackFunc func(effect *ModifierEff, item, owner, target *Object, context unsafe.Pointer)

// RegisterNativeModifDamageEffect retains the published callback address
// and supplies a Go call for effects that only use the modifier and context.
func RegisterNativeModifDamageEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc, apply func(*ModifierEff, unsafe.Pointer)) {
	if apply == nil {
		RegisterNativeModifAttackEffect(name, fnc, parse, nil)
		return
	}
	RegisterNativeModifAttackEffect(name, fnc, parse, func(effect *ModifierEff, _, _, _ *Object, context unsafe.Pointer) {
		apply(effect, context)
	})
}

// RegisterNativeModifAttackEffect associates a published C identity with a Go attack callback.
func RegisterNativeModifAttackEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc, apply ModifierAttackFunc) {
	RegisterModifDamageEffect(name, fnc, parse)
	modNativeDamageEffects[fnc] = apply
}

// CallModifierAttackEffect invokes a modifier with the game's attack context.
func CallModifierAttackEffect(fnc unsafe.Pointer, effect *ModifierEff, item, owner, target *Object, context unsafe.Pointer) {
	if apply := modNativeDamageEffects[fnc]; apply != nil {
		apply(effect, item, owner, target, context)
		return
	}
	callForeignModifierAttackEffect(fnc, effect, item, owner, target, context)
}

func RegisterModifDefendEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc) {
	registerModifierEffect(modDefendEffects, name, fnc, parse)
}

func RegisterModifUpdateEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc) {
	registerModifierEffect(modUpdateEffects, name, fnc, parse)
}

// RegisterNativeModifUpdateEffect keeps the C identity for a Go item update.
func RegisterNativeModifUpdateEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc, apply func(effect *ModifierEff, item *Object)) {
	RegisterModifUpdateEffect(name, fnc, parse)
	modNativeUpdateEffects[fnc] = apply
}

func callModifierUpdateEffect(fnc unsafe.Pointer, effect *ModifierEff, item *Object) {
	if apply := modNativeUpdateEffects[fnc]; apply != nil {
		apply(effect, item)
		return
	}
	callForeignModifierUpdateEffect(fnc, effect, item)
}

func RegisterModifEngageEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc) {
	registerModifierEffect(modEngageEffects, name, fnc, parse)
}

// RegisterNativeModifEngageEffect keeps the C identity for a Go equipment effect.
func RegisterNativeModifEngageEffect(name string, fnc unsafe.Pointer, parse ModifierParseFunc, apply func(effect *ModifierEff, owner, item *Object)) {
	RegisterModifEngageEffect(name, fnc, parse)
	modNativeEngageEffects[fnc] = apply
}

func callModifierEngageEffect(fnc unsafe.Pointer, effect *ModifierEff, owner, item *Object) {
	if apply := modNativeEngageEffects[fnc]; apply != nil {
		apply(effect, owner, item)
		return
	}
	callForeignModifierEngageEffect(fnc, effect, owner, item)
}

type serverModifiers struct {
	material7Effect_611C78           *ModifierEff // Cached descriptor at PE32 00611C78.
	strings                          *strman.StringManager
	effectsByCategory_611C54         [3]*ModifierEff // PE32 globals 00611C54, 00611C58, and 00611C5C hold effectiveness, material, and enchantment.
	descriptions                     map[**uint16]*modifierDescription
	nextEffectIndex_611C60           uint32    // 00611C60 is incremented at 00412B47.
	WeaponDefinitions_611C64         *Modifier // Head loaded at 00413250.
	ArmorDefinitions_611C6C          *Modifier // Head loaded at 00413270.
	Colors                           [3][32]types.RGB
	equipmentTypeIndicesReady_611C74 bool // Ready flag stored at 0041323F.
	boltDamageArcherType4EF1E0       uint32
	teamBaseTypeInd4E4990            uint32
}

type modifierDescription struct {
	id       strman.ID
	variants map[string]*uint16
}

// Material7CacheCell4133D0 is a typed native pointer cell owned by this server.
// Both gameplay and the raw caller retry resolution while this cell is nil.
func (s *serverModifiers) Material7CacheCell4133D0() **ModifierEff {
	return &s.material7Effect_611C78
}

func (s *serverModifiers) init(sm *strman.StringManager) {
	s.strings = sm
}

func (s *serverModifiers) setLocalizedDescription(dst **uint16, key string) {
	if key == "" {
		return
	}
	if s.descriptions == nil {
		s.descriptions = make(map[**uint16]*modifierDescription)
	}
	id := strman.ID(key)
	s.descriptions[dst] = &modifierDescription{id: id}
	*dst, _ = alloc.CString16(s.strings.GetStringInFile(id, "Modifier.c"))
}

func (s *serverModifiers) RefreshLocalizedText() {
	for dst, desc := range s.descriptions {
		text := s.strings.GetStringInFile(desc.id, "Modifier.c")
		current := alloc.GoString16(*dst)
		if text == current {
			continue
		}
		// Keep pointers returned to native callers valid until the modifier is freed.
		if desc.variants == nil {
			desc.variants = map[string]*uint16{current: *dst}
		}
		ptr := desc.variants[text]
		if ptr == nil {
			ptr, _ = alloc.CString16(text)
			desc.variants[text] = ptr
		}
		*dst = ptr
	}
}

func (s *serverModifiers) initColors() {
	for i := range len(s.Colors[0]) {
		name := fmt.Sprintf("UserColor%d", i+1)
		for m := s.effectsByCategory_611C54[2]; m != nil; m = m.Next() {
			if name == m.Name() {
				s.Colors[0][i] = m.Color
				break
			}
		}
	}
	copy(s.Colors[1][:], modColorsOne[:])
	copy(s.Colors[2][:], modColorsTwo[:])
}

func (s *Server) InitEquipmentTypeIndices_4131A0() {
	if s.Modif.equipmentTypeIndicesReady_611C74 {
		return
	}
	for definition := s.Modif.WeaponDefinitions_611C64; definition != nil; definition = definition.Next {
		var typeIndex int
		if noxflags.HasGame(noxflags.GameHost | noxflags.GameMapEditor) {
			typeIndex = s.Types.IndByID(definition.Name())
		} else {
			if !noxflags.HasGame(noxflags.GameClient) {
				return
			}
			typeIndex = s.Types.ClientTypeByID(definition.Name())
		}
		definition.TypeInd = uint32(typeIndex)
	}
	for definition := s.Modif.ArmorDefinitions_611C6C; definition != nil; definition = definition.Next {
		var typeIndex int
		if noxflags.HasGame(noxflags.GameHost | noxflags.GameMapEditor) {
			typeIndex = s.Types.IndByID(definition.Name())
		} else {
			if !noxflags.HasGame(noxflags.GameClient) {
				return
			}
			typeIndex = s.Types.ClientTypeByID(definition.Name())
		}
		definition.TypeInd = uint32(typeIndex)
	}
	s.Modif.equipmentTypeIndicesReady_611C74 = true
}

type Modifier struct {
	NamePtr                   *byte        // PE32 offset 0. Definition name stored at 00412DD4.
	TypeInd                   uint32       // PE32 offset 4. Object type index stored at 004131EA and 00413232.
	DescriptionPtr            *uint16      // PE32 offset 8.
	Colors                    [8]types.RGB // PE32 offset 12. Configured equipment colors.
	EffectivenessIndex        int32        // PE32 offset 36. One-based effectiveness color slot. A missing slot uses -1.
	MaterialIndex             int32        // PE32 offset 40. One-based material color slot.
	PrimaryEnchantmentIndex   int32        // PE32 offset 44. One-based primary enchantment color slot.
	SecondaryEnchantmentIndex int32        // PE32 offset 48. One-based secondary enchantment color slot.
	Durability                uint32       // PE32 offset 52. Configured durability stored at 00411F0F.
	ReservedAfterDurability   uint32       // PE32 +0x38. The equipment parser table at 0058DFB8 has no setter for this word.
	RequiredStrength          uint16       // PE32 +0x3C. 00411F5F stores one WORD.
	AllowedClassMask          byte         // PE32 +0x3E. 00411EB1 stores the class mask.
	ClassMaskPadding          byte         // PE32 +0x3F. Padding before the coefficient at +0x40.
	DamageCoefficientOrArmor  float32      // PE32 +0x40. Written by 00412004 and 004120F4.
	Range                     float32      // PE32 +0x44. Written by 004120A4.
	MinimumDamage             uint16       // PE32 +0x48. 00411FAF stores one WORD.
	MinimumDamagePadding      uint16       // PE32 +0x4A. Padding before the damage type at +0x4C.
	DamageType                uint32       // PE32 +0x4C. Written by 00412057.
	Next                      *Modifier    // PE32 offset 80. Next definition linked at 00412D98.
	Prev                      *Modifier    // PE32 offset 84. Previous definition linked at 00412DA4.
}

func (p *Modifier) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *Modifier) Name() string {
	return alloc.GoString(p.NamePtr)
}

func (p *Modifier) Index() int {
	return int(p.TypeInd)
}

func (p *Modifier) Desc() string {
	return alloc.GoString16(p.DescriptionPtr)
}

// Description16 exposes the native UTF-16 description pointer used by the
// legacy item-name and tooltip contracts without assuming a Win32 offset.
func (p *Modifier) Description16() *uint16 {
	return p.DescriptionPtr
}

func (p *Modifier) ColorIndexes() *[4]int32 {
	return (*[4]int32)(unsafe.Pointer(&p.EffectivenessIndex))
}

type ModifierEffFnc struct {
	Callback unsafe.Pointer // Offset 0 within the PE32 effect callback.
	FloatArg float32        // Offset 4 within the PE32 effect callback.
	IntArg   int32          // Offset 8 within the PE32 effect callback.
}

type ModifierEff struct { // obj_412ae0_t
	name                 *byte          // PE32 offset 0. Effect name stored at 00412B76.
	index                uint32         // PE32 offset 4. Index assigned at 00412B3C.
	description          *uint16        // PE32 offset 8.
	secondaryDescription *uint16        // PE32 offset 12.
	identifyDescription  *uint16        // PE32 offset 16.
	PriceBonus           int32          // PE32 offset 20. Bonus added to the item price at 0050E4EF.
	Color                types.RGB      // PE32 offset 24.
	_                    byte           // PE32 offset 27.
	AllowedWeaponMask    uint32         // PE32 offset 28.
	AllowedArmorMask     uint32         // PE32 offset 32.
	AllowedSlotMask      uint32         // PE32 offset 36.
	Attack               ModifierEffFnc // PE32 offset 40.
	AttackPreHit         ModifierEffFnc // PE32 offset 52.
	AttackPreDamage      ModifierEffFnc // PE32 offset 64.
	Defend               ModifierEffFnc // PE32 offset 76.
	DefendCollide        ModifierEffFnc // PE32 offset 88.
	Update               ModifierEffFnc // PE32 offset 100.
	Engage               unsafe.Pointer // PE32 offset 112.
	Disengage            unsafe.Pointer // PE32 offset 116.
	EngageFloatArg       float32        // PE32 offset 120.
	EngageIntArg         int32          // PE32 offset 124.
	DisengageFloatArg    float32        // PE32 offset 128.
	DisengageIntArg      int32          // PE32 offset 132.
	next                 *ModifierEff   // PE32 offset 136. Next effect in its category linked by 00412C60.
	prev                 *ModifierEff   // PE32 offset 140. Previous effect in its category linked at 00412C7C.
}

func (p *ModifierEff) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *ModifierEff) Name() string {
	return alloc.GoString(p.name)
}

func (p *ModifierEff) Index() int {
	return int(p.index)
}

func (p *ModifierEff) Desc() string {
	return alloc.GoString16(p.description)
}

// Description16 exposes the primary native UTF-16 modifier description.
func (p *ModifierEff) Description16() *uint16 {
	return p.description
}

// SecondaryDescription16 exposes the secondary suffix selected by GAME.EXE
// 004BF050 for modifier slot three; it is not the identification description.
func (p *ModifierEff) SecondaryDescription16() *uint16 {
	return p.secondaryDescription
}

// IdentificationDescription16 exposes the native UTF-16 identification
// suffix. GAME.EXE 004E77E0 uses this field only for modifier slot three.
func (p *ModifierEff) IdentificationDescription16() *uint16 {
	return p.identifyDescription
}

func (p *ModifierEff) Next() *ModifierEff {
	return p.next
}

func (p *ModifierEff) CallUpdateNil(obj *Object) {
	if p.Update.Callback != nil {
		callModifierUpdateEffect(p.Update.Callback, p, obj)
	}
}

func modParseBitList(table []string, arr []string) (uint32, error) {
	val := uint32(0)
	for _, s := range arr {
		ind := -1
		s = strings.ToUpper(s)
		for i, t := range table {
			if strings.ToUpper(t) == s {
				ind = i
				break
			}
		}
		if ind < 0 {
			return val, fmt.Errorf("unsupported list item: %q", s)
		}
		val |= 1 << ind
	}
	return val, nil
}

func modParseAllowed(table map[string]uint32, l modifiers.AllowList) (uint32, error) {
	if l.Base == "" && len(l.Terms) == 0 {
		return 0, nil
	}
	val, ok := table[strings.ToUpper(l.Base)]
	if !ok {
		return 0, fmt.Errorf("unsupported allow list: %q", l.Base)
	}
	for _, t := range l.Terms {
		v, ok := table[strings.ToUpper(t.Val)]
		if !ok {
			return val, fmt.Errorf("unsupported allow list: %q", t.Val)
		}
		if t.Add {
			val |= v
		} else {
			val &^= v
		}
	}
	return val, nil
}

// loadEquipmentDefinitions_412D40 reads the record shared by the original
// weapon parser at 00412D40 and armor parser at 00412ED0.
func (s *serverModifiers) loadEquipmentDefinitions_412D40(listHead **Modifier, records []modifiers.WeaponOrArmor) error {
	for _, record := range records {
		definition, _ := alloc.New(Modifier{})
		definition.Prev = nil
		definition.Next = *listHead
		if *listHead != nil {
			(*listHead).Prev = definition
		}
		*listHead = definition
		definition.NamePtr, _ = alloc.CString(record.Name)
		s.setLocalizedDescription(&definition.DescriptionPtr, record.Desc)
		for colorIndex := range definition.Colors {
			definition.Colors[colorIndex] = types.RGB{R: 0xff, G: 0xff, B: 0xff}
		}
		for colorIndex, colorSlot := range record.Colors {
			rgb := colorSlot.Color
			definition.Colors[colorIndex+1] = types.RGB{R: byte(rgb.R), G: byte(rgb.G), B: byte(rgb.B)}
		}
		if record.Effectiveness >= 0 {
			definition.EffectivenessIndex = int32(record.Effectiveness) + 1
		} else {
			definition.EffectivenessIndex = -1
		}
		if record.Material >= 0 {
			definition.MaterialIndex = int32(record.Material) + 1
		} else {
			definition.MaterialIndex = -1
		}
		if record.PriEnchant >= 0 {
			definition.PrimaryEnchantmentIndex = int32(record.PriEnchant) + 1
		} else {
			definition.PrimaryEnchantmentIndex = -1
		}
		if record.SecondEnchant >= 0 {
			definition.SecondaryEnchantmentIndex = int32(record.SecondEnchant) + 1
		} else {
			definition.SecondaryEnchantmentIndex = -1
		}
		var err error
		classMask, err := modParseBitList([]string{"Warrior", "Wizard", "Conjurer"}, record.Class)
		if err != nil {
			return err
		}
		definition.AllowedClassMask = byte(classMask)
		definition.Durability = uint32(record.Durability)
		definition.RequiredStrength = uint16(record.ReqStrength)
		definition.MinimumDamage = uint16(record.DamageMin)
		damageType, _ := object.ParseDamageType(record.DamageType)
		definition.DamageType = uint32(damageType)
		definition.Range = float32(record.Range)
		if record.DamageCoeff != 0 {
			definition.DamageCoefficientOrArmor = float32(record.DamageCoeff)
		} else {
			definition.DamageCoefficientOrArmor = float32(record.Armor)
		}
	}
	return nil
}

func (s *serverModifiers) loadModifierEffectDefinitions_412AE0(category int, records []modifiers.Effect) error {
	for _, record := range records {
		definition, _ := alloc.New(ModifierEff{})
		definition.index = s.nextEffectIndex_611C60
		s.nextEffectIndex_611C60++

		definition.prev = nil
		definition.next = s.effectsByCategory_611C54[category]
		if s.effectsByCategory_611C54[category] != nil {
			s.effectsByCategory_611C54[category].prev = definition
		}
		s.effectsByCategory_611C54[category] = definition

		definition.name, _ = alloc.CString(record.Name)
		primary := record.Desc
		if primary == "" {
			primary = record.PriDesc
		}
		s.setLocalizedDescription(&definition.description, primary)
		s.setLocalizedDescription(&definition.secondaryDescription, record.SecondDesc)
		s.setLocalizedDescription(&definition.identifyDescription, record.IdentifyDesc)
		definition.PriceBonus = int32(record.Price)
		definition.Color = types.RGB{R: byte(record.Color.R), G: byte(record.Color.G), B: byte(record.Color.B)}
		for _, callback := range []struct {
			text       string
			table      map[string]modifierEffectRegistration
			address    *unsafe.Pointer
			floatArg   *float32
			intArg     *int32
			expression string
		}{
			{"damage", modDamageEffects, &definition.Attack.Callback, &definition.Attack.FloatArg, &definition.Attack.IntArg, record.Attack},
			{"damage", modDamageEffects, &definition.AttackPreHit.Callback, &definition.AttackPreHit.FloatArg, &definition.AttackPreHit.IntArg, record.AttackPreHit},
			{"damage", modDamageEffects, &definition.AttackPreDamage.Callback, &definition.AttackPreDamage.FloatArg, &definition.AttackPreDamage.IntArg, record.AttackPreDamage},
			{"defend", modDefendEffects, &definition.Defend.Callback, &definition.Defend.FloatArg, &definition.Defend.IntArg, record.Defend},
			{"defend", modDefendEffects, &definition.DefendCollide.Callback, &definition.DefendCollide.FloatArg, &definition.DefendCollide.IntArg, record.DefendCollide},
			{"update", modUpdateEffects, &definition.Update.Callback, &definition.Update.FloatArg, &definition.Update.IntArg, record.Update},
			{"engage", modEngageEffects, &definition.Engage, &definition.EngageFloatArg, &definition.EngageIntArg, record.Engage},
			{"engage", modEngageEffects, &definition.Disengage, &definition.DisengageFloatArg, &definition.DisengageIntArg, record.Disengage},
		} {
			if err := parseModifierEffectExpression(callback.text, callback.table, definition, ModParseTarg{callback.address, callback.floatArg, callback.intArg}, callback.expression); err != nil {
				return err
			}
		}
		var err error
		definition.AllowedWeaponMask, err = modParseAllowed(modAllowList, record.AllowWeapons)
		if err != nil {
			return err
		}
		definition.AllowedArmorMask, err = modParseAllowed(modAllowList, record.AllowArmor)
		if err != nil {
			return err
		}
		definition.AllowedSlotMask, err = modParseBitList([]string{"PRIMARY", "SECONDARY"}, record.AllowPos)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *serverModifiers) LoadModifierDefinitions_412930(fileName string) error {
	s.material7Effect_611C78 = nil
	s.effectsByCategory_611C54[0] = nil
	s.effectsByCategory_611C54[1] = nil
	s.effectsByCategory_611C54[2] = nil
	s.nextEffectIndex_611C60 = 0
	s.WeaponDefinitions_611C64 = nil
	s.ArmorDefinitions_611C6C = nil
	definitions, err := modifiers.ReadFile(datapath.Data(fileName))
	if err != nil {
		return err
	}
	if err := s.loadEquipmentDefinitions_412D40(&s.WeaponDefinitions_611C64, definitions.Weapons); err != nil {
		return err
	}
	if err := s.loadEquipmentDefinitions_412D40(&s.ArmorDefinitions_611C6C, definitions.Armor); err != nil {
		return err
	}
	if err := s.loadModifierEffectDefinitions_412AE0(0, definitions.Effectiveness); err != nil {
		return err
	}
	if err := s.loadModifierEffectDefinitions_412AE0(1, definitions.Materials); err != nil {
		return err
	}
	if err := s.loadModifierEffectDefinitions_412AE0(2, definitions.Enchants); err != nil {
		return err
	}
	effectCount := 0
	for category := 0; category < 3; category++ {
		for effect := s.effectsByCategory_611C54[category]; effect != nil; effect = effect.next {
			effectCount++
		}
	}
	s.initColors()
	return nil
}

func (s *serverModifiers) ListByType(category int) *ModifierEff {
	return s.effectsByCategory_611C54[category]
}

func (s *serverModifiers) ModifierEffectByIndex_413330(effectIndex int) *ModifierEff {
	if effectIndex == math.MaxUint8 {
		return nil
	}
	for _, head := range s.effectsByCategory_611C54 {
		for effect := head; effect != nil; effect = effect.next {
			if effect.index == uint32(effectIndex) {
				return effect
			}
		}
	}
	return nil
}

func (s *serverModifiers) ModifierEffectIndexByName_413290(name string) int {
	if name == "" {
		return math.MaxUint8
	}
	for _, head := range s.effectsByCategory_611C54 {
		for effect := head; effect != nil; effect = effect.next {
			if alloc.GoString(effect.name) == name {
				return int(effect.index)
			}
		}
	}
	return math.MaxUint8
}

func (s *serverModifiers) WeaponDefinitionByType_413250(typeIndex int) *Modifier {
	for definition := s.WeaponDefinitions_611C64; definition != nil; definition = definition.Next {
		if definition.TypeInd == uint32(typeIndex) {
			return definition
		}
	}
	return nil
}

func (s *serverModifiers) ArmorDefinitionByType_413270(typeIndex int) *Modifier {
	for definition := s.ArmorDefinitions_611C6C; definition != nil; definition = definition.Next {
		if definition.TypeInd == uint32(typeIndex) {
			return definition
		}
	}
	return nil
}

func freeWeaponDefinitions_4130C0(head *Modifier) {
	var next *Modifier
	for definition := head; definition != nil; definition = next {
		next = definition.Next
		if definition.NamePtr != nil {
			alloc.Free(definition.NamePtr)
			definition.NamePtr = nil
		}
		if definition.DescriptionPtr != nil {
			alloc.Free(definition.DescriptionPtr)
			definition.DescriptionPtr = nil
		}
		alloc.Free(definition)
	}
}

func freeArmorDefinitions_413100(head *Modifier) {
	var next *Modifier
	for definition := head; definition != nil; definition = next {
		next = definition.Next
		if definition.NamePtr != nil {
			alloc.Free(definition.NamePtr)
			definition.NamePtr = nil
		}
		if definition.DescriptionPtr != nil {
			alloc.Free(definition.DescriptionPtr)
			definition.DescriptionPtr = nil
		}
		alloc.Free(definition)
	}
}

func freeModifierEffects_413140(head *ModifierEff) {
	var next *ModifierEff
	for effect := head; effect != nil; effect = next {
		next = effect.next
		if effect.name != nil {
			alloc.Free(effect.name)
			effect.name = nil
		}
		if effect.description != nil {
			alloc.Free(effect.description)
			effect.description = nil
		}
		if effect.secondaryDescription != nil {
			alloc.Free(effect.secondaryDescription)
			effect.secondaryDescription = nil
		}
		if effect.identifyDescription != nil {
			alloc.Free(effect.identifyDescription)
			effect.identifyDescription = nil
		}
		alloc.Free(effect)
	}
}

func (s *serverModifiers) FreeModifierDefinitions_413060() {
	for dst, desc := range s.descriptions {
		for _, ptr := range desc.variants {
			if ptr != *dst {
				alloc.Free(ptr)
			}
		}
	}
	clear(s.descriptions)
	s.material7Effect_611C78 = nil
	freeWeaponDefinitions_4130C0(s.WeaponDefinitions_611C64)
	s.WeaponDefinitions_611C64 = nil
	freeArmorDefinitions_413100(s.ArmorDefinitions_611C6C)
	s.ArmorDefinitions_611C6C = nil
	for i := int32(0); i < 3; i++ {
		freeModifierEffects_413140(s.effectsByCategory_611C54[i])
		s.effectsByCategory_611C54[i] = nil
	}
	s.nextEffectIndex_611C60 = 0
}

type ModParseTarg struct {
	Func  *unsafe.Pointer
	Float *float32
	Int   *int32
}

// The four GAME.EXE effect parsers at 00412380, 00412490, 00412580 and
// 00412670 split the registered name and its parameters on these bytes.
const modifierEffectDelimiters = " =\n\r\t"

func parseModifierEffectExpression(kind string, registry map[string]modifierEffectRegistration, effect *ModifierEff, target ModParseTarg, expression string) error {
	if expression == "" {
		return nil
	}
	name, args := strings.TrimLeft(expression, modifierEffectDelimiters), ""
	if i := strings.IndexAny(name, modifierEffectDelimiters); i >= 0 {
		args = strings.Trim(name[i:], modifierEffectDelimiters)
		name = name[:i]
	}
	registration, ok := registry[name]
	if !ok {
		return fmt.Errorf("unsupported %s effect: %q", kind, expression)
	}
	*target.Func = registration.Callback
	if registration.Parse != nil && !registration.Parse(effect, target, args) {
		return fmt.Errorf("cannot parse %s effect: %q", kind, expression)
	}
	return nil
}

type modifierEffectRegistration struct {
	Callback unsafe.Pointer
	Parse    ModifierParseFunc
}

type ModifierParseFunc func(mod *ModifierEff, p ModParseTarg, v string) bool

func ModEffectParseInt(_ *ModifierEff, p ModParseTarg, s string) bool {
	*p.Int = modifierIntParameterValue423780(firstWord(s))
	return true
}

func ModEffectParseFloat(_ *ModifierEff, p ModParseTarg, s string) bool {
	*p.Float = modifierFloatParameterValue4235C0(firstWord(s))
	return true
}

func (s *Server) ApplyFireModifier_4E0550(effect unsafe.Pointer, weapon, owner, target *Object) {
	// GAME.EXE 004E0559 reads the fire coefficient from PE32 offset +0x38.
	coefficient := (*ModifierEff)(effect).AttackPreHit.FloatArg
	if target != nil {
		// Both original __ftol calls truncate to signed qword and expose its
		// low dword. Native int conversions differ for out-of-range values.
		target.CallDamage(owner, weapon, int(x87TruncSignedQwordLow566DCC(float64(coefficient))), object.DamageExplosion)
		s.SendSparkExplosionFX_5231B0(target.WorldPosition, byte(x87TruncSignedQwordLow566DCC(float64(coefficient)*10.0)))
		s.Audio.EventObj(sound.SoundWeaponEffectFire, target, 0, 0)
	}
}

var modAllowList = map[string]uint32{
	"NO_ARMOR":                 0,
	"ALL_ARMOR":                0x3ffffff,
	"ALL_CLOTH_ARMOR":          0x4c0f,
	"ALL_LEATHER_ARMOR":        0x2090d0,
	"ALL_TORSO_ARMOR":          0x3cc02,
	"ALL_HELM_ARMOR":           0xfc0000,
	"ALL_ARM_ARMOR":            0x3000,
	"ALL_FEET_ARMOR":           0x1c1,
	"ALL_LEG_ARMOR":            0x23c,
	"ALL_HAND_ARMOR":           0x3000000,
	"STREET_PANTS":             0x4,
	"MEDIEVAL_PANTS":           0x8,
	"STREET_SNEAKERS":          0x1,
	"LEATHER_BOOTS":            0x40,
	"LEATHER_ARMORED_BOOTS":    0x80,
	"PLATE_BOOTS":              0x100,
	"LEATHER_LEGGINGS":         0x10,
	"CHAIN_LEGGINGS":           0x20,
	"PLATE_LEGGINGS":           0x200,
	"STREET_SHIRT":             0x400,
	"MEDIEVAL_SHIRT":           0x800,
	"WIZARD_ROBE":              0x4000,
	"LEATHER_TUNIC":            0x8000,
	"CHAIN_TUNIC":              0x10000,
	"PLATE_BREAST":             0x20000,
	"LEATHER_ARMBANDS":         0x1000,
	"PLATE_ARMS":               0x2000,
	"MEDIEVAL_CLOAK":           0x2,
	"ROUND_SHIELD":             0x1000000,
	"KITE_SHIELD":              0x2000000,
	"CHAIN_COIF":               0x40000,
	"WIZARD_HELM":              0x80000,
	"CONJURER_HELM":            0x100000,
	"LEATHER_HELM":             0x200000,
	"PLATE_HELM":               0x400000,
	"ORNATE_HELM":              0x800000,
	"NO_WEAPONS":               0,
	"ALL_WEAPONS":              0x7fffffe,
	"ALL_MAGICAL_STAVES":       0x47f0000,
	"ALL_STAVES":               0x7ff8000,
	"ALL_RANGED_WEAPONS":       0x47f00fe,
	"FLAG":                     0x1,
	"QUIVER":                   0x2,
	"BOW":                      0x4,
	"CROSSBOW":                 0x8,
	"ARROW":                    0x10,
	"BOLT":                     0x20,
	"CHAKRAM":                  0x40,
	"SHURIKEN":                 0x80,
	"SWORD":                    0x100,
	"LONG_SWORD":               0x200,
	"GREAT_SWORD":              0x400,
	"MACE":                     0x800,
	"AXE":                      0x1000,
	"OGRE_AXE":                 0x2000,
	"HAMMER":                   0x4000,
	"STAFF":                    0x8000,
	"STAFF_SULPHOROUS_FLARE":   0x10000,
	"STAFF_SULPHOROUS_SHOWER":  0x20000,
	"STAFF_LIGHTNING":          0x40000,
	"STAFF_FIREBALL":           0x80000,
	"STAFF_TRIPLE_FIREBALL":    0x100000,
	"STAFF_FORCE_OF_NATURE":    0x200000,
	"STAFF_DEATH_RAY":          0x400000,
	"STAFF_OBLIVION_HALBERD":   0x800000,
	"STAFF_OBLIVION_HEART":     0x1000000,
	"STAFF_OBLIVION_WIERDLING": 0x2000000,
	"STAFF_OBLIVION_ORB":       0x4000000,
}
