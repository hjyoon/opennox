package server

import (
	"github.com/opennox/libs/object"
	ns4 "github.com/opennox/noxscript/ns/v4"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type scriptCallbackNameSlot uint8

// Slots follow the PE32 ExtendedMapData prefix, before the drawable light
// block at +0x980. The event numbers use a different order.
const (
	scriptNamePickup scriptCallbackNameSlot = iota
	scriptNameHoleCollision
	scriptNameTriggerActivate
	scriptNameTriggerDeactivate
	scriptNameTriggerCollision
	scriptNameMonsterEnemySighted
	scriptNameMonsterLookingForEnemy
	scriptNameMonsterDeath
	scriptNameMonsterChangeFocus
	scriptNameMonsterIsHit
	scriptNameMonsterRetreat
	scriptNameMonsterCollision
	scriptNameMonsterHearEnemy
	scriptNameMonsterEndOfWaypoint
	scriptNameMonsterLostEnemy
	scriptNameGeneratorDamage
	scriptNameGeneratorDeath
	scriptNameGeneratorCollision
	scriptNameGeneratorSpawn
	scriptNameSlotCount
)

const scriptCallbackNameBytes = 128

type scriptCallbackNameTable [scriptNameSlotCount][scriptCallbackNameBytes]byte

const (
	scriptEventTriggerCollision   = 0
	scriptEventTriggerActivate    = 1
	scriptEventTriggerDeactivate  = 2
	scriptEventHoleCollision      = 12
	scriptEventPickup             = 14
	scriptEventGeneratorDamage    = 15
	scriptEventGeneratorDeath     = 16
	scriptEventGeneratorSpawn     = 17
	scriptEventGeneratorCollision = 18
)

type scriptCallbackField[T any] struct {
	nameSlot scriptCallbackNameSlot
	callback func(*T) *ScriptCallback
}

var triggerScriptCallbackFields = [...]scriptCallbackField[TriggerUpdateData]{
	scriptEventTriggerCollision:  {scriptNameTriggerCollision, func(data *TriggerUpdateData) *ScriptCallback { return &data.ScriptCollide }},
	scriptEventTriggerActivate:   {scriptNameTriggerActivate, func(data *TriggerUpdateData) *ScriptCallback { return &data.ScriptActivate }},
	scriptEventTriggerDeactivate: {scriptNameTriggerDeactivate, func(data *TriggerUpdateData) *ScriptCallback { return &data.ScriptDeactivate }},
}

var monsterScriptCallbackFields = [...]scriptCallbackField[MonsterUpdateData]{
	ns4.EventEnemySighted:    {scriptNameMonsterEnemySighted, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptEnemySighted }},
	ns4.EventLookingForEnemy: {scriptNameMonsterLookingForEnemy, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptLookingForEnemy }},
	ns4.EventDeath:           {scriptNameMonsterDeath, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptDeath }},
	ns4.EventChangeFocus:     {scriptNameMonsterChangeFocus, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptChangeFocus }},
	ns4.EventIsHit:           {scriptNameMonsterIsHit, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptIsHit }},
	ns4.EventRetreat:         {scriptNameMonsterRetreat, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptRetreat }},
	ns4.EventCollision:       {scriptNameMonsterCollision, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptCollision }},
	ns4.EventEnemyHeard:      {scriptNameMonsterHearEnemy, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptHearEnemy }},
	ns4.EventEndOfWaypoint:   {scriptNameMonsterEndOfWaypoint, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptEndOfWaypoint }},
	ns4.EventLostEnemy:       {scriptNameMonsterLostEnemy, func(data *MonsterUpdateData) *ScriptCallback { return &data.ScriptLostEnemy }},
}

var generatorScriptCallbackFields = [...]scriptCallbackField[MonsterGenUpdateData]{
	scriptEventGeneratorDamage:    {scriptNameGeneratorDamage, func(data *MonsterGenUpdateData) *ScriptCallback { return &data.ScriptDamage }},
	scriptEventGeneratorDeath:     {scriptNameGeneratorDeath, func(data *MonsterGenUpdateData) *ScriptCallback { return &data.ScriptDeath }},
	scriptEventGeneratorSpawn:     {scriptNameGeneratorSpawn, func(data *MonsterGenUpdateData) *ScriptCallback { return &data.ScriptSpawn }},
	scriptEventGeneratorCollision: {scriptNameGeneratorCollision, func(data *MonsterGenUpdateData) *ScriptCallback { return &data.ScriptCollision }},
}

