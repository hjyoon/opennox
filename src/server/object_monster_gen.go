package server

type MonsterGenUpdateData struct {
	SpawnTemplates        [12]*Object    // PE32 +0x00. Three groups of four, selected by 0054EB4C.
	ScriptDamageFlags     uint32         // PE32 +0x30. 004E27D0 dispatches the generator damage callback.
	ScriptDamageFunc      uint32         // PE32 +0x34.
	ScriptDeathFlags      uint32         // PE32 +0x38. 0054CB10 dispatches the generator death callback.
	ScriptDeathFunc       uint32         // PE32 +0x3C.
	ScriptSpawnFlags      uint32         // PE32 +0x40. 0054F070 dispatches the callback after creating the monster.
	ScriptSpawnFunc       uint32         // PE32 +0x44.
	ScriptCollision       ScriptCallback // PE32 +0x48.
	SpawnRate             [3]uint8       // 20, 80; normal-mode selector per generator group
	QuestSpawnRate        [3]uint8       // 20, 83; Quest selector per generator group
	ActiveCount           uint8          // 21, 86
	MaxActive             uint8          // 21, 87
	LastSpawnAttemptFrame uint32         // PE32 +0x58. Written at 0054EB74 after an attempt at an accepted position.
	SpawnTriggerFlags     uint32         // PE32 +0x5C. 0054EC09 and 0054EC2D select proximity or line of sight.
	HealthSamples         [32]uint16     // 24, 96; per-recipient damage-number cache
	UpdateRecordTailWord  uint32         // PE32 +0xA0. Last word of the 0xA4-byte record registered at 005C9388.
}
