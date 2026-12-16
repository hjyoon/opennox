package server

import "github.com/opennox/libs/object"

// Source-less Damage(..., nil, amount, BLADE) is used by stock map scripts,
// including Wiz01a's ApprenticeStart. The caller preserves the entry flags
// and invulnerability gates and caches the NPC absorption/marker at 004E187E.
// No facing, Reflect, sword or shield prefix runs without a source (004E19CE).
func playerDamageNPCScriptBlade4E17B0(
	target *Object, cached playerDamageGreatSwordContext4E17B0,
	absorption float32, damage int32, r PlayerDamageRuntime4E17B0,
) (handled, result bool) {
	const typ = object.DamageBlade
	reject := func(reason string) (bool, bool) {
		return playerDamageUnsupported4E17B0(r, reason, target, nil, nil, damage, typ)
	}
	liveNPC := func() bool {
		return target.Class().Has(object.ClassMonster) && !target.Class().Has(object.ClassPlayer) && target.UpdateData != nil
	}
	*cached.marker = 0
	if !liveNPC() || !playerDamageArmorReady4E17B0(target, r) || !liveNPC() {
		return reject("unsupported NPC scripted BLADE armor record")
	}
	// Case 0 enters the full-armor calculation at 004E1F84.
	var effective int32
	PlayerDamageCarry4E20F0(target, &effective, playerDamageFullArmorAmount4E17B0(absorption, damage))
	playerDamageApplyArmor4E17B0(target, nil, nil, damage-effective, typ, r)
	if !liveNPC() {
		return reject("unsupported live NPC scripted BLADE marker record")
	}
	if *cached.marker == 0 {
		*cached.marker, *cached.markerType = 2, uint32(typ)
	}
	if damage > 0 && effective == 0 {
		effective = 1
	}
	// 004E2025 queries GodMode after durability/marker; only a player
	// is immune. Do not turn that debug flag into NPC script immunity.
	if r.GodMode != nil && r.GodMode() && target.Class().Has(object.ClassPlayer) {
		return true, true
	}
	if r.QuestMode != nil && r.QuestMode() {
		if r.QuestDamageScale == nil {
			return reject("missing NPC scripted BLADE Quest scale")
		}
		effective = scalePlayerDamageForQuest_4E2052(effective, r.QuestDamageScale())
	}
	if r.DefaultDamage == nil {
		return reject("missing NPC scripted BLADE default damage")
	}
	return true, r.DefaultDamage(target, nil, nil, effective, typ)
}
