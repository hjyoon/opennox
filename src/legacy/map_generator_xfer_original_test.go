package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// These stock records cover empty prototype groups with different selectors,
// callback flags, versions, and both final inventory outcomes.
func TestOriginalMapGeneratorTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_GENERATOR_XFER", "testdata/map_generator_xfer_original.json", 30)
}

func runOriginalMapGeneratorXferCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase, transferInventory func(uint16, *server.Object, int32) int32) (int32, []uint32) {
	t.Helper()
	initial := tc.Initial
	data := &server.MonsterGenUpdateData{
		SpawnRate:             [3]uint8{uint8(initial[0]), uint8(initial[1]), uint8(initial[2])},
		QuestSpawnRate:        [3]uint8{uint8(initial[3]), uint8(initial[4]), uint8(initial[5])},
		ActiveCount:           uint8(initial[6]),
		MaxActive:             uint8(initial[7]),
		LastSpawnAttemptFrame: initial[8],
		SpawnTriggerFlags:     initial[9],
		ScriptDamage:          server.ScriptCallback{Flags: initial[10], Func: int32(initial[11])},
		ScriptDeath:           server.ScriptCallback{Flags: initial[12], Func: int32(initial[13])},
		ScriptCollision:       server.ScriptCallback{Flags: initial[14], Func: int32(initial[15])},
		ScriptSpawn:           server.ScriptCallback{Flags: initial[16], Func: int32(initial[17])},
	}
	obj.UpdateData = unsafe.Pointer(data)
	deps := monsterGeneratorXferRuntimeDeps4F7130(cf, obj)
	deps.transferInventory = transferInventory
	result := monsterGeneratorXferNative4F7130(cf, obj, deps)
	for slot, prototype := range data.SpawnTemplates {
		if prototype != nil {
			t.Errorf("unexpected prototype at slot %d", slot)
		}
	}
	fields := []uint32{
		uint32(data.SpawnRate[0]), uint32(data.SpawnRate[1]), uint32(data.SpawnRate[2]),
		uint32(data.QuestSpawnRate[0]), uint32(data.QuestSpawnRate[1]), uint32(data.QuestSpawnRate[2]),
		uint32(data.ActiveCount), uint32(data.MaxActive), data.LastSpawnAttemptFrame, data.SpawnTriggerFlags,
		data.ScriptDamage.Flags, uint32(data.ScriptDamage.Func), data.ScriptDeath.Flags, uint32(data.ScriptDeath.Func),
		data.ScriptCollision.Flags, uint32(data.ScriptCollision.Func), data.ScriptSpawn.Flags, uint32(data.ScriptSpawn.Func),
	}
	return result, fields
}
