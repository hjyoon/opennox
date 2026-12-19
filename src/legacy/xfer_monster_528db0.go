package legacy

import (
	"encoding/binary"
	"fmt"
	"io"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	monsterXferVersion528DB0          = 64
	shopItemRewardNameVersion52A840   = 47
	shopItemLegacyPrefixRemoved52A840 = 50
)

func monsterParseSpellID528DB0(name string) (spell.ID, error) {
	id := spell.ParseID(name)
	// ParseID returns zero both for an unknown name and for the serialized
	// SPELL_INVALID sentinel. The latter is present in original Nox map data
	// and must remain a valid zero-valued spell reference.
	if id == spell.SPELL_INVALID && name != spell.SPELL_INVALID.String() {
		return spell.SPELL_INVALID, fmt.Errorf("unknown spell %q", name)
	}
	return id, nil
}

func monsterParseAbilityID528DB0(name string) (server.Ability, error) {
	for id, candidate := range server.AbilityNames {
		if candidate == name {
			return server.Ability(id), nil
		}
	}
	return server.AbilityInvalid, fmt.Errorf("unknown ability %q", name)
}

// Shop parameter strings are polymorphic: FieldGuide stores an object type,
// AbilityReward stores an ability, and every other shop item stores a spell.
func monsterParseShopParam528DB0(
	typ *server.ObjectType,
	name string,
	objectIndex func(string) (uint32, bool),
) (uint32, error) {
	if name == "" {
		return 0, nil
	}
	switch typ.XferFunc() {
	case Get_nox_xxx_XFerFieldGuide_4F6390():
		id, ok := objectIndex(name)
		if !ok {
			return 0, fmt.Errorf("unknown field-guide creature %q", name)
		}
		return id, nil
	case Get_nox_xxx_XFerAbilityReward_4F6240():
		id, err := monsterParseAbilityID528DB0(name)
		return uint32(id), err
	default:
		id, err := monsterParseSpellID528DB0(name)
		return uint32(id), err
	}
}

func monsterShopParamName528DB0(
	typ *server.ObjectType,
	param uint32,
	objectName func(uint32) (string, bool),
) (string, error) {
	if param == 0 {
		return "", nil
	}
	switch typ.XferFunc() {
	case Get_nox_xxx_XFerFieldGuide_4F6390():
		name, ok := objectName(param)
		if !ok {
			return "", fmt.Errorf("unknown field-guide creature type index %d", param)
		}
		return name, nil
	case Get_nox_xxx_XFerAbilityReward_4F6240():
		id := server.Ability(param)
		if id < server.AbilityInvalid || id >= server.AbilityMax {
			return "", fmt.Errorf("unknown ability ID %d", param)
		}
		return id.String(), nil
	default:
		id := spell.ID(param)
		name := id.String()
		if parsed, err := monsterParseSpellID528DB0(name); err != nil || parsed != id {
			return "", fmt.Errorf("unknown spell ID %d", param)
		}
		return name, nil
	}
}

func monsterParseShopModifierSlot528DB0(name string, modifierID func(string) int) uint32 {
	if name == "" || modifierID == nil {
		return 0
	}
	id := modifierID(name)
	slot, ok := server.EncodeShopkeeperModifierID(id)
	if !ok {
		return 0
	}
	return slot
}

func monsterShopModifierName528DB0(slot uint32, modifierName func(int) (string, bool)) (string, error) {
	id, present, valid := server.DecodeShopkeeperModifierID(slot)
	if !valid {
		return "", fmt.Errorf("invalid modifier token %#x", slot)
	}
	if !present {
		return "", nil
	}
	if modifierName == nil {
		return "", fmt.Errorf("modifier ID %d cannot be resolved", id)
	}
	name, ok := modifierName(id)
	if !ok || name == "" {
		return "", fmt.Errorf("unknown modifier ID %d", id)
	}
	return name, nil
}

