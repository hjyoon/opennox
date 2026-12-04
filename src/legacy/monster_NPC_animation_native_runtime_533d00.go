package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Construction only creates lazy callbacks. Idle NPC and nil-table paths
// must return without requesting a server or animation frame provider.
var monsterNPCAnimationRuntimeNative533D00 = func() server.MonsterNPCAnimationNativeRuntime533D00 {
	return server.MonsterNPCAnimationNativeRuntime533D00{
		WeaponAnimation: server.PlayerWeaponAnimation,
		Frames: func(index int32) (int32, int32) {
			frames, duration := playerAnimFrames4F9F90(int(index))
			return int32(frames), int32(duration)
		},
		Selector: func(unit *server.Object) int32 {
			return server.MonsterAnimationNative533790(unit, monsterAnimationRuntimeNative533790())
		},
		Scratch: func() *server.MonsterAnim {
			return (*server.MonsterAnim)(memmap.PtrOff(0x5D4594, 2487964))
		},
	}
}
