package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	inventoryDollBoundsOffset_5A8490           = 0x5A8490 - 0x587000 // GAME.EXE 00462894 checks the doll panel.
	inventoryStorageBoundsOffset_5A84A0        = 0x5A84A0 - 0x587000 // GAME.EXE 00462868 checks the storage columns.
	inventoryReservedColumnBoundsOffset_5A84B0 = 0x5A84B0 - 0x587000 // GAME.EXE 0046287E checks the reserved column.
	inventoryIdentifyTitleOffset_6D7E68        = 0x6D7E68 - 0x5D4594 // GAME.EXE 004629AA writes this title.
	inventoryIdentifyArrowTypeOffset_6D8070    = 0x6D8070 - 0x5D4594 // GAME.EXE 00462D15 caches the arrow definition's type.
	inventoryIdentifyBoltTypeOffset_6D8074     = 0x6D8074 - 0x5D4594 // GAME.EXE 00462D25 caches the bolt definition's type.
	inventoryIdentifyPendingNameOffset_6D8078  = 0x6D8078 - 0x5D4594 // GAME.EXE 004629CF compares with this pending name.
	inventoryDurabilitySpacerOffset_6D807C     = 0x6D807C - 0x5D4594 // GAME.EXE 00462B85 appends the durability spacer.
	inventoryWeightSpacerOffset_6D8080         = 0x6D8080 - 0x5D4594 // GAME.EXE 00462BDE appends the weight spacer.
	inventoryArmorSpacerOffset_6D8084          = 0x6D8084 - 0x5D4594 // GAME.EXE 00462CBC appends the armor spacer.
	inventoryDamageSpacerOffset_6D8088         = 0x6D8088 - 0x5D4594 // GAME.EXE 004630C6 appends the damage spacer.
	inventoryEnchantmentSpacerOffset_6D808C    = 0x6D808C - 0x5D4594 // GAME.EXE 004632E1 appends the enchantment spacer.
	inventoryCoopBoltDamageKeyOffset_5A89A0    = 0x5A89A0 - 0x587000 // GAME.EXE 00462E0B selects the cooperative bolt damage key.

	inventoryIdentifyTitleUnits = (inventoryIdentifyArrowTypeOffset_6D8070 - inventoryIdentifyTitleOffset_6D7E68) / 2
	inventoryIdentifyTitleID    = 9151 // GAME.EXE 004629FB locates the title control.
	inventoryIdentifyImageID    = 9155 // GAME.EXE 00463332 locates the item image.
	inventoryIdentifyListID     = 9156 // GAME.EXE 00462A17 locates the description list.
)

type inventoryIdentifyList struct {
	window *gui.Window
}

func (list inventoryIdentifyList) add(text *uint16) {
	list.window.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventListAddText, unsafe.Pointer(text), ^uintptr(0)))
}

func (list inventoryIdentifyList) formatted(key string, values ...formatValue) {
	var text [256]uint16
	list.add(formatInventoryWideLine(&text, inventoryLocalizedString(key), values...))
}

func (list inventoryIdentifyList) spacer(offset uintptr) {
	list.add(memmap.PtrUint16(0x5D4594, offset))
}

func (list inventoryIdentifyList) indented(text *uint16) {
	var line [256]uint16
	line[0], line[1] = ' ', ' '
	alloc.StrCopyZero16P(line[2:], text)
	list.add(&line[0])
}

func (list inventoryIdentifyList) damage(key string, indented bool, value float32) {
	var line [256]uint16
	text := formatInventoryWideLine(&line, inventoryLocalizedString(key), formatValue{doubleBits: math.Float64bits(float64(value))})
	if indented {
		list.indented(text)
	} else {
		list.add(text)
	}
}

func inventoryIdentifyTitleBuffer_6D7E68() *[inventoryIdentifyTitleUnits]uint16 {
	return memmap.PtrT[[inventoryIdentifyTitleUnits]uint16](0x5D4594, inventoryIdentifyTitleOffset_6D7E68)
}