func monsterXferCall528DB0(cf *cryptfile.CryptFile, obj *server.Object) int32 {
	if err := xferMonsterNative528DB0(cf, obj); err != nil {
		mapLog.Printf("nox_xxx_XFerMonster_528DB0: %v", err)
		return 0
	}
	return 1
}

// transferCreatureMapVersion preserves the signed WORD comparison in the
// monster and NPC records. Callers apply their own setup before the base record.
func transferCreatureMapVersion(cf *cryptfile.CryptFile, currentVersion uint16) (int, error) {
	word, err := monsterRWU16(cf, currentVersion)
	if err != nil {
		return 0, fmt.Errorf("version: %w", err)
	}
	version := int(int16(word))
	if version > int(currentVersion) {
		return 0, fmt.Errorf("unsupported version %d", version)
	}
	return version, nil
}

func xferMonsterNative528DB0(cf *cryptfile.CryptFile, obj *server.Object) error {
	if cf == nil || obj == nil || obj.UpdateData == nil {
		return fmt.Errorf("missing crypt file, object, or monster update data")
	}
	if cf.ReadOnly() {
		obj.TakeMonsterActionRefs()
	}
	ud := obj.UpdateDataMonster()
	refs := new(server.MonsterActionRefs)
	savedStateFrame := obj.StateFrame

	version, err := transferCreatureMapVersion(cf, monsterXferVersion528DB0)
	if err != nil {
		return err
	}
	if transferMapObjectRecordRuntime_4F4530(cf, obj, int32(version)) == 0 {
		return fmt.Errorf("base object transfer failed")
	}
	if err := monsterXferDirectionAndCallbacks528DB0(cf, obj, version, false); err != nil {
		return err
	}
	if err := monsterXferDefinition528DB0(cf, ud, version); err != nil {
		return err
	}
	if version >= 41 {
		if err := monsterXferActionData529CE0(cf, obj, refs); err != nil {
			return err
		}
	}
	if err := monsterXferTail528DB0(cf, obj, version); err != nil {
		return err
	}

	if cf.ReadOnly() {
		obj.StoreMonsterActionRefs(refs)
		if obj.StateFrame != 0 {
			if err := monsterXferInventory4F3E30(cf, obj, version, obj.StateFrame); err != nil {
				obj.TakeMonsterActionRefs()
				return err
			}
		}
		if noxflags.HasGame(noxflags.GameMapEditor) || !RestoreSoloMapPending_4DB240() {
			monsterOnSpawnNative529BC0(obj, obj.Server)
		}
		monsterEnsureGlyph528DB0(obj)
	}
	obj.StateFrame = savedStateFrame
	return nil
}

func monsterXferDirectionAndCallbacks528DB0(cf *cryptfile.CryptFile, obj *server.Object, version int, npc bool) error {
	var direction [8]byte
	if !cf.ReadOnly() {
		var indexed server.IndexedDirectionVector509E20
		server.IndexedDirection509E20(int32(obj.FacingDirection), &indexed)
		binary.LittleEndian.PutUint32(direction[0:4], uint32(indexed.X))
		binary.LittleEndian.PutUint32(direction[4:8], uint32(indexed.Y))
	}
	// The original transfers the two direction components as one CRC item.
	if err := monsterRWBytes528DB0(cf, direction[:]); err != nil {
		return fmt.Errorf("direction: %w", err)
	}
	if err := monsterXferCallbacks528DB0(cf, obj, version, npc); err != nil {
		return err
	}
	if cf.ReadOnly() {
		angle := server.Dir16(server.DirectionToAngle509E00(&server.DirectionInitData{
			X: int32(binary.LittleEndian.Uint32(direction[0:4])),
			Y: int32(binary.LittleEndian.Uint32(direction[4:8])),
		}))
		obj.FacingDirection = angle
		obj.NextFacingDirection = angle
	}
	if npc || !cf.ReadOnly() || version >= 11 {
		if _, err := monsterRWU32(cf, 0); err != nil {
			return fmt.Errorf("direction scratch: %w", err)
		}
	}
	return nil
}

