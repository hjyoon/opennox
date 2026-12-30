package server

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/modifiers"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func (s *serverModifiers) LoadModifierDefinitions_412930(fileName string) error {
	s.material7Effect_611C78 = nil
	clear(s.effectsByCategory_611C54[:])
	s.nextEffectIndex_611C60 = 0
	s.WeaponDefinitions_611C64 = nil
	s.ArmorDefinitions_611C6C = nil
	return modifiers.ReadDefinitionText(datapath.Data(fileName), s.loadModifierDefinitionText_4129AF)
}

// loadModifierDefinitionText_4129AF dispatches each section as it is read.
// Effect IDs are shared across the three effect categories in file order.
func (s *serverModifiers) loadModifierDefinitionText_4129AF(input io.Reader) error {
	reader := bufio.NewReader(input)
	for {
		section, err := readModifierToken_409470(reader)
		if err == io.EOF {
			s.initColors()
			return nil
		}
		if err != nil {
			return err
		}
		switch section {
		case "WEAPON_DEFINITIONS":
			err = s.loadEquipmentDefinitions_412D40(reader, &s.WeaponDefinitions_611C64)
		case "ARMOR_DEFINITIONS":
			err = s.loadEquipmentDefinitions_412D40(reader, &s.ArmorDefinitions_611C6C)
		case "EFFECTIVENESS":
			err = s.loadModifierEffectDefinitions_412AE0(reader, 0)
		case "MATERIAL":
			err = s.loadModifierEffectDefinitions_412AE0(reader, 1)
		case "ENCHANTMENT":
			err = s.loadModifierEffectDefinitions_412AE0(reader, 2)
		default:
			return fmt.Errorf("unknown modifier section %q", section)
		}
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			return fmt.Errorf("modifier section %s: %w", section, err)
		}
	}
}

func isModifierTextSpace(b byte) bool {
	return b == ' ' || b >= '\t' && b <= '\r'
}

func readModifierToken_409470(reader *bufio.Reader) (string, error) {
	// The original section and record readers each have a 256-byte token
	// buffer, including the terminator.
	var token [255]byte
	var previous byte
	length := 0
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}
		switch {
		case isModifierTextSpace(b):
			if length != 0 {
				name, _, _ := strings.Cut(string(token[:length]), "\x00")
				return name, nil
			}
		case b == '/' && previous == '/':
			if _, err := reader.ReadString('\n'); err != nil {
				return "", err
			}
			length = 0
		default:
			if length == len(token) {
				return "", fmt.Errorf("modifier token exceeds %d bytes", len(token))
			}
			token[length] = b
			length++
		}
		previous = b
	}
}

func readModifierPropertyText_4093E0(reader *bufio.Reader) (string, error) {
	const capacity = 0x40000 // Value buffer capacity passed by the PE32 loaders.
	var value strings.Builder
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}
		if b == ';' {
			text, _, _ := strings.Cut(value.String(), "\x00")
			return text, nil
		}
		if isModifierTextSpace(b) {
			if value.Len() == 0 {
				continue
			}
			b = ' '
		}
		if value.Len() == capacity-1 {
			return "", fmt.Errorf("modifier property exceeds %d bytes", capacity-1)
		}
		value.WriteByte(b)
	}
}

type modifierPropertySetter func(key, value string) error

func readModifierDefinitionRecords(reader *bufio.Reader, beginRecord func(string) modifierPropertySetter) error {
	for {
		name, err := readModifierToken_409470(reader)
		if err != nil || name == "END" {
			return err
		}
		setProperty := beginRecord(name)
		for {
			key, err := readModifierToken_409470(reader)
			if err != nil {
				return err
			}
			if key == "END" {
				break
			}
			value, err := readModifierPropertyText_4093E0(reader)
			if err != nil {
				return err
			}
			if err := setProperty(key, value); err != nil {
				return fmt.Errorf("%s.%s: %w", name, key, err)
			}
		}
	}
}

// loadEquipmentDefinitions_412D40 reads the record shared by the original
// weapon parser at 00412D40 and armor parser at 00412ED0.
func (s *serverModifiers) loadEquipmentDefinitions_412D40(reader *bufio.Reader, listHead **Modifier) error {
	return readModifierDefinitionRecords(reader, func(name string) modifierPropertySetter {
		definition, _ := alloc.New(Modifier{})
		definition.NamePtr, _ = alloc.CString(name)
		definition.Next = *listHead
		if *listHead != nil {
			(*listHead).Prev = definition
		}
		*listHead = definition
		return func(key, value string) error {
			return s.applyEquipmentDefinitionProperty_412E99(definition, key, value)
		}
	})
}

