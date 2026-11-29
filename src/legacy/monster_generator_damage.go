package legacy

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

var monsterGeneratorDamageRuntimeForCall4E27D0 = monsterGeneratorDamageDefaultRuntime4E27D0

func monsterGeneratorDamageDefaultRuntime4E27D0() server.MonsterGeneratorDamageNativeRuntime4E27D0 {
	legacyServer := GetServer()
	s := legacyServer.S()
	return server.MonsterGeneratorDamageNativeRuntime4E27D0{
		Frame:   s.Frame,
		PointFX: s.SendMonsterGeneratorDamagePointFX4E27D0,
		Audio: func(id int32, unit *server.Object) {
			s.Audio.EventObj(sound.ID(id), unit, 0, 0)
		},
		GetHP: server.UnitGetHP4EE780,
		Default: func(unit, source, weapon *server.Object, damage, typ int32) int32 {
			return int32(bool2int(defaultDamageCallNative4E0B30(unit, source, weapon, damage, object.DamageType(typ))))
		},
		Script: func(block *server.ScriptCallback, source, unit *server.Object, event server.ScriptEventType) {
			legacyServer.NoxScriptC().ScriptCallback(block, source, unit, event)
		},
		SetStatus:   (*server.Object).SetXStatus,
		UnsetStatus: (*server.Object).UnsetXStatus,
	}
}

func Nox_xxx_damageMonsterGen_4E27D0(unit, source, weapon *server.Object, damage, typ int32) int32 {
	return server.MonsterGeneratorDamageNative4E27D0(unit, source, weapon, damage, typ, monsterGeneratorDamageRuntimeForCall4E27D0())
}
