package legacy

import (
	"sync/atomic"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type worldOwnerState struct {
	tile_coordinates              unsafe.Pointer
	focusGainCallbacks_68C73C     unsafe.Pointer
	focusLossCallbacks_68C740     unsafe.Pointer
	quickbar_data                 unsafe.Pointer
	secret_wall_head              unsafe.Pointer
	local_player_word             uintptr
	focusGainCallbackCount_68C744 int32
	focusLossCallbackCount_68C748 int32
}

var worldOwnerStorage, _ = alloc.New(worldOwnerState{})

// Keep a typed reference alongside the uintptr mirror consumed by legacy C.
var currentPlayer8531A02576 atomic.Pointer[server.Player]

func Get_dword_8531A0_2576() *server.Player {
	return currentPlayer8531A02576.Load()
}
func Set_dword_8531A0_2576(p *server.Player) {
	currentPlayer8531A02576.Store(p)
	worldOwnerStorage.local_player_word = uintptr(p.C())
}

func quickBarBase45DA50() unsafe.Pointer {
	return worldOwnerStorage.quickbar_data
}

func worldTileHeadCell411160() unsafe.Pointer {
	return unsafe.Pointer(&worldOwnerStorage.tile_coordinates)
}

func AsDrawableP(p unsafe.Pointer) *client.Drawable {
	return (*client.Drawable)(p)
}