func monsterXferCallbacks528DB0(cf *cryptfile.CryptFile, obj *server.Object, version int, npc bool) error {
	ud := obj.UpdateDataMonster()
	callbacks := [...]struct {
		name string
		cb   *server.ScriptCallback
		off  uintptr
	}{
		{"enemy sighted", &ud.ScriptEnemySighted, 640},
		{"death", &ud.ScriptDeath, 896},
		{"looking for enemy", &ud.ScriptLookingForEnemy, 768},
		{"change focus", &ud.ScriptChangeFocus, 1024},
		{"is hit", &ud.ScriptIsHit, 1152},
		{"retreat", &ud.ScriptRetreat, 1280},
		{"collision", &ud.ScriptCollision, 1408},
		{"hear enemy", &ud.ScriptHearEnemy, 1536},
		{"end waypoint", &ud.ScriptEndOfWaypoint, 1664},
		{"lost enemy", &ud.ScriptLostEnemy, 1792},
	}
	expanded, lostEnemy := 31, 52
	if npc {
		expanded, lostEnemy = 32, 50
	}
	count := 3
	if version >= expanded {
		count = 9
	}
	if version >= lostEnemy {
		count = len(callbacks)
	}
	for i, it := range callbacks[:count] {
		if i == 2 {
			low, err := monsterRWU16(cf, uint16(ud.IdleCallbackDelayFrames))
			if err != nil {
				return fmt.Errorf("callback field305: %w", err)
			}
			ud.IdleCallbackDelayFrames = ud.IdleCallbackDelayFrames&0xffff0000 | uint32(low)
		}
		if !npc && version < 3 {
			scriptCallbackInitRuntime4F5540(it.cb)
			continue
		}
		if err := monsterXferScriptCallback528DB0(cf, obj, it.cb, it.off); err != nil {
			return fmt.Errorf("%s callback: %w", it.name, err)
		}
	}
	return nil
}

func monsterXferScriptCallback528DB0(cf *cryptfile.CryptFile, obj *server.Object, cb *server.ScriptCallback, contextOff uintptr) error {
	var context unsafe.Pointer
	if obj.ExtendedMapData != nil {
		context = unsafe.Add(obj.ExtendedMapData, contextOff)
	}
	if scriptHandlerXferNative4F5580(cb, context, scriptHandlerXferRuntimeDeps4F5580(cf)) == 0 {
		return fmt.Errorf("script handler transfer failed")
	}
	return nil
}

func monsterXferDefinition528DB0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData, version int) error {
	return monsterXferDefinitionCommon528DB0(cf, ud, nil, version, false)
}

