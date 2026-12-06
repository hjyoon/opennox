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

// lookupPlayerByNetCode417040 finds the first active slot with this 32-bit
// net code and records its slot index. GAME.EXE PE32 file offset 0x017040.
func lookupPlayerByNetCode417040(netCode uint32) *server.Player {
	players := &GetServer().S().Players
	for slotIndex := 0; ; slotIndex++ {
		player := players.ByIndRaw(ntype.PlayerInd(slotIndex))
		if player == nil {
			return nil
		}
		if player.IsActive() && player.NetCodeVal == netCode {
			player.PlayerInd = byte(slotIndex)
			return player
		}
	}
}