// startIdentifyTitle_4629A4 publishes the title prefix before the item name lookup.
// GAME.EXE PE32 file offset 0x0629A4. The title ends at the arrow type slot.
func startIdentifyTitle_4629A4(title *[inventoryIdentifyTitleUnits]uint16, prefix *uint16) {
	limit := len(title) - 1
	length := copy(title[:limit], alloc.String16UnitsN(prefix, limit))
	if length < limit {
		title[length] = ' '
		length++
	}
	title[length] = 0
}

// updateInventoryIdentifyCursor_462852 selects the cursor for the hovered panel.
// GAME.EXE PE32 file offset 0x062852.
func updateInventoryIdentifyCursor_462852() {
	relative := GetClient().GetMousePos().Sub(inventoryWindowOwner.panel.GlobalPos())
	point := ntype.Point32{X: int32(relative.X), Y: int32(relative.Y)}
	inRect := func(base, offset uintptr) bool {
		return inventoryPointInRect(&point, base, offset)
	}
	switch {
	case inRect(0x587000, inventoryReservedColumnBoundsOffset_5A84B0):
		if (point.Y-13)/50 != 1 {
			GetClient().Nox_client_setCursorType(gui.CursorCantIdentify)
			return
		}
	case inRect(0x587000, inventoryStorageBoundsOffset_5A84A0):
	case inRect(0x587000, inventoryDollBoundsOffset_5A8490):
		GetClient().Nox_client_setCursorType(gui.CursorSelect)
		return
	case clientUIWords.shopActive_6E0914 != 0 && clientUIWords.shopMode_6E0918 == ShopModeStock && inRect(0x5D4594, shopStockBoundsOffset_6E0820):
	default:
		GetClient().Nox_client_setCursorType(gui.CursorCantIdentify)
		return
	}
	GetClient().Nox_client_setCursorType(gui.CursorIdentify)
}

// drawInventoryIdentify_4627F0 updates the title, description rows, and icon
// when the selected item changes. GAME.EXE PE32 file offset 0x0627F0.
func drawInventoryIdentify_4627F0(left, top int) uintptr {
	render := GetClient().R2()
	render.Data().SetTextColorPacked(clientRenderColors.white)
	black := clientRenderColors.black
	render.Data().SetColor2Packed(black)
	render.DrawRectFilledOpaquePacked(left+11, top+15, 200, 200, black)
	updateInventoryIdentifyCursor_462852()

	selected := inventoryIdentifyItem_6D7E60
	previous := inventoryIdentifyLastItem_6D7E64
	if selected == previous {
		return uintptr(unsafe.Pointer(selected))
	}
	inventoryIdentifyLastItem_6D7E64 = selected
	title := inventoryIdentifyTitleBuffer_6D7E68()
	if selected == nil {
		alloc.StrCopyZero16P(title[:], inventoryLocalizedString("thing.db:IdentifyDescription"))
		list := inventoryWindowOwner.identify.ChildByID(inventoryIdentifyListID)
		if result := list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0)); result != nil {
			return result.EventRespC()
		}
		return 0
	}
	startIdentifyTitle_4629A4(title, inventoryLocalizedString("IdentifyItem"))
	var itemName [256]uint16
	wideName := clientItemTooltipWide_4BF050(inventoryIdentifyItem_6D7E60, clientItemTooltipDepsFactory_4BF050())
	copy(itemName[:len(itemName)-1], alloc.String16UnitsN(wideName, len(itemName)-1))
	pendingName := memmap.PtrUint16(0x5D4594, inventoryIdentifyPendingNameOffset_6D8078)
	if equalLegacyWide(&itemName[0], pendingName) {
		inventoryIdentifyLastItem_6D7E64 = nil
	}
	titleEnd := alloc.StrLenS(title[:len(title)-1])
	alloc.StrCopyZero16P(title[titleEnd:], &itemName[0])
	inventoryWindowOwner.identify.ChildByID(inventoryIdentifyTitleID).DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventStaticTextSetText, unsafe.Pointer(&title[0]), 0))
	list := inventoryWindowOwner.identify.ChildByID(inventoryIdentifyListID)
	list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))

	description := inventoryIdentifyList{window: list}
	cooperative := noxflags.HasGame(noxflags.GameModeCoop)
	// 00462A40 and 00462B95 reload the selection after writing to the list.
	selected = inventoryIdentifyItem_6D7E60
	if selected == nil {
		return 0
	}
	appendIdentifyDurability_462A31(description, selected, cooperative)
	description.spacer(inventoryDurabilitySpacerOffset_6D807C)
	selected = inventoryIdentifyItem_6D7E60
	if selected == nil {
		return 0
	}
	description.formatted("IdentifyWeight", formatValue{number: int32(selected.Weight)})
	description.spacer(inventoryWeightSpacerOffset_6D8080)

	selected = inventoryIdentifyItem_6D7E60 // 00462BEE reloads before selecting the equipment details.
	if selected == nil {
		return 0
	}
	switch {
	case uint32(selected.ObjClass)&0x2000000 != 0:
		appendIdentifyArmor_462C05(description, selected)
	case uint32(selected.ObjClass)&0x1001000 != 0:
		appendIdentifyWeapon_462CD4(description, selected, cooperative)
	}
	selected = inventoryIdentifyItem_6D7E60 // 004630D9 reloads before the enchantment rows.
	if selected == nil {
		return 0
	}
	appendIdentifyEnchantments_4630D9(description, selected)
	if selected = inventoryIdentifyItem_6D7E60; selected != nil {
		if thing := GetClient().Cli().Things.TypeByInd(int(selected.TypeIDVal)); thing != nil && thing.Desc != nil {
			description.add(thing.Desc)
		}
	}
	// 0046331A reads the icon's thing type after inserting the description.
	var imageID uint32
	if selected = inventoryIdentifyItem_6D7E60; selected != nil {
		if thing := GetClient().Cli().Things.TypeByInd(int(selected.TypeIDVal)); thing != nil {
			imageID = thing.PrettyImage
		}
	}
	return uintptr(windowFieldImage(inventoryWindowOwner.identify.ChildByID(inventoryIdentifyImageID), alloc.PointerFromNativeWord(uintptr(imageID)), 1))
}

