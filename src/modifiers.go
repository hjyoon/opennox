package opennox

import (
	"sync"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var modifierColorsOnce sync.Once

func initCharacterClothingColors_4A5E90() {
	modifierColorsOnce.Do(copyCharacterClothingPalette_4A62B0)
	for definition := noxServer.Modif.ArmorDefinitions_611C6C; definition != nil; definition = definition.Next {
		switch definition.Name() {
		case "StreetPants":
			legacy.SetStreetPantsModifier_713B90(definition.C())
		case "StreetShirt":
			legacy.SetStreetShirtModifier_713B94(definition.C())
		case "StreetSneakers":
			legacy.SetStreetSneakersModifier_713B98(definition.C())
		}
	}
}

func copyCharacterClothingPalette_4A62B0() {
	srv := noxServer
	palette := memmap.PtrT[[3][32]types.RGB](0x5D4594, legacy.CharacterClothingPaletteOffset_713A28)
	copy(palette[:], srv.Modif.Colors[:])
}

func applyFireRingModifier_4E05B0(effect unsafe.Pointer, _, owner, _ *server.Object) {
	if owner != nil {
		castArgs, free := alloc.New(server.SpellAcceptArg{})
		defer free()
		castArgs.Obj = nil
		castArgs.Pos = owner.WorldPosition
		legacy.CastCleansingFlame_52D5C0(spell.SPELL_CLEANSING_FLAME, owner, owner, owner, castArgs, int((*server.ModifierEff)(effect).Attack.IntArg))
	}
}

func applyBlueFireRingModifier_4E05F0(effect unsafe.Pointer, _, owner, _ *server.Object) {
	if owner != nil {
		castArgs, free := alloc.New(server.SpellAcceptArg{})
		defer free()
		castArgs.Obj = nil
		castArgs.Pos = owner.WorldPosition
		legacy.CastCleansingFlame_52D5C0(spell.SPELL_CLEANSING_MANA_FLAME, owner, owner, owner, castArgs, int((*server.ModifierEff)(effect).Attack.IntArg))
	}
}
