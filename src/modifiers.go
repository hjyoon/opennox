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
	modifierColorsOnce.Do(sub_4A62B0)
	for it := noxServer.Modif.ArmorDefinitions_611C6C; it != nil; it = it.Next {
		switch it.Name() {
		case "StreetPants":
			legacy.Set_dword_5d4594_1308156(it.C())
		case "StreetShirt":
			legacy.Set_dword_5d4594_1308160(it.C())
		case "StreetSneakers":
			legacy.Set_dword_5d4594_1308164(it.C())
		}
	}
}

func sub_4A62B0() {
	s := noxServer
	arr := memmap.PtrT[[3][32]types.RGB](0x5D4594, 1307796)
	copy(arr[:], s.Modif.Colors[:])
}

func nox_xxx_fireRingEffect_4E05B0(a1 unsafe.Pointer, a2p, src, a4p *server.Object) {
	if src != nil {
		sa, free := alloc.New(server.SpellAcceptArg{})
		defer free()
		sa.Obj = nil
		sa.Pos = src.PosVec
		legacy.CastCleansingFlame_52D5C0(spell.SPELL_CLEANSING_FLAME, src, src, src, sa, int((*server.ModifierEff)(a1).Attack.IntArg))
	}
}

func nox_xxx_blueFREffect_4E05F0(a1 unsafe.Pointer, a2p, src, a4p *server.Object) {
	if src != nil {
		sa, free := alloc.New(server.SpellAcceptArg{})
		defer free()
		sa.Obj = nil
		sa.Pos = src.PosVec
		legacy.CastCleansingFlame_52D5C0(spell.SPELL_CLEANSING_MANA_FLAME, src, src, src, sa, int((*server.ModifierEff)(a1).Attack.IntArg))
	}
}
