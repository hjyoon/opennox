package legacy

import (
	"math"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type clientInventoryDescription struct {
	window *gui.Window
}

func (d clientInventoryDescription) add(text *uint16) {
	d.window.DispatchWindowMessage(gui.AsWindowPointerEvent(16397, unsafe.Pointer(text), ^uintptr(0)))
}

func (d clientInventoryDescription) label(key string, _ int32) {
	d.add(inventoryLocalizedString(key))
}

func (d clientInventoryDescription) text(text string) {
	ptr, free := alloc.CString16(text)
	defer free()
	d.add(ptr)
}

func (d clientInventoryDescription) gap(offset uintptr) {
	d.add((*uint16)(memmap.PtrOff(0x5D4594, offset)))
}

func (d clientInventoryDescription) damage(key string, _ int32, indent string, value float32) {
	var formatted [256]uint16
	formatBriefingText(&formatted[0], inventoryLocalizedString(key), formatValue{doubleBits: math.Float64bits(float64(value))})
	d.text(indent + alloc.GoString16(&formatted[0]))
}

func clientInventoryIdentifyCursor() {
	relative := GetClient().GetMousePos().Sub(inventoryWindowOwner.panel.GlobalPos())
	point := ntype.Point32{X: int32(relative.X), Y: int32(relative.Y)}
	inRect := func(base, offset uintptr) bool {
		return guiGeometryPointInRect4281F0(&point, (*[4]int32)(memmap.PtrOff(base, offset))) != 0
	}
	switch {
	case inRect(0x587000, 136368):
		if (point.Y-13)/50 != 1 {
			GetClient().Nox_client_setCursorType(7)
			return
		}
	case inRect(0x587000, 136352):
	case inRect(0x587000, 136336):
		GetClient().Nox_client_setCursorType(0)
		return
	case clientUIWords.shopActive_6E0914 != 0 && clientUIWords.shopMode_6E0918 == ShopModeStock && inRect(0x5D4594, shopStockBoundsOffset_6E0820):
	default:
		GetClient().Nox_client_setCursorType(7)
		return
	}
	GetClient().Nox_client_setCursorType(6)
}

func drawInventoryIdentify(left, top int) uintptr {
	render := GetClient().R2()
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	black := noxcolor.RGBA5551(Get_nox_color_black_2650656())
	render.Data().SetColor2(black)
	render.DrawRectFilledOpaque(left+11, top+15, 200, 200, black)
	clientInventoryIdentifyCursor()

	selected := inventoryTooltipItem
	previous := inventoryPreviousTooltipItem
	if selected == previous {
		return uintptr(unsafe.Pointer(selected))
	}
	inventoryPreviousTooltipItem = selected
	root := inventoryWindowOwner.identify
	title := (*uint16)(memmap.PtrOff(0x5D4594, 1063124))
	if selected == nil {
		alloc.StrCopy16P(unsafe.Slice(title, 260), inventoryLocalizedString("thing.db:IdentifyDescription"))
		list := root.ChildByID(9156)
		if result := list.DispatchWindowMessage(gui.AsWindowEvent(16399, 0, 0)); result != nil {
			return result.EventRespC()
		}
		return 0
	}
	name := ClientItemTooltip_4BF050(selected)
	if name == alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1063652))) {
		inventoryPreviousTooltipItem = nil
	}
	header := alloc.GoString16(inventoryLocalizedString("IdentifyItem")) + " " + name
	alloc.StrCopy16(unsafe.Slice(title, 260), header)
	root.ChildByID(9151).DispatchWindowMessage(gui.AsWindowPointerEvent(16385, unsafe.Pointer(title), 0))
	list := root.ChildByID(9156)
	list.DispatchWindowMessage(gui.AsWindowEvent(16399, 0, 0))

	description := clientInventoryDescription{window: list}
	cooperative := noxflags.HasGame(noxflags.GameModeCoop)
	clientInventoryDescribeDurability(description, selected, cooperative)
	description.gap(1063656)
	description.text(clientInventoryStatText("IdentifyWeight", 2620, int(selected.Weight), 0))
	description.gap(1063660)

	switch {
	case uint32(selected.ObjClass)&0x2000000 != 0:
		clientInventoryDescribeArmor(description, selected)
	case uint32(selected.ObjClass)&0x1001000 != 0:
		clientInventoryDescribeWeapon(description, selected, cooperative)
	}
	clientInventoryDescribeEnchantments(description, selected)
	var imageID uint32
	if thing := GetClient().Cli().Things.TypeByInd(int(selected.TypeIDVal)); thing != nil {
		if thing.Desc != nil {
			description.add(thing.Desc)
		}
		imageID = thing.PrettyImage
	}
	return uintptr(windowFieldImage(root.ChildByID(9155), alloc.PointerFromNativeWord(uintptr(imageID)), 1))
}

