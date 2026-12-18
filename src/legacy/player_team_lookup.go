package legacy

import "github.com/opennox/opennox/v1/server"

// GAME.EXE 0048F671 (PE32 file offset 0x8F671) stores the local net code at 0085319C.
var clientPlayerNetCode uint32

func ClientPlayerNetCode() int {
	return int(clientPlayerNetCode)
}

func ClientSetPlayerNetCode(id int) {
	clientPlayerNetCode = uint32(id)
}

// lookupPlayerByNetCode417040 binds the original lookup to the current server.
func lookupPlayerByNetCode417040(netCode uint32) *server.Player {
	return GetServer().S().Players.ByNetCode_417040(netCode)
}
