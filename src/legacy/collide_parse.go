package legacy

import (
	"fmt"
	"slices"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const unknownLegacyDamageType = int32(object.DamageAirborneElectric) + 1

func damageTypeNamed4E0A00(name string) int32 {
	if name, ok := strings.CutPrefix(name, "DAMAGE_"); ok {
		index := slices.Index(object.DamageTypeNames[:unknownLegacyDamageType], name)
		if index >= 0 {
			return int32(index)
		}
	}
	return unknownLegacyDamageType
}

func objectCollideParser[T any](parse func(*byte, *T) bool) server.ObjectParseFunc {
	return func(obj *server.ObjectType, args []string) error {
		text, free := alloc.CString(strings.Join(args, " "))
		defer free()
		if !parse(text, (*T)(obj.CollideData)) {
			return fmt.Errorf("cannot parse collide data for %q", obj.ID())
		}
		return nil
	}
}

func registerParsedObjectCollide[T any](name string, address unsafe.Pointer, collide server.CollideFunc, parse func(*byte, *T) bool) {
	var record T
	server.RegisterObjectCollideGo(name, address, collide, unsafe.Sizeof(record))
	server.RegisterObjectCollideParse(name, objectCollideParser(parse))
}

func parseProjectileCollideRecord(args *byte, record *server.ProjectileCollideData) bool {
	return readProjectileCollisionParameter_536D80(args, &record.Damage)
}

func readProjectileCollisionParameter_536D80(args *byte, data *int32) bool {
	if value, ok := server.ParseCRTDecimal32(alloc.GoString(args)); ok {
		*data = value
	}
	return true
}

func readAudioCollisionSound_536DA0(args *byte, data *server.AudioEventCollideData) bool {
	name, _ := scanThingWord(alloc.GoString(args))
	id := sound.ByLegacyName_40AF50(name)
	data.Sound = uint32(id)
	return id != 0
}

func parseCollideSpark(args *byte, data *server.SparkExplosionCollideData) bool {
	value, ok := server.ParseCRTDecimal32(alloc.GoString(args))
	if !ok {
		// The original scan leaves the input address in its stack slot.
		value = int32(uint8(uintptr(unsafe.Pointer(args))))
	}
	data.Power = uint8(value)
	return true
}

func parseCollideDamage(args *byte, cfg *server.DamageCollideData) bool {
	tokens := legacyByteTokens{next: args}
	value := alloc.GoString(tokens.take(" "))
	damage, _ := server.ParseCRTDecimal32(value)
	cfg.Damage = uint8(damage)
	cfg.DamageType = damageTypeNamed4E0A00(alloc.GoString(tokens.take(" ")))
	return cfg.DamageType != unknownLegacyDamageType
}

func parseCollideManaDrain(args *byte, data *server.ManaDrainCollideData) bool {
	tokens := legacyByteTokens{next: args}
	amount, _ := server.ParseCRTDecimal32(alloc.GoString(tokens.take(" ")))
	data.Amount = uint8(amount)
	return true
}

func readMonsterArrowCollisionDamage_536E80(args *byte, cfg *server.MonsterArrowCollideData) bool {
	tokens := legacyByteTokens{next: args}
	damage, _ := server.ParseCRTDecimal32(alloc.GoString(tokens.take(" ")))
	// GAME.EXE restarts tokenization at the original address after the first
	// token has been terminated, so both fields use its value.
	cfg.CoopDamage, cfg.NonCoopDamage = damage, damage
	return true
}
