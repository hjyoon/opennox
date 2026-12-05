package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func playerBotCreateAllocate4FA700() *server.MonsterUpdateData {
	p, _ := alloc.Calloc(1, unsafe.Sizeof(server.MonsterUpdateData{}))
	return (*server.MonsterUpdateData)(p)
}

func playerBotCreateRuntime4FA700() server.PlayerBotCreateRuntime4FA700 {
	if rt := playerBotCreateRuntimeOverride4FA700; rt != nil {
		return *rt
	}
	return server.PlayerBotCreateRuntime4FA700{
		Allocate: playerBotCreateAllocate4FA700,
		TypeID: func(name string) uint32 {
			return uint32(GetServer().S().Types.IndByID(name))
		},
		Definition: func(id uint32) *server.MonsterDef {
			return MonsterDefinitionByType_517560(int(id))
		},
		FPS: func() uint32 {
			return GetServer().S().TickRate()
		},
		Random: func(min, max int32) int32 {
			return int32(GetServer().S().Rand.Other.Int(int(min), int(max)))
		},
	}
}

var playerBotCreateRuntimeOverride4FA700 *server.PlayerBotCreateRuntime4FA700

func Nox_xxx_playerBotCreate_4FA700(unit *server.Object) { createPlayerBot4FA700(unit) }

func createPlayerBot4FA700(unit *server.Object) uint32 {
	return unit.PlayerBotCreate4FA700(playerBotCreateRuntime4FA700())
}