func appendIdentifyDurability_462A31(list inventoryIdentifyList, item *client.Drawable, cooperative bool) {
	if cooperative {
		if item.ItemMaxDurability == 0 {
			list.add(inventoryLocalizedString("IdentifyDurabilityIndestructable"))
			return
		}
		current, maximum := inventoryIdentifyDurability_4633B0(item)
		list.formatted("IdentifyDurability", formatValue{number: current}, formatValue{number: maximum})
		return
	}
	labels := [...]string{
		"IdentifyDurabilityNoDamage",
		"IdentifyDurabilitySlight",
		"IdentifyDurabilityModerate",
		"IdentifyDurabilitySevere",
		"IdentifyDurabilityIndestructable",
	}
	label := labels[itemHealthBucket57B190(uint16(item.ItemDurability), uint16(item.ItemMaxDurability))]
	list.formatted(label)
}

func appendIdentifyArmor_462C05(list inventoryIdentifyList, item *client.Drawable) {
	def := GetServer().S().Modif.ArmorDefinitionByType_413270(int(item.TypeIDVal))
	scale := 1.0
	modifier := (*server.ModifierEff)(inventoryDrawableItemData(item).EffectivenessModifier)
	if modifier != nil && modifier.Defend.Callback == modifierDefendScalarIDs[0] {
		scale = float64(modifier.Defend.FloatArg)
	}
	var coefficient float32
	if def != nil {
		coefficient = def.DamageCoefficientOrArmor
	}
	armorFactor := legacycrt.Mul53TowardZero(scale*float64(coefficient), 1000)
	armor := clientInventoryStatInt(legacycrt.Add53TowardZero(armorFactor, 0.5))
	if uint32(item.ObjSubClass)&2 != 0 {
		list.formatted("ArmorValueLabelNA")
	} else {
		list.formatted("ArmorValueLabel", formatValue{number: int32(armor)})
	}
	list.spacer(inventoryArmorSpacerOffset_6D8084)
}