func scriptCallbackFieldForEvent[T any](fields []scriptCallbackField[T], event int) scriptCallbackField[T] {
	if event < 0 || event >= len(fields) {
		return scriptCallbackField[T]{}
	}
	return fields[event]
}

// SetScriptCallbackIndex_5169AA applies the monster event jump table at
// GAME.EXE 00516A20. The selected branch writes ScriptCallback's function
// index at PE32 +0x04. PE32 file offset 0x1169AA.
func (update *MonsterUpdateData) SetScriptCallbackIndex_5169AA(event ns4.ObjectEvent, callbackIndex int32) {
	if update == nil {
		return
	}
	field := scriptCallbackFieldForEvent(monsterScriptCallbackFields[:], int(event))
	if field.callback != nil {
		field.callback(update).Func = callbackIndex
	}
}

type scriptCallbackBinding struct {
	nameSlot scriptCallbackNameSlot
	callback func() *ScriptCallback
}

func (field scriptCallbackField[T]) bind(data *T) scriptCallbackBinding {
	if field.callback == nil {
		return scriptCallbackBinding{}
	}
	return scriptCallbackBinding{field.nameSlot, func() *ScriptCallback { return field.callback(data) }}
}

// The two original entries capture the class record before checking game
// flags. Name-table mode never dereferences that record.
func (obj *Object) scriptCallbackBinding(event int) scriptCallbackBinding {
	if event == scriptEventPickup {
		return scriptCallbackBinding{scriptNamePickup, func() *ScriptCallback { return &obj.ScriptPickup }}
	}

	switch class := obj.Class(); {
	case class.Has(object.ClassTrigger):
		return scriptCallbackFieldForEvent(triggerScriptCallbackFields[:], event).bind(obj.UpdateDataTrigger())
	case class.Has(object.ClassMonster):
		return scriptCallbackFieldForEvent(monsterScriptCallbackFields[:], event).bind(obj.UpdateDataMonster())
	case class.Has(object.ClassHole):
		data := (*HoleCollideData)(obj.CollideData)
		if event == scriptEventHoleCollision {
			return scriptCallbackBinding{scriptNameHoleCollision, func() *ScriptCallback { return &data.Script }}
		}
	case class.Has(object.ClassMonsterGenerator):
		return scriptCallbackFieldForEvent(generatorScriptCallbackFields[:], event).bind(obj.UpdateDataMonsterGen())
	}
	return scriptCallbackBinding{}
}

func useStoredScriptCallbackName() bool {
	return noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration)
}

func scriptCallbackSet509120(
	obj *Object,
	event int,
	name string,
	nameMode func() bool,
	indexByName func(string) int32,
) bool {
	names := (*scriptCallbackNameTable)(obj.ExtendedMapData)
	if names == nil {
		return false
	}
	binding := obj.scriptCallbackBinding(event)
	if binding.callback == nil {
		return false
	}

	storeName := nameMode()
	name = classicScriptCString(name)
	if storeName {
		slot := names[binding.nameSlot][:]
		if len(name) >= len(slot) {
			return false
		}
		alloc.StrCopy(slot, name)
		return true
	}
	index := indexByName(name)
	binding.callback().Func = index
	return true
}

// SetObjectScriptCallback_509120 uses the same event bindings as the original
// callback name lookup. PE32 file offset 0x109120.
func (s *NoxScriptVM) SetObjectScriptCallback_509120(obj *Object, event int, name string) {
	scriptCallbackSet509120(obj, event, name, useStoredScriptCallbackName, func(name string) int32 {
		return int32(s.ScriptIndexByName(name))
	})
}

// ObjectScriptCallbackName_508CB0 reads the map name or the native compiled
// function name for the selected event. PE32 file offset 0x108CB0.
func (s *NoxScriptVM) ObjectScriptCallbackName_508CB0(obj *Object, event int) (string, bool) {
	names := (*scriptCallbackNameTable)(obj.ExtendedMapData)
	if names == nil {
		return "", false
	}
	binding := obj.scriptCallbackBinding(event)
	if binding.callback == nil {
		return "", false
	}
	if useStoredScriptCallbackName() {
		return alloc.GoStringS(names[binding.nameSlot][:]), true
	}
	index := binding.callback().Func
	return s.Funcs()[index].Name(), true
}
