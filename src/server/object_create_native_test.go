package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
)

func TestMonsterCreationUsesOriginalStoreWidths54C480(t *testing.T) {
	const preserved = 0x12345600
	update := &MonsterUpdateData{
		NPCStrength: preserved | 0x78, RoamFlags: preserved | 0x78,
		UseDefaultRetreatLevel: preserved | 0x78, UseDefaultResumeLevel: preserved | 0x78,
		DefinitionLoadOptions: preserved | 0x78,
	}
	callbacks := [...]*ScriptCallback{
		&update.ScriptLookingForEnemy, &update.ScriptEnemySighted, &update.ScriptChangeFocus,
		&update.ScriptIsHit, &update.ScriptRetreat, &update.ScriptDeath, &update.ScriptCollision,
		&update.ScriptHearEnemy, &update.ScriptEndOfWaypoint, &update.ScriptLostEnemy,
	}
	for i, callback := range callbacks {
		*callback = ScriptCallback{Flags: 0x98ab0000 + uint32(i), Func: int32(i + 1)}
	}
	health := &HealthData{Cur: 18, Max: 21, Baseline: 23}
	monster := &Object{ObjClass: object.ClassMonster, HealthData: health, UpdateData: unsafe.Pointer(update)}
	definition := &MonsterDef{ExperienceAward: 0xfffffff3, SpeedSetting: 0xffffffbf, BaseHealth: 0x12340021}
	s := new(Server)
	s.SetTickRate(73)
	spellCalls := 0
	s.InitializeMonsterCreationState54C480(monster, update, definition, func(unit *Object) {
		spellCalls++
		if unit != monster || update.MonsterDef != definition || update.SpellPower != 1 {
			t.Error("auto spells ran before the monster definition and spell power were installed")
		}
	})
	if spellCalls != 1 || update.InversionCooldownMax != 36 {
		t.Errorf("auto-spell calls = %d and inversion cooldown = %d, want 1 and 36", spellCalls, update.InversionCooldownMax)
	}
	if monster.Experience != -13 || monster.MovementSpeed != -65.0/32 || monster.BaseMovementSpeed != monster.MovementSpeed {
		t.Errorf("definition experience = %g and speeds = %g/%g, want -13 and -65/32 for both speeds",
			monster.Experience, monster.MovementSpeed, monster.BaseMovementSpeed)
	}
	if health.Cur != 33 || health.Max != 33 || health.Baseline != 33 {
		t.Errorf("definition health = %d/%d/%d, want 33 in each word", health.Cur, health.Max, health.Baseline)
	}
	for _, field := range []struct {
		name      string
		got, want uint32
	}{
		{"NPCStrength", update.NPCStrength, preserved | 30},
		{"RoamFlags", update.RoamFlags, preserved | 255},
		{"UseDefaultRetreatLevel", update.UseDefaultRetreatLevel, preserved | 1},
		{"UseDefaultResumeLevel", update.UseDefaultResumeLevel, preserved | 1},
		{"DefinitionLoadOptions", update.DefinitionLoadOptions, preserved | 1},
	} {
		if field.got != field.want {
			t.Errorf("%s = %#x, want %#x", field.name, field.got, field.want)
		}
	}
	for i, callback := range callbacks {
		want := ScriptCallback{Flags: 0x98ab0000 + uint32(i), Func: -1}
		if *callback != want {
			t.Errorf("script callback %d = %+v, want %+v", i, *callback, want)
		}
	}
}

func TestObeliskCreateNative54CA10(t *testing.T) {
	update := &ObeliskUpdateData{Mana: -7}
	obj := &Object{UpdateData: unsafe.Pointer(update), PendingSyncMask: 123}

	ObeliskCreateNative54CA10(obj)

	if update.Mana != 50 || obj.PendingSyncMask != math.MaxUint32 {
		t.Fatalf("obelisk create = mana %d sync %#x, want 50/%#x", update.Mana, obj.PendingSyncMask, uint32(math.MaxUint32))
	}
}

func TestAnimCreateNative54CA50(t *testing.T) {
	obj := &Object{ObjClass: object.ClassImmobile, XStatusFlags: 0x10, PendingSyncMask: 123}
	for i := range obj.RecipientSyncFlags {
		obj.RecipientSyncFlags[i] = 0x12345067
	}

	AnimCreateNative54CA50(obj)

	if obj.XStatusFlags != 0x12 || obj.PendingSyncMask != math.MaxUint32 {
		t.Fatalf("anim create = status %#x sync %#x", obj.XStatusFlags, obj.PendingSyncMask)
	}
	wantSyncField := uint32(0x12345067)&0xfffff000 | 0x80000
	for i, got := range obj.RecipientSyncFlags {
		if got != wantSyncField {
			t.Fatalf("sync field %d = %#x, want %#x", i, got, wantSyncField)
		}
	}
}

func TestTriggerCreateNative54CA60(t *testing.T) {
	update := &TriggerUpdateData{
		Flags:         0x11223344,
		TeamExclude:   0xaa,
		SoundActivate: 0x55667788,
		Colors:        [6]uint8{1, 2, 3, 4, 5, 6},
	}
	obj := &Object{UpdateData: unsafe.Pointer(update)}

	TriggerCreateNative54CA60(obj)

	if update.Colors != [6]uint8{90, 90, 90, 10, 10, 10} {
		t.Fatalf("trigger colors = %v", update.Colors)
	}
	if update.Flags != 0x11223344 || update.TeamExclude != 0xaa || update.SoundActivate != 0x55667788 {
		t.Fatalf("neighboring trigger fields changed: %+v", update)
	}
}

func TestRewardMarkerCreateNative54CAC0(t *testing.T) {
	data := &RewardMarkerInitData{
		CategoryMask:      0xaabbccdd,
		RewardFlags:       0x11,
		ReservedMapWordD0: 0x22334455,
		ChanceMode:        0x66778899,
		PlacementFlags:    0xaabbccdd,
	}
	obj := &Object{InitData: unsafe.Pointer(data)}

	RewardMarkerCreateNative54CAC0(obj)

	if data.CategoryMask != 255 || data.ChanceMode != 0 {
		t.Fatalf("reward marker create = mask %#x chance %#x", data.CategoryMask, data.ChanceMode)
	}
	if data.RewardFlags != 0x11 || data.ReservedMapWordD0 != 0x22334455 || data.PlacementFlags != 0xaabbccdd {
		t.Fatalf("neighboring reward fields changed: %+v", data)
	}
}
