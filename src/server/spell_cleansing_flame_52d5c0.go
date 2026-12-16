package server

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
)

const cleansingFlameTypeTableOffset_833B64 = 0x833B64 - 0x5D4594 // Five red types followed by five blue types.

func cleansingFlameCacheOffset52D5C0(slot int32) uintptr {
	return uintptr(cleansingFlameTypeTableOffset_833B64 + 4*uint32(slot))
}

type CleansingFlameCastRuntime52D5C0 struct {
	CreateAt       func(*Object, *Object, types.Pointf)
	DelayedDelete  func(*Object)
	UpdateCallback unsafe.Pointer
}

func (s *Server) CastCleansingFlame52D5C0(id int32, second, recipient, caster *Object, _ *SpellAcceptArg, level int32, runtime CleansingFlameCastRuntime52D5C0) int32 {
	return CleansingFlameNative52D5C0(id, second, recipient, caster, level, CleansingFlameNativeRuntime52D5C0{
		LoadCache: func(slot int32) uint32 { return memmap.Uint32(0x5D4594, cleansingFlameCacheOffset52D5C0(slot)) },
		StoreCache: func(slot int32, kind uint32) {
			*memmap.PtrUint32(0x5D4594, cleansingFlameCacheOffset52D5C0(slot)) = kind
		},
		LookupType:  func(name string) uint32 { return uint32(s.Types.IndByID(name)) },
		PriorityMsg: func(unit *Object, id string, arg byte) { s.NetPriMsgToPlayer(unit, strman.ID(id), arg) },
		HasGameFlag: func(flag uint32) bool { return noxflags.HasGame(noxflags.GameFlag(flag)) },
		Random:      func(min, max int32) int32 { return int32(s.Rand.Logic.IntClamp(int(min), int(max))) },
		NewObject:   func(kind uint32) *Object { return s.NewObjectByTypeInd(int(int32(kind))) },
		DirectionVector: func(direction int16) types.Pointf {
			offset := uint32(194136) + 8*uint32(int32(direction))
			return types.Ptf(memmap.Float32(0x587000, uintptr(offset)), memmap.Float32(0x587000, uintptr(offset+4)))
		},
		TraceRay:       s.MapTraceRay,
		CreateAt:       runtime.CreateAt,
		DelayedDelete:  runtime.DelayedDelete,
		Fps:            s.TickRate,
		Frame:          s.Frame,
		UpdateCallback: runtime.UpdateCallback,
		AddUpdatable:   s.Objs.AddToUpdatable,
		PredictLinear:  func(obj *Object) { s.NetClientPredictLinear523530(obj) },
		CastSound:      func(id int32) sound.ID { return s.Spells.DefByInd(spell.ID(id)).GetCastSound() },
		Audio:          func(id sound.ID, unit *Object, kind int, code uint32) { s.Audio.EventObj(id, unit, kind, code) },
	})
}
