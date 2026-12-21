package legacy

import (
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	itemTooltipScratchOffset_715E1C = 0x715E1C - 0x5D4594
	itemTooltipInitialOffset_71661C = 0x71661C - 0x5D4594
	itemTooltipSourceFile_5B312C    = `C:\NoxPost\src\client\Gui\ToolTip.c`
	tooltipNoCatalogText_58D65C     = "***FATAL*** String Manager failed to initilaized properly"
)

// The factory is a test seam for exercising the real C entry without replacing
// its native pointer ABI. Dependencies are resolved only on the selected branch.
var clientItemTooltipDepsFactory_4BF050 = func() clientItemTooltipDeps_4BF050 {
	return clientItemTooltipDeps_4BF050{
		scratch:      memmap.PtrUint16(0x5D4594, itemTooltipScratchOffset_715E1C),
		initial:      memmap.PtrUint16(0x5D4594, itemTooltipInitialOffset_71661C),
		space:        alloc.InternCString16(" "),
		prefixFormat: alloc.InternCString16("%s "),
		copyText:     copyLegacyWide,
		appendText:   appendLegacyWide,
		formatText: func(dst, format *uint16, arg unsafe.Pointer) {
			values := [...]formatValue{{text: arg}}
			formatWithArgs(dst, 0x3fffffff, format, formatArguments{values: values[:]})
		},
		prettyName: func(id uint32) *uint16 {
			if thing := GetClient().Cli().Things.TypeByInd(int(int32(id))); thing != nil {
				return thing.PrettyName
			}
			return nil
		},
		typeName: func(id uint32) *byte {
			if thing := GetClient().Cli().Things.TypeByInd(int(int32(id))); thing != nil {
				return thing.Name
			}
			return nil
		},
		weaponDef: func(id uint32) *server.Modifier {
			return GetServer().S().Modif.WeaponDefinitionByType_413250(int(int32(id)))
		},
		armorDef: func(id uint32) *server.Modifier {
			return GetServer().S().Modif.ArmorDefinitionByType_413270(int(int32(id)))
		},
		language:   func() int { return GetServer().S().Strings().Lang() },
		loadString: loadItemTooltipString_40F1D0,
		spellTitle: func(id uint32) *uint16 {
			return spellTitleWide(int(int32(id)))
		},
		creatureName: func(id uint32) *uint16 {
			return fieldGuideNameWide(int(int32(id)))
		},
		abilityName: func(id uint32) *uint16 {
			return bookAbilityTitleWide(int(int32(id)))
		},
		unitCode: func(drawable *client.Drawable) uint16 {
			return uint16(objectFieldDrawableCode578B00(drawable))
		},
		send: Nox_xxx_netClientSend2_4E53C0,
	}
}

func loadItemTooltipString_40F1D0(key string, _ int) *uint16 {
	world := GetServer().S()
	if !world.Strings().Loaded() {
		return alloc.InternCString16(tooltipNoCatalogText_58D65C)
	}
	if variant, ok := world.LocalizedVariant_40F1D0(strman.ID(key), itemTooltipSourceFile_5B312C); ok {
		return alloc.InternCString16(variant.Str)
	}
	// The missing-label path in GAME.EXE 0040F2C2 returns the original key.
	return alloc.InternCString16(key)
}

// ClientItemTooltip_4BF050 formats the tooltip for a drawable item.
func ClientItemTooltip_4BF050(drawable *client.Drawable) string {
	return alloc.GoString16(ClientItemTooltipUTF16_4BF050(drawable))
}

// ClientItemTooltipUTF16_4BF050 exposes the original item tooltip buffer.
func ClientItemTooltipUTF16_4BF050(drawable *client.Drawable) *uint16 {
	return clientItemTooltipWide_4BF050(drawable, clientItemTooltipDepsFactory_4BF050())
}

// Deprecated: Use ClientItemTooltip_4BF050.
func Nox_xxx_clientAskInfoMb_4BF050(drawable *client.Drawable) string {
	return ClientItemTooltip_4BF050(drawable)
}
