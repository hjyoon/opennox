package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

const triggerTypeCacheOffset_833EFC = 2488680 // GAME.EXE 0053B1D5. The PressurePlate cache precedes it at 00833EF8.

func TriggerImmediateTypeNative53B1B0(unit *server.Object, lookup func(string) uint32) bool {
	return server.TriggerImmediateTypeRaw53B1B0(unit, server.TriggerTypeCacheRuntime53B1B0{
		Load: func(slot int) uint32 {
			return *memmap.PtrUint32(0x5D4594, uintptr(triggerTypeCacheOffset_833EFC-4*slot))
		},
		Store: func(slot int, typeIndex uint32) {
			*memmap.PtrUint32(0x5D4594, uintptr(triggerTypeCacheOffset_833EFC-4*slot)) = typeIndex
		},
		Lookup: lookup,
	})
}

var toggleTriggerRawRuntime53B060 = func() server.ToggleTriggerRawRuntime53B060 {
	return server.ToggleTriggerRawRuntime53B060{
		Frame: func() uint32 { return GetServer().S().Frame() }, FPS: func() uint32 { return GetServer().S().TickRate() },
		MarkAnimFrame: (*server.Object).MarkAnimFrame,
		CollideTarget: func(o *server.Object, _ *server.TriggerUpdateData) *server.Object { return o.TriggerCollideTarget() },
		AudioEvent:    func(id uint32, o *server.Object) { GetServer().S().Audio.EventObj(sound.ID(id), o, 0, 0) },
		ScriptCallback: func(b *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
			GetServer().NoxScriptC().ScriptCallback(b, caller, trigger, event)
		},
	}
}
var triggerImmediateType53B1B0 = func(o *server.Object) bool {
	return TriggerImmediateTypeNative53B1B0(o, func(name string) uint32 { return uint32(GetServer().S().Types.IndByID(name)) })
}
var switchRawRuntime53B320 = func() server.SwitchUpdateRawRuntime53B320 {
	return server.SwitchUpdateRawRuntime53B320{NeedSync: (*server.Object).NeedSync, QueueCollision: pendingCollisionEnqueue537610}
}

func updateToggle53B060(unit *server.Object) int8 {
	return int8(server.ToggleUpdateRaw53B060(unit, toggleTriggerRawRuntime53B060()))
}

func updateTrigger53B1B0(unit *server.Object) int8 {
	runtime := server.TriggerUpdateRawRuntime53B1B0{
		ToggleTriggerRawRuntime53B060: toggleTriggerRawRuntime53B060(),
		ImmediateType:                 triggerImmediateType53B1B0,
	}
	return int8(server.TriggerUpdateRaw53B1B0(unit, runtime))
}

func updateSwitch53B320(unit *server.Object) int8 {
	return int8(server.SwitchUpdateRaw53B320(unit, switchRawRuntime53B320()))
}

func elevatorRuntimeNative53B5D0() server.ElevatorUpdateRuntime53B5D0 {
	return server.ElevatorUpdateRuntime53B5D0{
		Move:           Nox_xxx_unitMove_4E7010,
		QueueCollision: QueueObjectCollision_537610,
	}
}

func updateElevator53B5D0(unit *server.Object) {
	GetServer().S().ElevatorUpdate53B5D0(unit, elevatorRuntimeNative53B5D0())
}

func updateElevatorShaft53B380(unit *server.Object) int8 {
	return int8(GetServer().S().ElevatorShaftUpdate53B380(unit, elevatorRuntimeNative53B5D0()))
}

func updateTrapDoor53DE80(source *server.Object) {
	server.TrapDoorUpdateRaw53DE80(source, trapDoorUpdateRawRuntime53DE80())
}