// identifyWeaponDefinition_462CF0 selects the projectile definition for the
// player's equipped bow or crossbow. GAME.EXE PE32 file offset 0x062CF0.
func identifyWeaponDefinition_462CF0(srv *server.Server, item *client.Drawable, pl *server.Player) (*server.Modifier, bool) {
	arrow := memmap.PtrUint32(0x5D4594, inventoryIdentifyArrowTypeOffset_6D8070)
	bolt := memmap.PtrUint32(0x5D4594, inventoryIdentifyBoltTypeOffset_6D8074)
	if *arrow == 0 {
		*arrow = uint32(GetClient().Cli().Things.IndByID("ArcherArrow"))
		*bolt = uint32(GetClient().Cli().Things.IndByID("ArcherBolt"))
	}
	knownAmmo := false
	if pl != nil && uint32(item.ObjSubClass)&2 != 0 {
		switch {
		case pl.WeaponEquip&4 != 0:
			knownAmmo = true
			if def := srv.Modif.WeaponDefinitionByType_413250(int(*arrow)); def != nil {
				return def, true
			}
		case pl.WeaponEquip&8 != 0:
			knownAmmo = true
			if def := srv.Modif.WeaponDefinitionByType_413250(int(*bolt)); def != nil {
				return def, true
			}
		}
	}
	return srv.Modif.WeaponDefinitionByType_413250(int(item.TypeIDVal)), knownAmmo
}

func appendIdentifyWeapon_462CD4(list inventoryIdentifyList, item *client.Drawable, cooperative bool) {
	srv := GetServer().S()
	pl := LocalClientPlayer_853BB0()
	def, knownAmmo := identifyWeaponDefinition_462CF0(srv, item, pl)
	if def == nil || pl == nil {
		list.formatted("WeaponDamageLabelNA")
		list.spacer(inventoryDamageSpacerOffset_6D8088)
		return
	}
	lightning := inventoryLightningHitModifierAmount_4626C0(item)
	fire := inventoryFireHitModifierAmount_462700(item)
	scale := 1.0
	modifier := (*server.ModifierEff)(inventoryDrawableItemData(item).EffectivenessModifier)
	if modifier != nil && modifier.Attack.Callback == inventoryIdentifyAttackIDs[2] {
		scale = float64(modifier.Attack.FloatArg)
	}
	damage := srv.CalcBoltDamage4EF1E0(int32(pl.Info().Strength()), def)
	scaledDamage := legacycrt.Mul53TowardZero(damage, scale)
	withLightning := legacycrt.Add53TowardZero(scaledDamage, float64(lightning))
	total := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(withLightning, float64(fire)))
	minimum := float64(def.MinimumDamage)
	if cooperative && def.TypeInd == memmap.Uint32(0x5D4594, inventoryIdentifyBoltTypeOffset_6D8074) {
		damageKey := (*byte)(memmap.PtrOff(0x587000, inventoryCoopBoltDamageKeyOffset_5A89A0))
		minimum = float64(legacycrt.Float32TowardZero(srv.Balance.Float(alloc.GoString(damageKey))))
	}
	base := legacycrt.Float32TowardZero(legacycrt.Mul53TowardZero(minimum, scale))
	strengthDamage := legacycrt.Add53TowardZero(float64(total), -float64(base))
	strengthDamage = legacycrt.Add53TowardZero(strengthDamage, -float64(fire))
	strengthDamage = legacycrt.Add53TowardZero(strengthDamage, -float64(lightning))
	strength := legacycrt.Float32TowardZero(strengthDamage)
	if strengthDamage < 0 || math.IsNaN(strengthDamage) {
		total = legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(total), -float64(strength)))
		strength = 0
	}
	switch {
	case uint32(item.ObjSubClass)&0xc != 0:
		list.formatted("WeaponDamageLabelNA")
	case uint32(item.ObjSubClass)&2 == 0 || knownAmmo:
		list.damage("WeaponDamageLabel", false, total)
	default:
		list.damage("WeaponDamageLabelUnknownPlus", false, total)
	}
	list.damage("BaseDamageLabel", true, base)
	list.damage("StrengthDamageLabel", true, strength)
	if fire > 0 {
		list.damage("FireDamageLabel", true, fire)
	}
	if lightning > 0 {
		list.damage("ElectricalDamageLabel", true, lightning)
	}
	list.spacer(inventoryDamageSpacerOffset_6D8088)
}

