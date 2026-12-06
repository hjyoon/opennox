package opennox

import (
	"image"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// The name search at 005142A4 reads MSG_FX_ names from 005C1594
// through 005C1604. A recognized name can select the no-op dispatch arm.
var classicScriptEffectOpcodes_5C1594 = map[string]netmsg.Op{
	"summon":                 netmsg.MSG_FX_SUMMON,
	"summon_cancel":          netmsg.MSG_FX_SUMMON_CANCEL,
	"shield":                 netmsg.MSG_FX_SHIELD,
	"blue_sparks":            netmsg.MSG_FX_BLUE_SPARKS,
	"yellow_sparks":          netmsg.MSG_FX_YELLOW_SPARKS,
	"cyan_sparks":            netmsg.MSG_FX_CYAN_SPARKS,
	"violet_sparks":          netmsg.MSG_FX_VIOLET_SPARKS,
	"explosion":              netmsg.MSG_FX_EXPLOSION,
	"lesser_explosion":       netmsg.MSG_FX_LESSER_EXPLOSION,
	"counterspell_explosion": netmsg.MSG_FX_COUNTERSPELL_EXPLOSION,
	"thin_explosion":         netmsg.MSG_FX_THIN_EXPLOSION,
	"teleport":               netmsg.MSG_FX_TELEPORT,
	"smoke_blast":            netmsg.MSG_FX_SMOKE_BLAST,
	"damage_poof":            netmsg.MSG_FX_DAMAGE_POOF,
	"lightning":              netmsg.MSG_FX_LIGHTNING,
	"energy_bolt":            netmsg.MSG_FX_ENERGY_BOLT,
	"chain_lightning_bolt":   netmsg.MSG_FX_CHAIN_LIGHTNING_BOLT,
	"drain_mana":             netmsg.MSG_FX_DRAIN_MANA,
	"charm":                  netmsg.MSG_FX_CHARM,
	"greater_heal":           netmsg.MSG_FX_GREATER_HEAL,
	"magic":                  netmsg.MSG_FX_MAGIC,
	"spark_explosion":        netmsg.MSG_FX_SPARK_EXPLOSION,
	"death_ray":              netmsg.MSG_FX_DEATH_RAY,
	"sentry_ray":             netmsg.MSG_FX_SENTRY_RAY,
	"ricochet":               netmsg.MSG_FX_RICOCHET,
	"jiggle":                 netmsg.MSG_FX_JIGGLE,
	"green_bolt":             netmsg.MSG_FX_GREEN_BOLT,
	"green_explosion":        netmsg.MSG_FX_GREEN_EXPLOSION,
	"white_flash":            netmsg.MSG_FX_WHITE_FLASH,
}

// emitScriptEffect_514210 decodes the classic effect operands and follows
// the selected GAME.EXE dispatch arm. PE32 file offset 0x114210.
func emitScriptEffect_514210(vm noxscript.VM) int {
	script := vm.(*noxScript)
	destination := script.PopPointf()
	origin := script.PopPointf()
	opcode := classicScriptEffectOpcodes_5C1594[legacycrt.ASCIINameKey_407B00(script.PopString())]
	offset := script.DPos()
	switch opcode {
	case netmsg.MSG_FX_BLUE_SPARKS, netmsg.MSG_FX_YELLOW_SPARKS, netmsg.MSG_FX_CYAN_SPARKS, netmsg.MSG_FX_VIOLET_SPARKS,
		netmsg.MSG_FX_EXPLOSION, netmsg.MSG_FX_LESSER_EXPLOSION, netmsg.MSG_FX_COUNTERSPELL_EXPLOSION, netmsg.MSG_FX_THIN_EXPLOSION,
		netmsg.MSG_FX_TELEPORT, netmsg.MSG_FX_SMOKE_BLAST, netmsg.MSG_FX_DAMAGE_POOF, netmsg.MSG_FX_RICOCHET, netmsg.MSG_FX_WHITE_FLASH:
		script.s.SendPointFX_522FF0(opcode, scriptEffectOrigin_51423E(origin, offset))
	case netmsg.MSG_FX_LIGHTNING, netmsg.MSG_FX_DRAIN_MANA, netmsg.MSG_FX_CHARM, netmsg.MSG_FX_GREATER_HEAL, netmsg.MSG_FX_DEATH_RAY, netmsg.MSG_FX_SENTRY_RAY:
		script.s.SendRayFX_5232F0(opcode, scriptEffectRayEndpoint_51431A(origin, offset), scriptEffectRayEndpoint_51431A(destination, offset))
	case netmsg.MSG_FX_SPARK_EXPLOSION:
		strength := byte(server.X87TruncateSignedDWORD419A70(destination.X))
		script.s.SendSparkExplosionFX_5231B0(scriptEffectOrigin_51423E(origin, offset), strength)
	case netmsg.MSG_FX_JIGGLE:
		center := scriptEffectOrigin_51423E(origin, offset)
		script.s.EarthquakeFromNative4D9110(&center, server.X87TruncateSignedDWORD419A70(destination.X))
	case netmsg.MSG_FX_GREEN_BOLT:
		// GAME.EXE 00514301 passes uninitialized endpoints. OpenNox
		// uses the two supplied points for this effect.
		delta := script.DPosf()
		script.s.SendGreenBoltFX_523790(origin.Add(delta).Point(), destination.Add(delta).Point(), 30)
	}
	return 0
}

// scriptEffectOrigin_51423E adds the signed map offset before storing the
// effect origin as binary32. GAME.EXE PE32 file offset 0x11423E.
func scriptEffectOrigin_51423E(position types.Pointf, offset image.Point) types.Pointf {
	x := legacycrt.Add53TowardZero(float64(int32(offset.X)), float64(position.X))
	y := legacycrt.Add53TowardZero(float64(int32(offset.Y)), float64(position.Y))
	return types.Ptf(legacycrt.Float32TowardZero(x), legacycrt.Float32TowardZero(y))
}

// scriptEffectRayEndpoint_51431A converts each coordinate to a signed DWORD
// before adding the integer offset. GAME.EXE PE32 file offset 0x11431A.
func scriptEffectRayEndpoint_51431A(position types.Pointf, offset image.Point) image.Point {
	x := server.X87TruncateSignedDWORD419A70(position.X) + int32(offset.X)
	y := server.X87TruncateSignedDWORD419A70(position.Y) + int32(offset.Y)
	return image.Pt(int(x), int(y))
}
