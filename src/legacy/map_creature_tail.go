package legacy

import (
	"fmt"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const creatureMapDormancyMask = 0xff << 8 // PE32 MonsterUpdateData +0x5A5.

func transferCreatureMapDormancy(cf *cryptfile.CryptFile, update *server.MonsterUpdateData, version int) error {
	if version < 42 {
		return nil
	}
	dormant, err := monsterRWU8(cf, byte(update.DefinitionLoadOptions>>8))
	if err != nil {
		return fmt.Errorf("field361 high byte: %w", err)
	}
	update.DefinitionLoadOptions = update.DefinitionLoadOptions&^creatureMapDormancyMask | uint32(dormant)<<8
	return nil
}

// The save masks at 005298B0 and 0052B8A0 select Monitor and Migrate.
// Loading merges the whole serialized DWORD into the existing subclass.
func transferCreatureMapSubclasses(cf *cryptfile.CryptFile, obj *server.Object) error {
	const savedSubclasses = object.SubClass(object.MonsterMonitor | object.MonsterMigrate)
	serialized, err := monsterRWU32(cf, uint32(obj.ObjSubClass&savedSubclasses))
	if err != nil {
		return err
	}
	obj.ObjSubClass |= object.SubClass(serialized)
	return nil
}

// The original clears Max (+4), then Cur (+0), separately from Baseline (+2).
func clearDormantCreatureHealth(health *server.HealthData) {
	health.Max, health.Cur = 0, 0
}
