package legacy

import (
	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// finishMonsterMapTransfer529A6E restores the inventory before applying
// monster defaults and rebuilding the Bomber glyph. A failed inventory transfer
// returns before the saved frame can replace the pending inventory count.
func finishMonsterMapTransfer529A6E(
	cf *cryptfile.CryptFile,
	obj *server.Object,
	update *server.MonsterUpdateData,
	version int,
	refs *server.MonsterActionRefs,
	savedStateFrame uint32,
) error {
	if cf.ReadOnly() {
		obj.StoreMonsterActionRefs(refs)
		if obj.StateFrame != 0 {
			if err := monsterXferInventory4F3E30(cf, obj, version, obj.StateFrame); err != nil {
				obj.TakeMonsterActionRefs()
				return err
			}
		}
		if noxflags.HasGame(noxflags.GameMapEditor) || SoloMapRestoreInWorld(obj.Server()).Pending_751F44 == 0 {
			monsterOnSpawnNative529BC0(obj, obj.Server)
		}
		restoreMonsterMapGlyph529AE3(obj, update)
	}
	obj.StateFrame = savedStateFrame
	return nil
}

func restoreMonsterMapGlyph529AE3(obj *server.Object, update *server.MonsterUpdateData) {
	if obj == nil || !obj.Class().Has(object.ClassMonster) || !obj.MonsterClass().Has(object.MonsterBomber) {
		return
	}
	srv := obj.Server()
	glyphType := srv.Types.MonsterMapGlyphType_833B20()
	hasGlyph := false
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if uint32(item.TypeInd) == glyphType {
			hasGlyph = true
		}
	}
	count := update.BomberGlyphSpells().Count()
	if hasGlyph || count == 0 {
		return
	}
	glyph := srv.NewObjectByTypeID("Glyph")
	if glyph != nil {
		if glyph.InitData == nil {
			return
		}
		data := glyph.InitDataGlyph()
		// 00529B72 reads the live slots after allocation and copies the
		// prefix of the length counted before allocation.
		spells := update.BomberGlyphSpells()
		copy(data.Spells[:count], spells[:count])
		data.SetSpellCount(count)
		data.SpellArg = server.SpellAcceptArg{Pos: obj.Pos()}
	}
	PutInventoryItem_4F3070(obj, glyph, 1)
}
