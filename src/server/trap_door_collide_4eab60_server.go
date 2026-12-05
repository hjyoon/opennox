package server

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

// TrapDoorCollideData is the fixed-width 28-byte record registered for
// TrapDoorCollide. Its leading Script field is passed directly as the event
// block; no field depends on the host pointer width.
type TrapDoorCollideData struct {
	Script           ScriptCallback
	FallDestinationX int32 // PE32 offset 8. X coordinate used after the fall.
	FallDestinationY int32 // PE32 offset 12. Y coordinate used after the fall.
	NextFrame        uint32
	Delay            uint16
	Reserved22       uint16
	Activated        uint32
}

type TrapDoorCollideScriptCaller4EAB60 func(
	block *ScriptCallback,
	caller *Object,
	trigger *Object,
	event ScriptEventType,
) unsafe.Pointer

type TrapDoorCollideRuntime4EAB60 struct {
	ScriptCallback TrapDoorCollideScriptCaller4EAB60
}

type trapDoorCollideNativeDeps4EAB60 struct {
	mapPointInBox  func(*types.Pointf, *Shape, *types.Pointf) bool
	abilityActive  func(*Object, int32) int32
	gameFrame      func() uint32
	scriptCallback TrapDoorCollideScriptCaller4EAB60
}

func trapDoorCollideNative4EAB60(
	source, target *Object,
	collision *types.Pointf,
	deps trapDoorCollideNativeDeps4EAB60,
) {
	trapDoorCollide4EAB60(
		source,
		target,
		collision,
		trapDoorCollideHooks4EAB60[*Object, *TrapDoorCollideData]{
			loadCollideData: func(obj *Object) *TrapDoorCollideData {
				return (*TrapDoorCollideData)(obj.CollideData)
			},
			loadClass: func(obj *Object) uint32 {
				return uint32(obj.ObjClass)
			},
			loadFlags: func(obj *Object) uint32 {
				return uint32(obj.ObjFlags)
			},
			loadShapeKind: func(obj *Object) uint32 {
				return uint32(obj.Shape.Kind)
			},
			loadBoxWidth: func(obj *Object) float32 {
				return obj.Shape.Box.Width
			},
			loadBoxHeight: func(obj *Object) float32 {
				return obj.Shape.Box.Height
			},
			loadCircleRadius: func(obj *Object) float32 {
				return obj.Shape.Circle.Radius
			},
			mapPointInBox: func(source, target *Object) bool {
				return deps.mapPointInBox(&source.WorldPosition, &source.Shape, &target.WorldPosition)
			},
			orFlags: func(obj *Object, flags uint32) {
				obj.ObjFlags |= object.Flags(flags)
			},
			loadFallDestinationX: func(data *TrapDoorCollideData) int32 {
				return data.FallDestinationX
			},
			storeFallDestinationX: func(obj *Object, value float32) {
				obj.WarpDestXBits = math.Float32bits(value)
			},
			loadFallDestinationY: func(data *TrapDoorCollideData) int32 {
				return data.FallDestinationY
			},
			storeFallDestinationY: func(obj *Object, value float32) {
				obj.WarpDestYBits = math.Float32bits(value)
			},
			loadPosX: func(obj *Object) float32 {
				return obj.WorldPosition.X
			},
			storeFallPosX: func(obj *Object, value float32) {
				obj.ReferencePos.X = value
			},
			loadPosY: func(obj *Object) float32 {
				return obj.WorldPosition.Y
			},
			storeFallPosY: func(obj *Object, value float32) {
				obj.ReferencePos.Y = value
			},
			loadActivated: func(data *TrapDoorCollideData) uint32 {
				return data.Activated
			},
			abilityActive: deps.abilityActive,
			loadDelay: func(data *TrapDoorCollideData) uint16 {
				return data.Delay
			},
			gameFrame: deps.gameFrame,
			storeNextFrame: func(data *TrapDoorCollideData, value uint32) {
				data.NextFrame = value
			},
			scriptCallback: func(
				data *TrapDoorCollideData,
				caller, trigger *Object,
				event int32,
			) {
				_ = deps.scriptCallback(&data.Script, caller, trigger, ScriptEventType(event))
			},
			storeActivated: func(data *TrapDoorCollideData, value uint32) {
				data.Activated = value
			},
		},
	)
}

// TrapDoorCollide4EAB60 binds GAME.EXE's registered callback to native-width
// Object pointers while preserving the fixed-width collide record and existing
// script, frame and ability runtimes.
func (s *Server) TrapDoorCollide4EAB60(
	source, target *Object,
	collision *types.Pointf,
	runtime TrapDoorCollideRuntime4EAB60,
) {
	trapDoorCollideNative4EAB60(source, target, collision, trapDoorCollideNativeDeps4EAB60{
		mapPointInBox: MapPointInBox57B850,
		abilityActive: func(obj *Object, ability int32) int32 {
			if s.Abils.HasAbilityExecution_4FC250(obj, Ability(ability)) {
				return 1
			}
			return 0
		},
		gameFrame:      s.Frame,
		scriptCallback: runtime.ScriptCallback,
	})
}

var (
	_ = [1]struct{}{}[28-unsafe.Sizeof(TrapDoorCollideData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(TrapDoorCollideData{}.Script)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(TrapDoorCollideData{}.FallDestinationX)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(TrapDoorCollideData{}.FallDestinationY)]
	_ = [1]struct{}{}[16-unsafe.Offsetof(TrapDoorCollideData{}.NextFrame)]
	_ = [1]struct{}{}[20-unsafe.Offsetof(TrapDoorCollideData{}.Delay)]
	_ = [1]struct{}{}[22-unsafe.Offsetof(TrapDoorCollideData{}.Reserved22)]
	_ = [1]struct{}{}[24-unsafe.Offsetof(TrapDoorCollideData{}.Activated)]
)