func monsterXferDefinitionCommon528DB0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData, health *server.HealthData, version int, npc bool) error {
	definitionVersion, wideStatusVersion, pairWordVersion := 31, 51, 46
	timingVersion, extendedTimingVersion, actionNameVersion := 32, 33, 34
	if npc {
		definitionVersion, wideStatusVersion, pairWordVersion = 32, 49, 47
		timingVersion, extendedTimingVersion, actionNameVersion = 33, 34, 35
	}
	if version < definitionVersion {
		return nil
	}
	var err error
	if b, e := monsterRWU8(cf, byte(ud.RoamFlags)); e != nil {
		return fmt.Errorf("field333: %w", e)
	} else {
		ud.RoamFlags = ud.RoamFlags&0xffffff00 | uint32(b)
	}
	var status uint32
	if version >= wideStatusVersion {
		status, err = monsterRWU32(cf, uint32(ud.StatusFlags))
	} else {
		var word uint16
		word, err = monsterRWU16(cf, uint16(ud.StatusFlags))
		status = uint32(word)
	}
	if err != nil {
		return fmt.Errorf("status: %w", err)
	}
	ud.StatusFlags = object.MonsterStatus(status)
	for _, it := range []struct {
		name string
		p    *float32
	}{
		{"field338", &ud.InitialHealthScale},
		{"retreat", &ud.RetreatLevel},
		{"resume", &ud.ResumeLevel},
		{"sight", &ud.SightRange},
	} {
		if *it.p, err = monsterRWF32(cf, *it.p); err != nil {
			return fmt.Errorf("%s: %w", it.name, err)
		}
	}
	if npc {
		var current uint16
		if health != nil {
			current = health.Cur
		}
		current, err = monsterRWU16(cf, current)
		if err != nil {
			return fmt.Errorf("NPC definition health: %w", err)
		}
		if health != nil {
			health.Cur = current
		}
	} else if version < 33 {
		if err := cf.Seek(2, io.SeekCurrent); err != nil {
			return fmt.Errorf("legacy monster definition gap: %w", err)
		}
	}
	if ud.Aggression, err = monsterRWF32(cf, ud.Aggression); err != nil {
		return fmt.Errorf("aggression: %w", err)
	}
	ud.ConfiguredAggression = ud.Aggression
	if version < actionNameVersion {
		if ud.InitialAction, err = monsterRWU32(cf, ud.InitialAction); err != nil {
			return fmt.Errorf("legacy AI action: %w", err)
		}
	}

	buf := unsafe.Slice((*byte)(unsafe.Pointer(&ud.EscortTargetNameWord0)), 76)
	name, err := monsterRWString8(cf, cStringBytes528DB0(buf))
	if err != nil {
		return fmt.Errorf("definition name: %w", err)
	}
	if cf.ReadOnly() {
		setCStringBytes528DB0(buf, name)
	}

	if err := monsterXferDefinitionSpells528DB0(cf, ud, version); err != nil {
		return err
	}
	pairs := [...][2]*uint16{
		{&ud.InversionCooldownMin, &ud.InversionCooldownMax},
		{&ud.SelfBuffCooldownMin, &ud.SelfBuffCooldownMax},
		{&ud.OffensiveSpellCooldownMin, &ud.OffensiveSpellCooldownMax},
		{&ud.RelatedSpellCooldownMin, &ud.RelatedSpellCooldownMax},
		{&ud.RetreatSpellCooldownMin, &ud.RetreatSpellCooldownMax},
	}
	for i, pair := range pairs {
		for j, field := range pair {
			if version >= pairWordVersion {
				*field, err = monsterRWU16(cf, *field)
			} else {
				var low byte
				low, err = monsterRWU8(cf, byte(*field))
				*field = uint16(low)
			}
			if err != nil {
				return fmt.Errorf("definition pair[%d][%d]: %w", i, j, err)
			}
		}
		if version < extendedTimingVersion {
			if _, err := monsterRWU32(cf, 0); err != nil {
				return fmt.Errorf("legacy definition pair[%d] scratch: %w", i, err)
			}
		}
	}
	if version >= timingVersion {
		if ud.FollowRange, err = monsterRWF32(cf, ud.FollowRange); err != nil {
			return fmt.Errorf("field329: %w", err)
		}
	}
	if version >= extendedTimingVersion {
		if err := monsterXferDefinitionTimings528DB0(cf, ud, version, npc); err != nil {
			return err
		}
	}
	if version >= actionNameVersion {
		actionName := ""
		if !cf.ReadOnly() {
			actionName = monsterSelectedActionNameNative5345B0(ud.InitialAction)
		}
		actionName, err = monsterRWString8(cf, actionName)
		if err != nil {
			return fmt.Errorf("AI action: %w", err)
		}
		if cf.ReadOnly() {
			ud.InitialAction = uint32(monsterActionByName528DB0(actionName, 39, ai.ACTION_INVALID))
		}
	}
	return nil
}

