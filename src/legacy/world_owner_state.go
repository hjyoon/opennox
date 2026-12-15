package legacy

import (
	"sync/atomic"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 0047706E reads the local drawable pointer at 00852980.
const localPlayerDrawableOffset_852980 = 0x852980 - 0x852978

type worldOwnerState struct {
	floorTileRows_85B7C0          unsafe.Pointer // GAME.EXE 004D14EC indexes the row pointer table.
	focusGainCallbacks_68C73C     unsafe.Pointer
	focusLossCallbacks_68C740     unsafe.Pointer
	quickbarData_5A7968           unsafe.Pointer // GAME.EXE pointer slot. Bridge record +0x0C on 32-bit hosts.
	secret_wall_head              unsafe.Pointer
	localClientPlayerWord_853BB0  uintptr
	focusGainCallbackCount_68C744 int32
	focusLossCallbackCount_68C748 int32
}

var worldOwnerStorage, _ = alloc.New(worldOwnerState{})

// Keep a typed reference alongside the uintptr mirror consumed by legacy C.
var localClientPlayer_853BB0 atomic.Pointer[server.Player]

func LocalClientPlayer_853BB0() *server.Player {
	return localClientPlayer_853BB0.Load()
}
func SetLocalClientPlayer_853BB0(player *server.Player) {
	localClientPlayer_853BB0.Store(player)
	worldOwnerStorage.localClientPlayerWord_853BB0 = uintptr(player.C())
}

func localPlayerDrawable_852980() *client.Drawable {
	return AsDrawableP(*memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980))
}

func quickBarBase45DA50() unsafe.Pointer {
	return worldOwnerStorage.quickbarData_5A7968
}

func worldTileHeadCell411160() unsafe.Pointer {
	return unsafe.Pointer(&worldOwnerStorage.floorTileRows_85B7C0)
}

func AsDrawableP(p unsafe.Pointer) *client.Drawable {
	return (*client.Drawable)(p)
}
