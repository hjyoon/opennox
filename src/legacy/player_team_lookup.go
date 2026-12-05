package legacy

import (
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 0048F671 (PE32 file offset 0x8F671) stores the local net code at 0085319C.
var clientPlayerNetCode uint32

func ClientPlayerNetCode() int {
	return int(clientPlayerNetCode)
}

func ClientSetPlayerNetCode(id int) {
	clientPlayerNetCode = uint32(id)
}

func lookupPlayerByNetCode417040(id uint32) *server.Player {
	players := &GetServer().S().Players
	for i := 0; ; i++ {
		p := players.ByIndRaw(ntype.PlayerInd(i))
		if p == nil {
			return nil
		}
		if p.IsActive() && p.NetCodeVal == id {
			p.PlayerInd = byte(i)
			return p
		}
	}
}