func (s *serverModifiers) applyEquipmentDefinitionProperty_412E99(def *Modifier, key, value string) error {
	word := firstModifierPropertyWord(value)
	if word == "" && key != "CLASSUSE" {
		return fmt.Errorf("missing property value")
	}
	switch key {
	default:
		return fmt.Errorf("unknown equipment property")
	case "DESC":
		s.setLocalizedDescription(&def.DescriptionPtr, word)
	case "COLOR1", "COLOR2", "COLOR3", "COLOR4", "COLOR5", "COLOR6":
		return readModifierRGBTriplet_411CF0(&def.Colors[key[len("COLOR")]-'0'], value)
	case "EFFECTIVENESS":
		return setEquipmentColorSlot_411D90(&def.EffectivenessIndex, word)
	case "MATERIAL":
		return setEquipmentColorSlot_411D90(&def.MaterialIndex, word)
	case "PRIMARYENCHANTMENT":
		return setEquipmentColorSlot_411D90(&def.PrimaryEnchantmentIndex, word)
	case "SECONDARYENCHANTMENT":
		return setEquipmentColorSlot_411D90(&def.SecondaryEnchantmentIndex, word)
	case "CLASSUSE":
		def.AllowedClassMask = parseModifierFlagNames_423930([]string{"Warrior", "Wizard", "Conjurer"}, value)
	case "DURABILITY":
		def.Durability = uint32(modifierIntParameterValue423780(word))
	case "REQUIRED_STRENGTH":
		def.RequiredStrength = uint16(modifierIntParameterValue423780(word))
	case "DAMAGE_MIN":
		def.MinimumDamage = uint16(modifierIntParameterValue423780(word))
	case "DAMAGE_COEFFICIENT", "ARMOR_VALUE":
		def.DamageCoefficientOrArmor = modifierFloatParameterValue4235C0(word)
	case "RANGE":
		def.Range = modifierFloatParameterValue4235C0(word)
	case "DAMAGE_TYPE":
		for i, name := range object.DamageTypeNames {
			if word == "DAMAGE_"+name {
				def.DamageType = uint32(i)
				return nil
			}
		}
		def.DamageType = uint32(len(object.DamageTypeNames)) // Original invalid type 0x12.
		return fmt.Errorf("unknown damage type %q", word)
	}
	return nil
}

func (s *serverModifiers) loadModifierEffectDefinitions_412AE0(reader *bufio.Reader, category int) error {
	return readModifierDefinitionRecords(reader, func(name string) modifierPropertySetter {
		definition, _ := alloc.New(ModifierEff{})
		definition.name, _ = alloc.CString(name)
		definition.index = s.nextEffectIndex_611C60
		s.nextEffectIndex_611C60++
		definition.next = s.effectsByCategory_611C54[category]
		if definition.next != nil {
			definition.next.prev = definition
		}
		s.effectsByCategory_611C54[category] = definition
		return func(key, value string) error {
			return s.applyModifierEffectProperty_412C2D(definition, key, value)
		}
	})
}

