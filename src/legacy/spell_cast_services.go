package legacy

import (
	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/server"
)

func CastArachnaphobia_52DC80(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return arachnaphobiaCastCall52DC80(spellID, source, owner, caster, arg, level)
}

func CastBurn_52C3E0(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return burnCastCall52C3E0(spellID, source, owner, caster, arg, level)
}

func CastCleansingFlame_52D5C0(spellID spell.ID, source, recipient, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return cleansingFlameCastCall52D5C0(spellID, source, recipient, caster, arg, level)
}

func CastEarthquake_52DE40(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return earthquakeCastCall52DE40(spellID, source, owner, caster, arg, level)
}

func CastFist_52D3C0(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return fistCastCall52D3C0(spellID, source, owner, caster, arg, level)
}

func CastFumble_52C060(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return fumbleCastCall52C060(spellID, source, owner, caster, arg, level)
}

func CastInversion_52BEB0(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return inversionCastCall52BEB0(spellID, source, owner, caster, arg, level)
}

func CastLock_52CE90(spellID spell.ID, source, caster, aim *server.Object, arg *server.SpellAcceptArg, level int) int {
	return lockCastCall52CE90(spellID, source, caster, aim, arg, level)
}

func CastMark_52CA80(spellID spell.ID, source, caster, aim *server.Object, arg *server.SpellAcceptArg, level int) int {
	return markCastCall52CA80(spellID, source, caster, aim, arg, level)
}

func CastMarkSlot_52CBD0(spellID spell.ID, source, caster, aim *server.Object, arg *server.SpellAcceptArg, level int) int {
	return markSlotCastCall52CBD0(spellID, source, caster, aim, arg, level)
}

func CastMeteor_52D9D0(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return meteorCastCall52D9D0(spellID, source, owner, caster, arg, level)
}

func CastMeteorShower_52D8A0(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return meteorShowerCastCall52D8A0(spellID, source, owner, caster, arg, level)
}

func CastPoison_52C720(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return poisonCastCall52C720(spellID, source, owner, caster, arg, level)
}

func CastPull_52BFA0(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return pullCastCall52BFA0(spellID, source, owner, caster, arg, level)
}

func CastPush_52C000(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return pushCastCall52C000(spellID, source, owner, caster, arg, level)
}

func CastTelekinesis_52D330(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, power int) int {
	return telekinesisCastCall52D330(spellID, source, owner, caster, arg, power)
}

func CastToxicCloud_52DB60(spellID spell.ID, source, owner, caster *server.Object, arg *server.SpellAcceptArg, level int) int {
	return toxicCloudCastCall52DB60(spellID, source, owner, caster, arg, level)
}

func CastTriggerGlyph_52CCD0(spellID spell.ID, source, caster, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return triggerGlyphCastCall52CCD0(spellID, source, caster, castingObject, arg, level)
}
