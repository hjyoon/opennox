package legacy

import (
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type remoteConsoleGrant struct {
	player *server.Player // Player pointer at PE32 grant-node offset 0x0C.
	token  *int32         // Status token corresponding to the original node address.
}

const remoteConsoleGrantsInitializedOffset_74E66C = 1548504

// GAME.EXE 004D11A9 initializes the list head at 0074E660.
var remoteConsoleGrants []remoteConsoleGrant

func remoteConsoleGrantIndex(playerIndex int) int {
	for i, grant := range remoteConsoleGrants {
		if grant.player.Index() == playerIndex {
			return i
		}
	}
	return -1
}

func InitRemoteConsoleGrants_4D11A0() {
	*memmap.PtrUint32(0x5D4594, remoteConsoleGrantsInitializedOffset_74E66C) = 1
}

func ClearRemoteConsoleGrants_4D11D0() {
	for _, grant := range remoteConsoleGrants {
		alloc.Free(grant.token)
	}
	remoteConsoleGrants = nil
}

func GrantRemoteConsoleAccess_4D1210(playerIndex int) {
	playerIndex = int(int32(playerIndex))
	if remoteConsoleGrantIndex(playerIndex) >= 0 {
		return
	}
	player := GetServer().S().Players.ByInd(ntype.PlayerInd(playerIndex))
	if player == nil {
		return
	}
	token, free := alloc.Calloc(1, unsafe.Sizeof(int32(0)))
	if token == nil {
		free()
		return
	}
	remoteConsoleGrants = append(remoteConsoleGrants, remoteConsoleGrant{player, (*int32)(token)})
}

func revokeRemoteConsoleAccess_4D1250(playerIndex int32) *int32 {
	i := remoteConsoleGrantIndex(int(playerIndex))
	if i < 0 {
		return nil
	}
	token := remoteConsoleGrants[i].token
	remoteConsoleGrants = slices.Delete(remoteConsoleGrants, i, i+1)
	alloc.Free(token)
	// The original ABI returns the released entry's address as a status token.
	return token
}

func HasRemoteConsoleAccess_4D12A0(playerIndex int) int {
	return bool2int(remoteConsoleGrantIndex(int(int32(playerIndex))) >= 0)
}