func monsterXferDefinitionSpells528DB0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData, version int) error {
	spells := unsafe.Slice(&ud.SpellInvalidFlags, server.SpellsMax)
	if version < 34 {
		var data [4 * server.SpellsMax]byte
		if !cf.ReadOnly() {
			for i, value := range spells {
				binary.LittleEndian.PutUint32(data[4*i:], value)
			}
		}
		if err := monsterRWBytes528DB0(cf, data[:]); err != nil {
			return fmt.Errorf("legacy spell table: %w", err)
		}
		if cf.ReadOnly() {
			for i := range spells {
				spells[i] = binary.LittleEndian.Uint32(data[4*i:])
			}
		}
		return nil
	}
	var err error
	if cf.ReadOnly() {
		clear(spells)
	}
	count := uint32(0)
	if !cf.ReadOnly() {
		for _, value := range spells {
			if value != 0 {
				count++
			}
		}
	}
	if count, err = monsterRWU32(cf, count); err != nil {
		return fmt.Errorf("spell count: %w", err)
	}
	if count > server.SpellsMax {
		return fmt.Errorf("spell count %d exceeds %d", count, server.SpellsMax)
	}
	if cf.ReadOnly() {
		for i := uint32(0); i < count; i++ {
			spellName, e := monsterRWString8(cf, "")
			if e != nil {
				return fmt.Errorf("spell[%d] name: %w", i, e)
			}
			// GAME.EXE uses the case-sensitive lookup result as the slot,
			// including slot zero for an unknown name.
			id := spell.ParseID(spellName)
			if int(id) >= len(spells) {
				return fmt.Errorf("spell[%d] id %d exceeds %d", i, id, len(spells)-1)
			}
			value, e := monsterRWU32(cf, 0)
			if e != nil {
				return fmt.Errorf("spell[%d] value: %w", i, e)
			}
			spells[id] = value
		}
	} else {
		for id, value := range spells {
			if value == 0 {
				continue
			}
			if _, err = monsterRWString8(cf, spell.ID(id).String()); err != nil {
				return fmt.Errorf("spell[%d] name: %w", id, err)
			}
			if _, err = monsterRWU32(cf, value); err != nil {
				return fmt.Errorf("spell[%d] value: %w", id, err)
			}
		}
	}

	return nil
}

func monsterXferDefinitionTimings528DB0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData, version int, npc bool) error {
	var err error
	if ud.SpellPower, err = monsterRWU32(cf, ud.SpellPower); err != nil {
		return fmt.Errorf("field510: %w", err)
	}
	if npc {
		npcStrength, e := monsterRWU8(cf, byte(ud.NPCStrength))
		if e != nil {
			return fmt.Errorf("field331: %w", e)
		}
		ud.NPCStrength = ud.NPCStrength&0xffffff00 | uint32(npcStrength)
		if ud.NPCSpeedSetting, err = monsterRWF32(cf, ud.NPCSpeedSetting); err != nil {
			return fmt.Errorf("field332: %w", err)
		}
	}
	if ud.SpellAimAccuracy, err = monsterRWF32(cf, ud.SpellAimAccuracy); err != nil {
		return fmt.Errorf("field330: %w", err)
	}
	if version < 42 {
		enabled, e := monsterRWU16(cf, 0)
		if e != nil {
			return fmt.Errorf("legacy monster availability: %w", e)
		}
		if enabled == 0 {
			ud.DefinitionLoadOptions = ud.DefinitionLoadOptions&0xffff00ff | 0x100
		}
	}
	spellIDs := []*uint32{&ud.BomberGlyphSpell1, &ud.BomberGlyphSpell2, &ud.BomberGlyphSpell3}
	for i, p := range spellIDs {
		if !npc && version < 53 {
			if *p, err = monsterRWU32(cf, *p); err != nil {
				return fmt.Errorf("legacy auto spell[%d]: %w", i, err)
			}
			continue
		}
		cur := ""
		if !cf.ReadOnly() {
			// The original name table includes SPELL_INVALID at index zero.
			cur = spell.ID(*p).String()
		}
		value, e := monsterRWString8(cf, cur)
		if e != nil {
			return fmt.Errorf("auto spell[%d]: %w", i, e)
		}
		if cf.ReadOnly() {
			*p = uint32(spell.ParseID(value))
		}
	}
	return nil
}

