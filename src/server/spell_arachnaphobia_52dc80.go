package server

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
)

type ArachnaphobiaCastRuntime52DC80 struct {
	TypeCache *uint32
	CreateAt  func(*Object, *Object, types.Pointf)
}

func (s *Server) CastArachnaphobia52DC80(_ int32, _ *Object, owner, caster *Object, arg *SpellAcceptArg, _ int32, runtime ArachnaphobiaCastRuntime52DC80) int32 {
	return ArachnaphobiaNative52DC80(owner, caster, arg, ArachnaphobiaNativeRuntime52DC80{
		LoadCache:  func() uint32 { return *runtime.TypeCache },
		StoreCache: func(kind uint32) { *runtime.TypeCache = kind },
		LookupType: func(name string) uint32 { return uint32(s.Types.IndByID(name)) },
		TraceRay:   s.MapTraceRay,
		NewObject:  func(kind uint32) *Object { return s.NewObjectByTypeInd(int(int32(kind))) },
		CreateAt:   runtime.CreateAt,
		Inform: func(index uint8, code byte, value int32) {
			s.NetInformTextMsg(ntype.PlayerInd(index), code, int(value))
		},
	})
}