func (s *serverModifiers) applyModifierEffectProperty_412C2D(def *ModifierEff, key, value string) error {
	word := firstModifierPropertyWord(value)
	if word == "" {
		switch key {
		case "ALLOWED_WEAPONS", "ALLOWED_ARMOR", "ALLOWED_POSITION":
			// These setters clear their mask before checking the input.
		default:
			return fmt.Errorf("missing property value")
		}
	}
	switch key {
	default:
		return fmt.Errorf("unknown effect property")
	case "DESC", "PRIMARYDESC":
		s.setLocalizedDescription(&def.description, word)
	case "SECONDARYDESC":
		s.setLocalizedDescription(&def.secondaryDescription, word)
	case "IDENTIFYDESC":
		s.setLocalizedDescription(&def.identifyDescription, word)
	case "WORTH":
		def.PriceBonus = modifierIntParameterValue423780(word)
	case "COLOR":
		return readModifierRGBTriplet_411CF0(&def.Color, value)
	case "ALLOWED_WEAPONS":
		return parseModifierEquipmentCategoryMask_412760(&def.AllowedWeaponMask, value)
	case "ALLOWED_ARMOR":
		return parseModifierEquipmentCategoryMask_412760(&def.AllowedArmorMask, value)
	case "ALLOWED_POSITION":
		def.AllowedSlotMask = uint32(parseModifierFlagNames_423930([]string{"PRIMARY", "SECONDARY"}, value))
	case "ATTACKEFFECT":
		return parseModifierCallbackProperty("damage", modDamageEffects, def, &def.Attack, value)
	case "ATTACKPREHITEFFECT":
		return parseModifierCallbackProperty("damage", modDamageEffects, def, &def.AttackPreHit, value)
	case "ATTACKPREDAMAGEEFFECT":
		return parseModifierCallbackProperty("damage", modDamageEffects, def, &def.AttackPreDamage, value)
	case "DEFENDEFFECT":
		return parseModifierCallbackProperty("defend", modDefendEffects, def, &def.Defend, value)
	case "DEFENDCOLLIDEEFFECT":
		return parseModifierCallbackProperty("defend", modDefendEffects, def, &def.DefendCollide, value)
	case "UPDATEEFFECT":
		return parseModifierCallbackProperty("update", modUpdateEffects, def, &def.Update, value)
	case "ENGAGEEFFECT":
		target := ModParseTarg{&def.Engage, &def.EngageFloatArg, &def.EngageIntArg}
		return parseModifierEffectExpression("engage", modEngageEffects, def, target, value)
	case "DISENGAGEEFFECT":
		target := ModParseTarg{&def.Disengage, &def.DisengageFloatArg, &def.DisengageIntArg}
		return parseModifierEffectExpression("engage", modEngageEffects, def, target, value)
	}
	return nil
}

func parseModifierCallbackProperty(kind string, registry map[string]modifierEffectRegistration, def *ModifierEff, callback *ModifierEffFnc, value string) error {
	target := ModParseTarg{&callback.Callback, &callback.FloatArg, &callback.IntArg}
	return parseModifierEffectExpression(kind, registry, def, target, value)
}

func firstModifierPropertyWord(value string) string {
	value = strings.TrimLeft(value, modifierEffectDelimiters)
	if i := strings.IndexAny(value, modifierEffectDelimiters); i >= 0 {
		return value[:i]
	}
	return value
}

func modifierPropertyWords(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool {
		return strings.ContainsRune(modifierEffectDelimiters, r)
	})
}

func setEquipmentColorSlot_411D90(dst *int32, word string) error {
	for slot, name := range [...]string{"UNUSED", "COLOR1", "COLOR2", "COLOR3", "COLOR4", "COLOR5", "COLOR6"} {
		if word == name {
			*dst = int32(slot)
			return nil
		}
	}
	*dst = -1
	return fmt.Errorf("unknown equipment color slot %q", word)
}

func readModifierRGBTriplet_411CF0(dst *types.RGB, value string) error {
	words := modifierPropertyWords(value)
	if len(words) < 3 {
		return fmt.Errorf("expected three color components")
	}
	*dst = types.RGB{
		R: byte(modifierIntParameterValue423780(words[0])),
		G: byte(modifierIntParameterValue423780(words[1])),
		B: byte(modifierIntParameterValue423780(words[2])),
	}
	return nil
}

func parseModifierFlagNames_423930(table []string, value string) byte {
	value = strings.TrimLeft(value, "= ")
	if strings.HasPrefix(value, "NULL") {
		return 0
	}
	var mask byte
	for flag := range strings.SplitSeq(value, "+") {
		for i, name := range table {
			if alloc.EqualFoldASCII(name, flag) {
				mask |= 1 << i
				break
			}
		}
	}
	return mask
}

func parseModifierEquipmentCategoryMask_412760(dst *uint32, value string) error {
	*dst = 0
	words := modifierPropertyWords(value)
	if len(words) == 0 {
		return fmt.Errorf("missing equipment category")
	}
	add := true
	for i, word := range words {
		if i%2 != 0 {
			switch word {
			case "+":
				add = true
			case "-":
				add = false
			default:
				return fmt.Errorf("unknown equipment category operator %q", word)
			}
			continue
		}
		mask, ok := modAllowList[word]
		if !ok {
			return fmt.Errorf("unknown equipment category %q", word)
		}
		if add {
			*dst |= mask
		} else {
			*dst &^= mask
		}
	}
	return nil
}