func monsterXferTail528DB0(cf *cryptfile.CryptFile, obj *server.Object, version int) error {
	ud := obj.UpdateDataMonster()
	var err error
	dormantByte := byte(ud.DefinitionLoadOptions >> 8)
	if version >= 42 {
		if dormantByte, err = monsterRWU8(cf, dormantByte); err != nil {
			return fmt.Errorf("field361 high byte: %w", err)
		}
		ud.DefinitionLoadOptions = ud.DefinitionLoadOptions&0xffff00ff | uint32(dormantByte)<<8
	}
	if version >= 43 && obj.MonsterClass().Has(object.MonsterShopkeeper) {
		if err := monsterXferShop528DB0(cf, obj, version); err != nil {
			return err
		}
	}
	if version >= 44 {
		if ud.CurrentPolygonID, err = monsterRWU32(cf, ud.CurrentPolygonID); err != nil {
			return fmt.Errorf("field0: %w", err)
		}
	}
	if version >= 45 {
		serializedFlags, err := monsterRWU32(cf, uint32(obj.ObjSubClass)&0x180)
		if err != nil {
			return fmt.Errorf("monster subclass flags: %w", err)
		}
		obj.ObjSubClass |= object.SubClass(serializedFlags)
	}
	if version >= 49 {
		if obj.HealthData == nil {
			return fmt.Errorf("monster has no health data")
		}
		if obj.HealthData.Cur, err = monsterRWU16(cf, obj.HealthData.Cur); err != nil {
			return fmt.Errorf("health: %w", err)
		}
	}
	if version >= 51 {
		for _, it := range []struct {
			name string
			p    *uint32
		}{
			{"field337", &ud.UseDefaultResumeLevel},
			{"field335", &ud.UseDefaultRetreatLevel},
			{"field361", &ud.DefinitionLoadOptions},
			{"field509", &ud.UseDefaultSpells},
		} {
			b, e := monsterRWU8(cf, byte(*it.p))
			if e != nil {
				return fmt.Errorf("%s low byte: %w", it.name, e)
			}
			*it.p = *it.p&0xffffff00 | uint32(b)
		}
	}
	if version >= 54 && obj.MonsterClass().Has(object.MonsterFemaleNPC) {
		if err := npcXferColors52ADE0(cf, obj); err != nil {
			return err
		}
		if version >= 55 {
			if err := monsterXferVoice528DB0(cf, ud); err != nil {
				return fmt.Errorf("female NPC voice: %w", err)
			}
		}
	}
	// These fields were appended in different record versions. Reading them
	// from a version-60 map consumes the next object's aligned header.
	if version >= 62 {
		if err := monsterXferBuffs52AAB0(cf, obj); err != nil {
			return err
		}
	}
	if version >= 63 && obj.MonsterClass().Has(object.MonsterWoundedNPC) {
		if err := monsterXferVoice528DB0(cf, ud); err != nil {
			return fmt.Errorf("wounded NPC voice: %w", err)
		}
	}
	if version >= 64 {
		poison, err := monsterRWU8(cf, obj.PoisonLevel)
		if err != nil {
			return fmt.Errorf("poison: %w", err)
		}
		if cf.ReadOnly() && poison != 0 {
			setSomePoisonDataCall4EEA90(obj, int32(poison))
		}
	}
	if !cf.ReadOnly() {
		return nil
	}
	if dormantByte != 0 && noxflags.HasGame(noxflags.GameHost) {
		// GAME.EXE 00529A3D and 00529A49 clear health offsets 4 and 0:
		// Max and Cur, not the previous-health word at offset 2. Leaving
		// Max nonzero makes invulnerable female NPCs retreat and eat food.
		if obj.HealthData == nil {
			return fmt.Errorf("dormant monster has no health data")
		}
		obj.HealthData.Max, obj.HealthData.Cur = 0, 0
	}
	if obj.ObjFlags&0x8000 != 0 && !obj.Server().IsZombie(obj) {
		obj.ObjFlags |= 0x40
	}
	return nil
}

