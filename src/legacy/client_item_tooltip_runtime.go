package legacy

import (
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The factory is a test seam for exercising the real C entry without replacing
// its native pointer ABI. Dependencies are resolved only on the selected branch.
var clientItemTooltipDepsFactory_4BF050 = func() clientItemTooltipDeps_4BF050 {
	return clientItemTooltipDeps_4BF050{
		scratch:      (*uint16)(memmap.PtrOff(0x5D4594, 1317000)),
		initial:      (*uint16)(memmap.PtrOff(0x5D4594, 1319048)),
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
		language: func() int { return int(GetServer().S().Strings().Lang()) },
		loadString: func(id string, _ int) *uint16 {
			return alloc.InternCString16(GetServer().S().Strings().GetStringInFile(strman.ID(id), `C:\NoxPost\src\client\Gui\ToolTip.c`))
		},
		spellTitle: func(id uint32) *uint16 {
			return spellTitleWide(int(int32(id)))
		},
		creatureName: func(id uint32) *uint16 {
			return fieldGuideNameWide(int(int32(id)))
		},
		abilityName: func(id uint32) *uint16 {
			return alloc.InternCString16(AbilityDisplayName_425260(int(int32(id))))
		},
		unitCode: func(drawable *client.Drawable) uint16 {
			return uint16(objectFieldDrawableCode578B00(drawable))
		},
		send: Nox_xxx_netClientSend2_4E53C0,
	}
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
