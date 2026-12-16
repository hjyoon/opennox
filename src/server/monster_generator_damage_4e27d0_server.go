package server

import (
	"encoding/binary"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

// MonsterGeneratorDamageRuntime4E27D0 supplies services outside the object
// layout for the native-width restoration of GAME.EXE 004E27D0.
type MonsterGeneratorDamageRuntime4E27D0 struct {
	Frame   func() uint32
	PointFX func(byte, byte, types.Pointf)
	Audio   func(int, *Object)
	Script  func(*ScriptCallback, *Object, *Object, ScriptEventType)
	Default DamageFunc
}

func monsterGeneratorDamagePointFXPacket523150(op, subtype byte, pos types.Pointf) [6]byte {
	var packet [6]byte
	packet[0] = op
	packet[1] = subtype
	binary.LittleEndian.PutUint16(packet[2:4], uint16(netFXTruncateSignedDWORD419A70(pos.X)))
	binary.LittleEndian.PutUint16(packet[4:6], uint16(netFXTruncateSignedDWORD419A70(pos.Y)))
	return packet
}

// Nox_xxx_netSendPointFx2_523150 restores the fixed six-byte point-effect
// packet built by GAME.EXE 00523150.
func (s *Server) Nox_xxx_netSendPointFx2_523150(op, subtype byte, pos types.Pointf) {
	s.SendMonsterGeneratorDamagePointFX4E27D0(op, subtype, &pos)
}

// MonsterGeneratorDamage4E27D0 adapts the typed damage contract to the
// registered callback's native-width implementation.
func MonsterGeneratorDamage4E27D0(
	target, source, weapon *Object,
	damage int32,
	typ object.DamageType,
	runtime MonsterGeneratorDamageRuntime4E27D0,
) bool {
	return MonsterGeneratorDamageNative4E27D0(target, source, weapon, damage, int32(typ), MonsterGeneratorDamageNativeRuntime4E27D0{
		Frame: runtime.Frame,
		PointFX: func(op, subtype byte, point *types.Pointf) {
			runtime.PointFX(op, subtype, *point)
		},
		Audio: func(id int32, target *Object) {
			runtime.Audio(int(id), target)
		},
		GetHP: UnitGetHP4EE780,
		Default: func(target, source, weapon *Object, damage, typ int32) int32 {
			if runtime.Default(target, source, weapon, damage, object.DamageType(typ)) {
				return 1
			}
			return 0
		},
		Script:      runtime.Script,
		SetStatus:   (*Object).SetXStatus,
		UnsetStatus: (*Object).UnsetXStatus,
	}) != 0
}