func monsterXferShop528DB0(cf *cryptfile.CryptFile, obj *server.Object, version int) error {
	if obj.InitData == nil {
		if version < 48 {
			_, err := monsterRWU8(cf, 0)
			return err
		}
		return fmt.Errorf("shopkeeper has no init data")
	}
	shop := obj.InitDataShopkeeper()
	var err error
	if version >= 50 {
		if shop.BuyMultiplier, err = monsterRWF32(cf, shop.BuyMultiplier); err != nil {
			return fmt.Errorf("shop buy multiplier: %w", err)
		}
	}
	if version >= 61 {
		if shop.SellMultiplier, err = monsterRWF32(cf, shop.SellMultiplier); err != nil {
			return fmt.Errorf("shop sell multiplier: %w", err)
		}
	}
	if version >= 48 {
		text, err := monsterRWString8(cf, cStringBytes528DB0(shop.ShopText[:]))
		if err != nil {
			return fmt.Errorf("shop text: %w", err)
		}
		if len(text) >= len(shop.ShopText) {
			return fmt.Errorf("shop text length %d exceeds %d", len(text), len(shop.ShopText)-1)
		}
		if cf.ReadOnly() {
			setCStringBytes528DB0(shop.ShopText[:], text)
		}
	}
	if shop.Count, err = monsterRWU8(cf, shop.Count); err != nil {
		return fmt.Errorf("shop item count: %w", err)
	}
	if int(shop.Count) > len(shop.Items) {
		return fmt.Errorf("shop item count %d exceeds %d", shop.Count, len(shop.Items))
	}
	for i := 0; i < int(shop.Count); i++ {
		if err := monsterXferShopItem528DB0(cf, obj.Server(), &shop.Items[i], version); err != nil {
			return fmt.Errorf("shop item[%d]: %w", i, err)
		}
	}
	return nil
}

func monsterXferShopItem528DB0(cf *cryptfile.CryptFile, srv *server.Server, item *server.ShopkeeperItemDefinition, version int) error {
	var err error
	if version < shopItemLegacyPrefixRemoved52A840 {
		// GAME.EXE 0052A85C consumes the legacy word without storing it in the item.
		if _, err = monsterRWU32(cf, 0); err != nil {
			return err
		}
	}
	if item.Count, err = monsterRWU8(cf, item.Count); err != nil {
		return err
	}
	typeName := ""
	var typ *server.ObjectType
	if !cf.ReadOnly() {
		typ = srv.Types.ByInd(int(item.TypeInd))
		if typ == nil {
			return fmt.Errorf("unknown object type index %d", item.TypeInd)
		}
		typeName = typ.ID()
	}
	typeName, err = monsterRWString8(cf, typeName)
	if err != nil {
		return err
	}
	if cf.ReadOnly() {
		typ = srv.Types.ByID(typeName)
		if typ == nil {
			return fmt.Errorf("unknown object type %q", typeName)
		}
		item.TypeInd = uint32(typ.Ind())
	}
	if version >= shopItemRewardNameVersion52A840 {
		if err := transferMonsterShopReward_52A8C1(cf, srv, item, typ); err != nil {
			return err
		}
	}
	for i := range item.ModifierSlots {
		name := ""
		if !cf.ReadOnly() {
			name, err = monsterShopModifierName528DB0(item.ModifierSlots[i], func(id int) (string, bool) {
				modifier := srv.Modif.ModifierEffectByIndex_413330(id)
				if modifier == nil {
					return "", false
				}
				return modifier.Name(), true
			})
			if err != nil {
				return fmt.Errorf("modifier slot %d: %w", i, err)
			}
		}
		name, err = monsterRWOptionalString8(cf, name, item.ModifierSlots[i] != 0)
		if err != nil {
			return err
		}
		if cf.ReadOnly() {
			item.ModifierSlots[i] = monsterParseShopModifierSlot528DB0(name, srv.Modif.ModifierEffectIndexByName_413290)
		}
	}
	return nil
}