func appendIdentifyEnchantments_4630D9(list inventoryIdentifyList, item *client.Drawable) {
	if uint32(item.ObjClass)&0x13001000 == 0 {
		return
	}
	var def *server.Modifier
	if uint32(item.ObjClass)&0x11001000 != 0 {
		def = GetServer().S().Modif.WeaponDefinitionByType_413250(int(item.TypeIDVal))
	} else {
		def = GetServer().S().Modif.ArmorDefinitionByType_413270(int(item.TypeIDVal))
	}
	if def == nil {
		list.formatted("IdentifySpecialAttributes")
		list.formatted("IdentifyUnknown")
		return
	}
	if uint32(item.ObjClass)&0x10000000 != 0 {
		return
	}
	data := inventoryDrawableItemData(item)
	var first, second *uint16
	if modifier := (*server.ModifierEff)(data.FirstEnchantment); modifier != nil {
		first = modifier.IdentificationDescription16()
	}
	if modifier := (*server.ModifierEff)(data.SecondEnchantment); modifier != nil {
		second = modifier.IdentificationDescription16()
	}
	if first != nil {
		list.formatted("IdentifySpecialAttributes")
		list.indented(first)
	} else if second != nil {
		list.formatted("IdentifySpecialAttributes")
	}
	if second != nil {
		list.indented(second)
	}
	if first != nil || second != nil {
		list.spacer(inventoryEnchantmentSpacerOffset_6D808C)
	}
}

func inventoryLightningHitModifierAmount_4626C0(drawable *client.Drawable) float32 {
	return inventoryPreHitAmount(drawable, inventoryIdentifyAttackIDs[0])
}

func inventoryFireHitModifierAmount_462700(drawable *client.Drawable) float32 {
	return inventoryPreHitAmount(drawable, inventoryIdentifyAttackIDs[1])
}

func inventoryPreHitAmount(drawable *client.Drawable, effect unsafe.Pointer) float32 {
	if drawable == nil || uint32(drawable.ObjClass)&0x13001000 == 0 {
		return 0
	}
	item := inventoryDrawableItemData(drawable)
	for _, ptr := range [2]unsafe.Pointer{item.FirstEnchantment, item.SecondEnchantment} {
		if modifier := (*server.ModifierEff)(ptr); modifier != nil && modifier.AttackPreHit.Callback == effect {
			return modifier.AttackPreHit.FloatArg
		}
	}
	return 0
}

// inventoryIdentifyDurability_4633B0 applies the material factor to the two
// unsigned durability words. GAME.EXE PE32 file offset 0x0633B0.
func inventoryIdentifyDurability_4633B0(item *client.Drawable) (current, maximum int32) {
	current, maximum = int32(item.ItemDurability), int32(item.ItemMaxDurability)
	if uint32(item.ObjClass)&0x13001000 == 0 {
		return current, maximum
	}
	modifier := (*server.ModifierEff)(inventoryDrawableItemData(item).MaterialModifier)
	if modifier != nil && modifier.Defend.Callback == modifierDefendScalarIDs[1] {
		multiplier := float64(modifier.Defend.FloatArg)
		current = int32(clientInventoryStatInt(float64(current) * multiplier))
		maximum = int32(clientInventoryStatInt(float64(maximum) * multiplier))
	}
	return current, maximum
}

func applyModifierDamageMultiplier4E04C0(effect *server.ModifierEff, damage *float32) {
	if effect != nil && damage != nil {
		*damage = server.ModifierScalarMultiply32(*damage, effect.Attack.FloatArg)
	}
}
