package server

import (
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
)

// MeteorCastRuntime52D9D0 binds the Meteor type DWORD at 00833B90 and world placement.
type MeteorCastRuntime52D9D0 struct {
	TypeCache *uint32
	CreateAt  func(*Object, *Object, types.Pointf)
}

func (s *Server) CastMeteor52D9D0(id int32, _ *Object, owner, caster *Object, arg *SpellAcceptArg, level int32, runtime MeteorCastRuntime52D9D0) int32 {
	return MeteorNative52D9D0(id, owner, caster, arg, level, MeteorNativeRuntime52D9D0{
		LoadCache:  func() uint32 { return *runtime.TypeCache },
		StoreCache: func(kind uint32) { *runtime.TypeCache = kind },
		LookupType: func(name string) uint32 { return uint32(s.Types.IndByID(name)) },
		PriorityMsg: func(unit *Object, message string, arg byte) {
			s.NetPriMsgToPlayer(unit, strman.ID(message), arg)
		},
		HasGameFlag: func(flag uint32) bool { return noxflags.HasGame(noxflags.GameFlag(flag)) },
		TraceRay:    s.MapTraceRay,
		NewObject:   func(kind uint32) *Object { return s.NewObjectByTypeInd(int(kind)) },
		Balance:     func(key string, index int32) float64 { return s.Balance.FloatInd(key, int(index)) },
		CreateAt:    runtime.CreateAt,
		Raise:       (*Object).Raise,
		Speed:       s.Balance.Float,
		CastSound:   func(id int32) sound.ID { return s.Spells.DefByInd(spell.ID(id)).GetCastSound() },
		Audio:       s.Audio.EventPos,
		Inform: func(index uint8, code byte, value int32) {
			s.NetInformTextMsg(ntype.PlayerInd(index), code, int(value))
		},
	})
}
