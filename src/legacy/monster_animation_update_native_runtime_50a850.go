package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

// Keep the child lazy: completed, attack and nil-table paths need no server.
var monsterAnimationUpdateRuntimeNative50A850 = func() server.MonsterAnimationUpdateNativeRuntime50A850 {
	return server.MonsterAnimationUpdateNativeRuntime50A850{
		Animation: func(unit *server.Object) *server.MonsterAnim {
			return server.MonsterNPCAnimationNative533D00(unit, monsterNPCAnimationRuntimeNative533D00())
		},
	}
}
