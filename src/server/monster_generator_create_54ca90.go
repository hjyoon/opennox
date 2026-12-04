package server

import "math"

// MonsterGeneratorCreateNative54CA90 restores GAME.EXE 0054CA90 against the
// native-width MonsterGenUpdateData layout. The original C callback addresses
// these fields through PE32 byte offsets and therefore cannot initialize the
// widened leading Object pointer array on 64-bit hosts.
func MonsterGeneratorCreateNative54CA90(obj *Object) {
	update := (*MonsterGenUpdateData)(obj.UpdateData)
	update.SpawnTriggerFlags = monsterGeneratorTriggerSight
	update.ScriptDamageFunc = math.MaxUint32
	update.ScriptDeathFunc = math.MaxUint32
	update.ScriptCollision.Func = -1
	update.ScriptSpawnFunc = math.MaxUint32
}