func clientInventoryDescribeDurability(d clientInventoryDescription, item *client.Drawable, cooperative bool) {
	if cooperative {
		if item.ItemMaxDurability == 0 {
			d.label("IdentifyDurabilityIndestructable", 2583)
			return
		}
		current, maximum := inventoryIdentifyDurability(item)
		d.text(clientInventoryStatText("IdentifyDurability", 2575, int(current), int(maximum)))
		return
	}
	labels := [...]struct {
		key  string
		line int32
	}{
		{"IdentifyDurabilityNoDamage", 2595},
		{"IdentifyDurabilitySlight", 2599},
		{"IdentifyDurabilityModerate", 2603},
		{"IdentifyDurabilitySevere", 2607},
		{"IdentifyDurabilityIndestructable", 2591},
	}
	label := labels[itemHealthBucket57B190(uint16(item.ItemDurability), uint16(item.ItemMaxDurability))]
	d.label(label.key, label.line)
}

func clientInventoryDescribeArmor(d clientInventoryDescription, item *client.Drawable) {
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
	armor := clientInventoryStatInt(scale*float64(coefficient)*1000 + 0.5)
	if uint32(item.ObjSubClass)&2 != 0 {
		d.label("ArmorValueLabelNA", 2647)
	} else {
		d.text(clientInventoryStatText("ArmorValueLabel", 2649, armor, 0))
	}
	d.gap(1063664)
}

func clientInventoryIdentifyWeaponModifier(srv *server.Server, item *client.Drawable, pl *server.Player) (*server.Modifier, bool) {
	arrow := memmap.PtrUint32(0x5D4594, 1063644)
	bolt := memmap.PtrUint32(0x5D4594, 1063648)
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

func clientInventoryDescribeWeapon(d clientInventoryDescription, item *client.Drawable, cooperative bool) {
	srv := GetServer().S()
	pl := LocalClientPlayer_853BB0()
	def, knownAmmo := clientInventoryIdentifyWeaponModifier(srv, item, pl)
	if def == nil || pl == nil {
		d.label("WeaponDamageLabelNA", 2770)
		d.gap(1063668)
		return
	}
	lightning := inventoryPreHitAmount(item, inventoryIdentifyAttackIDs[0])
	fire := inventoryPreHitAmount(item, inventoryIdentifyAttackIDs[1])
	scale := 1.0
	modifier := (*server.ModifierEff)(inventoryDrawableItemData(item).EffectivenessModifier)
	if modifier != nil && modifier.Attack.Callback == inventoryIdentifyAttackIDs[2] {
		scale = float64(modifier.Attack.FloatArg)
	}
	damage := srv.CalcBoltDamage4EF1E0(int32(pl.Info().Strength()), def)
	total := float32(damage*scale + float64(lightning) + float64(fire))
	minimum := float64(def.MinimumDamage)
	if cooperative && def.TypeInd == memmap.Uint32(0x5D4594, 1063648) {
		minimum = float64(srv.Balance.Float(alloc.GoString((*byte)(memmap.PtrOff(0x587000, 137632)))))
	}
	base := float32(minimum * scale)
	strength := total - base - fire - lightning
	if strength < 0 {
		total -= strength
		strength = 0
	}
	switch {
	case uint32(item.ObjSubClass)&0xc != 0:
		d.label("WeaponDamageLabelNA", 2770)
	case uint32(item.ObjSubClass)&2 == 0 || knownAmmo:
		d.damage("WeaponDamageLabel", 2776, "", total)
	default:
		d.damage("WeaponDamageLabelUnknownPlus", 2773, "", total)
	}
	d.damage("BaseDamageLabel", 2785, "  ", base)
	d.damage("StrengthDamageLabel", 2792, "  ", strength)
	if fire > 0 {
		d.damage("FireDamageLabel", 2801, "  ", fire)
	}
	if lightning > 0 {
		d.damage("ElectricalDamageLabel", 2811, "  ", lightning)
	}
	d.gap(1063668)
}

func clientInventoryDescribeEnchantments(d clientInventoryDescription, item *client.Drawable) {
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
		d.label("IdentifySpecialAttributes", 2835)
		d.label("IdentifyUnknown", 2837)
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
		d.label("IdentifySpecialAttributes", 2851)
		d.text("  " + alloc.GoString16(first))
	} else if second != nil {
		d.label("IdentifySpecialAttributes", 2868)
	}
	if second != nil {
		d.text("  " + alloc.GoString16(second))
	}
	if first != nil || second != nil {
		d.gap(1063672)
	}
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

func inventoryIdentifyDurability(item *client.Drawable) (current, maximum float32) {
	current, maximum = float32(item.ItemDurability), float32(item.ItemMaxDurability)
	if uint32(item.ObjClass)&0x13001000 == 0 {
		return current, maximum
	}
	modifier := (*server.ModifierEff)(inventoryDrawableItemData(item).MaterialModifier)
	if modifier != nil && modifier.Defend.Callback == modifierDefendScalarIDs[1] {
		multiplier := float64(modifier.Defend.FloatArg)
		current = float32(server.X87TruncateSignedDWORD419A70(float32(float64(current) * multiplier)))
		maximum = float32(server.X87TruncateSignedDWORD419A70(float32(float64(maximum) * multiplier)))
	}
	return current, maximum
}

func applyModifierDamageMultiplier4E04C0(effect *server.ModifierEff, damage *float32) {
	if effect != nil && damage != nil {
		*damage = server.ModifierScalarMultiply32(*damage, effect.Attack.FloatArg)
	}
}