// transferMonsterShopReward_52A8C1 handles the reward before the four modifier
// slots. GAME.EXE 0052A8F1–0052A8F7 (PE32 0x12A8F1–0x12A8F7) skips the
// live reward field when the serialized name has zero length. The writer at
// 0052A637 (PE32 0x12A637) emits a name from the item's transfer kind.
func transferMonsterShopReward_52A8C1(cf *cryptfile.CryptFile, srv *server.Server, item *server.ShopkeeperItemDefinition, itemType *server.ObjectType) error {
	if cf.ReadOnly() {
		rewardName, err := monsterRWString8(cf, "")
		if err != nil || rewardName == "" {
			return err
		}
		rewardID, err := monsterParseShopParam528DB0(itemType, rewardName, func(name string) (uint32, bool) {
			rewardType := srv.Types.ByID(name)
			if rewardType == nil {
				return 0, false
			}
			return uint32(rewardType.Ind()), true
		})
		if err != nil {
			return fmt.Errorf("shop parameter for %q: %w", itemType.ID(), err)
		}
		item.Param = rewardID
		return nil
	}

	rewardName, err := monsterShopParamName528DB0(itemType, item.Param, func(index uint32) (string, bool) {
		rewardType := srv.Types.ByInd(int(index))
		if rewardType == nil {
			return "", false
		}
		return rewardType.ID(), true
	})
	if err != nil {
		return fmt.Errorf("shop parameter: %w", err)
	}
	rewardPresent := true
	if item.Param == 0 {
		// A missing Field Guide type writes only the length byte.
		// Spell and ability tables supply a named zero sentinel.
		switch itemType.XferFunc() {
		case Get_nox_xxx_XFerFieldGuide_4F6390():
			rewardPresent = false
		case Get_nox_xxx_XFerAbilityReward_4F6240():
			rewardName = server.AbilityInvalid.String()
		default:
			rewardName = spell.SPELL_INVALID.String()
		}
	}
	_, err = monsterRWOptionalString8(cf, rewardName, rewardPresent)
	return err
}

func monsterXferVoice528DB0(cf *cryptfile.CryptFile, ud *server.MonsterUpdateData) error {
	name := ""
	if !cf.ReadOnly() {
		name = soundSetName(ud.SoundSet)
	}
	name, err := monsterRWOptionalString8(cf, name, ud.SoundSet != nil)
	if err != nil {
		return err
	}
	if cf.ReadOnly() {
		ud.SoundSet = getDefaultSoundSet(name)
	}
	return nil
}

func monsterEnsureGlyph528DB0(obj *server.Object) {
	if obj == nil || !obj.Class().Has(object.ClassMonster) || !obj.MonsterClass().Has(object.MonsterBomber) {
		return
	}
	ud := obj.UpdateDataMonster()
	glyphType := obj.Server().Types.GlyphID()
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if int(item.TypeInd) == glyphType {
			return
		}
	}
	spells := [...]uint32{ud.BomberGlyphSpell1, ud.BomberGlyphSpell2, ud.BomberGlyphSpell3}
	count := 0
	for _, id := range spells {
		if id != 0 {
			count++
		}
	}
	if count == 0 {
		return
	}
	glyph := obj.Server().NewObjectByTypeID("Glyph")
	if glyph == nil || glyph.InitData == nil {
		return
	}
	data := glyph.InitDataGlyph()
	for i := 0; i < count; i++ {
		data.Spells[i] = spells[i]
	}
	data.SpellsCnt = uint32(count)
	data.SpellArg = server.SpellAcceptArg{Pos: obj.Pos()}
	PutInventoryItem_4F3070(obj, glyph, 1)
}
