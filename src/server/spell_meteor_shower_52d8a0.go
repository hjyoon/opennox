package server

import (
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
)

// MeteorShowerCastRuntime52D8A0 keeps the original packed cache DWORD;
// this scalar is not a pointer and must not be widened with the objects.
type MeteorShowerCastRuntime52D8A0 struct {
	TypeCache *uint32
	CreateAt  func(*Object, *Object, types.Pointf)
}

func (s *Server) CastMeteorShower52D8A0(id int32, _ *Object, owner, caster *Object, arg *SpellAcceptArg, level int32, runtime MeteorShowerCastRuntime52D8A0) int32 {
	return MeteorShowerNative52D8A0(id, owner, caster, arg, level, MeteorShowerNativeRuntime52D8A0{
		LoadCache:   func() uint32 { return *runtime.TypeCache },
		StoreCache:  func(kind uint32) { *runtime.TypeCache = kind },
		LookupType:  func(name string) uint32 { return uint32(s.Types.IndByID(name)) },
		HasGameFlag: func(flag uint32) bool { return noxflags.HasGame(noxflags.GameFlag(flag)) },
		TraceRay:    s.MapTraceRay,
		NewObject:   func(kind uint32) *Object { return s.NewObjectByTypeInd(int(kind)) },
		Balance:     func(key string, index int32) float64 { return s.Balance.FloatInd(key, int(index)) },
		CreateAt:    runtime.CreateAt,
		CastSound:   func(id int32) sound.ID { return s.Spells.DefByInd(spell.ID(id)).GetCastSound() },
		Audio: func(id sound.ID, owner *Object, kind int, code uint32) {
			s.Audio.EventObj(id, owner, kind, code)
		},
		Inform: func(index uint8, code byte, value int32) {
			s.NetInformTextMsg(ntype.PlayerInd(index), code, int(value))
		},
	})
}
