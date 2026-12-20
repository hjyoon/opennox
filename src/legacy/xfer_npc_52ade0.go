package legacy

import (
	"fmt"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const npcXferVersion52ADE0 = 62

func npcXferCall52ADE0(cf *cryptfile.CryptFile, obj *server.Object) int32 {
	if err := xferNPCNative52ADE0(cf, obj); err != nil {
		mapLog.Printf("nox_xxx_XFerNPC_52ADE0: %v", err)
		return 0
	}
	return 1
}

// xferNPCNative52ADE0 preserves the GAME.EXE byte stream while keeping every
// live Object, MonsterUpdateData and inventory link at the host pointer width.
func xferNPCNative52ADE0(cf *cryptfile.CryptFile, obj *server.Object) error {
	if cf == nil || obj == nil || obj.UpdateData == nil {
		return fmt.Errorf("missing crypt file, object, or NPC update data")
	}
	if cf.ReadOnly() {
		obj.TakeMonsterActionRefs()
	}
	savedStateFrame := obj.StateFrame
	ud := obj.UpdateDataMonster()
	// 0052AE01 captures the callback names before the map header and base object.
	callbackNames := (*creatureMapCallbackNames)(obj.ExtendedMapData)

	version, err := transferCreatureMapVersion(cf, npcXferVersion52ADE0)
	if err != nil {
		return err
	}

	if cf.ReadOnly() {
		ud.MonsterDef = MonsterDefinitionByType_517560(int(obj.TypeInd))
		if ud.MonsterDef != nil {
			ud.StatusFlags = ud.MonsterDef.DefaultStatusFlags
		}
	}
	if transferMapObjectRecordRuntime_4F4530(cf, obj, int32(version)) == 0 {
		return fmt.Errorf("base object transfer failed")
	}
	if err := transferCreatureMapPrelude528E38(cf, obj, ud, callbackNames, version, true); err != nil {
		return err
	}
	if err := npcXferColors52ADE0(cf, obj); err != nil {
		return err
	}
	if cf.ReadOnly() && version == 31 {
		if err := npcXferVersion31Spells52ADE0(cf); err != nil {
			return err
		}
	}
	if err := monsterXferDefinitionCommon528DB0(cf, ud, obj.HealthData, version, true); err != nil {
		return fmt.Errorf("NPC definition: %w", err)
	}

	refs := new(server.MonsterActionRefs)
	if version >= 41 {
		if err := monsterXferActionData529CE0(cf, obj, refs); err != nil {
			return err
		}
	}
	if err := npcXferTail52ADE0(cf, obj, version); err != nil {
		return err
	}
	return finishNPCMapTransfer52ADE0(cf, obj, version, refs, savedStateFrame)
}

// GAME.EXE 0052B9B4 restores the inventory before normalizing or replaying it.
func finishNPCMapTransfer52ADE0(cf *cryptfile.CryptFile, obj *server.Object, version int, refs *server.MonsterActionRefs, savedStateFrame uint32) error {
	reading := cf.ReadOnly()
	if reading && obj.StateFrame != 0 {
		if err := monsterXferInventory4F3E30(cf, obj, version, obj.StateFrame); err != nil {
			return err
		}
	}

	npcNormalizeEquipped52BA70(obj)
	if reading {
		if noxflags.HasGame(noxflags.GameHost) {
			npcRestoreEquipped52ADE0(obj)
		}
		obj.StoreMonsterActionRefs(refs)
	}
	obj.StateFrame = savedStateFrame
	return nil
}

func npcXferVersion31Spells52ADE0(cf *cryptfile.CryptFile) error {
	if _, err := monsterRWU16(cf, 0); err != nil {
		return fmt.Errorf("version 31 NPC spell prefix: %w", err)
	}
	count, err := monsterRWU8(cf, 0)
	if err != nil {
		return fmt.Errorf("version 31 NPC spell count: %w", err)
	}
	for i := 0; i < int(count); i++ {
		if _, err := monsterRWString8(cf, ""); err != nil {
			return fmt.Errorf("version 31 NPC spell[%d] name: %w", i, err)
		}
		for j := 0; j < 2; j++ {
			if _, err := monsterRWU8(cf, 0); err != nil {
				return fmt.Errorf("version 31 NPC spell[%d] byte %d: %w", i, j, err)
			}
		}
	}
	return nil
}

func npcXferColors52ADE0(cf *cryptfile.CryptFile, obj *server.Object) error {
	ud := obj.UpdateDataMonster()
	for i := range ud.Color {
		cl := ud.Color[i]
		buf := []byte{cl.R, cl.G, cl.B}
		if err := monsterRWBytes528DB0(cf, buf); err != nil {
			return fmt.Errorf("NPC color[%d]: %w", i, err)
		}
		if cf.ReadOnly() {
			cl = server.Color3{R: buf[0], G: buf[1], B: buf[2]}
			obj.SetNPCColor_4E4A90(byte(i), &cl)
		}
	}
	return nil
}

func npcXferTail52ADE0(cf *cryptfile.CryptFile, obj *server.Object, version int) error {
	ud := obj.UpdateDataMonster()
	var err error

	if err := transferCreatureMapDormancy(cf, ud, version); err != nil {
		return err
	}
	if version >= 44 {
		if ud.CurrentPolygonID, err = monsterRWU32(cf, ud.CurrentPolygonID); err != nil {
			return fmt.Errorf("field0: %w", err)
		}
	}
	if version >= 45 {
		var maximum uint32
		if health := obj.HealthData; health != nil {
			maximum = uint32(health.Max)
		}
		maximum, err = monsterRWU32(cf, maximum)
		if err != nil {
			return fmt.Errorf("maximum health: %w", err)
		}
		if health := obj.HealthData; health != nil {
			health.Max = uint16(maximum)
		}
	}
	if version >= 46 {
		if err := transferCreatureMapSubclasses(cf, obj); err != nil {
			return fmt.Errorf("NPC subclass flags: %w", err)
		}
	}
	if version >= 48 {
		health := obj.HealthData
		if health == nil {
			return fmt.Errorf("NPC has no health data")
		}
		if health.Cur, err = monsterRWU16(cf, health.Cur); err != nil {
			return fmt.Errorf("health: %w", err)
		}
	}
	// GAME.EXE 0052B8DA..0052B965 gates each later field separately.
	// In particular, version-60 Kalen ends after voice, before buffs/poison.
	if version >= 51 {
		if obj.Experience, err = monsterRWF32(cf, obj.Experience); err != nil {
			return fmt.Errorf("experience: %w", err)
		}
	}
	if version >= 52 {
		if err := monsterXferVoice528DB0(cf, ud); err != nil {
			return fmt.Errorf("NPC voice: %w", err)
		}
	}
	if version >= 61 {
		if err := monsterXferBuffs52AAB0(cf, obj); err != nil {
			return err
		}
	}
	var poison byte
	if version >= 62 {
		if poison, err = monsterRWU8(cf, obj.PoisonLevel); err != nil {
			return fmt.Errorf("poison: %w", err)
		}
	}
	if !cf.ReadOnly() {
		return nil
	}
	if poison != 0 {
		setSomePoisonDataCall4EEA90(obj, int32(poison))
	}
	if ud.DefinitionLoadOptions&creatureMapDormancyMask != 0 && noxflags.HasGame(noxflags.GameHost) {
		// GAME.EXE 0052B98C skips the stores for NPCs without health data.
		if health := obj.HealthData; health != nil {
			clearDormantCreatureHealth(health)
		}
	}
	if obj.ObjFlags.Has(object.FlagDead) {
		obj.ObjFlags |= object.FlagNoCollide
	}
	return nil
}
